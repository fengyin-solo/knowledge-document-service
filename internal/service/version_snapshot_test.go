package service

import (
	"testing"
	"knowledgebase/internal/model"
)

func TestUpdateDocumentVersionKeepsPreviousContent(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username:"version", Email:"version@example.com", Role:model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name:"version"})
	d, _ := s.CreateDocument(model.Document{Title:"version doc", Content:"before", CategoryID:cat.ID, AuthorID:u.ID})
	if _, err := s.UpdateDocument(d.ID, model.Document{Content:"after"}); err != nil { t.Fatal(err) }
	items, total, err := s.ListVersions(model.VersionFilter{DocumentID:d.ID}, 1, 10)
	if err != nil || total != 1 { t.Fatalf("versions: %d %v", total, err) }
	if items[0].Content != "before" { t.Fatalf("snapshot content = %q", items[0].Content) }
}
