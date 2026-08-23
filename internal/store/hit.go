package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task155-archverify/internal/model"
)

// SaveHit 持久化一条命中坐标。
func (s *Store) SaveHit(h model.Hit) error {
	_, err := s.db.Exec(
		`INSERT INTO hits(id,doc_id,rule_id,category,start,end,snippet,source,reviewed,created_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?)`,
		h.ID, h.DocID, h.RuleID, h.Category, h.Start, h.End, h.Snippet, h.Source,
		boolToInt(h.Reviewed), h.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("save hit: %w", err)
	}
	return nil
}

// SaveManualHit 幂等地持久化一条人工标记命中。
// 同一文档、区间与类别的人工标记视为同一标记，重复提交时不再写入新记录，
// 也不覆盖既有记录的复核状态。返回 found 指示是否已存在等价标记。
func (s *Store) SaveManualHit(h model.Hit) (found bool, err error) {
	if h.Source != "manual" {
		return false, fmt.Errorf("save manual hit: source %q is not manual", h.Source)
	}
	// 人工标记以 (doc_id, start, end, category) 为业务键去重；既有则视为重复提交。
	var existing int
	if qerr := s.db.QueryRow(
		`SELECT 1 FROM hits WHERE doc_id=? AND source='manual' AND start=? AND end=? AND category=? LIMIT 1`,
		h.DocID, h.Start, h.End, h.Category).Scan(&existing); qerr == nil {
		return true, nil
	} else if !errors.Is(qerr, sql.ErrNoRows) {
		return false, fmt.Errorf("check manual hit: %w", qerr)
	}
	if _, err := s.db.Exec(
		`INSERT INTO hits(id,doc_id,rule_id,category,start,end,snippet,source,reviewed,created_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?)`,
		h.ID, h.DocID, h.RuleID, h.Category, h.Start, h.End, h.Snippet, h.Source,
		boolToInt(h.Reviewed), h.CreatedAt.Format(time.RFC3339)); err != nil {
		return false, fmt.Errorf("save manual hit: %w", err)
	}
	return false, nil
}

// ListHits 列出某文档的全部命中坐标。
func (s *Store) ListHits(docID string) ([]model.Hit, error) {
	rows, err := s.db.Query(
		`SELECT id,doc_id,rule_id,category,start,end,snippet,source,reviewed,created_at
		 FROM hits WHERE doc_id=? ORDER BY start ASC`, docID)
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
			&h.Snippet, &h.Source, &reviewed, &c); err != nil {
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
