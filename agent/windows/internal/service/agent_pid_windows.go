//go:build windows

package service

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// AgentPIDPath returns data/agent.pid beside the config file.
func AgentPIDPath(configPath string) string {
	dir := filepath.Dir(configPath)
	return filepath.Join(dir, "data", "agent.pid")
}

// WriteAgentPID records the running agent process ID beside config.
func WriteAgentPID(configPath string, pid int) error {
	return WriteAgentPIDFile(AgentPIDPath(configPath), pid)
}

// writeRunningPID records this process ID under dataDir.
func writeRunningPID(dataDir string) error {
	if dataDir == "" {
		return nil
	}
	return WriteAgentPIDFile(filepath.Join(dataDir, "agent.pid"), os.Getpid())
}

// WriteAgentPIDFile writes pid to an absolute path.
func WriteAgentPIDFile(path string, pid int) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strconv.Itoa(pid)), 0o600)
}

// ReadAgentPID reads the last recorded PID, if any.
func ReadAgentPID(configPath string) (int, bool) {
	path := AgentPIDPath(configPath)
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return 0, false
	}
	return pid, true
}

