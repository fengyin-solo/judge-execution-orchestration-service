package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerContestProblemRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/contest-problems", s.createContestProblem)
	mux.HandleFunc("GET /api/contest-problems", s.listContestProblems)
	mux.HandleFunc("GET /api/contest-problems/{id}", s.getContestProblem)
	mux.HandleFunc("PUT /api/contest-problems/{id}", s.updateContestProblem)
	mux.HandleFunc("DELETE /api/contest-problems/{id}", s.deleteContestProblem)
}

type createContestProblemRequest struct {
	ContestID string `json:"contest_id"`
	ProblemID string `json:"problem_id"`
	SortOrder int    `json:"sort_order"`
	Score     int    `json:"score"`
}

func (s *Server) createContestProblem(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	var req createContestProblemRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	cp, err := s.svc.CreateContestProblem(model.ContestProblem{ContestID: req.ContestID, ProblemID: req.ProblemID, SortOrder: req.SortOrder, Score: req.Score})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, cp)
}

func (s *Server) listContestProblems(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ContestProblemFilter{
		ContestID: r.URL.Query().Get("contest_id"),
		ProblemID: r.URL.Query().Get("problem_id"),
	}
	items, total, err := s.svc.ListContestProblems(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getContestProblem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	cp, err := s.svc.GetContestProblem(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, cp)
}

func (s *Server) updateContestProblem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createContestProblemRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	cp, err := s.svc.UpdateContestProblem(id, model.ContestProblem{SortOrder: req.SortOrder, Score: req.Score})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, cp)
}

func (s *Server) deleteContestProblem(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	id := r.PathValue("id")
	if err := s.svc.DeleteContestProblem(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
