package service

import (
	"task155-archverify/internal/model"
	"task155-archverify/internal/store"
	"task155-archverify/internal/verify"
)

// DocHits 返回文档命中坐标。
func (s *Service) DocHits(docID string) ([]model.Hit, error) {
	if _, err := s.store.GetDocument(docID); err != nil {
		return nil, err
	}
	return s.store.ListHits(docID)
}

// DocReviews 返回文档复核记录。
func (s *Service) DocReviews(docID string) ([]model.Review, error) {
	if _, err := s.store.GetDocument(docID); err != nil {
		return nil, err
	}
	return s.store.ListReviews(docID)
}

// DocAudit 返回文档审计轨迹。
func (s *Service) DocAudit(docID string) ([]model.AuditEntry, error) {
	if _, err := s.store.GetDocument(docID); err != nil {
		return nil, err
	}
	return s.store.ListAudit(docID)
}

// Reverify 重新计算文档结论（用于局部复核/标记后刷新）。
func (s *Service) Reverify(docID string) (model.ConclusionResult, error) {
	hits, err := s.store.ListHits(docID)
	if err != nil {
		return model.ConclusionResult{}, err
	}
	reviews, err := s.store.ListReviews(docID)
	if err != nil {
		return model.ConclusionResult{}, err
	}
	return verify.Classify(hits, reviews), nil
}

// DocVersions 返回文档发布版本列表。
func (s *Service) DocVersions(docID string) ([]model.PublishVersion, error) {
	if _, err := s.store.GetDocument(docID); err != nil {
		return nil, err
	}
	return s.store.ListPublishVersions(docID)
}

// ListRuleSets 列出规则集。
func (s *Service) ListRuleSets() ([]model.RuleSet, error) {
	return s.store.ListRuleSets()
}

// GetRuleSet 获取规则集。
func (s *Service) GetRuleSet(id string) (model.RuleSet, error) {
	return s.store.GetRuleSet(id)
}

// Stats 返回全局聚合统计。
func (s *Service) Stats() (store.Stats, error) {
	return s.store.Stats()
}

// ListDocuments 分页列出文档。
func (s *Service) ListDocuments(limit, offset int) ([]model.Document, error) {
	return s.store.ListDocuments(limit, offset)
}
