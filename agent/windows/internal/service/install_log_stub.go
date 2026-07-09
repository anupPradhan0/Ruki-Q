//go:build !windows

package service

func LogInstall(configPath, level, msg string)              {}
func AppendSpawnLog(configPath, line string)               {}
func AppendCrashLog(configPath, msg string)               {}
func AppendCrashLogDataDir(dataDir, msg string)           {}
func LogSpawnHealth(configPath string, pid int)           {}
func IsProcessAlive(pid int) bool                         { return false }
func TasklistHasAgent() bool                              { return false }
func PrintDiagnose(configPath string) error               { return nil }
