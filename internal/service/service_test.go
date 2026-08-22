package service

import (
	"testing"

	"knowledgebase/internal/config"
	"knowledgebase/internal/model"
	"knowledgebase/internal/store"
	"knowledgebase/pkg/idgen"
	"knowledgebase/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestCreateUser(t *testing.T) {
	s := newTestService()
	u, err := s.CreateUser(model.User{Username: "alice", Email: "alice@example.com", Role: model.RoleAdmin})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if u.ID == "" {
		t.Fatalf("user id empty")
	}
	_, err = s.CreateUser(model.User{Username: "alice", Email: "b@example.com", Role: model.RoleViewer})
	if err == nil {
		t.Fatalf("expected conflict")
	}
}

func TestUserCRUD(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "bob", Email: "bob@example.com", Role: model.RoleEditor})
	got, err := s.GetUser(u.ID)
	if err != nil || got.Username != "bob" {
		t.Fatalf("get user failed")
	}
	items, total, err := s.ListUsers(model.UserFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list users failed")
	}
	updated, err := s.UpdateUser(u.ID, model.User{Username: "bob2"})
	if err != nil || updated.Username != "bob2" {
		t.Fatalf("update user failed")
	}
	if err := s.DeleteUser(u.ID); err != nil {
		t.Fatalf("delete user failed")
	}
	if _, err := s.GetUser(u.ID); err == nil {
		t.Fatalf("expected not found after delete")
	}
}

func TestCreateCategory(t *testing.T) {
	s := newTestService()
	c, err := s.CreateCategory(model.Category{Name: "Tech", SortOrder: 1})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	if c.ID == "" {
		t.Fatalf("category id empty")
	}
}

func TestCategoryParentValidation(t *testing.T) {
	s := newTestService()
	parent, _ := s.CreateCategory(model.Category{Name: "Parent"})
	_, err := s.CreateCategory(model.Category{Name: "Child", ParentID: parent.ID})
	if err != nil {
		t.Fatalf("create child category: %v", err)
	}
	_, err = s.CreateCategory(model.Category{Name: "Bad", ParentID: "notexist"})
	if err == nil {
		t.Fatalf("expected validation error for missing parent")
	}
}

func TestCreateDocument(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "author", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	_, err := s.CreateDocument(model.Document{Title: "doc1", Content: "hello", CategoryID: cat.ID, AuthorID: u.ID})
	if err != nil {
		t.Fatalf("create document: %v", err)
	}
}

func TestDocumentCrossValidation(t *testing.T) {
	s := newTestService()
	_, err := s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: "bad", AuthorID: "bad"})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestDocumentStatusTransition(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	d, _ := s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: cat.ID, AuthorID: u.ID})
	_, err := s.TransitionDocumentStatus(d.ID, model.StatusPublished)
	if err != nil {
		t.Fatalf("draft->published: %v", err)
	}
	_, err = s.TransitionDocumentStatus(d.ID, model.StatusArchived)
	if err != nil {
		t.Fatalf("published->archived: %v", err)
	}
	_, err = s.TransitionDocumentStatus(d.ID, model.StatusDraft)
	if err == nil {
		t.Fatalf("archived->draft should fail")
	}
}

func TestDocumentUpdateCreatesVersion(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	d, _ := s.CreateDocument(model.Document{Title: "doc", Content: "v1", CategoryID: cat.ID, AuthorID: u.ID})
	_, err := s.UpdateDocument(d.ID, model.Document{Content: "v2"})
	if err != nil {
		t.Fatalf("update document: %v", err)
	}
	versions, total, err := s.ListVersions(model.VersionFilter{DocumentID: d.ID}, 1, 10)
	if err != nil || total != 1 || len(versions) != 1 {
		t.Fatalf("expected 1 version, got %d", total)
	}
	if versions[0].Content != "v1" {
		t.Fatalf("version content mismatch")
	}
}

