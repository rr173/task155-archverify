package service_test

import (
	"path/filepath"
	"testing"

	"task155-archverify/internal/detect"
	"task155-archverify/internal/model"
	"task155-archverify/internal/service"
	"task155-archverify/internal/store"
)

func TestBug05_ConfirmedManualHitCannotPublish(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil { t.Fatal(err) }
	defer s.Close()
	svc := service.NewService(s)
	res, err := svc.SubmitDocument(service.SubmitInput{Title: "manual", Content: "abc", Marks: []detect.ManualMark{{Start: 0, End: 3, Category: "secret"}}}, "probe")
	if err != nil { t.Fatal(err) }
	hits, err := s.ListHits(res.Doc.ID)
	if err != nil || len(hits) != 1 { t.Fatalf("hits=%+v err=%v", hits, err) }
	concl, err := svc.ReviewHit(res.Doc.ID, hits[0].ID, "confirm", "reviewer", "confirmed sensitive")
	if err != nil { t.Fatal(err) }
	if concl.Conclusion != model.ConclusionForbid { t.Fatalf("confirm conclusion=%s, want %s", concl.Conclusion, model.ConclusionForbid) }
}
