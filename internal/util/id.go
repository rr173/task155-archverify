package util

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// NewID 生成带前缀的随机 ID，含时间戳便于排序与排查。
func NewID(prefix string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return prefix + "-" + time.Now().Format("20060102150405")
	}
	return prefix + "-" + time.Now().Format("20060102150405") + "-" + hex.EncodeToString(b)
}
