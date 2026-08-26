package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerAnnouncementRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/announcements", s.createAnnouncement)
	mux.HandleFunc("GET /api/announcements", s.listAnnouncements)
	mux.HandleFunc("GET /api/announcements/{id}", s.getAnnouncement)
	mux.HandleFunc("PUT /api/announcements/{id}", s.updateAnnouncement)
	mux.HandleFunc("DELETE /api/announcements/{id}", s.deleteAnnouncement)
}

type createAnnouncementRequest struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	Priority  string `json:"priority"`
	CreatedBy string `json:"created_by"`
}

func (s *Server) createAnnouncement(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	var req createAnnouncementRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateAnnouncement(model.Announcement{Title: req.Title, Content: req.Content, Priority: req.Priority, CreatedBy: req.CreatedBy})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listAnnouncements(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AnnouncementFilter{
		Status:    r.URL.Query().Get("status"),
		Priority:  r.URL.Query().Get("priority"),
		CreatedBy: r.URL.Query().Get("created_by"),
		Keyword:   r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListAnnouncements(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAnnouncement(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.GetAnnouncement(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) updateAnnouncement(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createAnnouncementRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.UpdateAnnouncement(id, model.Announcement{Title: req.Title, Content: req.Content, Priority: req.Priority})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) deleteAnnouncement(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	id := r.PathValue("id")
	if err := s.svc.DeleteAnnouncement(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
