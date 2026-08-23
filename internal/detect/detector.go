package detect

import (
	"task155-archverify/internal/model"
	"task155-archverify/internal/rule"
	"task155-archverify/internal/util"
)

// ManualMark 人工标记的命中区间。
type ManualMark struct {
	Start    int
	End      int
	Category string
	Comment  string
}

// ValidateManualMark 校验人工标记区间是否落在文档边界内且语义合法。
// 非法区间（负下标、逆序、超出 content 长度、零长度）返回 ErrInvalidInput，
// 由调用方据此向客户端返回 4xx，且不写入任何命中。
func ValidateManualMark(content string, mk ManualMark) error {
	n := len(content)
	if mk.Start < 0 || mk.End < 0 {
		return model.ErrInvalidInput
	}
	if mk.Start > mk.End {
		return model.ErrInvalidInput
	}
	if mk.Start >= n || mk.End > n {
		return model.ErrInvalidInput
	}
	if mk.Start == mk.End {
		return model.ErrInvalidInput
	}
	return nil
}

// Detect 在文档内容上运行规则 + 例外 + 人工标记，产出命中坐标列表。
func Detect(docID, content string, rs model.RuleSet, marks []ManualMark) ([]model.Hit, error) {
	for _, mk := range marks {
		if err := ValidateManualMark(content, mk); err != nil {
			return nil, err
		}
	}
	compiled, err := rule.CompileRules(rs.Rules)
	if err != nil {
		return nil, err
	}
	matches := rule.MatchAll(content, rs.Rules, compiled)
	var hits []model.Hit
	for _, m := range matches {
		hits = append(hits, model.Hit{
			ID:       util.NewID("hit"),
			DocID:    docID,
			RuleID:   m.RuleID,
			Category: m.Category,
			Start:    m.Start,
			End:      m.End,
			Snippet:  snippet(content, m.Start, m.End),
			Source:   m.Source,
			Reviewed: false,
		})
	}
	for _, mk := range marks {
		hits = append(hits, model.Hit{
			ID:       util.NewID("hit"),
			DocID:    docID,
			RuleID:   "manual",
			Category: mk.Category,
			Start:    mk.Start,
			End:      mk.End,
			Snippet:  snippet(content, mk.Start, mk.End),
			Source:   "manual",
			Reviewed: false,
		})
	}
	return hits, nil
}

func snippet(s string, start, end int) string {
	if start < 0 || end > len(s) || start > end {
		return ""
	}
	if end-start > 64 {
		return s[start:end][:64]
	}
	return s[start:end]
}
