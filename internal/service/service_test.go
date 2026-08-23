package service

import (
	"errors"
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

func TestAddManualMarkOutOfBoundsRejected(t *testing.T) {
	svc := newTestSvc(t)
	res, err := svc.SubmitDocument(SubmitInput{Content: "普通文本没有敏感词"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	// 文档长度仅 9，提交一个 end=9999 的人工标记：必须返回客户端错误，且不写入任何命中。
	_, err = svc.AddManualMark(res.Doc.ID, detect.ManualMark{Start: 0, End: 9999, Category: "name"}, "tester")
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	hits, err := svc.DocHits(res.Doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("illegal mark must not persist any hits, got %+v", hits)
	}
	// 即便之后尝试发布，也不应触发 panic；该文档无命中，结论为可发布。
	pv, err := svc.Publish(res.Doc.ID, "tester")
	if err != nil {
		t.Fatalf("publish should succeed on clean doc, got %v", err)
	}
	if pv.Version != 1 {
		t.Fatalf("version %d", pv.Version)
	}
}

func TestSubmitDocumentWithIllegalMarkRejected(t *testing.T) {
	svc := newTestSvc(t)
	// 随提交一起传入非法标记：必须被拒绝，且不落库文档/命中。
	_, err := svc.SubmitDocument(SubmitInput{
		Content: "普通文本",
		Marks:   []detect.ManualMark{{Start: -1, End: 4, Category: "name"}},
	}, "tester")
	if !errors.Is(err, model.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	docs, err := svc.ListDocuments(100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 0 {
		t.Fatalf("illegal mark must not persist the document, got %d docs", len(docs))
	}
}

func TestAddManualMarkValidStillWorks(t *testing.T) {
	svc := newTestSvc(t)
	res, err := svc.SubmitDocument(SubmitInput{Content: "普通文本没有敏感词"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	concl, err := svc.AddManualMark(res.Doc.ID, detect.ManualMark{Start: 0, End: 2, Category: "name"}, "tester")
	if err != nil {
		t.Fatalf("valid mark should be accepted, got %v", err)
	}
	if concl.Conclusion != model.ConclusionReview {
		t.Fatalf("expected review after pending manual mark, got %s", concl.Conclusion)
	}
}
