package store

import (
	"knowledgebase/internal/model"
)

func (s *MemoryStore) CreateDocument(d *model.Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.documents[d.ID] = d
	return nil
}

func (s *MemoryStore) GetDocument(id string) (*model.Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.documents[id]
	if !ok {
		return nil, ErrNotFound
	}
	return d, nil
}

func (s *MemoryStore) ListDocuments() []*model.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Document, 0, len(s.documents))
	for _, d := range s.documents {
		list = append(list, d)
	}
	return list
}

func (s *MemoryStore) UpdateDocument(d *model.Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.documents[d.ID]; !ok {
		return ErrNotFound
	}
	s.documents[d.ID] = d
	return nil
}

func (s *MemoryStore) DeleteDocument(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.documents[id]; !ok {
		return ErrNotFound
	}
	for _, v := range s.versions {
		if v.DocumentID == id {
			delete(s.versions, v.ID)
		}
	}
	for _, c := range s.comments {
		if c.DocumentID == id {
			delete(s.comments, c.ID)
		}
	}
	delete(s.documents, id)
	return nil
}
