package detect

import (
	"errors"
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

func TestManualMarkOutOfBoundsRejected(t *testing.T) {
	rs := rule.BuildDefaultRuleSet("rs-test")
	content := "abcdefgh" // 长度 8（纯 ASCII，便于精确边界断言）
	cases := []ManualMark{
		{Start: 0, End: 100, Category: "name"},   // 超出上限
		{Start: -1, End: 2, Category: "name"},    // 负下标
		{Start: 5, End: 2, Category: "name"},     // 逆序
		{Start: 3, End: 3, Category: "name"},     // 零长度
		{Start: 8, End: 12, Category: "name"},     // 起点已达末尾
		{Start: 0, End: 9, Category: "name"},       // 终点越界
	}
	for i, mk := range cases {
		hits, err := Detect("d", content, rs, []ManualMark{mk})
		if !errors.Is(err, model.ErrInvalidInput) {
			t.Fatalf("case %d (%+v): expected ErrInvalidInput, got %v", i, mk, err)
		}
		if hits != nil {
			t.Fatalf("case %d (%+v): expected no hits on invalid mark, got %+v", i, mk, hits)
		}
	}
}
