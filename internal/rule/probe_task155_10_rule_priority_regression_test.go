package rule_test

import (
	"testing"

	"task155-archverify/internal/model"
	"task155-archverify/internal/rule"
)

func TestBug10_HigherPriorityRuleWinsSameSpan(t *testing.T) {
	rules := []model.Rule{
		{ID: "low", Type: "pattern", Category: "generic", Pattern: "SECRET", Action: "mask", Priority: 1},
		{ID: "high", Type: "exception", Category: "blocked", Pattern: "SECRET", Action: "allow", Priority: 100},
	}
	compiled, err := rule.CompileRules(rules)
	if err != nil {
		t.Fatal(err)
	}
	ms := rule.MatchAll("SECRET", rules, compiled)
	if len(ms) == 0 || ms[0].RuleID != "high" {
		t.Fatalf("match order=%+v, want high priority first", ms)
	}
}
