package publish

import (
	"testing"

	"task155-archverify/internal/detect"
	"task155-archverify/internal/model"
)

func TestBuildVersion(t *testing.T) {
	reps := []detect.Replacement{{Original: "13800138000", Masked: "138****8000", Category: "phone"}}
	pv, err := BuildVersion("doc1", 1, "hash", "rs", 1, reps, 0)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Token == "" {
		t.Fatal("token empty")
	}
	if pv.Status != model.PubActive {
		t.Fatal("status not active")
	}
}

func TestCompare(t *testing.T) {
	a := model.PublishVersion{Replacements: `[{"original":"x","masked":"*","category":"phone"}]`}
	b := model.PublishVersion{Replacements: `[{"original":"y","masked":"*","category":"email"}]`}
	d, err := Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.OnlyInA) != 1 || len(d.OnlyInB) != 1 {
		t.Fatalf("diff wrong: %+v", d)
	}
}
