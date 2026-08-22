package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task155-archverify/internal/model"
)

// SaveReview 持久化一条局部复核记录。
func (s *Store) SaveReview(r model.Review) error {
	_, err := s.db.Exec(
		`INSERT INTO reviews(id,doc_id,hit_id,decision,reviewer,comment,created_at)
		 VALUES(?,?,?,?,?,?,?)`,
		r.ID, r.DocID, r.HitID, r.Decision, r.Reviewer, r.Comment, r.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("save review: %w", err)
	}
	return nil
}

// ListReviews 列出某文档的复核记录。
func (s *Store) ListReviews(docID string) ([]model.Review, error) {
	rows, err := s.db.Query(
		`SELECT id,doc_id,hit_id,decision,reviewer,comment,created_at FROM reviews WHERE doc_id=? ORDER BY created_at ASC`, docID)
	if err != nil {
		return nil, fmt.Errorf("list reviews: %w", err)
	}
	defer rows.Close()
	var out []model.Review
	for rows.Next() {
		var r model.Review
		var c string
		if err := rows.Scan(&r.ID, &r.DocID, &r.HitID, &r.Decision, &r.Reviewer, &r.Comment, &c); err != nil {
			return nil, fmt.Errorf("scan review: %w", err)
		}
		r.CreatedAt, _ = time.Parse(time.RFC3339, c)
		out = append(out, r)
	}
	return out, rows.Err()
}

// MarkHitReviewed 标记命中已复核。
func (s *Store) MarkHitReviewed(hitID string, reviewed bool) error {
	_, err := s.db.Exec(`UPDATE hits SET reviewed=? WHERE id=?`, boolToInt(reviewed), hitID)
	if err != nil {
		return fmt.Errorf("mark hit reviewed: %w", err)
	}
	return nil
}

var _ = sql.ErrNoRows
var _ = errors.Is
