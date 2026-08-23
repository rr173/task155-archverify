package review

import (
	"time"

	"task155-archverify/internal/model"
	"task155-archverify/internal/util"
)

// Decide 局部复核决策：confirm（确认敏感）/ dismiss（误报）/ escalate（升级禁止）。
// 记录创建时间，使存储按 created_at 排序时同一命中的多次复核"最新决策胜出"确定。
func Decide(hit model.Hit, decision, reviewer, comment string) (model.Review, error) {
	if decision != "confirm" && decision != "dismiss" && decision != "escalate" {
		return model.Review{}, model.ErrInvalidInput
	}
	return model.Review{
		ID:        util.NewID("rev"),
		DocID:     hit.DocID,
		HitID:     hit.ID,
		Decision:  decision,
		Reviewer:  reviewer,
		Comment:   comment,
		CreatedAt: time.Now(),
	}, nil
}
