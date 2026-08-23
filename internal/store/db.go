package store

import (
	"database/sql"
	"errors"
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
			priority INTEGER DEFAULT 0,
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
	// 兼容旧库：hits 表可能缺少 priority 列（历史 schema），按需补列。
	if err := s.ensureColumn("hits", "priority", "INTEGER DEFAULT 0"); err != nil {
		return fmt.Errorf("migrate hits.priority: %w", err)
	}
	return nil
}

// ensureColumn 在表存在但缺少某列时通过 ALTER TABLE 补列。SQLite 的
// CREATE TABLE IF NOT EXISTS 不会给既有表加列，故迁移历史库时用此兜底。
func (s *Store) ensureColumn(table, column, decl string) error {
	var name string
	err := s.db.QueryRow(
		`SELECT name FROM pragma_table_info(?) WHERE name = ?`, table, column,
	).Scan(&name)
	if err == nil {
		return nil // 列已存在
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = s.db.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, column, decl))
	return err
}
