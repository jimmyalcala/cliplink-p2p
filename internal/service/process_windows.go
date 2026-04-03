//go:build windows

package service

import (
	"os"
)

// IsRunning checks if the process with the stored PID is alive.
func IsRunning() (bool, int) {
	pid := ReadPID()
	if pid == 0 {
		return false, 0
	}
	// On Windows, best effort — trust the PID file
	_, err := os.FindProcess(pid)
	if err != nil {
		RemovePID()
		return false, 0
	}
	return true, pid
}

// StopProcess kills the running process on Windows.
func StopProcess() error {
	pid := ReadPID()
	if pid == 0 {
		return nil
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		RemovePID()
		return err
	}
	err = process.Kill()
	RemovePID()
	return err
}
