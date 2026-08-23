package detect

import (
	"sort"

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

// Detect 在文档内容上运行规则 + 例外 + 人工标记，产出命中坐标列表。
//
// 规则命中已由 rule.MatchAll 按位置归并（同位置仅保留 priority 最高者）。
// 人工标记以低 priority 追加，随后统一按 (start, priority) 重排与同位置归并，
// 使最终命中列表在“同位置多命中”时由 priority 决定唯一结果。
func Detect(docID, content string, rs model.RuleSet, marks []ManualMark) ([]model.Hit, error) {
	compiled, err := rule.CompileRules(rs.Rules)
	if err != nil {
		return nil, err
	}
	matches := rule.MatchAll(content, rs.Rules, compiled)
	hits := make([]model.Hit, 0, len(matches)+len(marks))
	for _, m := range matches {
		hits = append(hits, model.Hit{
			ID:       util.NewID("hit"),
			DocID:    docID,
			RuleID:   m.RuleID,
			Category: m.Category,
			Start:    m.Start,
			End:      m.End,
			Priority: m.Priority,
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
			Priority: 0, // 人工标记优先级最低，同位置时让位于规则命中
			Snippet:  snippet(content, mk.Start, mk.End),
			Source:   "manual",
			Reviewed: false,
		})
	}
	hits = mergeSamePositionHits(hits)
	return hits, nil
}

// mergeSamePositionHits 归并同位置（相同 start+end）的命中，保留 priority 最高者。
func mergeSamePositionHits(hits []model.Hit) []model.Hit {
	if len(hits) <= 1 {
		return hits
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Start != hits[j].Start {
			return hits[i].Start < hits[j].Start
		}
		return hits[i].Priority > hits[j].Priority
	})
	out := make([]model.Hit, 0, len(hits))
	for i := 0; i < len(hits); {
		j := i + 1
		for j < len(hits) && hits[j].Start == hits[i].Start && hits[j].End == hits[i].End {
			j++
		}
		out = append(out, hits[i])
		i = j
	}
	return out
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
