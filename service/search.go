package service

import (
	"context"
	"strings"
	"unicode/utf8"

	m "imed/pkg/models"
	st "imed/storage/postgres"
)

const (
	searchMinLen       = 2
	searchDefaultLimit = 10
	searchMaxLimit     = 50
)

type SearchService struct {
	storage st.Storage
}

func NewSearchService(storage *st.Storage) *SearchService {
	return &SearchService{storage: *storage}
}

// Search fan, kurs, mavzu va test nomlari bo'yicha qidiradi. 2 belgidan qisqa so'rovga bo'sh natija qaytadi.
func (s *SearchService) Search(ctx context.Context, req *m.SearchReq) (*m.SearchRes, error) {
	req.Query = strings.TrimSpace(req.Query)
	if req.Limit <= 0 {
		req.Limit = searchDefaultLimit
	}
	if req.Limit > searchMaxLimit {
		req.Limit = searchMaxLimit
	}
	if utf8.RuneCountInString(req.Query) < searchMinLen {
		return &m.SearchRes{
			Query:    req.Query,
			Subjects: []m.SearchSubject{},
			Courses:  []m.SearchCourse{},
			Lessons:  []m.SearchLesson{},
			Tests:    []m.SearchTest{},
		}, nil
	}
	return s.storage.SearchS.Search(ctx, req)
}
