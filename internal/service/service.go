package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Paths returns log and PID file paths.
func Paths() (logFile, pidFile string) {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".cliplink")
	logFile = filepath.Join(dir, "cliplink.log")
	pidFile = filepath.Join(dir, "cliplink.pid")
	return
}

// EnsureDir creates ~/.cliplink if needed.
func EnsureDir() error {
	home, _ := os.UserHomeDir()
	return os.MkdirAll(filepath.Join(home, ".cliplink"), 0700)
}

// ReadPID reads the PID from file. Returns 0 if not found.
func ReadPID() int {
	_, pidFile := Paths()
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return 0
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0
	}
	return pid
}

// WritePID writes a PID to the PID file.
func WritePID(pid int) error {
	_, pidFile := Paths()
	return os.WriteFile(pidFile, []byte(fmt.Sprintf("%d", pid)), 0600)
}

// RemovePID removes the PID file.
func RemovePID() {
	_, pidFile := Paths()
	os.Remove(pidFile)
}

// StatusInfo holds runtime status written by the agent process.
type StatusInfo struct {
	Mode     string   `json:"mode"`      // "listening" or "connected"
	PeerAddr string   `json:"peer_addr"` // peer IP if connecting
	Peers    []string `json:"peers"`     // connected peer addresses
}

func statusFilePath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cliplink", "status.json")
}

// WriteStatus saves the current status to disk.
func WriteStatus(info StatusInfo) {
	data, _ := json.Marshal(info)
	os.WriteFile(statusFilePath(), data, 0600)
}

// ReadStatus reads the current status from disk.
func ReadStatus() *StatusInfo {
	data, err := os.ReadFile(statusFilePath())
	if err != nil {
		return nil
	}
	var info StatusInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil
	}
	return &info
}

// RemoveStatus removes the status file.
func RemoveStatus() {
	os.Remove(statusFilePath())
}
