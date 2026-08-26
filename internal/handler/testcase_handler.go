package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerTestCaseRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/test-cases", s.createTestCase)
	mux.HandleFunc("GET /api/test-cases", s.listTestCases)
	mux.HandleFunc("GET /api/test-cases/{id}", s.getTestCase)
	mux.HandleFunc("PUT /api/test-cases/{id}", s.updateTestCase)
	mux.HandleFunc("DELETE /api/test-cases/{id}", s.deleteTestCase)
}

type createTestCaseRequest struct {
	ProblemID      string `json:"problem_id"`
	Input          string `json:"input"`
	ExpectedOutput string `json:"expected_output"`
	Score          int    `json:"score"`
	IsSample       bool   `json:"is_sample"`
}

func (s *Server) createTestCase(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin, model.RoleJudge) {
		return
	}
	var req createTestCaseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	tc, err := s.svc.CreateTestCase(model.TestCase{ProblemID: req.ProblemID, Input: req.Input, ExpectedOutput: req.ExpectedOutput, Score: req.Score, IsSample: req.IsSample})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, tc)
}

func (s *Server) listTestCases(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.TestCaseFilter{ProblemID: r.URL.Query().Get("problem_id")}
	items, total, err := s.svc.ListTestCases(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTestCase(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	tc, err := s.svc.GetTestCase(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, tc)
}

func (s *Server) updateTestCase(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createTestCaseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	tc, err := s.svc.UpdateTestCase(id, model.TestCase{Input: req.Input, ExpectedOutput: req.ExpectedOutput, Score: req.Score, IsSample: req.IsSample})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, tc)
}

func (s *Server) deleteTestCase(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin, model.RoleJudge) {
		return
	}
	id := r.PathValue("id")
	if err := s.svc.DeleteTestCase(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
