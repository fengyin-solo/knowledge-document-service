package model

import (
	"strings"
	"time"
)

type Category struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	ParentID    string    `json:"parent_id"`
	Description string    `json:"description"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
}

func (c *Category) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return NewValidationError("name", "目录名称不能为空")
	}
	if c.ParentID != "" && c.ParentID == c.ID {
		return NewValidationError("parent_id", "目录不能指向自己")
	}
	return nil
}

type CategoryFilter struct {
	ParentID string
	Keyword  string
}

func (f CategoryFilter) Match(c *Category) bool {
	if f.ParentID != "" && c.ParentID != f.ParentID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Name), k) {
			return false
		}
	}
	return true
}
