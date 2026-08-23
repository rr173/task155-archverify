package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Store 封装 SQLite 持久化。CGO_ENABLED=0 可用 modernc.org/sqlite。
type Store struct {
	db *sql.DB
}

// Open 打开（或创建）数据库并执行迁移。
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, fmt.Errorf("pragma: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

// Close 关闭数据库。
func (s *Store) Close() error { return s.db.Close() }

// DB 暴露底层连接（供统计类查询复用）。
func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS documents (
			id TEXT PRIMARY KEY,
			title TEXT,
			content TEXT,
			content_hash TEXT,
			ruleset_id TEXT,
			rule_version INTEGER DEFAULT 0,
			status TEXT,
			created_at TEXT,
			updated_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS rulesets (
			id TEXT PRIMARY KEY,
			name TEXT,
			version INTEGER,
			rules TEXT,
			created_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS hits (
			id TEXT PRIMARY KEY,
			doc_id TEXT,
			rule_id TEXT,
			category TEXT,
			start INTEGER,
			end INTEGER,
			snippet TEXT,
			source TEXT,
			reviewed INTEGER,
			created_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS reviews (
			id TEXT PRIMARY KEY,
			doc_id TEXT,
			hit_id TEXT,
			decision TEXT,
			reviewer TEXT,
			comment TEXT,
			created_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS publish_versions (
			id TEXT PRIMARY KEY,
			doc_id TEXT,
			version INTEGER,
			content_hash TEXT,
			ruleset_id TEXT,
			rule_version INTEGER,
			replacements TEXT,
			token TEXT,
			status TEXT,
			parent_version INTEGER,
			created_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS audit_entries (
			id TEXT PRIMARY KEY,
			doc_id TEXT,
			action TEXT,
			actor TEXT,
			detail TEXT,
			created_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS batch_jobs (
			id TEXT PRIMARY KEY,
			status TEXT,
			total INTEGER,
			processed INTEGER,
			cursor INTEGER,
			items TEXT,
			created_at TEXT,
			updated_at TEXT
		)`,
	}
	for _, st := range stmts {
		if _, err := s.db.Exec(st); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	// 兼容老库：在历史 documents 表上补齐 rule_version 列（带默认值 0，表示未绑定版本）。
	// SQLite 的 ADD COLUMN 不支持 IF NOT EXISTS，故先查列名集合再按需追加，保证幂等。
	var hasRuleVer int
	if err := s.db.QueryRow(
		`SELECT count(*) FROM pragma_table_info('documents') WHERE name='rule_version'`).Scan(&hasRuleVer); err != nil {
		return fmt.Errorf("migrate check rule_version: %w", err)
	}
	if hasRuleVer == 0 {
		if _, err := s.db.Exec(`ALTER TABLE documents ADD COLUMN rule_version INTEGER DEFAULT 0`); err != nil {
			return fmt.Errorf("migrate add rule_version: %w", err)
		}
	}
	// 去重维度：(content_hash, ruleset_id, rule_version) —— 同原文在不同规则集/版本下
	// 分别保存与查询，避免错误复用其他规则集的核验结论。须在补列之后创建（老库此时才有该列）。
	// IF NOT EXISTS 保证幂等。
	if _, err := s.db.Exec(
		`CREATE INDEX IF NOT EXISTS idx_documents_dedup ON documents(content_hash, ruleset_id, rule_version)`); err != nil {
		return fmt.Errorf("migrate dedup index: %w", err)
	}
	return nil
}
