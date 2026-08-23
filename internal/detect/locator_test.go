package detect

import (
	"strings"
	"testing"

	"task155-archverify/internal/model"
	"task155-archverify/internal/rule"
)

// actionOf 仅用于测试：按 RuleID 映射动作，缺失则默认 mask（与生产 actionOf 行为一致）。
func actionOf(rules []model.Rule) func(string) string {
	return func(rid string) string {
		for _, r := range rules {
			if r.ID == rid {
				return r.Action
			}
		}
		return "mask"
	}
}

// TestMaskTextNoOverlap 单条不重叠命中：原行为不变。
func TestMaskTextNoOverlap(t *testing.T) {
	content := "phone:13800138000;end" // "phone:"=[0:6), num=[6:17), ";end"=[17:21)
	hits := []model.Hit{{ID: "h1", DocID: "d", RuleID: "r-phone", Category: "phone", Start: 6, End: 17, Source: "auto"}}
	masked, reps := MaskText(content, hits, actionOf(nil))
	if len(reps) != 1 {
		t.Fatalf("expected 1 rep, got %d", len(reps))
	}
	if reps[0].Start != 6 || reps[0].End != 17 {
		t.Fatalf("bad span [%d:%d]", reps[0].Start, reps[0].End)
	}
	if reps[0].Original != "13800138000" {
		t.Fatalf("bad original %q", reps[0].Original)
	}
	if masked != "phone:1*********0;end" {
		t.Fatalf("bad masked %q", masked)
	}
}

// TestMaskTextIdenticalSpan 两条规则命中完全相同的区间：只产生一个替换，不重复替换、不错位。
func TestMaskTextIdenticalSpan(t *testing.T) {
	content := "phone:13800138000;end"
	hits := []model.Hit{
		{ID: "h1", DocID: "d", RuleID: "r-phone", Category: "phone", Start: 6, End: 17, Source: "auto"},
		{ID: "h2", DocID: "d", RuleID: "r-phone2", Category: "phone", Start: 6, End: 17, Source: "auto"},
	}
	masked, reps := MaskText(content, hits, actionOf(nil))
	if len(reps) != 1 {
		t.Fatalf("expected 1 coalesced rep, got %d: %+v", len(reps), reps)
	}
	if reps[0].Start != 6 || reps[0].End != 17 {
		t.Fatalf("bad span [%d:%d]", reps[0].Start, reps[0].End)
	}
	if masked != "phone:1*********0;end" {
		t.Fatalf("bad masked %q", masked)
	}
	// 关键：脱敏文本中不应出现双重脱敏或乱码（11 位 → 中间 9 个星号）。
	if strings.Count(masked, "*") != 9 {
		t.Fatalf("expected 9 mask chars, got masked=%q", masked)
	}
}

// TestMaskTextIdenticalSpanMultibyte 多字节内容下完全相同区间归并：字节偏移正确、不错位。
func TestMaskTextIdenticalSpanMultibyte(t *testing.T) {
	content := "手机13800138000尾" // 手机=字节0..5, num=字节6..16([6:17)), 尾=17..19
	hits := []model.Hit{
		{ID: "h1", DocID: "d", RuleID: "r-phone", Category: "phone", Start: 6, End: 17, Source: "auto"},
		{ID: "h2", DocID: "d", RuleID: "r-phone2", Category: "phone", Start: 6, End: 17, Source: "auto"},
	}
	masked, reps := MaskText(content, hits, actionOf(nil))
	if len(reps) != 1 {
		t.Fatalf("expected 1 rep, got %d: %+v", len(reps), reps)
	}
	if reps[0].Start != 6 || reps[0].End != 17 || reps[0].Original != "13800138000" {
		t.Fatalf("bad span/orig %+v", reps[0])
	}
	if masked != "手机1*********0尾" {
		t.Fatalf("bad masked %q", masked)
	}
}

