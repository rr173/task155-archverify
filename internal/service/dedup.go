package service

import "task155-archverify/internal/model"

// FindExistingByHash 按原文哈希查找既有结论（重复上传去重对外 API）。
func (s *Service) FindExistingByHash(hash string) (model.Document, []model.Hit, model.ConclusionResult, bool, error) {
	doc, err := s.store.GetDocumentByHash(hash)
	if err != nil {
		return model.Document{}, nil, model.ConclusionResult{}, false, err
	}
	doc2, hits, _, concl, rerr := s.conclusionFor(doc.ID)
	if rerr != nil {
		return model.Document{}, nil, model.ConclusionResult{}, false, rerr
	}
	return doc2, hits, concl, true, nil
}
