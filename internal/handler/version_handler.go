package handler

import (
	"net/http"

	"knowledgebase/internal/model"
	"knowledgebase/pkg/httpx"
)

func (s *Server) registerVersionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/versions", s.listVersions)
	mux.HandleFunc("GET /api/versions/{id}", s.getVersion)
	mux.HandleFunc("DELETE /api/versions/{id}", s.deleteVersion)
}

func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	v, err := s.svc.GetVersion(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}

func (s *Server) listVersions(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.VersionFilter{
		DocumentID: r.URL.Query().Get("document_id"),
	}
	items, total, err := s.svc.ListVersions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) deleteVersion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteVersion(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
