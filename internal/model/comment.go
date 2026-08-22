package model

import (
	"strings"
	"time"
)

const (
	CommentVisible = "visible"
	CommentHidden  = "hidden"
)

type Comment struct {
	ID         string    `json:"id"`
	DocumentID string    `json:"document_id"`
	AuthorID   string    `json:"author_id"`
	Content    string    `json:"content"`
	ParentID   string    `json:"parent_id"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

func (c *Comment) Validate() error {
	c.Content = strings.TrimSpace(c.Content)
	if c.Content == "" {
		return NewValidationError("content", "评论内容不能为空")
	}
	if c.DocumentID == "" {
		return NewValidationError("document_id", "文档 ID 不能为空")
	}
	if c.AuthorID == "" {
		return NewValidationError("author_id", "作者不能为空")
	}
	if c.Status == "" {
		c.Status = CommentVisible
	}
	if c.Status != CommentVisible && c.Status != CommentHidden {
		return NewValidationError("status", "评论状态不合法")
	}
	if c.ParentID != "" && c.ParentID == c.ID {
		return NewValidationError("parent_id", "评论不能回复自己")
	}
	return nil
}

type CommentFilter struct {
	DocumentID string
	AuthorID   string
	Status     string
	ParentID   string
	Keyword    string
}

func (f CommentFilter) Match(c *Comment) bool {
	if f.DocumentID != "" && c.DocumentID != f.DocumentID {
		return false
	}
	if f.AuthorID != "" && c.AuthorID != f.AuthorID {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.ParentID != "" && c.ParentID != f.ParentID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Content), k) {
			return false
		}
	}
	return true
}
