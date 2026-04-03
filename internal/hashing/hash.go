package hashing

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// SHA256 returns the hex-encoded SHA-256 hash of the given content.
// Line endings are normalized to \n before hashing for cross-platform consistency.
func SHA256(content string) string {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	h := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(h[:])
}
