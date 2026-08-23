package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task155-archverify/internal/model"
)

// SaveDocument 持久化一份文档。
func (s *Store) SaveDocument(d model.Document) error {
	_, err := s.db.Exec(
		`INSERT INTO documents(id,title,content,content_hash,ruleset_id,rule_version,status,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?)`,
		d.ID, d.Title, d.Content, d.ContentHash, d.RuleSetID, d.RuleVersion, d.Status,
		d.CreatedAt.Format(time.RFC3339), d.UpdatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("save document: %w", err)
	}
	return nil
}

// GetDocument 按 ID 获取文档。
func (s *Store) GetDocument(id string) (model.Document, error) {
	var d model.Document
	var c, u string
	err := s.db.QueryRow(
		`SELECT id,title,content,content_hash,ruleset_id,rule_version,status,created_at,updated_at
		 FROM documents WHERE id=?`, id).
		Scan(&d.ID, &d.Title, &d.Content, &d.ContentHash, &d.RuleSetID, &d.RuleVersion, &d.Status, &c, &u)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Document{}, model.ErrNotFound
	}
	if err != nil {
		return model.Document{}, fmt.Errorf("get document: %w", err)
	}
	d.CreatedAt, _ = time.Parse(time.RFC3339, c)
	d.UpdatedAt, _ = time.Parse(time.RFC3339, u)
	return d, nil
}

// GetDocumentByHash 按原文哈希查已有文档（用于重复上传去重）。
//
// 去重范围必须包含规则集版本：同一原文在不同规则集（或同一规则集的不同版本）下
// 的核验结论是各自独立的，不应被互相复用。这里按 (content_hash, ruleset_id,
// rule_version) 三元组精确匹配；rs 与 ruleVer 缺省时退化为仅按哈希的旧行为，
// 仅供向后兼容的测试路径使用。
func (s *Store) GetDocumentByHash(hash, rs string, ruleVer int) (model.Document, error) {
	var d model.Document
	var c, u string
	query := `SELECT id,title,content,content_hash,ruleset_id,rule_version,status,created_at,updated_at
		 FROM documents WHERE content_hash=?`
	args := []any{hash}
	if rs != "" {
		query += ` AND ruleset_id=?`
		args = append(args, rs)
	}
	if ruleVer > 0 {
		query += ` AND rule_version=?`
		args = append(args, ruleVer)
	}
	query += ` ORDER BY created_at LIMIT 1`
	err := s.db.QueryRow(query, args...).
		Scan(&d.ID, &d.Title, &d.Content, &d.ContentHash, &d.RuleSetID, &d.RuleVersion, &d.Status, &c, &u)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Document{}, model.ErrNotFound
	}
	if err != nil {
		return model.Document{}, fmt.Errorf("get document by hash: %w", err)
	}
	d.CreatedAt, _ = time.Parse(time.RFC3339, c)
	d.UpdatedAt, _ = time.Parse(time.RFC3339, u)
	return d, nil
}

// UpdateDocumentStatus 更新文档状态。
func (s *Store) UpdateDocumentStatus(id, status string) error {
	_, err := s.db.Exec(`UPDATE documents SET status=?, updated_at=? WHERE id=?`,
		status, time.Now().Format(time.RFC3339), id)
	if err != nil {
		return fmt.Errorf("update document status: %w", err)
	}
	return nil
}

// ListDocuments 分页列出文档。
func (s *Store) ListDocuments(limit, offset int) ([]model.Document, error) {
	rows, err := s.db.Query(
		`SELECT id,title,content_hash,ruleset_id,rule_version,status,created_at,updated_at
		 FROM documents ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()
	var out []model.Document
	for rows.Next() {
		var d model.Document
		var c, u string
		if err := rows.Scan(&d.ID, &d.Title, &d.ContentHash, &d.RuleSetID, &d.RuleVersion, &d.Status, &c, &u); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		d.CreatedAt, _ = time.Parse(time.RFC3339, c)
		d.UpdatedAt, _ = time.Parse(time.RFC3339, u)
		out = append(out, d)
	}
	return out, rows.Err()
}
