package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerSubmissionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/submissions", s.createSubmission)
	mux.HandleFunc("GET /api/submissions", s.listSubmissions)
	mux.HandleFunc("GET /api/submissions/{id}", s.getSubmission)
	mux.HandleFunc("PUT /api/submissions/{id}", s.updateSubmission)
	mux.HandleFunc("DELETE /api/submissions/{id}", s.deleteSubmission)
	mux.HandleFunc("POST /api/submissions/{id}/judge", s.judgeSubmission)
}

type createSubmissionRequest struct {
	ProblemID string `json:"problem_id"`
	UserID    string `json:"user_id"`
	ContestID string `json:"contest_id,omitempty"`
	Language  string `json:"language"`
	Code      string `json:"code"`
}

func (s *Server) createSubmission(w http.ResponseWriter, r *http.Request) {
	var req createSubmissionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sub, err := s.svc.CreateSubmission(model.Submission{ProblemID: req.ProblemID, UserID: req.UserID, ContestID: req.ContestID, Language: req.Language, Code: req.Code})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, sub)
}

func (s *Server) listSubmissions(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SubmissionFilter{
		ProblemID: r.URL.Query().Get("problem_id"),
		UserID:    r.URL.Query().Get("user_id"),
		ContestID: r.URL.Query().Get("contest_id"),
		Language:  r.URL.Query().Get("language"),
		Status:    r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListSubmissions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSubmission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sub, err := s.svc.GetSubmission(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sub)
}

func (s *Server) updateSubmission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createSubmissionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sub, err := s.svc.UpdateSubmission(id, model.Submission{Language: req.Language, Code: req.Code})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sub)
}

func (s *Server) deleteSubmission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteSubmission(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) judgeSubmission(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin, model.RoleJudge) {
		return
	}
	id := r.PathValue("id")
	sub, err := s.svc.JudgeSubmission(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sub)
}
