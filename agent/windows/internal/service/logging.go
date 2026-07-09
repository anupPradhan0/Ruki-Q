package service

import (
	"io"
	"os"

	"rukiq/agent/pkg/logger"
)

// SetupAgentLogger writes to agent.log and stdout (stdout skipped when running as Windows service).
func SetupAgentLogger(cfg Config, serviceMode bool) (*logger.Logger, string, error) {
	var writers []io.Writer

	logFile, logPath, err := logger.OpenLogFile(cfg.Agent.DataDir)
	if err != nil {
		return nil, "", err
	}
	writers = append(writers, logFile)

	if !serviceMode {
		writers = append(writers, os.Stdout)
	}

	log := logger.NewMulti(writers...).WithLevel(cfg.Logging.Level)
	return log, logPath, nil
}
