package service_test

import (
	"path/filepath"
	"testing"

	"task155-archverify/internal/model"
	"task155-archverify/internal/service"
	"task155-archverify/internal/store"
)

func TestBug06_RevokeUpdatesDocumentLifecycle(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := service.NewService(s)
	res, err := svc.SubmitDocument(service.SubmitInput{Title: "safe", Content: "hello"}, "probe")
	if err != nil {
		t.Fatal(err)
	}
	pv, err := svc.Publish(res.Doc.ID, "probe")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokePublish(pv.ID, "probe"); err != nil {
		t.Fatal(err)
	}
	doc, err := s.GetDocument(res.Doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Status != model.DocRevoked {
		t.Fatalf("document status=%s, want %s", doc.Status, model.DocRevoked)
	}
}
