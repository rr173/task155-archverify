package service

import (
	"task155-archverify/internal/model"
	"task155-archverify/internal/verify"
)

// DocReport 单文档完整报告。
type DocReport struct {
	Doc        model.Document
	Hits       []model.Hit
	Reviews    []model.Review
	Conclusion model.ConclusionResult
	Audits     []model.AuditEntry
	Publishs   []model.PublishVersion
}

// DocReport 聚合某文档的全部视图。
func (s *Service) DocReport(docID string) (DocReport, error) {
	doc, err := s.store.GetDocument(docID)
	if err != nil {
		return DocReport{}, err
	}
	hits, _ := s.store.ListHits(docID)
	reviews, _ := s.store.ListReviews(docID)
	audits, _ := s.store.ListAudit(docID)
	pubs, _ := s.store.ListPublishVersions(docID)
	concl := verify.Classify(hits, reviews)
	return DocReport{
		Doc:        doc,
		Hits:       hits,
		Reviews:    reviews,
		Conclusion: concl,
		Audits:     audits,
		Publishs:   pubs,
	}, nil
}
