package service

import (
	"encoding/json"
	"fmt"
	"time"

	"task155-archverify/internal/audit"
	"task155-archverify/internal/model"
	"task155-archverify/internal/util"
)

// BatchItem 批量任务中的单条文档。
type BatchItem struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// SubmitBatch 创建批量核验任务并立即处理（带断点持久化）。
func (s *Service) SubmitBatch(items []BatchItem, actor string) (string, error) {
	data, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	job := model.BatchJob{
		ID:        util.NewID("batch"),
		Status:    model.BatchRunning,
		Total:     len(items),
		Processed: 0,
		Cursor:    0,
		Items:     string(data),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.store.SaveBatchJob(job); err != nil {
		return "", err
	}
	if err := s.ResumeBatch(job.ID, actor); err != nil {
		return job.ID, err
	}
	return job.ID, nil
}

// ResumeBatch 从断点继续处理批量任务（可重复调用以恢复）。
func (s *Service) ResumeBatch(jobID, actor string) error {
	job, err := s.store.GetBatchJob(jobID)
	if err != nil {
		return err
	}
	var items []BatchItem
	if err := json.Unmarshal([]byte(job.Items), &items); err != nil {
		return err
	}
	for i := job.Cursor; i < len(items); i++ {
		in := SubmitInput{Title: items[i].Title, Content: items[i].Content}
		if _, err := s.SubmitDocument(in, actor); err != nil {
			job.Status = model.BatchFailed
			job.UpdatedAt = time.Now()
			_ = s.store.UpdateBatchJob(job)
			return err
		}
		job.Processed++
		job.Cursor = i + 1
		job.UpdatedAt = time.Now()
		_ = s.store.UpdateBatchJob(job)
	}
	job.Status = model.BatchDone
	job.UpdatedAt = time.Now()
	_ = s.trail.Log("", audit.ActRecover, actor, fmt.Sprintf("批量任务 %s 处理完成 %d/%d", jobID, job.Processed, job.Total))
	return s.store.UpdateBatchJob(job)
}

// GetBatchJob 获取批量任务进度。
func (s *Service) GetBatchJob(id string) (model.BatchJob, error) {
	return s.store.GetBatchJob(id)
}
