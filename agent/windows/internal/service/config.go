package service

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"rukiq/agent/internal/models"
	"rukiq/agent/pkg/winutil"
)

// Config holds runtime agent settings.
type Config struct {
	Server   models.ServerConfig `yaml:"server"`
	Agent    AgentConfig         `yaml:"agent"`
	Logging  LoggingConfig       `yaml:"logging"`
	Features FeaturesConfig      `yaml:"features"`
}

// AgentConfig defines local agent behavior.
type AgentConfig struct {
	DeviceID           string        `yaml:"device_id"`
	Hostname           string        `yaml:"hostname"`
	CollectionInterval time.Duration `yaml:"collection_interval"`
	UploadInterval     time.Duration `yaml:"upload_interval"`
	ScreenshotInterval time.Duration `yaml:"screenshot_interval"`
	FocusPollInterval  time.Duration `yaml:"focus_poll_interval"`
	DataDir            string        `yaml:"data_dir"`
}

// LoggingConfig defines log verbosity.
type LoggingConfig struct {
	Level string `yaml:"level"`
}

// FeaturesConfig toggles individual collectors (slim agent).
type FeaturesConfig struct {
	App          bool `yaml:"app"`
	Browser      bool `yaml:"browser"`
	Screenshot   bool `yaml:"screenshot"`
	SystemEvents bool `yaml:"system_events"`
}

// Defaults returns a production-safe default configuration.
func Defaults() Config {
	return Config{
		Server: models.ServerConfig{
			BaseURL:  "https://api.example.com/v1",
			Timeout:  30 * time.Second,
			RetryMax: 3,
		},
		Agent: AgentConfig{
			CollectionInterval: time.Minute,
			UploadInterval:     time.Minute,
			ScreenshotInterval: time.Minute,
			FocusPollInterval:  2 * time.Second,
		},
		Logging: LoggingConfig{Level: "info"},
		Features: FeaturesConfig{
			App:          true,
			Browser:      true,
			Screenshot:   true,
			SystemEvents: true,
		},
	}
}

// LoadConfig reads YAML from path or searches beside the executable.
func LoadConfig(path string) (Config, error) {
	cfg := Defaults()
	resolved, err := ResolveConfigPath(path)
	if err != nil {
		return cfg, fmt.Errorf("resolve config path: %w", err)
	}
	path = resolved
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return applyDataDir(cfg, path)
		}
		return cfg, fmt.Errorf("read config %q: %w", path, err)
	}
	if err := decodeYAML(data, &cfg); err != nil {
		return cfg, err
	}
	return applyDataDir(cfg, path)
}

func applyDataDir(cfg Config, configPath string) (Config, error) {
	if cfg.Agent.DataDir != "" {
		cfg.Agent.DataDir = winutil.ExpandEnv(cfg.Agent.DataDir)
		return cfg, nil
	}
	cfg.Agent.DataDir = filepath.Join(filepath.Dir(configPath), "data")
	return cfg, nil
}

func defaultDataDir() (string, error) {
	root, err := ResolveInstallRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "data"), nil
}
