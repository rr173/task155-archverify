package service

import (
	"path/filepath"
	"testing"

	"task155-archverify/internal/detect"
	"task155-archverify/internal/model"
	"task155-archverify/internal/store"
)

func newTestSvc(t *testing.T) *Service {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	return NewService(s)
}

func TestSubmitAndPublish(t *testing.T) {
	svc := newTestSvc(t)
	res, err := svc.SubmitDocument(SubmitInput{Title: "doc", Content: "联系 13800138000"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if res.Conclusion.Conclusion != model.ConclusionPublish {
		t.Fatalf("unexpected %s", res.Conclusion.Conclusion)
	}
	if res.Duplicate {
		t.Fatal("should not be duplicate")
	}
	pv, err := svc.Publish(res.Doc.ID, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if pv.Version != 1 {
		t.Fatalf("version %d", pv.Version)
	}
}

func TestForbidBlocksPublish(t *testing.T) {
	svc := newTestSvc(t)
	res, err := svc.SubmitDocument(SubmitInput{Content: "这是绝密文档不得外传"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if res.Conclusion.Conclusion != model.ConclusionForbid {
		t.Fatalf("expected forbid, got %s", res.Conclusion.Conclusion)
	}
	if _, err := svc.Publish(res.Doc.ID, "tester"); err == nil {
		t.Fatal("forbid doc should not publish")
	}
}

func TestDedup(t *testing.T) {
	svc := newTestSvc(t)
	if _, err := svc.SubmitDocument(SubmitInput{Content: "重复内容 13800138000"}, "t"); err != nil {
		t.Fatal(err)
	}
	res2, err := svc.SubmitDocument(SubmitInput{Content: "重复内容 13800138000"}, "t")
	if err != nil {
		t.Fatal(err)
	}
	if !res2.Duplicate {
		t.Fatal("expected duplicate")
	}
}

func TestBatchWithCheckpoint(t *testing.T) {
	svc := newTestSvc(t)
	items := []BatchItem{{Content: "手机 13800138000"}, {Content: "邮箱 a@b.com"}, {Content: "正常文本"}}
	id, err := svc.SubmitBatch(items, "tester")
	if err != nil {
		t.Fatal(err)
	}
	job, err := svc.GetBatchJob(id)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != model.BatchDone || job.Processed != 3 {
		t.Fatalf("batch not done: %+v", job)
	}
}

// TestAddManualMarkIdempotent 验证同一人工标记重复提交时命中记录不被重复写入，
// 且核验结论保持不变（不因重复提交放大为 review 或污染既有复核结论）。
func TestAddManualMarkIdempotent(t *testing.T) {
	svc := newTestSvc(t)
	res, err := svc.SubmitDocument(SubmitInput{Content: "普通文本，无敏感词"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	mark := detect.ManualMark{Start: 0, End: 2, Category: "name", Comment: "人名"}

	c1, err := svc.AddManualMark(res.Doc.ID, mark, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if c1.Conclusion != model.ConclusionReview {
		t.Fatalf("expected review after first mark, got %s", c1.Conclusion)
	}
	if c1.ReviewHits != 1 {
		t.Fatalf("expected 1 pending manual hit, got %d", c1.ReviewHits)
	}

	// 重复提交完全相同的标记。
	c2, err := svc.AddManualMark(res.Doc.ID, mark, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if c2.ReviewHits != 1 {
		t.Fatalf("duplicate mark must not add a hit; got pending=%d", c2.ReviewHits)
	}
	if c2.Conclusion != c1.Conclusion {
		t.Fatalf("conclusion changed on duplicate mark: %s -> %s", c1.Conclusion, c2.Conclusion)
	}

	// 命中记录数应保持为 1（重复提交不产生新行）。
	hits, err := svc.DocHits(res.Doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	var manualCount int
	for _, h := range hits {
		if h.Source == "manual" {
			manualCount++
		}
	}
	if manualCount != 1 {
		t.Fatalf("expected exactly 1 manual hit, got %d", manualCount)
	}

	// 复核消解后结论应为 publish。
	hitID := ""
	for _, h := range hits {
		if h.Source == "manual" {
			hitID = h.ID
			break
		}
	}
	if _, err := svc.ReviewHit(res.Doc.ID, hitID, "dismiss", "tester", ""); err != nil {
		t.Fatal(err)
	}
	// 重复提交同一标记后结论仍应保持 publish（既有复核未被新命中覆盖）。
	c3, err := svc.AddManualMark(res.Doc.ID, mark, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if c3.Conclusion != model.ConclusionPublish {
		t.Fatalf("reviewed mark must stay resolved on duplicate submit; got %s", c3.Conclusion)
	}

	// 不同区间或类别的标记仍应正常写入并影响结论。
	c4, err := svc.AddManualMark(res.Doc.ID, detect.ManualMark{Start: 2, End: 4, Category: "phone"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if c4.Conclusion != model.ConclusionReview {
		t.Fatalf("distinct mark should yield review, got %s", c4.Conclusion)
	}
	if c4.ReviewHits != 1 {
		t.Fatalf("distinct mark should add exactly 1 pending hit, got %d", c4.ReviewHits)
	}
}
