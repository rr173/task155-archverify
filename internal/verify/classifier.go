package verify

import "task155-archverify/internal/model"

// Classify 依据命中分布给出核验结论。
// 规则：存在 exception 命中 → forbid；存在未复核 manual 命中 → review；否则 publish。
func Classify(hits []model.Hit, reviews []model.Review) model.ConclusionResult {
	res := model.ConclusionResult{Conclusion: model.ConclusionPublish}
	reviewedHits := map[string]bool{}
	for _, r := range reviews {
		// confirm/dismiss/escalate 任一决策都表示该人工命中已消解（不再阻塞）。
		if r.Decision == "confirm" || r.Decision == "dismiss" || r.Decision == "escalate" {
			reviewedHits[r.HitID] = true
		}
	}
	forbidden, pending := 0, 0
	for _, h := range hits {
		res.HitCount++
		switch h.Source {
		case "exception":
			forbidden++
		case "manual":
			if !reviewedHits[h.ID] {
				pending++
			}
		}
	}
	res.ForbidHits = forbidden
	res.ReviewHits = pending
	switch {
	case forbidden > 0:
		res.Conclusion = model.ConclusionForbid
		res.Reason = "存在禁止外泄标记"
	case pending > 0:
		res.Conclusion = model.ConclusionReview
		res.Reason = "存在待人工复核的敏感项"
	default:
		res.Conclusion = model.ConclusionPublish
		res.Reason = "未发现禁止项且无需复核"
	}
	return res
}
