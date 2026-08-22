package store

import (
	"testing"

	"knowledgebase/internal/model"
	"knowledgebase/pkg/idgen"
)

func TestUserStore(t *testing.T) {
	s := NewMemoryStore()
	u := &model.User{ID: idgen.Hex(), Username: "alice", Email: "alice@example.com", Role: model.RoleAdmin}
	if err := s.CreateUser(u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if _, err := s.GetUser(u.ID); err != nil {
		t.Fatalf("get user: %v", err)
	}
	if _, err := s.GetUserByUsername("alice"); err != nil {
		t.Fatalf("get user by username: %v", err)
	}
	if len(s.ListUsers()) != 1 {
		t.Fatalf("list users count")
	}
	u2 := &model.User{ID: idgen.Hex(), Username: "alice", Email: "b@example.com", Role: model.RoleViewer}
	if err := s.CreateUser(u2); err != ErrConflict {
		t.Fatalf("expected conflict")
	}
	u.Email = "alice2@example.com"
	if err := s.UpdateUser(u); err != nil {
		t.Fatalf("update user: %v", err)
	}
	if err := s.DeleteUser(u.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if _, err := s.GetUser(u.ID); err != ErrNotFound {
		t.Fatalf("expected not found")
	}
}

func TestCategoryStore(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Category{ID: idgen.Hex(), Name: "Go", SortOrder: 1}
	if err := s.CreateCategory(c); err != nil {
		t.Fatalf("create category: %v", err)
	}
	if _, err := s.GetCategory(c.ID); err != nil {
		t.Fatalf("get category: %v", err)
	}
	if len(s.ListCategories()) != 1 {
		t.Fatalf("list categories count")
	}
	c.Name = "Golang"
	if err := s.UpdateCategory(c); err != nil {
		t.Fatalf("update category: %v", err)
	}
	if err := s.DeleteCategory(c.ID); err != nil {
		t.Fatalf("delete category: %v", err)
	}
	if _, err := s.GetCategory(c.ID); err != ErrNotFound {
		t.Fatalf("expected not found")
	}
}

func TestDocumentStore(t *testing.T) {
	s := NewMemoryStore()
	d := &model.Document{ID: idgen.Hex(), Title: "doc1", Content: "hello", CategoryID: idgen.Hex(), AuthorID: idgen.Hex()}
	if err := s.CreateDocument(d); err != nil {
		t.Fatalf("create document: %v", err)
	}
	if _, err := s.GetDocument(d.ID); err != nil {
		t.Fatalf("get document: %v", err)
	}
	if len(s.ListDocuments()) != 1 {
		t.Fatalf("list documents count")
	}
	d.Title = "doc2"
	if err := s.UpdateDocument(d); err != nil {
		t.Fatalf("update document: %v", err)
	}
	if err := s.DeleteDocument(d.ID); err != nil {
		t.Fatalf("delete document: %v", err)
	}
	if _, err := s.GetDocument(d.ID); err != ErrNotFound {
		t.Fatalf("expected not found")
	}
}

func TestTagStore(t *testing.T) {
	s := NewMemoryStore()
	tag := &model.Tag{ID: idgen.Hex(), Name: "backend", Color: "#ff0000"}
	if err := s.CreateTag(tag); err != nil {
		t.Fatalf("create tag: %v", err)
	}
	if _, err := s.GetTag(tag.ID); err != nil {
		t.Fatalf("get tag: %v", err)
	}
	if _, err := s.GetTagByName("backend"); err != nil {
		t.Fatalf("get tag by name: %v", err)
	}
	if len(s.ListTags()) != 1 {
		t.Fatalf("list tags count")
	}
	tag.Color = "#00ff00"
	if err := s.UpdateTag(tag); err != nil {
		t.Fatalf("update tag: %v", err)
	}
	if err := s.DeleteTag(tag.ID); err != nil {
		t.Fatalf("delete tag: %v", err)
	}
	if _, err := s.GetTag(tag.ID); err != ErrNotFound {
		t.Fatalf("expected not found")
	}
}

func TestVersionStore(t *testing.T) {
	s := NewMemoryStore()
	v := &model.Version{ID: idgen.Hex(), DocumentID: idgen.Hex(), VersionNo: 1, Content: "v1", AuthorID: idgen.Hex()}
	if err := s.CreateVersion(v); err != nil {
		t.Fatalf("create version: %v", err)
	}
	if _, err := s.GetVersion(v.ID); err != nil {
		t.Fatalf("get version: %v", err)
	}
	if len(s.ListVersions()) != 1 {
		t.Fatalf("list versions count")
	}
	if err := s.DeleteVersion(v.ID); err != nil {
		t.Fatalf("delete version: %v", err)
	}
	if _, err := s.GetVersion(v.ID); err != ErrNotFound {
		t.Fatalf("expected not found")
	}
}

func TestCommentStore(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Comment{ID: idgen.Hex(), DocumentID: idgen.Hex(), AuthorID: idgen.Hex(), Content: "nice"}
	if err := s.CreateComment(c); err != nil {
		t.Fatalf("create comment: %v", err)
	}
	if _, err := s.GetComment(c.ID); err != nil {
		t.Fatalf("get comment: %v", err)
	}
	if len(s.ListComments()) != 1 {
		t.Fatalf("list comments count")
	}
	c.Content = "great"
	if err := s.UpdateComment(c); err != nil {
		t.Fatalf("update comment: %v", err)
	}
	if err := s.DeleteComment(c.ID); err != nil {
		t.Fatalf("delete comment: %v", err)
	}
	if _, err := s.GetComment(c.ID); err != ErrNotFound {
		t.Fatalf("expected not found")
	}
}