func TestCreateTag(t *testing.T) {
	s := newTestService()
	tag, err := s.CreateTag(model.Tag{Name: "backend", Color: "#ff0000"})
	if err != nil {
		t.Fatalf("create tag: %v", err)
	}
	if tag.ID == "" {
		t.Fatalf("tag id empty")
	}
	_, err = s.CreateTag(model.Tag{Name: "backend", Color: "#00ff00"})
	if err == nil {
		t.Fatalf("expected conflict")
	}
}

func TestCreateComment(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	d, _ := s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: cat.ID, AuthorID: u.ID})
	c, err := s.CreateComment(model.Comment{DocumentID: d.ID, AuthorID: u.ID, Content: "nice"})
	if err != nil {
		t.Fatalf("create comment: %v", err)
	}
	if c.ID == "" {
		t.Fatalf("comment id empty")
	}
	reply, err := s.CreateComment(model.Comment{DocumentID: d.ID, AuthorID: u.ID, Content: "reply", ParentID: c.ID})
	if err != nil {
		t.Fatalf("create reply: %v", err)
	}
	if reply.ParentID != c.ID {
		t.Fatalf("reply parent mismatch")
	}
}

func TestCommentCrossValidation(t *testing.T) {
	s := newTestService()
	_, err := s.CreateComment(model.Comment{DocumentID: "bad", AuthorID: "bad", Content: "c"})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestStatsOverview(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	d, _ := s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: cat.ID, AuthorID: u.ID})
	_, _ = s.CreateComment(model.Comment{DocumentID: d.ID, AuthorID: u.ID, Content: "nice"})
	stats, err := s.GetOverviewStats()
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats.TotalDocuments != 1 {
		t.Fatalf("expected 1 document")
	}
	if stats.TotalComments != 1 {
		t.Fatalf("expected 1 comment")
	}
}

func TestIncrementView(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	d, _ := s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: cat.ID, AuthorID: u.ID})
	d2, _ := s.IncrementDocumentView(d.ID)
	if d2.ViewCount != 1 {
		t.Fatalf("expected view count 1")
	}
}

func TestTagDeleteReferenced(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	tag, _ := s.CreateTag(model.Tag{Name: "go", Color: "#ff0000"})
	_, _ = s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: cat.ID, AuthorID: u.ID, Tags: []string{tag.ID}})
	if err := s.DeleteTag(tag.ID); err == nil {
		t.Fatalf("expected conflict when deleting referenced tag")
	}
}

func TestCategoryDeleteReferenced(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	_, _ = s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: cat.ID, AuthorID: u.ID})
	if err := s.DeleteCategory(cat.ID); err == nil {
		t.Fatalf("expected conflict when deleting referenced category")
	}
}

func TestUserDeleteReferenced(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	_, _ = s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: cat.ID, AuthorID: u.ID})
	if err := s.DeleteUser(u.ID); err == nil {
		t.Fatalf("expected conflict when deleting referenced user")
	}
}

func TestDocumentWithTags(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	tag, _ := s.CreateTag(model.Tag{Name: "tips", Color: "#ff0000"})
	d, err := s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: cat.ID, AuthorID: u.ID, Tags: []string{tag.ID}})
	if err != nil {
		t.Fatalf("create document with tag: %v", err)
	}
	if len(d.Tags) != 1 || d.Tags[0] != tag.ID {
		t.Fatalf("tag mismatch")
	}
	items, _, _ := s.ListDocuments(model.DocumentFilter{Tag: tag.ID}, 1, 10)
	if len(items) != 1 {
		t.Fatalf("expected 1 document by tag filter")
	}
}

func TestDocumentKeywordSearch(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	_, _ = s.CreateDocument(model.Document{Title: "hello world", Content: "foo bar", CategoryID: cat.ID, AuthorID: u.ID})
	items, _, _ := s.ListDocuments(model.DocumentFilter{Keyword: "world"}, 1, 10)
	if len(items) != 1 {
		t.Fatalf("expected 1 result for keyword search in title")
	}
	items, _, _ = s.ListDocuments(model.DocumentFilter{Keyword: "bar"}, 1, 10)
	if len(items) != 1 {
		t.Fatalf("expected 1 result for keyword search in content")
	}
}

