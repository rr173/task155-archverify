package service_test

import (
	"path/filepath"
	"testing"

	"task155-archverify/internal/detect"
	"task155-archverify/internal/service"
	"task155-archverify/internal/store"
)

func TestBug09_RepeatedManualMarkIsIdempotent(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := service.NewService(s)
	res, err := svc.SubmitDocument(service.SubmitInput{Content: "hello"}, "probe")
	if err != nil {
		t.Fatal(err)
	}
	mark := detect.ManualMark{Start: 0, End: 2, Category: "name"}
	if _, err = svc.AddManualMark(res.Doc.ID, mark, "probe"); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.AddManualMark(res.Doc.ID, mark, "probe"); err != nil {
		t.Fatal(err)
	}
	hits, err := s.ListHits(res.Doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("manual mark count=%d, want 1", len(hits))
	}
}
