package service

import (
	"testing"
	"knowledgebase/internal/model"
)

func TestDeleteParentCommentDetachesReplies(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username:"reply", Email:"reply@example.com", Role:model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name:"reply"})
	d, _ := s.CreateDocument(model.Document{Title:"reply doc", Content:"body", CategoryID:cat.ID, AuthorID:u.ID})
	parent, err := s.CreateComment(model.Comment{DocumentID:d.ID, AuthorID:u.ID, Content:"parent"})
	if err != nil { t.Fatal(err) }
	child, err := s.CreateComment(model.Comment{DocumentID:d.ID, AuthorID:u.ID, Content:"child", ParentID:parent.ID})
	if err != nil { t.Fatal(err) }
	if err := s.DeleteComment(parent.ID); err != nil { t.Fatal(err) }
	got, err := s.GetComment(child.ID)
	if err != nil { t.Fatal(err) }
	if got.ParentID != "" { t.Fatalf("reply still points to deleted parent: %q", got.ParentID) }
}
