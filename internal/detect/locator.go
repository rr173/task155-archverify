package detect

import (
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

// MaskText 按命中区间生成脱敏文本与替换清单（从后向前替换，避免偏移错位）。
// exception 类命中不脱敏，仅作为禁止标记；review 类不自动脱敏，留待复核。
// 与 exception 区间相交的 auto/manual 命中同样跳过：例外覆盖范围保持原文，
// 不再被自动替换。
func MaskText(content string, hits []model.Hit, actionOf func(ruleID string) string) (string, []Replacement) {
	type span struct {
		start, end int
		repl       string
	}
	var spans []span
	var reps []Replacement
	exceptions := exceptionSpans(hits)
	for _, h := range hits {
		if h.Source == "exception" {
			continue
		}
		if overlapsAny(h.Start, h.End, exceptions) {
			continue // 例外覆盖范围保持原文，跳过自动替换
		}
		orig := content[h.Start:h.End]
		masked := maskFor(actionOf(h.RuleID), orig)
		spans = append(spans, span{h.Start, h.End, masked})
		reps = append(reps, Replacement{
			Category: h.Category, Start: h.Start, End: h.End, Original: orig, Masked: masked,
		})
	}
	out := content
	for i := len(spans) - 1; i >= 0; i-- {
		s := spans[i]
		out = out[:s.start] + s.repl + out[s.end:]
	}
	return out, reps
}

// exceptionSpans 收集 exception 来源的命中区间，供 MaskText 跳过重叠区间。
func exceptionSpans(hits []model.Hit) []model.Hit {
	var out []model.Hit
	for _, h := range hits {
		if h.Source == "exception" {
			out = append(out, h)
		}
	}
	return out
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
