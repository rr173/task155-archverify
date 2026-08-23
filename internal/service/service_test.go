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

func TestConfirmManualHitBlocksPublish(t *testing.T) {
	svc := newTestSvc(t)
	// 提交一段无自动命中的普通文本，再追加人工标记命中。
	res, err := svc.SubmitDocument(SubmitInput{Content: "这是一段普通文本"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if res.Conclusion.Conclusion != model.ConclusionPublish {
		t.Fatalf("baseline expected publish, got %s", res.Conclusion.Conclusion)
	}
	// 追加人工敏感标记 -> 待复核。
	concl, err := svc.AddManualMark(res.Doc.ID, detect.ManualMark{
		Start: 2, End: 4, Category: "name", Comment: "疑似人名",
	}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if concl.Conclusion != model.ConclusionReview {
		t.Fatalf("expected review after manual mark, got %s", concl.Conclusion)
	}
	// 人工复核 confirm（确认敏感）-> 必须禁止发布。
	hits, err := svc.DocHits(res.Doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Source != "manual" {
		t.Fatalf("expected one manual hit, got %+v", hits)
	}
	concl, err = svc.ReviewHit(res.Doc.ID, hits[0].ID, "confirm", "rev", "确认敏感")
	if err != nil {
		t.Fatal(err)
	}
	if concl.Conclusion != model.ConclusionForbid {
		t.Fatalf("expected forbid after confirm, got %s", concl.Conclusion)
	}
	// 发布门禁必须阻止。
	if _, err := svc.Publish(res.Doc.ID, "tester"); err == nil {
		t.Fatal("confirm-ed hit should block publish")
	}
	// 后续 dismiss 明确改判为误报后，风险被明确处理，方可发布。
	if _, err := svc.ReviewHit(res.Doc.ID, hits[0].ID, "dismiss", "rev", "改判误报"); err != nil {
		t.Fatal(err)
	}
	if pv, err := svc.Publish(res.Doc.ID, "tester"); err != nil {
		t.Fatalf("expected publish after dismiss, got %v", err)
	} else if pv.Version != 1 {
		t.Fatalf("version %d", pv.Version)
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
