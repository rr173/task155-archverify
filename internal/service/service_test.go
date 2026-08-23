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

// TestRevokeRejectsCrossDocument 确保撤销接口收到其他文档的发布版本 ID 时，
// 返回客户端错误并保持原版本 active。
func TestRevokeRejectsCrossDocument(t *testing.T) {
	svc := newTestSvc(t)
	docA, err := svc.SubmitDocument(SubmitInput{Title: "A", Content: "联系 13800138000"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	docB, err := svc.SubmitDocument(SubmitInput{Title: "B", Content: "另一文档 13900139000"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	pvA, err := svc.Publish(docA.Doc.ID, "tester")
	if err != nil {
		t.Fatal(err)
	}
	pvB, err := svc.Publish(docB.Doc.ID, "tester")
	if err != nil {
		t.Fatal(err)
	}

	// 用 B 的版本 ID 去 A 的文档下撤销：必须失败。
	if err := svc.RevokePublish(docA.Doc.ID, pvB.ID, "tester"); err == nil {
		t.Fatal("cross-document revoke should fail")
	}

	// B 的版本仍须 active。
	gotB, err := svc.store.GetPublishVersion(pvB.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotB.Status != model.PubActive {
		t.Fatalf("version B status changed to %s; must stay active", gotB.Status)
	}

	// 同文档撤销应成功。
	if err := svc.RevokePublish(docA.Doc.ID, pvA.ID, "tester"); err != nil {
		t.Fatalf("own revoke failed: %v", err)
	}
	gotA, _ := svc.store.GetPublishVersion(pvA.ID)
	if gotA.Status != model.PubRevoked {
		t.Fatalf("version A status %s; expected revoked", gotA.Status)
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
