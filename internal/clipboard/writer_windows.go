//go:build windows

package clipboard

import (
	"os/exec"
	"strings"
)

// WriteText writes text content to the Windows clipboard using PowerShell with UTF-8.
func WriteText(content string) error {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		"[Console]::InputEncoding = [System.Text.Encoding]::UTF8; $input | Set-Clipboard")
	cmd.Stdin = strings.NewReader(content)
	return cmd.Run()
}
