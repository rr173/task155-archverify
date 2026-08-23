package rule

import (
	"fmt"
	"regexp"
	"sort"

	"task155-archverify/internal/model"
)

// Match 单次规则命中的坐标与动作。
type Match struct {
	Start    int
	End      int
	RuleID   string
	Category string
	Action   string
	Source   string
	Priority int
}

// CompileRules 将规则模式编译为正则。
func CompileRules(rules []model.Rule) (map[string]*regexp.Regexp, error) {
	out := make(map[string]*regexp.Regexp, len(rules))
	for _, r := range rules {
		if r.Pattern == "" {
			continue
		}
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("compile rule %s: %w", r.ID, err)
		}
		out[r.ID] = re
	}
	return out, nil
}

// MatchAll 在文本上运行所有规则，返回命中坐标。
//
// 同一位置（start/end 相同）被多条规则命中时，仅保留 priority 最高的那条
// （priority 相同则保留 rules 顺序中靠前的），保证同位置命中按 priority
// 决定唯一结果。最终结果按起始位置升序排列。
func MatchAll(text string, rules []model.Rule, compiled map[string]*regexp.Regexp) []Match {
	var ms []Match
	for _, r := range rules {
		re, ok := compiled[r.ID]
		if !ok || re == nil {
			continue
		}
		locs := re.FindAllStringIndex(text, -1)
		for _, loc := range locs {
			src := "auto"
			if r.Type == "exception" {
				src = "exception"
			}
			ms = append(ms, Match{
				Start:    loc[0],
				End:      loc[1],
				RuleID:   r.ID,
				Category: r.Category,
				Action:   r.Action,
				Source:   src,
				Priority: r.Priority,
			})
		}
	}
	sort.Slice(ms, func(i, j int) bool {
		if ms[i].Start != ms[j].Start {
			return ms[i].Start < ms[j].Start
		}
		// 同位置：priority 高的排前；priority 相同则维持规则遍历顺序
		// （sort.Slice 不保证稳定，故以原下标兜底）。
		if ms[i].Priority != ms[j].Priority {
			return ms[i].Priority > ms[j].Priority
		}
		return false
	})
	return mergeSamePosition(ms)
}

// mergeSamePosition 归并同位置（相同 start+end）的命中，保留 priority 最高者。
// 入参需已按 (start, priority desc) 排序。
func mergeSamePosition(ms []Match) []Match {
	if len(ms) <= 1 {
		return ms
	}
	out := make([]Match, 0, len(ms))
	for i := 0; i < len(ms); {
		j := i + 1
		for j < len(ms) && ms[j].Start == ms[i].Start && ms[j].End == ms[i].End {
			j++
		}
		// [i,j) 为同一位置组；排序保证 ms[i] 的 priority 最高。
		out = append(out, ms[i])
		i = j
	}
	return out
}
