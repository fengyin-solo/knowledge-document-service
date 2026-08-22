package model

import (
	"strings"
	"time"
)

type Version struct {
	ID         string    `json:"id"`
	DocumentID string    `json:"document_id"`
	VersionNo  int       `json:"version_no"`
	Content    string    `json:"content"`
	ChangeNote string    `json:"change_note"`
	AuthorID   string    `json:"author_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (v *Version) Validate() error {
	if v.DocumentID == "" {
		return NewValidationError("document_id", "文档 ID 不能为空")
	}
	if v.VersionNo <= 0 {
		return NewValidationError("version_no", "版本号必须大于 0")
	}
	v.ChangeNote = strings.TrimSpace(v.ChangeNote)
	if v.AuthorID == "" {
		return NewValidationError("author_id", "作者不能为空")
	}
	return nil
}

type VersionFilter struct {
	DocumentID string
}

func (f VersionFilter) Match(v *Version) bool {
	if f.DocumentID != "" && v.DocumentID != f.DocumentID {
		return false
	}
	return true
}
