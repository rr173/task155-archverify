package detect

import (
	"testing"

	"task155-archverify/internal/model"
	"task155-archverify/internal/rule"
)

func TestDetect(t *testing.T) {
	rs := rule.BuildDefaultRuleSet("rs-test")
	hits, err := Detect("doc1", "手机 13800138000 邮箱 x@y.com", rs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) < 2 {
		t.Fatalf("expected >=2 hits, got %d", len(hits))
	}
}

func TestMaskText(t *testing.T) {
	content := "手机13800138000尾号"
	rs := rule.BuildDefaultRuleSet("rs-test")
	hits, _ := Detect("d", content, rs, nil)
	masked, reps := MaskText(content, hits, func(rid string) string { return "mask" })
	if len(reps) == 0 {
		t.Fatal("expected replacements")
	}
	if masked == content {
		t.Fatal("expected masking changed text")
	}
}

func TestManualMark(t *testing.T) {
	rs := rule.BuildDefaultRuleSet("rs-test")
	hits, err := Detect("d", "普通文本没有敏感词", rs, []ManualMark{{Start: 0, End: 2, Category: "name", Comment: "人工标记"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Source != "manual" {
		t.Fatalf("expected one manual hit, got %+v", hits)
	}
}

// TestDetectSamePositionPriorityWins 验证两条规则在同一位置命中时，
// 检测归并后仅保留 priority 更高者（结论唯一）。
func TestDetectSamePositionPriorityWins(t *testing.T) {
	rs := model.RuleSet{ID: "rs-test", Rules: []model.Rule{
		{ID: "r-low", Type: "pii", Category: rule.CatPhone, Pattern: `1[3-9]\d{9}`, Action: "review", Priority: 1, Description: "低优先级"},
		{ID: "r-high", Type: "pii", Category: rule.CatPhone, Pattern: `1[3-9]\d{9}`, Action: "mask", Priority: 99, Description: "高优先级"},
	}}
	content := "手机 13800138000 尾号"
	for run := 0; run < 20; run++ {
		hits, err := Detect("d", content, rs, nil)
		if err != nil {
			t.Fatal(err)
		}
		var phone []model.Hit
		for _, h := range hits {
			if h.RuleID == "r-low" || h.RuleID == "r-high" {
				phone = append(phone, h)
			}
		}
		if len(phone) != 1 {
			t.Fatalf("run %d: expected exactly 1 same-position hit, got %d (%+v)", run, len(phone), phone)
		}
		if phone[0].RuleID != "r-high" {
			t.Fatalf("run %d: expected r-high to win, got %s", run, phone[0].RuleID)
		}
		if phone[0].Priority != 99 {
			t.Fatalf("run %d: expected priority 99, got %d", run, phone[0].Priority)
		}
	}
}
