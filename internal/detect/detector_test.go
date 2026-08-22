package detect

import (
	"testing"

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
