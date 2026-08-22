package service

import (
	"testing"
	"knowledgebase/internal/model"
)

func TestDeleteCategoryWithChildrenIsRejected(t *testing.T) {
	s := newTestService()
	parent, err := s.CreateCategory(model.Category{Name: "parent"})
	if err != nil { t.Fatal(err) }
	child, err := s.CreateCategory(model.Category{Name: "child", ParentID: parent.ID})
	if err != nil { t.Fatal(err) }
	if err := s.DeleteCategory(parent.ID); err == nil { t.Fatal("parent category deletion should be rejected") }
	if _, err := s.GetCategory(child.ID); err != nil { t.Fatalf("child category disappeared: %v", err) }
}
