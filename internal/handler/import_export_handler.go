package handler

import (
	"net/http"
	"time"

	"onlinejudge/internal/model"
	"onlinejudge/internal/service"
	"onlinejudge/pkg/httpx"
)

func (s *Server) registerImportExportRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/import/problems", s.importProblems)
	mux.HandleFunc("GET /api/export/contests/{id}", s.exportContest)
}

func (s *Server) importProblems(w http.ResponseWriter, r *http.Request) {
	if !requireRole(w, r, model.RoleAdmin) {
		return
	}
	var batch service.ProblemImportBatch
	if err := httpx.Decode(r, &batch); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.ImportProblems(batch)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"created": count})
}

func (s *Server) exportContest(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	data, err := s.svc.ExportContestJSON(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=contest-"+id+".json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func parseTime(v string) (time.Time, error) {
	if v == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, v)
}
