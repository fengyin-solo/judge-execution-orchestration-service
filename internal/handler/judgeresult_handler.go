package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerJudgeResultRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/judge-results", s.createJudgeResult)
	mux.HandleFunc("GET /api/judge-results", s.listJudgeResults)
	mux.HandleFunc("GET /api/judge-results/{id}", s.getJudgeResult)
	mux.HandleFunc("PUT /api/judge-results/{id}", s.updateJudgeResult)
	mux.HandleFunc("DELETE /api/judge-results/{id}", s.deleteJudgeResult)
}

type createJudgeResultRequest struct {
	SubmissionID string `json:"submission_id"`
	TestCaseID   string `json:"test_case_id"`
	Verdict      string `json:"verdict"`
	TimeMs       int    `json:"time_ms"`
	MemoryMb     int    `json:"memory_mb"`
	Message      string `json:"message"`
}

func (s *Server) createJudgeResult(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin, model.RoleJudge) {
		return
	}
	var req createJudgeResultRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	jr, err := s.svc.CreateJudgeResult(model.JudgeResult{SubmissionID: req.SubmissionID, TestCaseID: req.TestCaseID, Verdict: req.Verdict, TimeMs: req.TimeMs, MemoryMb: req.MemoryMb, Message: req.Message})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, jr)
}

func (s *Server) listJudgeResults(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.JudgeResultFilter{
		SubmissionID: r.URL.Query().Get("submission_id"),
		Verdict:      r.URL.Query().Get("verdict"),
	}
	items, total, err := s.svc.ListJudgeResults(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getJudgeResult(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	jr, err := s.svc.GetJudgeResult(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, jr)
}

func (s *Server) updateJudgeResult(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createJudgeResultRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	jr, err := s.svc.UpdateJudgeResult(id, model.JudgeResult{Verdict: req.Verdict, TimeMs: req.TimeMs, MemoryMb: req.MemoryMb, Message: req.Message})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, jr)
}

func (s *Server) deleteJudgeResult(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin, model.RoleJudge) {
		return
	}
	id := r.PathValue("id")
	if err := s.svc.DeleteJudgeResult(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
