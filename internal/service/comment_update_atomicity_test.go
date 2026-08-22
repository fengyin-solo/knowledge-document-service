package service

import (
	"testing"
	"knowledgebase/internal/model"
)

func TestCommentStatusErrorKeepsBody(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username:"commentfix", Email:"commentfix@example.com", Role:model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name:"commentfix"})
	d, _ := s.CreateDocument(model.Document{Title:"comment doc", Content:"body", CategoryID:cat.ID, AuthorID:u.ID})
	c, _ := s.CreateComment(model.Comment{DocumentID:d.ID, AuthorID:u.ID, Content:"old"})
	if _, err := s.UpdateComment(c.ID, model.Comment{Content:"new", Status:"invalid"}); err == nil { t.Fatal("expected invalid status error") }
	got, _ := s.GetComment(c.ID)
	if got.Content != "old" { t.Fatalf("partial comment mutation: %q", got.Content) }
}
