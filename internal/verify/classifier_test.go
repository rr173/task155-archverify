package verify

import (
	"testing"
	"time"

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

func TestClassifyConfirmBlocks(t *testing.T) {
	hits := []model.Hit{{Source: "manual", ID: "h1", Category: "name"}}
	reviews := []model.Review{{HitID: "h1", Decision: "confirm"}}
	if r := Classify(hits, reviews); r.Conclusion != model.ConclusionForbid {
		t.Fatalf("expected forbid after confirm, got %s", r.Conclusion)
	}
}

func TestClassifyEscalateBlocks(t *testing.T) {
	hits := []model.Hit{{Source: "manual", ID: "h1", Category: "name"}}
	reviews := []model.Review{{HitID: "h1", Decision: "escalate"}}
	if r := Classify(hits, reviews); r.Conclusion != model.ConclusionForbid {
		t.Fatalf("expected forbid after escalate, got %s", r.Conclusion)
	}
}

func TestClassifyConfirmThenDismissPublishes(t *testing.T) {
	hits := []model.Hit{{Source: "manual", ID: "h1", Category: "name"}}
	// 先 confirm 后 dismiss：最新决策胜出 -> 误报消解 -> publish
	reviews := []model.Review{
		{HitID: "h1", Decision: "confirm", CreatedAt: parseTime("2026-01-01T00:00:00Z")},
		{HitID: "h1", Decision: "dismiss", CreatedAt: parseTime("2026-01-02T00:00:00Z")},
	}
	if r := Classify(hits, reviews); r.Conclusion != model.ConclusionPublish {
		t.Fatalf("expected publish after confirm-then-dismiss, got %s", r.Conclusion)
	}
}

func TestClassifyDismissThenConfirmForbids(t *testing.T) {
	hits := []model.Hit{{Source: "manual", ID: "h1", Category: "name"}}
	// 先 dismiss 后 confirm：最新决策胜出 -> 确认敏感 -> forbid
	reviews := []model.Review{
		{HitID: "h1", Decision: "dismiss", CreatedAt: parseTime("2026-01-01T00:00:00Z")},
		{HitID: "h1", Decision: "confirm", CreatedAt: parseTime("2026-01-02T00:00:00Z")},
	}
	if r := Classify(hits, reviews); r.Conclusion != model.ConclusionForbid {
		t.Fatalf("expected forbid after dismiss-then-confirm, got %s", r.Conclusion)
	}
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}
