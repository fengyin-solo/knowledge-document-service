package service

import (
	"sort"

	"knowledgebase/internal/model"
)

type OverviewStats struct {
	TotalDocuments   int                 `json:"total_documents"`
	ByStatus         map[string]int      `json:"by_status"`
	ByCategory       map[string]int      `json:"by_category"`
	ByAuthor         map[string]int      `json:"by_author"`
	TopViewed        []*model.Document   `json:"top_viewed"`
	TagCounts        map[string]int      `json:"tag_counts"`
	TotalUsers       int                 `json:"total_users"`
	TotalCategories  int                 `json:"total_categories"`
	TotalTags        int                 `json:"total_tags"`
	TotalComments    int                 `json:"total_comments"`
}

func (s *Service) GetOverviewStats() (*OverviewStats, error) {
	docs := s.store.ListDocuments()
	users := s.store.ListUsers()
	categories := s.store.ListCategories()
	tags := s.store.ListTags()
	comments := s.store.ListComments()

	stats := &OverviewStats{
		TotalDocuments:  len(docs),
		TotalUsers:      len(users),
		TotalCategories: len(categories),
		TotalTags:       len(tags),
		TotalComments:   len(comments),
		ByStatus:        make(map[string]int),
		ByCategory:      make(map[string]int),
		ByAuthor:        make(map[string]int),
		TagCounts:       make(map[string]int),
	}

	for _, d := range docs {
		stats.ByStatus[d.Status]++
		stats.ByCategory[d.CategoryID]++
		stats.ByAuthor[d.AuthorID]++
		for _, tagID := range d.Tags {
			stats.TagCounts[tagID]++
		}
	}

	sorted := make([]*model.Document, len(docs))
	copy(sorted, docs)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].ViewCount > sorted[j].ViewCount
	})
	limit := 5
	if len(sorted) < limit {
		limit = len(sorted)
	}
	stats.TopViewed = sorted[:limit]

	return stats, nil
}
