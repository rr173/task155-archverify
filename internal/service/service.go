package service

import (
	"fmt"
	"time"

	"task155-archverify/internal/audit"
	"task155-archverify/internal/detect"
	"task155-archverify/internal/model"
	"task155-archverify/internal/publish"
	"task155-archverify/internal/review"
	"task155-archverify/internal/rule"
	"task155-archverify/internal/store"
	"task155-archverify/internal/util"
	"task155-archverify/internal/verify"
)

// Service 编排各业务包，提供对外能力。
type Service struct {
	store           *store.Store
	trail           *audit.Trail
	defaultRuleSetID string
}

// NewService 构造服务，并确保内置默认规则集存在（幂等）。
func NewService(s *store.Store) *Service {
	const id = "rs-default"
	if _, err := s.GetRuleSet(id); err != nil {
		_ = s.SaveRuleSet(rule.BuildDefaultRuleSet(id))
	}
	return &Service{store: s, trail: audit.NewTrail(s), defaultRuleSetID: id}
}

// DefaultRuleSetID 返回内置默认规则集 ID。
func (s *Service) DefaultRuleSetID() string { return s.defaultRuleSetID }

// SubmitInput 提交文档输入。
type SubmitInput struct {
	Title     string
	Content   string
	RuleSetID string
	Marks     []detect.ManualMark
}

// SubmitResult 提交结果。
type SubmitResult struct {
	Doc        model.Document
	Hits       []model.Hit
	Conclusion model.ConclusionResult
	Masked     string
	Duplicate  bool
}

