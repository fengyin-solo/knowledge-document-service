package service

import (
	"testing"
	"knowledgebase/internal/model"
)

func TestUserRoleErrorKeepsName(t *testing.T) {
	s := newTestService()
	u, err := s.CreateUser(model.User{Username:"before", Email:"before@example.com", Role:model.RoleEditor})
	if err != nil { t.Fatal(err) }
	if _, err := s.UpdateUser(u.ID, model.User{Username:"after", Role:"owner"}); err == nil { t.Fatal("expected invalid role error") }
	got, err := s.GetUser(u.ID)
	if err != nil { t.Fatal(err) }
	if got.Username != "before" { t.Fatalf("partial username mutation: %q", got.Username) }
}
