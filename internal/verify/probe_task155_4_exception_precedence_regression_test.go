package verify_test

import (
	"testing"

	"task155-archverify/internal/model"
	"task155-archverify/internal/verify"
)

func TestBug04_ExceptionSuppressesOverlappingAutomaticMask(t *testing.T) {
	rs := model.RuleSet{ID: "rs", Version: 1, Rules: []model.Rule{
		{ID: "exception", Type: "exception", Category: "allowlisted", Pattern: "SECRET", Action: "allow"},
		{ID: "pii", Type: "pattern", Category: "secret", Pattern: "SEC", Action: "redact"},
	}}
	rep, err := verify.Run("doc", "SECRET", rs, nil, nil)
	if err != nil { t.Fatal(err) }
	if rep.Conclusion.Conclusion != model.ConclusionForbid { t.Fatalf("exception conclusion=%s", rep.Conclusion.Conclusion) }
	if rep.Masked != "SECRET" { t.Fatalf("overlapping automatic hit changed exception text to %q", rep.Masked) }
	if len(rep.Hits) != 1 || rep.Hits[0].Source != "exception" { t.Fatalf("exception did not win overlap: %+v", rep.Hits) }
}