// SubmitDocument 提交一份文档并核验。
func (s *Service) SubmitDocument(in SubmitInput, actor string) (SubmitResult, error) {
	if in.Content == "" {
		return SubmitResult{}, model.ErrInvalidInput
	}
	// 提前校验随文档提交的人工标记区间，非法区间直接返回客户端错误，
	// 不写入任何命中（也不会落库文档）。
	for _, mk := range in.Marks {
		if err := detect.ValidateManualMark(in.Content, mk); err != nil {
			return SubmitResult{}, err
		}
	}
	ruleSetID := in.RuleSetID
	if ruleSetID == "" {
		ruleSetID = s.defaultRuleSetID
	}
	rs, err := s.store.GetRuleSet(ruleSetID)
	if err != nil {
		return SubmitResult{}, fmt.Errorf("get ruleset: %w", err)
	}
	hash := util.SHA256Hex(in.Content)
	if existing, derr := s.store.GetDocumentByHash(hash); derr == nil {
		doc, hits, _, concl, rerr := s.conclusionFor(existing.ID)
		if rerr != nil {
			return SubmitResult{}, rerr
		}
		_ = s.trail.Log(existing.ID, audit.ActDuplicate, actor, "重复上传，命中既有文档")
		return SubmitResult{Doc: doc, Hits: hits, Conclusion: concl, Duplicate: true}, nil
	}
	doc := model.Document{
		ID:          util.NewID("doc"),
		Title:       in.Title,
		Content:     in.Content,
		ContentHash: hash,
		RuleSetID:   ruleSetID,
		Status:      model.DocPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.store.SaveDocument(doc); err != nil {
		return SubmitResult{}, err
	}
	rep, err := verify.Run(doc.ID, doc.Content, rs, in.Marks, nil)
	if err != nil {
		return SubmitResult{}, err
	}
	for _, h := range rep.Hits {
		if err := s.store.SaveHit(h); err != nil {
			return SubmitResult{}, err
		}
	}
	_ = s.trail.Log(doc.ID, audit.ActSubmit, actor, fmt.Sprintf("提交文档，命中 %d 项", len(rep.Hits)))
	return SubmitResult{Doc: doc, Hits: rep.Hits, Conclusion: rep.Conclusion, Masked: rep.Masked}, nil
}

// conclusionFor 聚合某文档的命中、复核与结论。
func (s *Service) conclusionFor(docID string) (model.Document, []model.Hit, []model.Review, model.ConclusionResult, error) {
	doc, err := s.store.GetDocument(docID)
	if err != nil {
		return model.Document{}, nil, nil, model.ConclusionResult{}, err
	}
	hits, err := s.store.ListHits(docID)
	if err != nil {
		return model.Document{}, nil, nil, model.ConclusionResult{}, err
	}
	reviews, err := s.store.ListReviews(docID)
	if err != nil {
		return model.Document{}, nil, nil, model.ConclusionResult{}, err
	}
	return doc, hits, reviews, verify.Classify(hits, reviews), nil
}

// AddManualMark 追加人工标记并重新核验。
func (s *Service) AddManualMark(docID string, mark detect.ManualMark, actor string) (model.ConclusionResult, error) {
	doc, err := s.store.GetDocument(docID)
	if err != nil {
		return model.ConclusionResult{}, err
	}
	// 提前校验区间，非法区间直接返回客户端错误，绝不进入检测/写入路径。
	if err := detect.ValidateManualMark(doc.Content, mark); err != nil {
		return model.ConclusionResult{}, err
	}
	rs, err := s.store.GetRuleSet(doc.RuleSetID)
	if err != nil {
		return model.ConclusionResult{}, err
	}
	newHits, err := detect.Detect(docID, doc.Content, rs, []detect.ManualMark{mark})
	if err != nil {
		return model.ConclusionResult{}, err
	}
	for _, h := range newHits {
		if err := s.store.SaveHit(h); err != nil {
			return model.ConclusionResult{}, err
		}
	}
	allHits, err := s.store.ListHits(docID)
	if err != nil {
		return model.ConclusionResult{}, err
	}
	reviews, _ := s.store.ListReviews(docID)
	_ = s.trail.Log(docID, audit.ActVerify, actor, "追加人工标记并重新核验")
	return verify.Classify(allHits, reviews), nil
}

// ReviewHit 对单个命中做局部复核。
func (s *Service) ReviewHit(docID, hitID, decision, reviewer, comment string) (model.ConclusionResult, error) {
	hit, err := s.findHit(docID, hitID)
	if err != nil {
		return model.ConclusionResult{}, err
	}
	r, err := review.Decide(hit, decision, reviewer, comment)
	if err != nil {
		return model.ConclusionResult{}, err
	}
	if err := s.store.SaveReview(r); err != nil {
		return model.ConclusionResult{}, err
	}
	if decision == "confirm" || decision == "escalate" {
		_ = s.store.MarkHitReviewed(hitID, true)
	}
	_ = s.trail.Log(docID, audit.ActReview, reviewer, fmt.Sprintf("复核命中 %s: %s", hitID, decision))
	allHits, _ := s.store.ListHits(docID)
	reviews, _ := s.store.ListReviews(docID)
	return verify.Classify(allHits, reviews), nil
}

func (s *Service) findHit(docID, hitID string) (model.Hit, error) {
	hits, err := s.store.ListHits(docID)
	if err != nil {
		return model.Hit{}, err
	}
	for _, h := range hits {
		if h.ID == hitID {
			return h, nil
		}
	}
	return model.Hit{}, model.ErrNotFound
}

// Publish 发布不可变版本（结论必须为可发布）。
func (s *Service) Publish(docID, actor string) (model.PublishVersion, error) {
	doc, err := s.store.GetDocument(docID)
	if err != nil {
		return model.PublishVersion{}, err
	}
	hits, err := s.store.ListHits(docID)
	if err != nil {
		return model.PublishVersion{}, err
	}
	reviews, _ := s.store.ListReviews(docID)
	concl := verify.Classify(hits, reviews)
	if concl.Conclusion != model.ConclusionPublish {
		return model.PublishVersion{}, model.ErrForbidden
	}
	rs, err := s.store.GetRuleSet(doc.RuleSetID)
	if err != nil {
		return model.PublishVersion{}, err
	}
	actionOf := func(rid string) string {
		for _, r := range rs.Rules {
			if r.ID == rid {
				return r.Action
			}
		}
		return "mask"
	}
	_, reps := detect.MaskText(doc.Content, hits, actionOf)
	ver, err := s.store.NextPublishVersion(docID)
	if err != nil {
		return model.PublishVersion{}, err
	}
	pv, err := publish.BuildVersion(docID, ver, doc.ContentHash, doc.RuleSetID, rs.Version, reps, ver-1)
	if err != nil {
		return model.PublishVersion{}, err
	}
	if err := s.store.SavePublishVersion(pv); err != nil {
		return model.PublishVersion{}, err
	}
	_ = s.store.UpdateDocumentStatus(docID, model.DocPublished)
	_ = s.trail.Log(docID, audit.ActPublish, actor, fmt.Sprintf("发布不可变版本 v%d", ver))
	return pv, nil
}

// RevokePublish 撤销某发布版本（不可覆盖，仅改状态）。
func (s *Service) RevokePublish(versionID, actor string) error {
	pv, err := s.store.GetPublishVersion(versionID)
	if err != nil {
		return err
	}
	if pv.Status == model.PubRevoked {
		return model.ErrConflict
	}
	if err := s.store.RevokePublishVersion(versionID); err != nil {
		return err
	}
	_ = s.trail.Log(pv.DocID, audit.ActRevoke, actor, fmt.Sprintf("撤销发布版本 %s", versionID))
	return nil
}

// CompareVersions 比较两个发布版本。
func (s *Service) CompareVersions(docID, aID, bID string) (publish.Diff, error) {
	a, err := s.store.GetPublishVersion(aID)
	if err != nil {
		return publish.Diff{}, err
	}
	b, err := s.store.GetPublishVersion(bID)
	if err != nil {
		return publish.Diff{}, err
	}
	if a.DocID != docID || b.DocID != docID {
		return publish.Diff{}, model.ErrInvalidInput
	}
	return publish.Compare(a, b)
}
