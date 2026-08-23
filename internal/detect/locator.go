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
// 越界/逆序命中被跳过而非参与切片，确保即便存在脏数据也不会 panic。
func MaskText(content string, hits []model.Hit, actionOf func(ruleID string) string) (string, []Replacement) {
	type span struct {
		start, end int
		repl       string
	}
	var spans []span
	var reps []Replacement
	for _, h := range hits {
		if h.Source == "exception" {
			continue
		}
		if !inBounds(content, h.Start, h.End) {
			continue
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

// inBounds 判断 [start,end) 是否完全落在 content 内、非负、且非零长度。
func inBounds(content string, start, end int) bool {
	n := len(content)
	return start >= 0 && end >= 0 && start <= end && start < n && end <= n && start < end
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
