package model

import "time"

// Document 待公开核验的档案文档。
type Document struct {
	ID          string
	Title       string
	Content     string
	ContentHash string
	RuleSetID   string
	RuleVersion int    // 核验所用规则集版本（去重维度之一：同原文在不同规则集/版本下分别保存）
	Status      string // pending / verified / published / revoked
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// RuleSet 脱敏规则集（带版本）。
type RuleSet struct {
	ID        string
	Name      string
	Version   int
	Rules     []Rule
	CreatedAt time.Time
}

// Rule 单条脱敏规则。
type Rule struct {
	ID          string
	Type        string // pii / pattern / exception
	Category    string // phone/email/idcard/name/address ...
	Pattern     string
	Action      string // mask / redact / review / allow
	Priority    int
	Description string
}

// Hit 命中坐标（PII 定位结果）。
type Hit struct {
	ID        string
	DocID     string
	RuleID    string
	Category  string
	Start     int
	End       int
	Snippet   string
	Source    string // auto / manual / exception
	Reviewed  bool
	CreatedAt time.Time
}

// Review 局部复核记录。
type Review struct {
	ID        string
	DocID     string
	HitID     string
	Decision  string // confirm / dismiss / escalate
	Reviewer  string
	Comment   string
	CreatedAt time.Time
}

// PublishVersion 不可变发布版本。
type PublishVersion struct {
	ID            string
	DocID         string
	Version       int
	ContentHash   string
	RuleSetID     string
	RuleVersion   int
	Replacements  string // JSON 替换清单
	Token         string
	Status        string // active / revoked
	ParentVersion int
	CreatedAt     time.Time
}

// AuditEntry 审计轨迹。
type AuditEntry struct {
	ID        string
	DocID     string
	Action    string
	Actor     string
	Detail    string
	CreatedAt time.Time
}

// BatchJob 批量核验任务（支持断点恢复）。
type BatchJob struct {
	ID        string
	Status    string // running / paused / done / failed
	Total     int
	Processed int
	Cursor    int // 下一个待处理下标（断点）
	Items     string // JSON 输入持久化
	CreatedAt time.Time
	UpdatedAt time.Time
}

// 核验结论。
const (
	ConclusionPublish = "publish" // 可发布
	ConclusionReview  = "review"  // 待复核
	ConclusionForbid  = "forbid"  // 禁止发布
)

// 文档状态。
const (
	DocPending   = "pending"
	DocVerified  = "verified"
	DocPublished = "published"
	DocRevoked   = "revoked"
)

// 发布版本状态。
const (
	PubActive  = "active"
	PubRevoked = "revoked"
)

// 批处理状态。
const (
	BatchRunning = "running"
	BatchPaused  = "paused"
	BatchDone    = "done"
	BatchFailed  = "failed"
)

// ConclusionResult 单次核验的结论聚合。
type ConclusionResult struct {
	DocID        string
	Conclusion   string // publish / review / forbid
	HitCount     int
	ReviewCount  int
	ForbidHits   int
	ReviewHits   int
	Published    bool
	PublishToken string
	Reason       string
}
