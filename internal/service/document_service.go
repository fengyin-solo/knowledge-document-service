package service

import (
	"sort"
	"time"

	"knowledgebase/internal/model"
	"knowledgebase/pkg/idgen"
)

func (s *Service) CreateDocument(input model.Document) (*model.Document, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCategory(input.CategoryID); err != nil {
		return nil, model.NewValidationError("category_id", "分类不存在")
	}
	if _, err := s.store.GetUser(input.AuthorID); err != nil {
		return nil, model.NewValidationError("author_id", "作者不存在")
	}
	for _, tagID := range input.Tags {
		if _, err := s.store.GetTag(tagID); err != nil {
			return nil, model.NewValidationError("tags", "标签不存在: "+tagID)
		}
	}
	now := time.Now()
	d := &model.Document{
		ID:         idgen.Hex(),
		Title:      input.Title,
		Content:    input.Content,
		CategoryID: input.CategoryID,
		AuthorID:   input.AuthorID,
		Status:     input.Status,
		ViewCount:  0,
		Tags:       input.Tags,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.store.CreateDocument(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) GetDocument(id string) (*model.Document, error) {
	return s.store.GetDocument(id)
}

func (s *Service) ListDocuments(filter model.DocumentFilter, page, size int) ([]*model.Document, int, error) {
	all := s.store.ListDocuments()
	matched := make([]*model.Document, 0, len(all))
	for _, d := range all {
		if filter.Match(d) {
			matched = append(matched, d)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].UpdatedAt.After(matched[j].UpdatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Document{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateDocument(id string, input model.Document) (*model.Document, error) {
	d, err := s.store.GetDocument(id)
	if err != nil {
		return nil, err
	}
	if input.Title != "" {
		d.Title = input.Title
	}
	if input.Content != "" {
		v := &model.Version{
			ID:         idgen.Hex(),
			DocumentID: d.ID,
			VersionNo:  s.nextVersionNo(d.ID),
			Content:    input.Content,
			ChangeNote: "更新文档内容",
			AuthorID:   d.AuthorID,
			CreatedAt:  time.Now(),
		}
		_ = s.store.CreateVersion(v)
		d.Content = input.Content
	}
	if input.CategoryID != "" && input.CategoryID != d.CategoryID {
		if _, err := s.store.GetCategory(input.CategoryID); err != nil {
			return nil, model.NewValidationError("category_id", "分类不存在")
		}
		d.CategoryID = input.CategoryID
	}
	if input.AuthorID != "" && input.AuthorID != d.AuthorID {
		if _, err := s.store.GetUser(input.AuthorID); err != nil {
			return nil, model.NewValidationError("author_id", "作者不存在")
		}
		d.AuthorID = input.AuthorID
	}
	if len(input.Tags) > 0 {
		for _, tagID := range input.Tags {
			if _, err := s.store.GetTag(tagID); err != nil {
				return nil, model.NewValidationError("tags", "标签不存在: "+tagID)
			}
		}
		d.Tags = input.Tags
	}
	d.UpdatedAt = time.Now()
	if err := d.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateDocument(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) DeleteDocument(id string) error {
	return s.store.DeleteDocument(id)
}

func (s *Service) TransitionDocumentStatus(id string, toStatus string) (*model.Document, error) {
	d, err := s.store.GetDocument(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransition(d.Status, toStatus) {
		return nil, model.NewValidationError("status", "非法的状态流转")
	}
	d.Status = toStatus
	d.UpdatedAt = time.Now()
	if err := s.store.UpdateDocument(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) IncrementDocumentView(id string) (*model.Document, error) {
	d, err := s.store.GetDocument(id)
	if err != nil {
		return nil, err
	}
	d.ViewCount++
	if err := s.store.UpdateDocument(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) nextVersionNo(docID string) int {
	all := s.store.ListVersions()
	maxNo := 0
	for _, v := range all {
		if v.DocumentID == docID && v.VersionNo > maxNo {
			maxNo = v.VersionNo
		}
	}
	return maxNo + 1
}
