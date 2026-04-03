//go:build darwin

package clipboard

import (
	"os/exec"
	"strings"
)

// ReadText reads text content from the macOS clipboard using pbpaste.
func ReadText() (string, error) {
	cmd := exec.Command("pbpaste")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\n"), nil
}
