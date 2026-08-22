package service_test

import (
	"path/filepath"
	"testing"

	"task155-archverify/internal/model"
	"task155-archverify/internal/rule"
	"task155-archverify/internal/service"
	"task155-archverify/internal/store"
)

func TestBug01_DuplicateContentRespectsRuleSet(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := service.NewService(s)
	if err := s.SaveRuleSet(model.RuleSet{ID: "rs-secret", Name: "secret", Version: 2, Rules: []model.Rule{{ID: "secret", Type: "pattern", Category: "secret", Pattern: `SECRET`, Action: "redact"}}}); err != nil {
		t.Fatal(err)
	}
	first, err := svc.SubmitDocument(service.SubmitInput{Title: "default", Content: "SECRET"}, "probe")
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.SubmitDocument(service.SubmitInput{Title: "custom", Content: "SECRET", RuleSetID: "rs-secret"}, "probe")
	if err != nil {
		t.Fatal(err)
	}
	if second.Duplicate || second.Doc.ID == first.Doc.ID {
		t.Fatalf("same content under different rulesets was deduplicated: first=%s second=%s duplicate=%v", first.Doc.ID, second.Doc.ID, second.Duplicate)
	}
}

var _ = rule.BuildDefaultRuleSet
