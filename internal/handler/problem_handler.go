package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerProblemRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/problems", s.createProblem)
	mux.HandleFunc("GET /api/problems", s.listProblems)
	mux.HandleFunc("GET /api/problems/{id}", s.getProblem)
	mux.HandleFunc("PUT /api/problems/{id}", s.updateProblem)
	mux.HandleFunc("DELETE /api/problems/{id}", s.deleteProblem)
	mux.HandleFunc("POST /api/problems/{id}/publish", s.publishProblem)
	mux.HandleFunc("POST /api/problems/{id}/hide", s.hideProblem)
}

type createProblemRequest struct {
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Difficulty    string   `json:"difficulty"`
	TimeLimitMs   int      `json:"time_limit_ms"`
	MemoryLimitMb int      `json:"memory_limit_mb"`
	AuthorID      string   `json:"author_id"`
	Tags          []string `json:"tags"`
}

func (s *Server) createProblem(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	var req createProblemRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreateProblem(model.Problem{Title: req.Title, Description: req.Description, Difficulty: req.Difficulty, TimeLimitMs: req.TimeLimitMs, MemoryLimitMb: req.MemoryLimitMb, AuthorID: req.AuthorID, Tags: req.Tags})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listProblems(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ProblemFilter{
		Difficulty: r.URL.Query().Get("difficulty"),
		Status:     r.URL.Query().Get("status"),
		AuthorID:   r.URL.Query().Get("author_id"),
		Tag:        r.URL.Query().Get("tag"),
		Keyword:    r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListProblems(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getProblem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := s.svc.GetProblem(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updateProblem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createProblemRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdateProblem(id, model.Problem{Title: req.Title, Description: req.Description, Difficulty: req.Difficulty, TimeLimitMs: req.TimeLimitMs, MemoryLimitMb: req.MemoryLimitMb, Tags: req.Tags})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deleteProblem(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	id := r.PathValue("id")
	if err := s.svc.DeleteProblem(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) publishProblem(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	id := r.PathValue("id")
	p, err := s.svc.TransitionProblemStatus(id, model.ProblemPublished)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) hideProblem(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	id := r.PathValue("id")
	p, err := s.svc.TransitionProblemStatus(id, model.ProblemHidden)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}
