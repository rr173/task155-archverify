package store

import (
	"fmt"
	"time"

	"task155-archverify/internal/model"
)

// SaveHit 持久化一条命中坐标。
func (s *Store) SaveHit(h model.Hit) error {
	_, err := s.db.Exec(
		`INSERT INTO hits(id,doc_id,rule_id,category,start,end,priority,snippet,source,reviewed,created_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		h.ID, h.DocID, h.RuleID, h.Category, h.Start, h.End, h.Priority, h.Snippet, h.Source,
		boolToInt(h.Reviewed), h.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("save hit: %w", err)
	}
	return nil
}

// ListHits 列出某文档的全部命中坐标（按起始位置升序；同位置按 priority 降序）。
func (s *Store) ListHits(docID string) ([]model.Hit, error) {
	rows, err := s.db.Query(
		`SELECT id,doc_id,rule_id,category,start,end,priority,snippet,source,reviewed,created_at
		 FROM hits WHERE doc_id=? ORDER BY start ASC, priority DESC`, docID)
	if err != nil {
		return nil, fmt.Errorf("list hits: %w", err)
	}
	defer rows.Close()
	var out []model.Hit
	for rows.Next() {
		var h model.Hit
		var reviewed int
		var c string
		if err := rows.Scan(&h.ID, &h.DocID, &h.RuleID, &h.Category, &h.Start, &h.End,
			&h.Priority, &h.Snippet, &h.Source, &reviewed, &c); err != nil {
			return nil, fmt.Errorf("scan hit: %w", err)
		}
		h.Reviewed = reviewed != 0
		h.CreatedAt, _ = time.Parse(time.RFC3339, c)
		out = append(out, h)
	}
	return out, rows.Err()
}

// CountHitsBySource 统计某文档命中（按来源/类别聚合，供结论引擎使用）。
func (s *Store) CountHits(docID string) (total, forbid, review int, err error) {
	rows, err := s.db.Query(
		`SELECT category, source FROM hits WHERE doc_id=?`, docID)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("count hits: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var cat, src string
		if err := rows.Scan(&cat, &src); err != nil {
			return 0, 0, 0, fmt.Errorf("scan hit count: %w", err)
		}
		total++
		if src == "exception" {
			forbid++
		} else if src == "manual" {
			review++
		}
	}
	return total, forbid, review, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
