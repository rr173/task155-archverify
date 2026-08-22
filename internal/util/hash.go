package util

import (
	"crypto/sha256"
	"encoding/hex"
)

// SHA256Hex 返回字符串的 sha256 十六进制摘要（用于原文哈希去重）。
func SHA256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
