package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task155-archverify/internal/model"
)

// SavePublishVersion 持久化一条不可变发布版本。
func (s *Store) SavePublishVersion(p model.PublishVersion) error {
	_, err := s.db.Exec(
		`INSERT INTO publish_versions(id,doc_id,version,content_hash,ruleset_id,rule_version,
			replacements,token,status,parent_version,created_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		p.ID, p.DocID, p.Version, p.ContentHash, p.RuleSetID, p.RuleVersion,
		p.Replacements, p.Token, p.Status, p.ParentVersion, p.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("save publish version: %w", err)
	}
	return nil
}

// GetPublishVersion 按 version ID 获取。
func (s *Store) GetPublishVersion(id string) (model.PublishVersion, error) {
	var p model.PublishVersion
	var c string
	err := s.db.QueryRow(
		`SELECT id,doc_id,version,content_hash,ruleset_id,rule_version,replacements,token,status,parent_version,created_at
		 FROM publish_versions WHERE id=?`, id).
		Scan(&p.ID, &p.DocID, &p.Version, &p.ContentHash, &p.RuleSetID, &p.RuleVersion,
			&p.Replacements, &p.Token, &p.Status, &p.ParentVersion, &c)
	if errors.Is(err, sql.ErrNoRows) {
		return model.PublishVersion{}, model.ErrNotFound
	}
	if err != nil {
		return model.PublishVersion{}, fmt.Errorf("get publish version: %w", err)
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339, c)
	return p, nil
}

// ListPublishVersions 列出某文档的全部发布版本（按版本号升序）。
func (s *Store) ListPublishVersions(docID string) ([]model.PublishVersion, error) {
	rows, err := s.db.Query(
		`SELECT id,doc_id,version,content_hash,ruleset_id,rule_version,replacements,token,status,parent_version,created_at
		 FROM publish_versions WHERE doc_id=? ORDER BY version ASC`, docID)
	if err != nil {
		return nil, fmt.Errorf("list publish versions: %w", err)
	}
	defer rows.Close()
	var out []model.PublishVersion
	for rows.Next() {
		var p model.PublishVersion
		var c string
		if err := rows.Scan(&p.ID, &p.DocID, &p.Version, &p.ContentHash, &p.RuleSetID, &p.RuleVersion,
			&p.Replacements, &p.Token, &p.Status, &p.ParentVersion, &c); err != nil {
			return nil, fmt.Errorf("scan publish version: %w", err)
		}
		p.CreatedAt, _ = time.Parse(time.RFC3339, c)
		out = append(out, p)
	}
	return out, rows.Err()
}

// RevokePublishVersion 撤销某发布版本（不可覆盖，仅改状态）。
func (s *Store) RevokePublishVersion(id string) error {
	_, err := s.db.Exec(`UPDATE publish_versions SET status=? WHERE id=?`, model.PubRevoked, id)
	if err != nil {
		return fmt.Errorf("revoke publish version: %w", err)
	}
	return nil
}

// NextPublishVersion 返回某文档下一个版本号。
func (s *Store) NextPublishVersion(docID string) (int, error) {
	var n sql.NullInt64
	err := s.db.QueryRow(`SELECT MAX(version) FROM publish_versions WHERE doc_id=?`, docID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("next publish version: %w", err)
	}
	if !n.Valid {
		return 1, nil
	}
	return int(n.Int64) + 1, nil
}

// HasActivePublishVersion 报告某文档是否仍存在活动发布版本。
func (s *Store) HasActivePublishVersion(docID string) (bool, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM publish_versions WHERE doc_id=? AND status=?`,
		docID, model.PubActive).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("count active publish versions: %w", err)
	}
	return n > 0, nil
}
