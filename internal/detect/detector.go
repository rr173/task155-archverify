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
func Detect(docID, content string, rs model.RuleSet, marks []ManualMark) ([]model.Hit, error) {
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
	hits = resolveOverlaps(hits)
	return hits, nil
}

// resolveOverlaps 解决命中区间重叠，确保例外压制自动/人工命中。
//
// 规则例外（exception）的覆盖范围内不得再被自动脱敏或人工标记替换：凡与
// 任意 exception 区间相交的 auto / manual 命中一律丢弃，使该区间保持原文并
// 交由 exception 的禁止标记处理。exception 之间互不压制。其余命中保持原序。
func resolveOverlaps(hits []model.Hit) []model.Hit {
	var exceptions []model.Hit
	for _, h := range hits {
		if h.Source == "exception" {
			exceptions = append(exceptions, h)
		}
	}
	if len(exceptions) == 0 {
		return hits
	}
	out := hits[:0:0] // 新切片，避免就地改写导致歧义
	out = append(out, exceptions...)
	for _, h := range hits {
		if h.Source == "exception" {
			continue
		}
		if overlapsAny(h.Start, h.End, exceptions) {
			continue // 被例外覆盖，丢弃以保持原文
		}
		out = append(out, h)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out
}

// overlapsAny 判断 [start,end) 是否与任一例外区间相交（含部分重叠与完全包含）。
func overlapsAny(start, end int, exceptions []model.Hit) bool {
	for _, e := range exceptions {
		if start < e.End && e.Start < end {
			return true
		}
	}
	return false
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
