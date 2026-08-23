package service

import (
	"fmt"

	"task155-archverify/internal/model"
)

// FindExistingByHash 按 (原文哈希, 规则集, 规则集版本) 查找既有结论（重复上传去重对外 API）。
//
// 去重范围必须包含规则集版本：同一原文在不同规则集/版本下的核验结论相互独立，
// 不得跨规则集复用。rs 为空时使用内置默认规则集；ruleVer<=0 时按规则集最新版本解析。
func (s *Service) FindExistingByHash(hash, rs string, ruleVer int) (model.Document, []model.Hit, model.ConclusionResult, bool, error) {
	ruleSetID := rs
	if ruleSetID == "" {
		ruleSetID = s.defaultRuleSetID
	}
	if ruleVer <= 0 {
		rs0, err := s.store.GetRuleSet(ruleSetID)
		if err != nil {
			return model.Document{}, nil, model.ConclusionResult{}, false, fmt.Errorf("get ruleset: %w", err)
		}
		ruleVer = rs0.Version
	}
	doc, err := s.store.GetDocumentByHash(hash, ruleSetID, ruleVer)
	if err != nil {
		return model.Document{}, nil, model.ConclusionResult{}, false, err
	}
	doc2, hits, _, concl, rerr := s.conclusionFor(doc.ID)
	if rerr != nil {
		return model.Document{}, nil, model.ConclusionResult{}, false, rerr
	}
	return doc2, hits, concl, true, nil
}
