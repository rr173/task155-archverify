package detect

import (
	"sort"
	"strings"

	"task155-archverify/internal/model"
)

// Replacement 单条替换记录。
type Replacement struct {
	Category string `json:"category"`
	Start    int    `json:"start"`
	End      int    `json:"end"`
	Original string `json:"original"`
	Masked   string `json:"masked"`
}

// actionRank 将动作映射为严格度秩：越大越严格（更保护），用于归并时在同一段文本上
// 多条规则命中时选出唯一胜出动作。未知动作按 mask 处理（与 maskFor 默认一致）。
func actionRank(action string) int {
	switch action {
	case "redact":
		return 3
	case "mask":
		return 2
	case "review", "allow":
		return 1
	default:
		return 2
	}
}

// coalesceSpan 归并后的一个不重叠覆盖区间，绑定唯一胜出命中及其动作。
type coalesceSpan struct {
	start, end int
	hit        model.Hit
	action     string
}

// CoalesceReplacements 将命中区间归并为不重叠覆盖区间，并为每个区间选出唯一胜出命中，
// 保证“同一覆盖区间只生成一个确定的替换结果”。
//
// 规则：exception 类命中不参与脱敏（仅作禁止标记），其余命中按 [Start,End) 归并；
// 相邻（仅接触、不重叠）的命中保持为各自独立的区间，不并入同一组。
// 组内胜出命中按动作严格度 > 区间长度 > RuleID（字典序）确定，确保结果稳定。
func CoalesceReplacements(content string, hits []model.Hit, actionOf func(ruleID string) string) []coalesceSpan {
	type cand struct {
		hit    model.Hit
		action string
	}
	var cands []cand
	for _, h := range hits {
		if h.Source == "exception" {
			continue
		}
		// 越界或空区间直接丢弃，避免 content 切片越界。
		if h.Start < 0 || h.End > len(content) || h.Start >= h.End {
			continue
		}
		cands = append(cands, cand{hit: h, action: actionOf(h.RuleID)})
	}
	if len(cands) == 0 {
		return nil
	}
	// 按起始升序、结束降序排序，使后续归并扫描确定且左对齐优先。
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].hit.Start != cands[j].hit.Start {
			return cands[i].hit.Start < cands[j].hit.Start
		}
		return cands[i].hit.End > cands[j].hit.End
	})

	build := func(gStart, gEnd int, group []cand) coalesceSpan {
		w := group[0]
		wRank := actionRank(w.action)
		wLen := w.hit.End - w.hit.Start
		for _, c := range group[1:] {
			r := actionRank(c.action)
			l := c.hit.End - c.hit.Start
			switch {
			case r > wRank:
			case r == wRank && l > wLen:
			case r == wRank && l == wLen && c.hit.RuleID < w.hit.RuleID:
			default:
				continue
			}
			w, wRank, wLen = c, r, l
		}
		return coalesceSpan{start: gStart, end: gEnd, hit: w.hit, action: w.action}
	}

	var out []coalesceSpan
	gStart, gEnd := cands[0].hit.Start, cands[0].hit.End
	group := []cand{cands[0]}
	for i := 1; i < len(cands); i++ {
		c := cands[i]
		if c.hit.Start < gEnd { // 重叠或重复 → 并入当前组
			if c.hit.End > gEnd {
				gEnd = c.hit.End
			}
			group = append(group, c)
			continue
		}
		// 不重叠（含相邻）→ 冲出当前组，开始新组
		out = append(out, build(gStart, gEnd, group))
		gStart, gEnd = c.hit.Start, c.hit.End
		group = []cand{c}
	}
	out = append(out, build(gStart, gEnd, group))
	return out
}

// MaskText 按命中区间生成脱敏文本与替换清单。
//
// 归并后的区间互不重叠，从后向前替换即得确定结果，避免重复替换或偏移错位。
// exception 类命中不脱敏，仅作为禁止标记；review 类不自动脱敏，留待复核。
func MaskText(content string, hits []model.Hit, actionOf func(ruleID string) string) (string, []Replacement) {
	spans := CoalesceReplacements(content, hits, actionOf)
	var reps []Replacement
	type span struct{ start, end int; repl string }
	apply := make([]span, 0, len(spans))
	for _, s := range spans {
		orig := content[s.start:s.end]
		masked := maskFor(s.action, orig)
		apply = append(apply, span{s.start, s.end, masked})
		reps = append(reps, Replacement{
			Category: s.hit.Category, Start: s.start, End: s.end, Original: orig, Masked: masked,
		})
	}
	out := content
	for i := len(apply) - 1; i >= 0; i-- {
		s := apply[i]
		out = out[:s.start] + s.repl + out[s.end:]
	}
	return out, reps
}

func maskFor(action, orig string) string {
	switch action {
	case "redact":
		return "***"
	case "review", "allow":
		return orig
	default: // mask
		if len(orig) <= 2 {
			return "**"
		}
		return string(orig[0]) + strings.Repeat("*", len(orig)-2) + string(orig[len(orig)-1])
	}
}
