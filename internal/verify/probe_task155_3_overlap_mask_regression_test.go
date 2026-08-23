package verify_test

import (
	"testing"

	"task155-archverify/internal/model"
	"task155-archverify/internal/verify"
)

func TestBug03_OverlappingMatchesProduceOneDeterministicReplacement(t *testing.T) {
	rs := model.RuleSet{ID: "rs", Version: 1, Rules: []model.Rule{
		{ID: "left", Type: "pattern", Category: "left", Pattern: "ABC", Action: "redact"},
		{ID: "right", Type: "pattern", Category: "right", Pattern: "BCD", Action: "redact"},
	}}
	rep, err := verify.Run("doc", "ABCD", rs, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Masked != "***" {
		t.Fatalf("overlapping replacements produced %q, want %q", rep.Masked, "***")
	}
}
