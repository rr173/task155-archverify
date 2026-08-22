package store

import (
	"fmt"
	"time"

	"task155-archverify/internal/model"
	"task155-archverify/internal/util"
)

func newAuditID() string { return util.NewID("audit") }

// Log 追加一条审计轨迹。
func (s *Store) Log(docID, action, actor, detail string) error {
	id := newAuditID()
	_, err := s.db.Exec(
		`INSERT INTO audit_entries(id,doc_id,action,actor,detail,created_at) VALUES(?,?,?,?,?,?)`,
		id, docID, action, actor, detail, time.Now().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("log audit: %w", err)
	}
	return nil
}

// ListAudit 列出某文档的审计轨迹（按时间升序）。
func (s *Store) ListAudit(docID string) ([]model.AuditEntry, error) {
	rows, err := s.db.Query(
		`SELECT id,doc_id,action,actor,detail,created_at FROM audit_entries WHERE doc_id=? ORDER BY created_at ASC`, docID)
	if err != nil {
		return nil, fmt.Errorf("list audit: %w", err)
	}
	defer rows.Close()
	var out []model.AuditEntry
	for rows.Next() {
		var a model.AuditEntry
		var c string
		if err := rows.Scan(&a.ID, &a.DocID, &a.Action, &a.Actor, &a.Detail, &c); err != nil {
			return nil, fmt.Errorf("scan audit: %w", err)
		}
		a.CreatedAt, _ = time.Parse(time.RFC3339, c)
		out = append(out, a)
	}
	return out, rows.Err()
}
