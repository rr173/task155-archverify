package verify

import (
	"task155-archverify/internal/detect"
	"task155-archverify/internal/model"
)

// Report 一次完整核验的报告。
type Report struct {
	Conclusion   model.ConclusionResult
	Hits         []model.Hit
	Masked       string
	Replacements []detect.Replacement
}

// Run 执行一次完整核验：检测 + 结论 + 脱敏文本。
func Run(docID, content string, rs model.RuleSet, marks []detect.ManualMark, reviews []model.Review) (Report, error) {
	hits, err := detect.Detect(docID, content, rs, marks)
	if err != nil {
		return Report{}, err
	}
	actionOf := func(ruleID string) string {
		for _, r := range rs.Rules {
			if r.ID == ruleID {
				return r.Action
			}
		}
		return "mask"
	}
	masked, reps := detect.MaskText(content, hits, actionOf)
	conclusion := Classify(hits, reviews)
	return Report{
		Conclusion:    conclusion,
		Hits:          hits,
		Masked:        masked,
		Replacements:  reps,
	}, nil
}
