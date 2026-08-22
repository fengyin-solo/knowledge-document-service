package service

import (
	"sort"

	"knowledgebase/internal/model"
)

func (s *Service) ListVersions(filter model.VersionFilter, page, size int) ([]*model.Version, int, error) {
	all := s.store.ListVersions()
	matched := make([]*model.Version, 0, len(all))
	for _, v := range all {
		if filter.Match(v) {
			matched = append(matched, v)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].VersionNo > matched[j].VersionNo
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Version{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetVersion(id string) (*model.Version, error) {
	return s.store.GetVersion(id)
}

func (s *Service) DeleteVersion(id string) error {
	return s.store.DeleteVersion(id)
}
