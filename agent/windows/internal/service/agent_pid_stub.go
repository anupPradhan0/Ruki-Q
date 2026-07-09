//go:build !windows

package service

func writeRunningPID(dataDir string) error { return nil }
