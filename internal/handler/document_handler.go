package handler

import (
	"net/http"

	"knowledgebase/internal/model"
	"knowledgebase/pkg/httpx"
)

func (s *Server) registerDocumentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/documents", s.createDocument)
	mux.HandleFunc("GET /api/documents", s.listDocuments)
	mux.HandleFunc("GET /api/documents/{id}", s.getDocument)
	mux.HandleFunc("PUT /api/documents/{id}", s.updateDocument)
	mux.HandleFunc("DELETE /api/documents/{id}", s.deleteDocument)
	mux.HandleFunc("POST /api/documents/{id}/transition", s.transitionDocumentStatus)
	mux.HandleFunc("POST /api/documents/{id}/view", s.incrementDocumentView)
}

type createDocumentRequest struct {
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	CategoryID string   `json:"category_id"`
	AuthorID   string   `json:"author_id"`
	Status     string   `json:"status"`
	Tags       []string `json:"tags"`
}

func (s *Server) createDocument(w http.ResponseWriter, r *http.Request) {
	var req createDocumentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.CreateDocument(model.Document{Title: req.Title, Content: req.Content, CategoryID: req.CategoryID, AuthorID: req.AuthorID, Status: req.Status, Tags: req.Tags})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, d)
}

func (s *Server) getDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d, err := s.svc.GetDocument(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) listDocuments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.DocumentFilter{
		CategoryID: r.URL.Query().Get("category_id"),
		AuthorID:   r.URL.Query().Get("author_id"),
		Status:     r.URL.Query().Get("status"),
		Tag:        r.URL.Query().Get("tag"),
		Keyword:    r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListDocuments(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

type updateDocumentRequest struct {
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	CategoryID string   `json:"category_id"`
	AuthorID   string   `json:"author_id"`
	Tags       []string `json:"tags"`
}

func (s *Server) updateDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateDocumentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.UpdateDocument(id, model.Document{Title: req.Title, Content: req.Content, CategoryID: req.CategoryID, AuthorID: req.AuthorID, Tags: req.Tags})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) deleteDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteDocument(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transitionRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionDocumentStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.TransitionDocumentStatus(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) incrementDocumentView(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d, err := s.svc.IncrementDocumentView(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}
