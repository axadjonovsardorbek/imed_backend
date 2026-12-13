package service

import (
	"context"

	m "imed/pkg/models"
	st "imed/storage/postgres"
)

// anonymousUserId token'siz so'rovlar uchun: hech bir foydalanuvchiga to'g'ri kelmaydi, is_completed doim false.
const anonymousUserId = "00000000-0000-0000-0000-000000000000"

// PublicService veb-sayt uchun ochiq katalog (TZ 2.1, 2-bosqich).
type PublicService struct {
	storage st.Storage
	search  *SearchService
}

func NewPublicService(storage *st.Storage, search *SearchService) *PublicService {
	return &PublicService{storage: *storage, search: search}
}

func (s *PublicService) Subjects(ctx context.Context, lang string) ([]m.PublicSubject, error) {
	return s.storage.PublicS.Subjects(ctx, lang)
}

func (s *PublicService) Subject(ctx context.Context, id, lang string) (*m.PublicSubjectRes, error) {
	return s.storage.PublicS.Subject(ctx, id, lang)
}

func (s *PublicService) Course(ctx context.Context, id, lang string) (*m.PublicCourseRes, error) {
	return s.storage.PublicS.Course(ctx, id, lang)
}

// Lesson faqat bepul (is_public) mavzuning kontentini qaytaradi.
func (s *PublicService) Lesson(ctx context.Context, id, lang string) (*m.SourceLessonMobileRes, error) {
	if err := s.storage.PublicS.LessonIsPublic(ctx, id); err != nil {
		return nil, err
	}
	req := &m.ByIdMobile{Id: id, UserId: anonymousUserId, Language: lang}
	res, err := s.storage.LessonS.GetByIdMobile(req)
	if err != nil {
		return nil, err
	}
	res.Quizzes, err = s.storage.TestS.GetByLessonMobile(ctx, id, anonymousUserId, lang)
	if err != nil {
		return nil, err
	}
	fillContentTypes(res)
	return res, nil
}

func (s *PublicService) Search(ctx context.Context, req *m.SearchReq) (*m.SearchRes, error) {
	return s.search.Search(ctx, req)
}
