package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerRatingRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/ratings", s.createRating)
	mux.HandleFunc("GET /api/ratings", s.listRatings)
	mux.HandleFunc("GET /api/ratings/{id}", s.getRating)
	mux.HandleFunc("PUT /api/ratings/{id}", s.updateRating)
	mux.HandleFunc("DELETE /api/ratings/{id}", s.deleteRating)
}

type createRatingRequest struct {
	UserID       string `json:"user_id"`
	ContestID    string `json:"contest_id,omitempty"`
	RatingBefore int    `json:"rating_before"`
	RatingAfter  int    `json:"rating_after"`
}

func (s *Server) createRating(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	var req createRatingRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	item, err := s.svc.CreateRating(model.Rating{UserID: req.UserID, ContestID: req.ContestID, RatingBefore: req.RatingBefore, RatingAfter: req.RatingAfter, Delta: req.RatingAfter - req.RatingBefore})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, item)
}

func (s *Server) listRatings(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RatingFilter{
		UserID:    r.URL.Query().Get("user_id"),
		ContestID: r.URL.Query().Get("contest_id"),
	}
	items, total, err := s.svc.ListRatings(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRating(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := s.svc.GetRating(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, item)
}

func (s *Server) updateRating(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createRatingRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	item, err := s.svc.UpdateRating(id, model.Rating{RatingBefore: req.RatingBefore, RatingAfter: req.RatingAfter})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, item)
}

func (s *Server) deleteRating(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	id := r.PathValue("id")
	if err := s.svc.DeleteRating(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
