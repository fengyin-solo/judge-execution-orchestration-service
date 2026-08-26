package handler

import (
	"net/http"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerContestRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/contests", s.createContest)
	mux.HandleFunc("GET /api/contests", s.listContests)
	mux.HandleFunc("GET /api/contests/{id}", s.getContest)
	mux.HandleFunc("PUT /api/contests/{id}", s.updateContest)
	mux.HandleFunc("DELETE /api/contests/{id}", s.deleteContest)
	mux.HandleFunc("POST /api/contests/{id}/start-registration", s.startRegistration)
	mux.HandleFunc("POST /api/contests/{id}/start-running", s.startRunning)
	mux.HandleFunc("POST /api/contests/{id}/finish", s.finishContest)
}

type createContestRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	CreatedBy   string `json:"created_by"`
}

func (s *Server) createContest(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	var req createContestRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	start, _ := parseTime(req.StartTime)
	end, _ := parseTime(req.EndTime)
	c, err := s.svc.CreateContest(model.Contest{Title: req.Title, Description: req.Description, StartTime: start, EndTime: end, CreatedBy: req.CreatedBy})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listContests(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ContestFilter{
		Status:    r.URL.Query().Get("status"),
		CreatedBy: r.URL.Query().Get("created_by"),
		Keyword:   r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListContests(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getContest(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetContest(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) updateContest(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createContestRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	start, _ := parseTime(req.StartTime)
	end, _ := parseTime(req.EndTime)
	c, err := s.svc.UpdateContest(id, model.Contest{Title: req.Title, Description: req.Description, StartTime: start, EndTime: end})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteContest(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	id := r.PathValue("id")
	if err := s.svc.DeleteContest(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) startRegistration(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	id := r.PathValue("id")
	c, err := s.svc.TransitionContestStatus(id, model.ContestRegistration)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) startRunning(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	id := r.PathValue("id")
	c, err := s.svc.TransitionContestStatus(id, model.ContestRunning)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) finishContest(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	id := r.PathValue("id")
	c, err := s.svc.TransitionContestStatus(id, model.ContestFinished)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}
