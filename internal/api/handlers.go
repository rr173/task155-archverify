package api

import (
	"errors"
	"net/http"

	"task155-archverify/internal/detect"
	"task155-archverify/internal/model"
	"task155-archverify/internal/service"
)

type submitReq struct {
	Title     string             `json:"title"`
	Content   string             `json:"content"`
	RuleSetID string             `json:"ruleset_id"`
	Marks     []detect.ManualMark `json:"marks"`
}

type markReq struct {
	Start    int    `json:"start"`
	End      int    `json:"end"`
	Category string `json:"category"`
	Comment  string `json:"comment"`
}

type reviewReq struct {
	HitID   string `json:"hit_id"`
	Decision string `json:"decision"`
	Reviewer string `json:"reviewer"`
	Comment  string `json:"comment"`
}

type compareReq struct {
	A string `json:"a"`
	B string `json:"b"`
}

type batchReq struct {
	Items []service.BatchItem `json:"items"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) handleSelfCheck(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.Stats()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "stats": stats})
}

func (s *Server) handleSubmit(w http.ResponseWriter, r *http.Request) {
	var req submitReq
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad json"})
		return
	}
	res, err := s.svc.SubmitDocument(service.SubmitInput{
		Title:     req.Title,
		Content:   req.Content,
		RuleSetID: req.RuleSetID,
		Marks:     req.Marks,
	}, "api")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListDocuments(w http.ResponseWriter, r *http.Request) {
	docs, err := s.svc.ListDocuments(100, 0)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"documents": docs})
}

func (s *Server) handleDocReport(w http.ResponseWriter, r *http.Request) {
	rep, err := s.svc.DocReport(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleDocHits(w http.ResponseWriter, r *http.Request) {
	hits, err := s.svc.DocHits(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"hits": hits})
}

func (s *Server) handleDocReviews(w http.ResponseWriter, r *http.Request) {
	reviews, err := s.svc.DocReviews(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reviews": reviews})
}

func (s *Server) handleDocAudit(w http.ResponseWriter, r *http.Request) {
	audits, err := s.svc.DocAudit(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"audit": audits})
}

func (s *Server) handleAddMark(w http.ResponseWriter, r *http.Request) {
	var req markReq
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad json"})
		return
	}
	concl, err := s.svc.AddManualMark(r.PathValue("id"), detect.ManualMark{
		Start: req.Start, End: req.End, Category: req.Category, Comment: req.Comment,
	}, "api")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, concl)
}

func (s *Server) handleReview(w http.ResponseWriter, r *http.Request) {
	var req reviewReq
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad json"})
		return
	}
	concl, err := s.svc.ReviewHit(r.PathValue("id"), req.HitID, req.Decision, req.Reviewer, req.Comment)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, concl)
}

func (s *Server) handleReverify(w http.ResponseWriter, r *http.Request) {
	concl, err := s.svc.Reverify(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, concl)
}

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request) {
	pv, err := s.svc.Publish(r.PathValue("id"), "api")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, pv)
}

func (s *Server) handleVersions(w http.ResponseWriter, r *http.Request) {
	vers, err := s.svc.DocVersions(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": vers})
}

func (s *Server) handleCompare(w http.ResponseWriter, r *http.Request) {
	var req compareReq
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad json"})
		return
	}
	d, err := s.svc.CompareVersions(r.PathValue("id"), req.A, req.B)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleRevoke(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.RevokePublish(r.PathValue("id"), r.PathValue("vid"), "api"); err != nil {
		status := http.StatusBadRequest
		switch {
		case errors.Is(err, model.ErrNotFound):
			status = http.StatusNotFound
		case errors.Is(err, model.ErrForbidden), errors.Is(err, model.ErrConflict):
			status = http.StatusForbidden
		}
		writeJSON(w, status, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "revoked"})
}

func (s *Server) handleBatch(w http.ResponseWriter, r *http.Request) {
	var req batchReq
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad json"})
		return
	}
	id, err := s.svc.SubmitBatch(req.Items, "api")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"batch_id": id})
}

func (s *Server) handleBatchStatus(w http.ResponseWriter, r *http.Request) {
	job, err := s.svc.GetBatchJob(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func (s *Server) handleListRuleSets(w http.ResponseWriter, r *http.Request) {
	rs, err := s.svc.ListRuleSets()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rulesets": rs})
}

func (s *Server) handleGetRuleSet(w http.ResponseWriter, r *http.Request) {
	rs, err := s.svc.GetRuleSet(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rs)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.Stats()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

var _ = model.ErrNotFound
