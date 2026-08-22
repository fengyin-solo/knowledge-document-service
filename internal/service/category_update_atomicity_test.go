package service

import (
	"testing"
	"knowledgebase/internal/model"
)

func TestMissingParentLeavesCategoryUnchanged(t *testing.T) {
	s := newTestService()
	c, err := s.CreateCategory(model.Category{Name:"before", Description:"stable"})
	if err != nil { t.Fatal(err) }
	if _, err := s.UpdateCategory(c.ID, model.Category{Name:"after", ParentID:"missing"}); err == nil { t.Fatal("expected missing parent error") }
	got, err := s.GetCategory(c.ID)
	if err != nil { t.Fatal(err) }
	if got.Name != "before" { t.Fatalf("partial category mutation: %q", got.Name) }
}
