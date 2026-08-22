package service

import (
	"sort"
	"time"

	"knowledgebase/internal/model"
	"knowledgebase/pkg/idgen"
)

func (s *Service) CreateCategory(input model.Category) (*model.Category, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if input.ParentID != "" {
		if _, err := s.store.GetCategory(input.ParentID); err != nil {
			return nil, model.NewValidationError("parent_id", "父目录不存在")
		}
	}
	c := &model.Category{
		ID:          idgen.Hex(),
		Name:        input.Name,
		ParentID:    input.ParentID,
		Description: input.Description,
		SortOrder:   input.SortOrder,
		CreatedAt:   time.Now(),
	}
	if err := s.store.CreateCategory(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetCategory(id string) (*model.Category, error) {
	return s.store.GetCategory(id)
}

func (s *Service) ListCategories(filter model.CategoryFilter, page, size int) ([]*model.Category, int, error) {
	all := s.store.ListCategories()
	matched := make([]*model.Category, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].SortOrder != matched[j].SortOrder {
			return matched[i].SortOrder < matched[j].SortOrder
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Category{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCategory(id string, input model.Category) (*model.Category, error) {
	c, err := s.store.GetCategory(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		c.Name = input.Name
	}
	if input.Description != "" {
		c.Description = input.Description
	}
	if input.SortOrder != c.SortOrder {
		c.SortOrder = input.SortOrder
	}
	if input.ParentID != c.ParentID {
		if input.ParentID == id {
			return nil, model.NewValidationError("parent_id", "目录不能指向自己")
		}
		if input.ParentID != "" {
			if _, err := s.store.GetCategory(input.ParentID); err != nil {
				return nil, model.NewValidationError("parent_id", "父目录不存在")
			}
		}
		c.ParentID = input.ParentID
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateCategory(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCategory(id string) error {
	return s.store.DeleteCategory(id)
}
