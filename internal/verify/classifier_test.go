package verify

import (
	"testing"

	"task155-archverify/internal/model"
)

func TestClassifyPublish(t *testing.T) {
	res := Classify([]model.Hit{{Source: "auto", Category: "phone"}}, nil)
	if res.Conclusion != model.ConclusionPublish {
		t.Fatalf("got %s", res.Conclusion)
	}
}

func TestClassifyForbid(t *testing.T) {
	res := Classify([]model.Hit{{Source: "exception", Category: "secret"}}, nil)
	if res.Conclusion != model.ConclusionForbid {
		t.Fatalf("got %s", res.Conclusion)
	}
}

func TestClassifyReviewThenResolve(t *testing.T) {
	hits := []model.Hit{{Source: "manual", ID: "h1", Category: "name"}}
	// 未复核 -> review
	if r := Classify(hits, nil); r.Conclusion != model.ConclusionReview {
		t.Fatalf("expected review, got %s", r.Conclusion)
	}
	// dismiss 后消解 -> publish
	reviews := []model.Review{{HitID: "h1", Decision: "dismiss"}}
	if r := Classify(hits, reviews); r.Conclusion != model.ConclusionPublish {
		t.Fatalf("expected publish after dismiss, got %s", r.Conclusion)
	}
}
