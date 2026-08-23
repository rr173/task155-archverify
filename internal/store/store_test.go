package store

import (
	"path/filepath"
	"testing"

	"task155-archverify/internal/model"
	"task155-archverify/internal/util"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestDocumentRoundTrip(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()
	doc := model.Document{ID: util.NewID("doc"), Title: "t", Content: "c", ContentHash: "h", RuleSetID: "rs", Status: model.DocPending}
	if err := s.SaveDocument(doc); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetDocument(doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "t" {
		t.Fatalf("title mismatch")
	}
	if _, err := s.GetDocumentByHash("h"); err != nil {
		t.Fatalf("get by hash: %v", err)
	}
	if _, err := s.GetDocumentByHash("nope"); err == nil {
		t.Fatal("expected not found")
	}
}

func TestPublishVersionFlow(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()
	if err := s.SaveDocument(model.Document{ID: "d1", ContentHash: "h", RuleSetID: "rs", Status: model.DocPending}); err != nil {
		t.Fatal(err)
	}
	v, err := s.NextPublishVersion("d1")
	if err != nil {
		t.Fatal(err)
	}
	if v != 1 {
		t.Fatalf("first version should be 1, got %d", v)
	}
	pv := model.PublishVersion{ID: "p1", DocID: "d1", Version: 1, ContentHash: "h", RuleSetID: "rs", Replacements: "[]", Token: "tok", Status: model.PubActive}
	if err := s.SavePublishVersion(pv); err != nil {
		t.Fatal(err)
	}
	if err := s.RevokePublishVersion("p1"); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetPublishVersion("p1")
	if got.Status != model.PubRevoked {
		t.Fatal("should be revoked")
	}
	// 撤销后历史版本记录应仍可列出。
	vers, err := s.ListPublishVersions("d1")
	if err != nil {
		t.Fatal(err)
	}
	if len(vers) != 1 || vers[0].ID != "p1" {
		t.Fatalf("historical version not preserved: %+v", vers)
	}
	// 撤销后不应再有活动发布版本。
	active, err := s.HasActivePublishVersion("d1")
	if err != nil {
		t.Fatal(err)
	}
	if active {
		t.Fatal("should have no active version after revoke")
	}
}
