package store

import (
	"database/sql"
	"fmt"
)

// Stats 聚合统计。
type Stats struct {
	Documents    int
	Published    int
	Hits         int
	Reviews      int
	PublishVers  int
	AuditEntries int
}

// Stats 返回全局聚合统计（用于自检/统计 API）。
func (s *Store) Stats() (Stats, error) {
	var st Stats
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM documents`).Scan(&st.Documents); err != nil {
		return st, fmt.Errorf("count documents: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM documents WHERE status=?`, "published").Scan(&st.Published); err != nil {
		return st, fmt.Errorf("count published: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM hits`).Scan(&st.Hits); err != nil {
		return st, fmt.Errorf("count hits: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM reviews`).Scan(&st.Reviews); err != nil {
		return st, fmt.Errorf("count reviews: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM publish_versions`).Scan(&st.PublishVers); err != nil {
		return st, fmt.Errorf("count publish versions: %w", err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM audit_entries`).Scan(&st.AuditEntries); err != nil {
		return st, fmt.Errorf("count audit: %w", err)
	}
	return st, nil
}

var _ = sql.ErrNoRows
