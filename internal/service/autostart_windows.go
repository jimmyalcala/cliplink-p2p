//go:build windows

package service

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const taskName = "ClipLink"

// InstallAutostart creates a Windows Task Scheduler task to start ClipLink on login.
func InstallAutostart(execPath, peerAddr, password string) error {
	args := []string{"run"}
	if peerAddr != "" {
		args = append(args, peerAddr)
	}
	args = append(args, "-p", password)

	argStr := strings.Join(args, " ")

	// Create scheduled task that runs at logon
	cmd := exec.Command("schtasks", "/Create",
		"/TN", taskName,
		"/TR", fmt.Sprintf(`"%s" %s`, execPath, argStr),
		"/SC", "ONLOGON",
		"/RL", "HIGHEST",
		"/F", // force overwrite if exists
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("create scheduled task: %w", err)
	}

	return nil
}

// UninstallAutostart removes the Windows Task Scheduler task.
func UninstallAutostart() error {
	cmd := exec.Command("schtasks", "/Delete", "/TN", taskName, "/F")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// IsAutostartInstalled checks if the scheduled task exists.
func IsAutostartInstalled() bool {
	cmd := exec.Command("schtasks", "/Query", "/TN", taskName)
	return cmd.Run() == nil
}
