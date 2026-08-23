package detect

import (
	"strings"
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

// TestExceptionSuppressesOverlappingAuto 回归：规则例外与自动脱敏命中重叠时，
// 例外必须压制自动处理——重叠的 auto 命中被丢弃，覆盖范围保持原文且不出现在替换清单中。
func TestExceptionSuppressesOverlappingAuto(t *testing.T) {
	rs := model.RuleSet{ID: "rs", Rules: []model.Rule{
		{ID: "auto1", Type: "pii", Category: "phone", Pattern: `1[3-9]\d{9}`, Action: "mask", Priority: 10},
		{ID: "exc1", Type: "exception", Category: "secret", Pattern: `1[3-9]\d{9}`, Action: "review", Priority: 100},
	}}
	content := "联系13800138000结束"
	hits, err := Detect("d", content, rs, nil)
	if err != nil {
		t.Fatal(err)
	}
	// 例外区间内的 auto 命中应被压制，只保留 exception 命中。
	var gotAuto, gotExc int
	for _, h := range hits {
		switch h.Source {
		case "auto":
			gotAuto++
		case "exception":
			gotExc++
		}
	}
	if gotAuto != 0 {
		t.Fatalf("auto hit overlapping exception must be suppressed, got %d auto hits: %+v", gotAuto, hits)
	}
	if gotExc != 1 {
		t.Fatalf("expected exactly one exception hit, got %d", gotExc)
	}

	masked, reps := MaskText(content, hits, func(rid string) string {
		for _, r := range rs.Rules {
			if r.ID == rid {
				return r.Action
			}
		}
		return "mask"
	})
	// 例外覆盖范围必须保持原文，不得出现任何脱敏星号。
	if strings.Contains(masked, "*") {
		t.Fatalf("exception-overlapped range must keep original text, got masked=%q", masked)
	}
	if masked != content {
		t.Fatalf("exception coverage must equal original, got %q", masked)
	}
	// 替换清单不得包含被例外覆盖的区间。
	for _, r := range reps {
		if r.Start >= 2 && r.End <= 13 {
			t.Fatalf("exception range must not appear in replacements: %+v", r)
		}
	}
}

// TestExceptionSuppressesOverlappingManual 回归：例外同样压制与其重叠的人工标记。
func TestExceptionSuppressesOverlappingManual(t *testing.T) {
	rs := model.RuleSet{ID: "rs", Rules: []model.Rule{
		{ID: "exc1", Type: "exception", Category: "secret", Pattern: `绝密`, Action: "review", Priority: 100},
	}}
	content := "这是绝密文档"
	// "绝密" 位于字节 [6,12)；人工标记 [9,15) 与其相交。
	marks := []ManualMark{{Start: 9, End: 15, Category: "name", Comment: "标记与例外重叠"}}
	hits, err := Detect("d", content, rs, marks)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hits {
		if h.Source == "manual" {
			t.Fatalf("manual hit overlapping exception must be suppressed, got %+v", h)
		}
	}
	masked, reps := MaskText(content, hits, func(string) string { return "mask" })
	if strings.Contains(masked, "*") {
		t.Fatalf("exception-overlapped manual range must keep original, got %q", masked)
	}
	if len(reps) != 0 {
		t.Fatalf("no replacements expected, got %+v", reps)
	}
}
