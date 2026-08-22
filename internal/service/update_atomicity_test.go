package service

import (
	"testing"
	"knowledgebase/internal/model"
)

func TestDocumentMoveErrorKeepsTitle(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username:"atomic", Email:"atomic@example.com", Role:model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name:"atomic"})
	d, _ := s.CreateDocument(model.Document{Title:"original", Content:"body", CategoryID:cat.ID, AuthorID:u.ID})
	_, err := s.UpdateDocument(d.ID, model.Document{Title:"changed", CategoryID:"missing"})
	if err == nil { t.Fatal("expected invalid category error") }
	got, _ := s.GetDocument(d.ID)
	if got.Title != "original" { t.Fatalf("partial title mutation: %q", got.Title) }
}
