package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerDiscussionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/discussions", s.createDiscussion)
	mux.HandleFunc("GET /api/discussions", s.listDiscussions)
	mux.HandleFunc("GET /api/discussions/{id}", s.getDiscussion)
	mux.HandleFunc("PUT /api/discussions/{id}", s.updateDiscussion)
	mux.HandleFunc("DELETE /api/discussions/{id}", s.deleteDiscussion)
}

type createDiscussionRequest struct {
	ProblemID string `json:"problem_id"`
	UserID    string `json:"user_id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
}

func (s *Server) createDiscussion(w http.ResponseWriter, r *http.Request) {
	var req createDiscussionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.CreateDiscussion(model.Discussion{ProblemID: req.ProblemID, UserID: req.UserID, Title: req.Title, Content: req.Content})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, d)
}

func (s *Server) listDiscussions(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.DiscussionFilter{
		ProblemID: r.URL.Query().Get("problem_id"),
		UserID:    r.URL.Query().Get("user_id"),
		Keyword:   r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListDiscussions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getDiscussion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d, err := s.svc.GetDiscussion(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) updateDiscussion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createDiscussionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.UpdateDiscussion(id, model.Discussion{Title: req.Title, Content: req.Content})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) deleteDiscussion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteDiscussion(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