func TestCommentListFilter(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	d, _ := s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: cat.ID, AuthorID: u.ID})
	_, _ = s.CreateComment(model.Comment{DocumentID: d.ID, AuthorID: u.ID, Content: "first"})
	_, _ = s.CreateComment(model.Comment{DocumentID: d.ID, AuthorID: u.ID, Content: "second", Status: model.CommentHidden})
	visible, _, _ := s.ListComments(model.CommentFilter{DocumentID: d.ID, Status: model.CommentVisible}, 1, 10)
	if len(visible) != 1 {
		t.Fatalf("expected 1 visible comment")
	}
	hidden, _, _ := s.ListComments(model.CommentFilter{DocumentID: d.ID, Status: model.CommentHidden}, 1, 10)
	if len(hidden) != 1 {
		t.Fatalf("expected 1 hidden comment")
	}
}

func TestUpdateComment(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	d, _ := s.CreateDocument(model.Document{Title: "doc", Content: "c", CategoryID: cat.ID, AuthorID: u.ID})
	c, _ := s.CreateComment(model.Comment{DocumentID: d.ID, AuthorID: u.ID, Content: "old"})
	updated, err := s.UpdateComment(c.ID, model.Comment{Content: "new", Status: model.CommentHidden})
	if err != nil {
		t.Fatalf("update comment: %v", err)
	}
	if updated.Content != "new" || updated.Status != model.CommentHidden {
		t.Fatalf("update comment mismatch")
	}
}

func TestVersionDelete(t *testing.T) {
	s := newTestService()
	u, _ := s.CreateUser(model.User{Username: "a", Email: "a@example.com", Role: model.RoleEditor})
	cat, _ := s.CreateCategory(model.Category{Name: "Go"})
	d, _ := s.CreateDocument(model.Document{Title: "doc", Content: "v1", CategoryID: cat.ID, AuthorID: u.ID})
	_, _ = s.UpdateDocument(d.ID, model.Document{Content: "v2"})
	versions, total, _ := s.ListVersions(model.VersionFilter{DocumentID: d.ID}, 1, 10)
	if total != 1 {
		t.Fatalf("expected 1 version")
	}
	if err := s.DeleteVersion(versions[0].ID); err != nil {
		t.Fatalf("delete version: %v", err)
	}
	_, total, _ = s.ListVersions(model.VersionFilter{DocumentID: d.ID}, 1, 10)
	if total != 0 {
		t.Fatalf("expected 0 versions after delete")
	}
}

func TestTagUpdate(t *testing.T) {
	s := newTestService()
	tag, _ := s.CreateTag(model.Tag{Name: "old", Color: "#ff0000"})
	updated, err := s.UpdateTag(tag.ID, model.Tag{Name: "new", Color: "#00ff00"})
	if err != nil {
		t.Fatalf("update tag: %v", err)
	}
	if updated.Name != "new" || updated.Color != "#00ff00" {
		t.Fatalf("tag update mismatch")
	}
}

func TestListPagination(t *testing.T) {
	s := newTestService()
	for i := 0; i < 5; i++ {
		_, _ = s.CreateUser(model.User{Username: idgen.Hex(), Email: "a@example.com", Role: model.RoleViewer})
	}
	items, total, err := s.ListUsers(model.UserFilter{}, 1, 2)
	if err != nil || total != 5 || len(items) != 2 {
		t.Fatalf("pagination failed: total=%d len=%d", total, len(items))
	}
	items, total, err = s.ListUsers(model.UserFilter{}, 3, 2)
	if err != nil || total != 5 || len(items) != 1 {
		t.Fatalf("pagination page 3 failed: total=%d len=%d", total, len(items))
	}
}
