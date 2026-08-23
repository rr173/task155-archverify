package service

import (
	"path/filepath"
	"testing"
	"time"

	"task155-archverify/internal/model"
	"task155-archverify/internal/rule"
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

// TestDedupScopedByRuleSet 验证去重范围包含规则集/版本：同一原文在不同规则集下
// 提交时，不得复用其他规则集的既有文档与结论，必须分别保存与核验。
func TestDedupScopedByRuleSet(t *testing.T) {
	svc := newTestSvc(t)
	// 两个仅禁止标记范围不同的规则集：strict 会命中"绝密"→forbid，
	// loose 不含该例外规则 → publish。同一原文分别提交，结论必须各自独立。
	strict := buildRuleSet(t, svc, "rs-strict", 1, true)
	loose := buildRuleSet(t, svc, "rs-loose", 1, false)
	content := "绝密文档：13612345678"

	r1, err := svc.SubmitDocument(SubmitInput{Content: content, RuleSetID: strict.ID}, "t")
	if err != nil {
		t.Fatal(err)
	}
	if r1.Conclusion.Conclusion != model.ConclusionForbid {
		t.Fatalf("strict should forbid, got %s", r1.Conclusion.Conclusion)
	}
	if r1.Duplicate {
		t.Fatal("first submit must not be duplicate")
	}

	// 同一原文换规则集：禁止复用 strict 的 forbid 结论，应按 loose 独立核验为 publish。
	r2, err := svc.SubmitDocument(SubmitInput{Content: content, RuleSetID: loose.ID}, "t")
	if err != nil {
		t.Fatal(err)
	}
	if r2.Duplicate {
		t.Fatal("must not dedup across rulesets")
	}
	if r2.Conclusion.Conclusion != model.ConclusionPublish {
		t.Fatalf("loose should publish, got %s", r2.Conclusion.Conclusion)
	}
	if r2.Doc.ID == r1.Doc.ID {
		t.Fatal("different ruleset must produce different document")
	}

	// 再用 strict 重复提交同一原文：应在 strict 规则集内命中既有文档（去重生效）。
	r3, err := svc.SubmitDocument(SubmitInput{Content: content, RuleSetID: strict.ID}, "t")
	if err != nil {
		t.Fatal(err)
	}
	if !r3.Duplicate {
		t.Fatal("same content+ruleset should dedup")
	}
	if r3.Doc.ID != r1.Doc.ID {
		t.Fatal("dedup should return same strict document")
	}
	if r3.Conclusion.Conclusion != model.ConclusionForbid {
		t.Fatalf("dedup conclusion should match strict forbid, got %s", r3.Conclusion.Conclusion)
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

// buildRuleSet 构造并持久化一个测试用规则集。
// withSecret 为 true 时包含"绝密"例外规则（→forbid），false 时去掉该规则（→publish）。
func buildRuleSet(t *testing.T, svc *Service, id string, ver int, withSecret bool) model.RuleSet {
	t.Helper()
	rules := rule.DefaultRules()
	if !withSecret {
		filtered := rules[:0]
		for _, r := range rules {
			if r.Type != "exception" {
				filtered = append(filtered, r)
			}
		}
		rules = filtered
	}
	rs := model.RuleSet{ID: id, Name: id, Version: ver, Rules: rules, CreatedAt: time.Now()}
	if err := svc.store.SaveRuleSet(rs); err != nil {
		t.Fatal(err)
	}
	return rs
}
