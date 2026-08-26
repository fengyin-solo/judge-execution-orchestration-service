package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerSeedRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/seed/demo", s.seedDemo)
}

func (s *Server) seedDemo(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	if err := s.svc.SeedDemoData(); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]string{"message": "演示数据已初始化"})
}

func (s *Server) registerBulkRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/bulk/problems/delete", s.bulkDeleteProblems)
	mux.HandleFunc("POST /api/problems/{id}/test-cases/bulk", s.bulkCreateTestCases)
	mux.HandleFunc("GET /api/submissions/{id}/judge-results", s.getSubmissionJudgeResults)
	mux.HandleFunc("GET /api/problems/{id}/test-cases", s.getProblemTestCases)
}

type bulkDeleteRequest struct {
	IDs []string `json:"ids"`
}

func (s *Server) bulkDeleteProblems(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	var req bulkDeleteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BulkDeleteProblems(req.IDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"deleted": count})
}

type bulkTestCasesRequest struct {
	Cases []model.TestCase `json:"cases"`
}

func (s *Server) bulkCreateTestCases(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin, model.RoleJudge) {
		return
	}
	id := r.PathValue("id")
	var req bulkTestCasesRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BulkCreateTestCases(id, req.Cases)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"created": count})
}

func (s *Server) getSubmissionJudgeResults(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	items, err := s.svc.GetSubmissionJudgeResults(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}

func (s *Server) getProblemTestCases(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	items, err := s.svc.GetProblemTestCases(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}
