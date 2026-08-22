package service

import (
	"sort"
	"time"

	"knowledgebase/internal/model"
	"knowledgebase/pkg/idgen"
)

func (s *Service) CreateComment(input model.Comment) (*model.Comment, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetDocument(input.DocumentID); err != nil {
		return nil, model.NewValidationError("document_id", "文档不存在")
	}
	if _, err := s.store.GetUser(input.AuthorID); err != nil {
		return nil, model.NewValidationError("author_id", "作者不存在")
	}
	if input.ParentID != "" {
		if _, err := s.store.GetComment(input.ParentID); err != nil {
			return nil, model.NewValidationError("parent_id", "父评论不存在")
		}
	}
	c := &model.Comment{
		ID:         idgen.Hex(),
		DocumentID: input.DocumentID,
		AuthorID:   input.AuthorID,
		Content:    input.Content,
		ParentID:   input.ParentID,
		Status:     input.Status,
		CreatedAt:  time.Now(),
	}
	if err := s.store.CreateComment(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetComment(id string) (*model.Comment, error) {
	return s.store.GetComment(id)
}

func (s *Service) ListComments(filter model.CommentFilter, page, size int) ([]*model.Comment, int, error) {
	all := s.store.ListComments()
	matched := make([]*model.Comment, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Comment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateComment(id string, input model.Comment) (*model.Comment, error) {
	c, err := s.store.GetComment(id)
	if err != nil {
		return nil, err
	}
	if input.Content != "" {
		c.Content = input.Content
	}
	if input.Status != "" {
		c.Status = input.Status
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateComment(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteComment(id string) error {
	return s.store.DeleteComment(id)
}
