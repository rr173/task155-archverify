package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	"task155-archverify/internal/model"
	"task155-archverify/internal/util"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// openRaw 以原始驱动打开一个数据库（不经 Store 迁移），用于构造历史 schema。
func openRaw(path string) (*sql.DB, error) {
	return sql.Open("sqlite", path)
}

func TestDocumentRoundTrip(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()
	doc := model.Document{ID: util.NewID("doc"), Title: "t", Content: "c", ContentHash: "h", RuleSetID: "rs", RuleVersion: 2, Status: model.DocPending}
	if err := s.SaveDocument(doc); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetDocument(doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "t" {
		t.Fatalf("title mismatch")
	}
	if got.RuleVersion != 2 {
		t.Fatalf("rule version mismatch: %d", got.RuleVersion)
	}
	if _, err := s.GetDocumentByHash("h", "rs", 2); err != nil {
		t.Fatalf("get by hash: %v", err)
	}
	if _, err := s.GetDocumentByHash("nope", "rs", 2); err == nil {
		t.Fatal("expected not found")
	}
}

func TestDocumentDedupScopeByRuleSetVersion(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()
	// 同一原文哈希、同一规则集 ID，但不同规则集版本 —— 必须各自独立保存。
	d1 := model.Document{ID: "d1", Title: "v1", Content: "c", ContentHash: "h", RuleSetID: "rs", RuleVersion: 1, Status: model.DocPending}
	d2 := model.Document{ID: "d2", Title: "v2", Content: "c", ContentHash: "h", RuleSetID: "rs", RuleVersion: 2, Status: model.DocPending}
	// 同一规则集、同一版本，但不同规则集 ID —— 也各自独立。
	d3 := model.Document{ID: "d3", Title: "rs2", Content: "c", ContentHash: "h", RuleSetID: "rs2", RuleVersion: 1, Status: model.DocPending}
	for _, d := range []model.Document{d1, d2, d3} {
		if err := s.SaveDocument(d); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.GetDocumentByHash("h", "rs", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "d1" {
		t.Fatalf("dedup v1 mismatch: got %s", got.ID)
	}
	got, err = s.GetDocumentByHash("h", "rs", 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "d2" {
		t.Fatalf("dedup v2 mismatch: got %s", got.ID)
	}
	got, err = s.GetDocumentByHash("h", "rs2", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "d3" {
		t.Fatalf("dedup ruleset2 mismatch: got %s", got.ID)
	}
	// 缺省版本参数的兼容路径应能命中任意版本中最早的一条，不破坏旧行为。
	if _, err := s.GetDocumentByHash("h", "", 0); err != nil {
		t.Fatalf("fallback by hash only: %v", err)
	}
}

func TestPublishVersionFlow(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()
	if err := s.SaveDocument(model.Document{ID: "d1", ContentHash: "h", RuleSetID: "rs", RuleVersion: 1, Status: model.DocPending}); err != nil {
		t.Fatal(err)
	}
	v, err := s.NextPublishVersion("d1")
	if err != nil {
		t.Fatal(err)
	}
	if v != 1 {
		t.Fatalf("first version should be 1, got %d", v)
	}
	pv := model.PublishVersion{ID: "p1", DocID: "d1", Version: 1, ContentHash: "h", RuleSetID: "rs", Replacements: "[]", Token: "tok", Status: model.PubActive}
	if err := s.SavePublishVersion(pv); err != nil {
		t.Fatal(err)
	}
	if err := s.RevokePublishVersion("p1"); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetPublishVersion("p1")
	if got.Status != model.PubRevoked {
		t.Fatal("should be revoked")
	}
}

// TestLegacyDocumentMigration 验证对历史库（documents 表无 rule_version 列）的幂等迁移：
// 老行补列默认 0，再次打开不报错；带版本号的去重查询不会误命中版本为 0 的老行。
func TestLegacyDocumentMigration(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	// 先用原始 SQL 建一张"老 schema"documents 表并写入一条无 rule_version 的文档。
	db, err := openRaw(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	oldSchema := `CREATE TABLE documents (
		id TEXT PRIMARY KEY, title TEXT, content TEXT, content_hash TEXT,
		ruleset_id TEXT, status TEXT, created_at TEXT, updated_at TEXT
	)`
	if _, err := db.Exec(oldSchema); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO documents(id,title,content,content_hash,ruleset_id,status,created_at,updated_at)
		VALUES('doc-old','t','c','h','rs','pending','2020-01-01T00:00:00Z','2020-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	// 用新 Store 打开（触发迁移）。
	s, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open legacy: %v", err)
	}
	defer s.Close()
	got, err := s.GetDocument("doc-old")
	if err != nil {
		t.Fatalf("get legacy doc: %v", err)
	}
	if got.RuleVersion != 0 {
		t.Fatalf("legacy rule_version should default 0, got %d", got.RuleVersion)
	}
	// 带版本号的去重查询不应命中版本为 0 的老行（避免跨版本复用）。
	if _, err := s.GetDocumentByHash("h", "rs", 1); err == nil {
		t.Fatal("legacy v0 row must not match v1 dedup query")
	}
	// 再次打开应保持幂等（不重复 ALTER）。
	s2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("reopen legacy: %v", err)
	}
	defer s2.Close()
}
