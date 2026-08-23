package publish

import (
	"testing"

	"task155-archverify/internal/detect"
	"task155-archverify/internal/model"
)

func TestBuildVersion(t *testing.T) {
	reps := []detect.Replacement{{Original: "13800138000", Masked: "138****8000", Category: "phone"}}
	pv, err := BuildVersion("doc1", 1, "hash", "rs", 1, reps, 0)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Token == "" {
		t.Fatal("token empty")
	}
	if pv.Status != model.PubActive {
		t.Fatal("status not active")
	}
}

func TestCompare(t *testing.T) {
	a := model.PublishVersion{Replacements: `[{"original":"x","masked":"*","category":"phone"}]`}
	b := model.PublishVersion{Replacements: `[{"original":"y","masked":"*","category":"email"}]`}
	d, err := Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.OnlyInA) != 1 || len(d.OnlyInB) != 1 {
		t.Fatalf("diff wrong: %+v", d)
	}
}

// 重复出现的相同原文必须按位置各保留一条，且仅对真实缺失的那次出现计入差异：
// B 比起 A 仅少了第二次出现，旧实现会因按原文去重而把两次合并、差异丢失。
func TestCompareRepeatedOriginalPreservesPositions(t *testing.T) {
	// 同一手机号 13800138000 在 0..11 与 20..31 出现两次。
	a := model.PublishVersion{Replacements: `[
		{"original":"13800138000","masked":"138****8000","category":"phone","start":0,"end":11},
		{"original":"13800138000","masked":"138****8000","category":"phone","start":20,"end":31}
	]`}
	// B 只有第一次出现，第二次缺失。
	b := model.PublishVersion{Replacements: `[
		{"original":"13800138000","masked":"138****8000","category":"phone","start":0,"end":11}
	]`}
	d, err := Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.OnlyInA) != 1 {
		t.Fatalf("OnlyInA want 1 (the missing 2nd occurrence), got %d: %+v", len(d.OnlyInA), d.OnlyInA)
	}
	if d.OnlyInA[0].Start != 20 || d.OnlyInA[0].End != 31 {
		t.Fatalf("OnlyInA must be the 2nd occurrence at 20..31, got %+v", d.OnlyInA[0])
	}
	if len(d.OnlyInB) != 0 {
		t.Fatalf("OnlyInB want 0, got %d: %+v", len(d.OnlyInB), d.OnlyInB)
	}
}

// 同一位置上替换结果不同（如分类或脱敏方式变更）也应作为差异保留，
// 而非因原文相同被判定为"两版本一致"。
func TestCompareSamePositionDifferentReplacement(t *testing.T) {
	a := model.PublishVersion{Replacements: `[
		{"original":"13800138000","masked":"138****8000","category":"phone","start":0,"end":11}
	]`}
	// B 在同一位置脱敏成 ***（redact），分类不同。
	b := model.PublishVersion{Replacements: `[
		{"original":"13800138000","masked":"***","category":"redact","start":0,"end":11}
	]`}
	d, err := Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.OnlyInA) != 1 || len(d.OnlyInB) != 1 {
		t.Fatalf("replacement change at same position must surface as a diff, got %+v", d)
	}
}

// 两侧完全一致的两条重复出现应相互抵消，差异为空。
func TestCompareIdenticalRepeatsNoDiff(t *testing.T) {
	a := model.PublishVersion{Replacements: `[
		{"original":"13800138000","masked":"138****8000","category":"phone","start":0,"end":11},
		{"original":"13800138000","masked":"138****8000","category":"phone","start":20,"end":31}
	]`}
	b := model.PublishVersion{Replacements: `[
		{"original":"13800138000","masked":"138****8000","category":"phone","start":0,"end":11},
		{"original":"13800138000","masked":"138****8000","category":"phone","start":20,"end":31}
	]`}
	d, err := Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.OnlyInA) != 0 || len(d.OnlyInB) != 0 {
		t.Fatalf("identical repeats should cancel, got %+v", d)
	}
}
