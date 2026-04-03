//go:build windows

package clipboard

import (
	"os/exec"
	"strings"
)

// ReadText reads text content from the Windows clipboard using PowerShell with UTF-8.
// Line endings are normalized to \n for cross-platform consistency.
func ReadText() (string, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		"[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Clipboard")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	text := strings.TrimRight(string(out), "\r\n")
	// Normalize line endings
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return text, nil
}
