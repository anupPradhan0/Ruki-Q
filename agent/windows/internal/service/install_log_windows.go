//go:build windows

package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// LogDir returns data/logs beside config.
func LogDir(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), "data", "logs")
}

func appendLogFile(configPath, name, level, msg string) {
	dir := LogDir(configPath)
	_ = os.MkdirAll(dir, 0o700)
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s level=%s %s\n", time.Now().Format(time.RFC3339), level, msg)
}

// LogInstall writes to data/logs/install.log.
func LogInstall(configPath, level, msg string) {
	appendLogFile(configPath, "install.log", level, msg)
}

// AppendSpawnLog writes to data/logs/spawn.log.
func AppendSpawnLog(configPath, line string) {
	appendLogFile(configPath, "spawn.log", "info", line)
}

// AppendCrashLog writes to data/logs/crash.log.
func AppendCrashLog(configPath, msg string) {
	appendLogFile(configPath, "crash.log", "error", msg)
}

// AppendCrashLogDataDir writes crash log when only data dir is known.
func AppendCrashLogDataDir(dataDir, msg string) {
	if dataDir == "" {
		return
	}
	dir := filepath.Join(dataDir, "logs")
	_ = os.MkdirAll(dir, 0o700)
	path := filepath.Join(dir, "crash.log")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s level=error %s\n", time.Now().Format(time.RFC3339), msg)
}

// LogPaths returns standard log file paths for a config.
func LogPaths(configPath string) map[string]string {
	dir := LogDir(configPath)
	return map[string]string{
		"install":    filepath.Join(dir, "install.log"),
		"spawn":      filepath.Join(dir, "spawn.log"),
		"agent":      filepath.Join(dir, "agent.log"),
		"bootstrap":  filepath.Join(dir, "bootstrap.log"),
		"crash":      filepath.Join(dir, "crash.log"),
		"agent_pid":  AgentPIDPath(configPath),
	}
}

// IsProcessAlive reports whether a PID is still running.
func IsProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	const processQueryLimited = 0x1000
	handle, err := syscall.OpenProcess(processQueryLimited, false, uint32(pid))
	if err != nil {
		return tasklistHasPID(pid)
	}
	_ = syscall.CloseHandle(handle)
	return true
}

func tasklistHasPID(pid int) bool {
	out, err := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/NH").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), strconv.Itoa(pid))
}

// TasklistHasAgent reports whether Ruki-Q.exe is in tasklist.
func TasklistHasAgent() bool {
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq Ruki-Q.exe", "/NH").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "Ruki-Q.exe")
}

// LogSpawnHealth checks child PID at intervals and logs results.
func LogSpawnHealth(configPath string, pid int) {
	if pid <= 0 {
		return
	}
	for _, delay := range []time.Duration{time.Second, 5 * time.Second} {
		time.Sleep(delay)
		alive := IsProcessAlive(pid)
		agentListed := TasklistHasAgent()
		AppendSpawnLog(configPath, fmt.Sprintf("health_check after=%s pid=%d alive=%v tasklist_agent=%v",
			delay, pid, alive, agentListed))
		if !alive {
			AppendCrashLog(configPath, fmt.Sprintf("spawned pid=%d exited before %s", pid, delay))
		}
	}
}

// PrintDiagnose prints log paths, tails, status, and tasklist.
func PrintDiagnose(configPath string) error {
	configPath, err := AbsPath(configPath)
	if err != nil {
		return err
	}
	fmt.Println("=== Ruki-Q diagnose ===")
	fmt.Println("Config:", configPath)
	paths := LogPaths(configPath)
	for name, path := range paths {
		fmt.Printf("\n--- %s: %s ---\n", name, path)
		tailFile(path, 20)
	}
	fmt.Println("\n--- tasklist Ruki-Q.exe ---")
	out, _ := exec.Command("tasklist", "/FI", "IMAGENAME eq Ruki-Q.exe", "/NH").Output()
	fmt.Print(string(out))
	fmt.Println("\n--- status ---")
	_ = PrintEasyStatus()
	return nil
}

func tailFile(path string, n int) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("(not found)")
		return
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) == 0 {
		fmt.Println("(empty)")
		return
	}
	start := 0
	if len(lines) > n {
		start = len(lines) - n
	}
	for _, line := range lines[start:] {
		fmt.Println(line)
	}
}
