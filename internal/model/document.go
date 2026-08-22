package model

import (
	"strings"
	"time"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusArchived  = "archived"
)

var documentTransitions = map[string]map[string]bool{
	StatusDraft:     {StatusPublished: true},
	StatusPublished: {StatusArchived: true, StatusDraft: true},
	StatusArchived:  {StatusPublished: true},
}

func CanTransition(from, to string) bool {
	if m, ok := documentTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Document struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	CategoryID string    `json:"category_id"`
	AuthorID   string    `json:"author_id"`
	Status     string    `json:"status"`
	ViewCount  int       `json:"view_count"`
	Tags       []string  `json:"tags"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (d *Document) Validate() error {
	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" {
		return NewValidationError("title", "文档标题不能为空")
	}
	if d.CategoryID == "" {
		return NewValidationError("category_id", "分类不能为空")
	}
	if d.AuthorID == "" {
		return NewValidationError("author_id", "作者不能为空")
	}
	if d.Status == "" {
		d.Status = StatusDraft
	}
	if d.Status != StatusDraft && d.Status != StatusPublished && d.Status != StatusArchived {
		return NewValidationError("status", "文档状态不合法")
	}
	return nil
}

type DocumentFilter struct {
	CategoryID string
	AuthorID   string
	Status     string
	Tag        string
	Keyword    string
}

func (f DocumentFilter) Match(d *Document) bool {
	if f.CategoryID != "" && d.CategoryID != f.CategoryID {
		return false
	}
	if f.AuthorID != "" && d.AuthorID != f.AuthorID {
		return false
	}
	if f.Status != "" && d.Status != f.Status {
		return false
	}
	if f.Tag != "" {
		found := false
		for _, t := range d.Tags {
			if t == f.Tag {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(d.Title), k) &&
			!strings.Contains(strings.ToLower(d.Content), k) {
			return false
		}
	}
	return true
}
