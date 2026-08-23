package service

import (
	"path/filepath"
	"testing"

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

func TestRevokeTransitionsDocToRevoked(t *testing.T) {
	svc := newTestSvc(t)
	res, err := svc.SubmitDocument(SubmitInput{Title: "doc", Content: "联系 13800138000"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	pv, err := svc.Publish(res.Doc.ID, "tester")
	if err != nil {
		t.Fatal(err)
	}
	// 撤销唯一的活动版本后，文档应转为 revoked。
	if err := svc.RevokePublish(pv.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	doc, err := svc.store.GetDocument(res.Doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Status != model.DocRevoked {
		t.Fatalf("doc status %s, want revoked", doc.Status)
	}
	// 历史版本记录应全部保留。
	vers, err := svc.store.ListPublishVersions(res.Doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(vers) != 1 {
		t.Fatalf("expected 1 historical version, got %d", len(vers))
	}
	if vers[0].Status != model.PubRevoked {
		t.Fatalf("historical version status %s, want revoked", vers[0].Status)
	}
}

func TestRevokeKeepsDocPublishedWhenActiveRemains(t *testing.T) {
	svc := newTestSvc(t)
	res, err := svc.SubmitDocument(SubmitInput{Title: "doc", Content: "联系 13800138000"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	v1, err := svc.Publish(res.Doc.ID, "tester")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(res.Doc.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	// 撤销旧版本时仍存在活动版本，文档应保持 published。
	if err := svc.RevokePublish(v1.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	doc, err := svc.store.GetDocument(res.Doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Status != model.DocPublished {
		t.Fatalf("doc status %s, want published", doc.Status)
	}
	// 再次撤销最后一个版本，文档随之转为 revoked。
	vers, _ := svc.store.ListPublishVersions(res.Doc.ID)
	var lastID string
	for _, v := range vers {
		if v.Status == model.PubActive {
			lastID = v.ID
		}
	}
	if err := svc.RevokePublish(lastID, "tester"); err != nil {
		t.Fatal(err)
	}
	doc, _ = svc.store.GetDocument(res.Doc.ID)
	if doc.Status != model.DocRevoked {
		t.Fatalf("doc status %s, want revoked", doc.Status)
	}
	if len(vers) != 2 {
		t.Fatalf("expected 2 historical versions preserved, got %d", len(vers))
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
