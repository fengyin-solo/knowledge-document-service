package service

import (
	"testing"
	"knowledgebase/internal/model"
)

func TestDeleteAuthorReferencedByDocumentIsRejected(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username:"author", Email:"author@example.com", Role:model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name:"author"})
	if _, err := s.CreateDocument(model.Document{Title:"owned", Content:"body", CategoryID:cat.ID, AuthorID:u.ID}); err != nil { t.Fatal(err) }
	if err := s.DeleteUser(u.ID); err == nil { t.Fatal("author deletion should be rejected while document exists") }
}
