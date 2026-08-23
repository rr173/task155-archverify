package review

import (
	"testing"

	"task155-archverify/internal/model"
)

func TestDecide(t *testing.T) {
	h := model.Hit{ID: "h1", DocID: "d1", Category: "name"}
	r, err := Decide(h, "confirm", "rev", "ok")
	if err != nil {
		t.Fatal(err)
	}
	if r.Decision != "confirm" {
		t.Fatal("decision")
	}
	if r.CreatedAt.IsZero() {
		t.Fatal("createdAt should be set")
	}
	if _, err := Decide(h, "bogus", "rev", ""); err == nil {
		t.Fatal("expected invalid decision error")
	}
}
