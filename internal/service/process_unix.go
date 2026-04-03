//go:build darwin || linux

package service

import (
	"os"
	"syscall"
)

// IsRunning checks if the process with the stored PID is alive.
func IsRunning() (bool, int) {
	pid := ReadPID()
	if pid == 0 {
		return false, 0
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false, 0
	}
	if err := process.Signal(syscall.Signal(0)); err != nil {
		RemovePID()
		return false, 0
	}
	return true, pid
}

// StopProcess sends SIGTERM to the running process.
func StopProcess() error {
	pid := ReadPID()
	if pid == 0 {
		return nil
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	err = process.Signal(syscall.SIGTERM)
	RemovePID()
	return err
}
