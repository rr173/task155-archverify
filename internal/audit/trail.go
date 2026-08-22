package audit

import (
	"task155-archverify/internal/store"
)

// 审计动作常量。
const (
	ActSubmit    = "submit"
	ActDuplicate = "submit_duplicate"
	ActVerify    = "verify"
	ActReview    = "review"
	ActPublish   = "publish"
	ActRevoke    = "publish_revoke"
	ActRecover   = "batch_recover"
)

// Trail 审计轨迹辅助，封装 store 的写操作。
type Trail struct {
	store *store.Store
}

// NewTrail 构造审计辅助。
func NewTrail(s *store.Store) *Trail { return &Trail{store: s} }

// Log 记录一条审计轨迹。
func (t *Trail) Log(docID, action, actor, detail string) error {
	return t.store.Log(docID, action, actor, detail)
}
