package publish

import (
	"crypto/rand"
	"encoding/hex"

	"task155-archverify/internal/util"
)

// NewToken 生成发布令牌。
func NewToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return "pub-" + util.NewID("tok") + "-" + hex.EncodeToString(b)[:8]
}
