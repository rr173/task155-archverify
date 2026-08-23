package verify

import "task155-archverify/internal/model"

// Classify 依据命中分布给出核验结论。
// 规则：存在 exception 命中 → forbid；存在未复核 manual 命中 → review；
// manual 命中的最终复核为 confirm/escalate → forbid（确认敏感/升级禁止，阻止发布，
// 须由后续 dismiss 明确改判方可解除）；manual 命中最终复核为 dismiss → 视为误报消解；
// 否则 publish。
// 复核按时间顺序遍历，同一命中后写覆盖前写，即"最新决策胜出"。
func Classify(hits []model.Hit, reviews []model.Review) model.ConclusionResult {
	res := model.ConclusionResult{Conclusion: model.ConclusionPublish}
	// 聚合每个命中的最终决策（reviews 按 created_at ASC 返回，后写覆盖前写）。
	finalDecision := map[string]string{}
	for _, r := range reviews {
		switch r.Decision {
		case "confirm", "dismiss", "escalate":
			finalDecision[r.HitID] = r.Decision
		}
	}
	forbidden, pending := 0, 0
	for _, h := range hits {
		res.HitCount++
		switch h.Source {
		case "exception":
			forbidden++
		case "manual":
			switch finalDecision[h.ID] {
			case "confirm", "escalate":
				// 人工确认敏感或升级禁止：阻止发布。
				forbidden++
			case "dismiss":
				// 误报：消解，不再阻塞。
			default:
				// 未复核：待人工复核。
				pending++
			}
		}
	}
	res.ForbidHits = forbidden
	res.ReviewHits = pending
	switch {
	case forbidden > 0:
		res.Conclusion = model.ConclusionForbid
		res.Reason = "存在禁止外泄项"
	case pending > 0:
		res.Conclusion = model.ConclusionReview
		res.Reason = "存在待人工复核的敏感项"
	default:
		res.Conclusion = model.ConclusionPublish
		res.Reason = "未发现禁止项且无需复核"
	}
	return res
}
