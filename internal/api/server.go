package api

import (
	"encoding/json"
	"net/http"

	"task155-archverify/internal/service"
)

// Server 持有服务并暴露 HTTP 路由。
type Server struct {
	svc *service.Service
}

// New 构造 API 服务器。
func New(svc *service.Service) *Server { return &Server{svc: svc} }

// Handler 返回注册好路由的 http.Handler。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/selfcheck", s.handleSelfCheck)
	mux.HandleFunc("POST /api/documents", s.handleSubmit)
	mux.HandleFunc("GET /api/documents", s.handleListDocuments)
	mux.HandleFunc("GET /api/documents/{id}", s.handleDocReport)
	mux.HandleFunc("GET /api/documents/{id}/hits", s.handleDocHits)
	mux.HandleFunc("GET /api/documents/{id}/reviews", s.handleDocReviews)
	mux.HandleFunc("GET /api/documents/{id}/audit", s.handleDocAudit)
	mux.HandleFunc("POST /api/documents/{id}/marks", s.handleAddMark)
	mux.HandleFunc("POST /api/documents/{id}/reviews", s.handleReview)
	mux.HandleFunc("POST /api/documents/{id}/reverify", s.handleReverify)
	mux.HandleFunc("POST /api/documents/{id}/publish", s.handlePublish)
	mux.HandleFunc("GET /api/documents/{id}/versions", s.handleVersions)
	mux.HandleFunc("POST /api/documents/{id}/versions/compare", s.handleCompare)
	mux.HandleFunc("POST /api/documents/{id}/versions/{vid}/revoke", s.handleRevoke)
	mux.HandleFunc("POST /api/batch", s.handleBatch)
	mux.HandleFunc("GET /api/batch/{id}", s.handleBatchStatus)
	mux.HandleFunc("GET /api/rulesets", s.handleListRuleSets)
	mux.HandleFunc("GET /api/rulesets/{id}", s.handleGetRuleSet)
	mux.HandleFunc("GET /api/stats", s.handleStats)
	return mux
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	return dec.Decode(v)
}
