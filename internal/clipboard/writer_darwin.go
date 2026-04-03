//go:build darwin

package clipboard

import (
	"os/exec"
	"strings"
)

// WriteText writes text content to the macOS clipboard using pbcopy.
func WriteText(content string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(content)
	return cmd.Run()
}
