package service

import (
	"testing"
	"knowledgebase/internal/model"
)

func TestCreateDocumentDoesNotAliasCallerTags(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username:"tags", Email:"tags@example.com", Role:model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name:"tags"})
	tag, _ := s.CreateTag(model.Tag{Name:"stable"})
	tags := []string{tag.ID}
	d, err := s.CreateDocument(model.Document{Title:"tag doc", Content:"body", CategoryID:cat.ID, AuthorID:u.ID, Tags:tags})
	if err != nil { t.Fatal(err) }
	tags[0] = "corrupted"
	got, err := s.GetDocument(d.ID)
	if err != nil { t.Fatal(err) }
	if len(got.Tags) != 1 || got.Tags[0] != tag.ID { t.Fatalf("document tags were aliased: %#v", got.Tags) }
}
