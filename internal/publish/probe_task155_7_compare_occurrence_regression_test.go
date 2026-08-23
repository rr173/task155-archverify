package publish_test

import (
	"testing"

	"task155-archverify/internal/model"
	"task155-archverify/internal/publish"
)

func TestBug07_CompareKeepsRepeatedOccurrencesDistinct(t *testing.T) {
	a := model.PublishVersion{Replacements: "[ {\"category\":\"id\",\"start\":0,\"end\":3,\"original\":\"ABC\",\"masked\":\"***\"}, {\"category\":\"id\",\"start\":10,\"end\":13,\"original\":\"ABC\",\"masked\":\"***\"} ]"}
	b := model.PublishVersion{Replacements: "[ {\"category\":\"id\",\"start\":0,\"end\":3,\"original\":\"ABC\",\"masked\":\"***\"} ]"}
	d, err := publish.Compare(a, b)
	if err != nil { t.Fatal(err) }
	if len(d.OnlyInA) != 1 || d.OnlyInA[0].Start != 10 { t.Fatalf("comparison lost repeated occurrence: %+v", d.OnlyInA) }
}
