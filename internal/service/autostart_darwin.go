//go:build darwin

package service

import (
	"fmt"
	"os"
	"path/filepath"
)

const plistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.medanosoft.cliplink</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
        <string>run</string>
        %s
        <string>-p</string>
        <string>%s</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>%s</string>
    <key>StandardErrorPath</key>
    <string>%s</string>
</dict>
</plist>`

func plistPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", "com.medanosoft.cliplink.plist")
}

// InstallAutostart creates a launchd plist to start ClipLink on login.
func InstallAutostart(execPath, peerAddr, password string) error {
	logFile, _ := Paths()

	peerArg := ""
	if peerAddr != "" {
		peerArg = fmt.Sprintf("<string>%s</string>", peerAddr)
	}

	content := fmt.Sprintf(plistTemplate, execPath, peerArg, password, logFile, logFile)

	path := plistPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create LaunchAgents dir: %w", err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("write plist: %w", err)
	}

	return nil
}

// UninstallAutostart removes the launchd plist.
func UninstallAutostart() error {
	path := plistPath()
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// IsAutostartInstalled checks if the plist exists.
func IsAutostartInstalled() bool {
	_, err := os.Stat(plistPath())
	return err == nil
}
