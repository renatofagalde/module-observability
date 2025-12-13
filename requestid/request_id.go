package requestid

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

func NormalizeOrGenerate(current string) string {
	cur := strings.TrimSpace(current)
	if cur != "" {
		return cur
	}
	b := make([]byte, 16) // 32 hex chars
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
