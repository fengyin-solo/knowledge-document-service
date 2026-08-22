package store

import (
	"sync"

	"knowledgebase/internal/model"
)

type MemoryStore struct {
	mu        sync.RWMutex
	users     map[string]*model.User
	categories map[string]*model.Category
	documents  map[string]*model.Document
	tags       map[string]*model.Tag
	versions   map[string]*model.Version
	comments   map[string]*model.Comment
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:      make(map[string]*model.User),
		categories: make(map[string]*model.Category),
		documents:  make(map[string]*model.Document),
		tags:       make(map[string]*model.Tag),
		versions:   make(map[string]*model.Version),
		comments:   make(map[string]*model.Comment),
	}
}

var _ Store = (*MemoryStore)(nil)
