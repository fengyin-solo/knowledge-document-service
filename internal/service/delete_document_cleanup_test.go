package service

import (
	"testing"

	"knowledgebase/internal/model"
)

func TestDeleteDocumentRemovesAssociatedComments(t *testing.T) {
	s := newTestService()
	u, err := s.CreateUser(model.User{Username: "cleanup", Email: "cleanup@example.com", Role: model.RoleEditor})
	if err != nil { t.Fatal(err) }
	c, err := s.CreateCategory(model.Category{Name: "cleanup"})
	if err != nil { t.Fatal(err) }
	d, err := s.CreateDocument(model.Document{Title: "cleanup doc", Content: "body", CategoryID: c.ID, AuthorID: u.ID})
	if err != nil { t.Fatal(err) }
	comment, err := s.CreateComment(model.Comment{DocumentID: d.ID, AuthorID: u.ID, Content: "linked"})
	if err != nil { t.Fatal(err) }
	if err := s.DeleteDocument(d.ID); err != nil { t.Fatal(err) }
	if _, err := s.GetDocument(d.ID); err == nil { t.Fatal("deleted document is still readable") }
	if _, err := s.GetComment(comment.ID); err == nil { t.Fatal("comment belonging to deleted document is still readable") }
}
