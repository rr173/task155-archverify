package review

import (
	"task155-archverify/internal/model"
	"task155-archverify/internal/util"
)

// Decide 局部复核决策：confirm（确认敏感）/ dismiss（误报）/ escalate（升级禁止）。
func Decide(hit model.Hit, decision, reviewer, comment string) (model.Review, error) {
	if decision != "confirm" && decision != "dismiss" && decision != "escalate" {
		return model.Review{}, model.ErrInvalidInput
	}
	return model.Review{
		ID:       util.NewID("rev"),
		DocID:    hit.DocID,
		HitID:    hit.ID,
		Decision: decision,
		Reviewer: reviewer,
		Comment:  comment,
	}, nil
}
