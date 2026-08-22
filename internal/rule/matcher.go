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

// MatchAll 在文本上运行所有规则，返回命中坐标（按起始位置升序）。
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
			})
		}
	}
	sort.Slice(ms, func(i, j int) bool { return ms[i].Start < ms[j].Start })
	return ms
}
