package handler

import (
	"net/http"

	"knowledgebase/internal/model"
	"knowledgebase/pkg/httpx"
)

func (s *Server) registerCommentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/comments", s.createComment)
	mux.HandleFunc("GET /api/comments", s.listComments)
	mux.HandleFunc("GET /api/comments/{id}", s.getComment)
	mux.HandleFunc("PUT /api/comments/{id}", s.updateComment)
	mux.HandleFunc("DELETE /api/comments/{id}", s.deleteComment)
}

type createCommentRequest struct {
	DocumentID string `json:"document_id"`
	AuthorID   string `json:"author_id"`
	Content    string `json:"content"`
	ParentID   string `json:"parent_id"`
}

func (s *Server) createComment(w http.ResponseWriter, r *http.Request) {
	var req createCommentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateComment(model.Comment{DocumentID: req.DocumentID, AuthorID: req.AuthorID, Content: req.Content, ParentID: req.ParentID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) getComment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetComment(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) listComments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CommentFilter{
		DocumentID: r.URL.Query().Get("document_id"),
		AuthorID:   r.URL.Query().Get("author_id"),
		Status:     r.URL.Query().Get("status"),
		ParentID:   r.URL.Query().Get("parent_id"),
		Keyword:    r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListComments(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

type updateCommentRequest struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}

func (s *Server) updateComment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCommentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateComment(id, model.Comment{Content: req.Content, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteComment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteComment(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
