package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task155-archverify/internal/model"
)

// SaveBatchJob 持久化一次批量核验任务（含输入，支持断点恢复）。
func (s *Store) SaveBatchJob(j model.BatchJob) error {
	_, err := s.db.Exec(
		`INSERT INTO batch_jobs(id,status,total,processed,cursor,items,created_at,updated_at)
		 VALUES(?,?,?,?,?,?,?,?)`,
		j.ID, j.Status, j.Total, j.Processed, j.Cursor, j.Items,
		j.CreatedAt.Format(time.RFC3339), j.UpdatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("save batch job: %w", err)
	}
	return nil
}

// GetBatchJob 按 ID 获取批量任务。
func (s *Store) GetBatchJob(id string) (model.BatchJob, error) {
	var j model.BatchJob
	var c, u string
	err := s.db.QueryRow(
		`SELECT id,status,total,processed,cursor,items,created_at,updated_at FROM batch_jobs WHERE id=?`, id).
		Scan(&j.ID, &j.Status, &j.Total, &j.Processed, &j.Cursor, &j.Items, &c, &u)
	if errors.Is(err, sql.ErrNoRows) {
		return model.BatchJob{}, model.ErrNotFound
	}
	if err != nil {
		return model.BatchJob{}, fmt.Errorf("get batch job: %w", err)
	}
	j.CreatedAt, _ = time.Parse(time.RFC3339, c)
	j.UpdatedAt, _ = time.Parse(time.RFC3339, u)
	return j, nil
}

// UpdateBatchJob 更新批量任务的进度与断点（cursor）。
func (s *Store) UpdateBatchJob(j model.BatchJob) error {
	_, err := s.db.Exec(
		`UPDATE batch_jobs SET status=?,total=?,processed=?,cursor=?,updated_at=? WHERE id=?`,
		j.Status, j.Total, j.Processed, j.Cursor, j.UpdatedAt.Format(time.RFC3339), j.ID)
	if err != nil {
		return fmt.Errorf("update batch job: %w", err)
	}
	return nil
}