// TestMaskTextOverlappingContain 包含关系重叠：较宽 mask + 较窄 redact，redact 严格度更高胜出，
// 整段归并为一个区间，仅产生一个替换。
func TestMaskTextOverlappingContain(t *testing.T) {
	// "ID:"=[0:3), 19位=字节[3:22)(r-bank mask), 18位=字节[3:21)(r-idcard redact), " and "=...,"num"=[27:38)
	content := "ID:6222021234567890123 and 13800138000"
	hits := []model.Hit{
		{ID: "h1", DocID: "d", RuleID: "r-bank", Category: "bankcard", Start: 3, End: 22, Source: "auto"},
		{ID: "h2", DocID: "d", RuleID: "r-idcard", Category: "idcard", Start: 3, End: 21, Source: "auto"},
		{ID: "h3", DocID: "d", RuleID: "r-phone", Category: "phone", Start: 27, End: 38, Source: "auto"},
	}
	// 使用内置默认规则集，使 r-idcard→redact、r-bank→mask、r-phone→mask 与生产一致。
	rs := rule.BuildDefaultRuleSet("rs-test")
	masked, reps := MaskText(content, hits, actionOf(rs.Rules))
	// 银行卡段与身份证段归并为一（覆盖[3:22)），电话段为另一，共 2 个替换。
	if len(reps) != 2 {
		t.Fatalf("expected 2 reps, got %d: %+v", len(reps), reps)
	}
	if reps[0].Start != 3 || reps[0].End != 22 {
		t.Fatalf("bad first span [%d:%d]", reps[0].Start, reps[0].End)
	}
	if reps[0].Masked != "***" {
		t.Fatalf("expected redact ***, got %q", reps[0].Masked)
	}
	if reps[0].Category != "idcard" {
		t.Fatalf("expected idcard winner, got %s", reps[0].Category)
	}
	for i := 1; i < len(reps); i++ {
		if reps[i].Start < reps[i-1].End {
			t.Fatalf("reps overlap: %+v", reps)
		}
	}
	if masked != "ID:*** and 1*********0" {
		t.Fatalf("bad masked %q", masked)
	}
}

// TestMaskTextAdjacentNotMerged 相邻（仅接触、不重叠）命中保持独立，不被错误并入。
func TestMaskTextAdjacentNotMerged(t *testing.T) {
	content := "A13800138000B" // A=[0:1), num=[1:12), B=[12:13)
	hits := []model.Hit{
		{ID: "h1", DocID: "d", RuleID: "r-phone", Category: "phone", Start: 1, End: 7, Source: "auto"},  // "138001"
		{ID: "h2", DocID: "d", RuleID: "r-phone", Category: "phone", Start: 7, End: 12, Source: "auto"}, // "38000"
	}
	masked, reps := MaskText(content, hits, actionOf(nil))
	if len(reps) != 2 {
		t.Fatalf("expected 2 independent reps, got %d: %+v", len(reps), reps)
	}
	if reps[0].End != reps[1].Start {
		t.Fatalf("adjacent reps should touch: %+v", reps)
	}
	// "138001"(6) → "1****1"；"38000"(5) → "3***0"
	if masked != "A1****13***0B" {
		t.Fatalf("bad masked %q", masked)
	}
}

// TestMaskTextExceptionSkipped exception 命中不脱敏（跳过），不参与归并。
func TestMaskTextExceptionSkipped(t *testing.T) {
	content := "XX13800138000" // "XX"=[0:2), num=[2:13)
	hits := []model.Hit{
		{ID: "h1", DocID: "d", RuleID: "r-exception", Category: "secret", Start: 0, End: 2, Source: "exception"},
		{ID: "h2", DocID: "d", RuleID: "r-phone", Category: "phone", Start: 2, End: 13, Source: "auto"},
	}
	masked, reps := MaskText(content, hits, actionOf(nil))
	if len(reps) != 1 {
		t.Fatalf("expected 1 rep (exception skipped), got %d", len(reps))
	}
	if reps[0].Start != 2 || reps[0].End != 13 {
		t.Fatalf("bad span [%d:%d]", reps[0].Start, reps[0].End)
	}
	if masked != "XX1*********0" {
		t.Fatalf("bad masked %q", masked)
	}
}

