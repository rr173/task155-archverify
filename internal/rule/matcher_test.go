package rule

import (
	"testing"

	"task155-archverify/internal/model"
)

func TestMatchAll(t *testing.T) {
	rs := BuildDefaultRuleSet("rs-test")
	compiled, err := CompileRules(rs.Rules)
	if err != nil {
		t.Fatal(err)
	}
	text := "联系 13800138000 或 email a@b.com，机密请绝密处理"
	ms := MatchAll(text, rs.Rules, compiled)
	if len(ms) == 0 {
		t.Fatal("expected matches")
	}
	foundPhone, foundSecret := false, false
	for _, m := range ms {
		if m.Category == CatPhone {
			foundPhone = true
		}
		if m.Source == "exception" {
			foundSecret = true
		}
	}
	if !foundPhone {
		t.Fatal("phone not matched")
	}
	if !foundSecret {
		t.Fatal("exception not matched")
	}
}

// TestMatchAllSamePositionPriorityWins 验证同位置命中时 priority 更高者唯一胜出。
// 两条规则都精确匹配 "13800138000"（同一 [start,end)），priority 高的 r-keep 必须
// 成为唯一结果，priority 低的 r-drop 必须被丢弃，且结论稳定。
func TestMatchAllSamePositionPriorityWins(t *testing.T) {
	rules := []model.Rule{
		{ID: "r-drop", Type: "pii", Category: CatPhone, Pattern: `1[3-9]\d{9}`, Action: "review", Priority: 1, Description: "低优先级手机号"},
		{ID: "r-keep", Type: "pii", Category: CatPhone, Pattern: `1[3-9]\d{9}`, Action: "mask", Priority: 99, Description: "高优先级手机号"},
	}
	compiled, err := CompileRules(rules)
	if err != nil {
		t.Fatal(err)
	}
	text := "手机 13800138000 尾号"

	// 多次运行验证稳定性（不受 map/遍历顺序影响）。
	for run := 0; run < 20; run++ {
		ms := MatchAll(text, rules, compiled)
		var phoneMatches []Match
		for _, m := range ms {
			if m.Start == len("手机 ") && m.End == len("手机 13800138000") {
				phoneMatches = append(phoneMatches, m)
			}
		}
		if len(phoneMatches) != 1 {
			t.Fatalf("run %d: expected exactly 1 same-position hit, got %d (%+v)", run, len(phoneMatches), phoneMatches)
		}
		if phoneMatches[0].RuleID != "r-keep" {
			t.Fatalf("run %d: expected r-keep to win, got %s", run, phoneMatches[0].RuleID)
		}
		if phoneMatches[0].Priority != 99 {
			t.Fatalf("run %d: expected priority 99, got %d", run, phoneMatches[0].Priority)
		}
	}
}

// TestMatchAllSamePositionSamePriorityKeepsFirst 验证同位置且 priority 相同时，
// 结果唯一（仅保留一条），且稳定。
func TestMatchAllSamePositionSamePriorityKeepsFirst(t *testing.T) {
	rules := []model.Rule{
		{ID: "r-a", Type: "pii", Category: CatPhone, Pattern: `1[3-9]\d{9}`, Action: "mask", Priority: 10},
		{ID: "r-b", Type: "pii", Category: CatPhone, Pattern: `1[3-9]\d{9}`, Action: "mask", Priority: 10},
	}
	compiled, err := CompileRules(rules)
	if err != nil {
		t.Fatal(err)
	}
	text := "13800138000"
	first := ""
	for run := 0; run < 20; run++ {
		ms := MatchAll(text, rules, compiled)
		if len(ms) != 1 {
			t.Fatalf("run %d: expected exactly 1 hit, got %d (%+v)", run, len(ms), ms)
		}
		if first == "" {
			first = ms[0].RuleID
		} else if ms[0].RuleID != first {
			t.Fatalf("run %d: expected stable winner %s, got %s", run, first, ms[0].RuleID)
		}
	}
}
