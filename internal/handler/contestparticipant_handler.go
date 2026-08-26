package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerContestParticipantRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/contest-participants", s.createContestParticipant)
	mux.HandleFunc("GET /api/contest-participants", s.listContestParticipants)
	mux.HandleFunc("GET /api/contest-participants/{id}", s.getContestParticipant)
	mux.HandleFunc("PUT /api/contest-participants/{id}", s.updateContestParticipant)
	mux.HandleFunc("DELETE /api/contest-participants/{id}", s.deleteContestParticipant)
}

type createContestParticipantRequest struct {
	ContestID string `json:"contest_id"`
	UserID    string `json:"user_id"`
}

func (s *Server) createContestParticipant(w http.ResponseWriter, r *http.Request) {
	var req createContestParticipantRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	cp, err := s.svc.CreateContestParticipant(model.ContestParticipant{ContestID: req.ContestID, UserID: req.UserID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, cp)
}

func (s *Server) listContestParticipants(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ContestParticipantFilter{
		ContestID: r.URL.Query().Get("contest_id"),
		UserID:    r.URL.Query().Get("user_id"),
	}
	items, total, err := s.svc.ListContestParticipants(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getContestParticipant(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	cp, err := s.svc.GetContestParticipant(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, cp)
}

func (s *Server) updateContestParticipant(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Score int `json:"score"`
		Rank  int `json:"rank"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	cp, err := s.svc.UpdateContestParticipant(id, model.ContestParticipant{Score: req.Score, Rank: req.Rank})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, cp)
}

func (s *Server) deleteContestParticipant(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteContestParticipant(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