// TestMaskTextManualOverlapAuto 人工标记与自动命中重叠：归并为一个区间，确定单一结果。
func TestMaskTextManualOverlapAuto(t *testing.T) {
	content := "RR13800138000" // "RR"=[0:2), num=[2:13)
	hits := []model.Hit{
		{ID: "h1", DocID: "d", RuleID: "r-phone", Category: "phone", Start: 2, End: 13, Source: "auto"},
		{ID: "h2", DocID: "d", RuleID: "manual", Category: "name", Start: 2, End: 5, Source: "manual"},
	}
	masked, reps := MaskText(content, hits, actionOf(nil))
	if len(reps) != 1 {
		t.Fatalf("expected 1 coalesced rep, got %d: %+v", len(reps), reps)
	}
	if reps[0].Start != 2 || reps[0].End != 13 {
		t.Fatalf("bad span [%d:%d]", reps[0].Start, reps[0].End)
	}
	if reps[0].Original != "13800138000" {
		t.Fatalf("bad original %q", reps[0].Original)
	}
	if masked != "RR1*********0" {
		t.Fatalf("bad masked %q", masked)
	}
}

// TestMaskTextOutOfBoundDropped 越界/空区间被丢弃，不影响归并。
func TestMaskTextOutOfBoundDropped(t *testing.T) {
	content := "P:13800138000;" // "P:"=[0:2), num=[2:13), ";"=[13:14)
	hits := []model.Hit{
		{ID: "h1", DocID: "d", RuleID: "r-phone", Category: "phone", Start: 2, End: 13, Source: "auto"},
		{ID: "h2", DocID: "d", RuleID: "bad", Category: "x", Start: 100, End: 200, Source: "auto"}, // 越界
		{ID: "h3", DocID: "d", RuleID: "empty", Category: "y", Start: 5, End: 5, Source: "auto"},    // 空区间
		{ID: "h4", DocID: "d", RuleID: "neg", Category: "z", Start: -1, End: 3, Source: "auto"},      // 负起始
	}
	masked, reps := MaskText(content, hits, actionOf(nil))
	if len(reps) != 1 {
		t.Fatalf("expected 1 rep after dropping bad hits, got %d: %+v", len(reps), reps)
	}
	if masked != "P:1*********0;" {
		t.Fatalf("bad masked %q", masked)
	}
}

// TestCoalesceRedactBeatsMask 同段文本上 redact 与 mask 重叠，redact（更严格）胜出且仅产生一个结果。
func TestCoalesceRedactBeatsMask(t *testing.T) {
	content := "X12345678901234567Y" // X=[0:1), 17位=[1:18), Y=[18:19)
	hits := []model.Hit{
		{ID: "h1", DocID: "d", RuleID: "r-mask", Category: "bankcard", Start: 1, End: 18, Source: "auto"},
		{ID: "h2", DocID: "d", RuleID: "r-redact", Category: "idcard", Start: 1, End: 18, Source: "auto"},
	}
	rules := []model.Rule{
		{ID: "r-mask", Action: "mask"},
		{ID: "r-redact", Action: "redact"},
	}
	spans := CoalesceReplacements(content, hits, actionOf(rules))
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	if spans[0].action != "redact" {
		t.Fatalf("expected redact winner, got %s", spans[0].action)
	}
	masked, reps := MaskText(content, hits, actionOf(rules))
	if len(reps) != 1 || reps[0].Masked != "***" {
		t.Fatalf("expected single redact ***, got %+v", reps)
	}
	if masked != "X***Y" {
		t.Fatalf("bad masked %q", masked)
	}
}

// TestCoalesceNonOverlapping 全不重叠时每条命中各占一区间（与原行为一致）。
func TestCoalesceNonOverlapping(t *testing.T) {
	content := "a13800138000b@c.comc" // a=[0:1), num=[1:12), b@c.com=[12:19), c=[19:20)
	hits := []model.Hit{
		{ID: "h1", DocID: "d", RuleID: "r-phone", Category: "phone", Start: 1, End: 12, Source: "auto"},
		{ID: "h2", DocID: "d", RuleID: "r-email", Category: "email", Start: 12, End: 19, Source: "auto"},
	}
	spans := CoalesceReplacements(content, hits, actionOf(nil))
	if len(spans) != 2 {
		t.Fatalf("expected 2 spans, got %d", len(spans))
	}
	for i := 1; i < len(spans); i++ {
		if spans[i].start < spans[i-1].end {
			t.Fatalf("spans overlap: %+v", spans)
		}
	}
}
