package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	m "imed/pkg/models"
)

type SearchRepo struct {
	db *sql.DB
}

func NewSearchRepo(db *sql.DB) *SearchRepo {
	return &SearchRepo{db: db}
}

// likePattern foydalanuvchi matnidagi LIKE belgilarini ekranlab, "%matn%" qiladi.
func likePattern(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(q) + "%"
}

// Qidiruv tanlangan tilda, u bo'lmasa o'zbekcha nomda olib boriladi. $1 — til, $2 — namuna, $3 — limit.
const (
	searchSubjectsSQL = `
	SELECT sb.id::text, COALESCE(sb.name->>$1, sb.name->>'uz'), sb.image_url
	FROM subjects sb
	WHERE sb.deleted_at = 0
	  AND COALESCE(sb.name->>$1, sb.name->>'uz') ILIKE $2
	ORDER BY sb.order_num
	LIMIT $3`

	searchCoursesSQL = `
	SELECT c.id::text, COALESCE(c.name->>$1, c.name->>'uz'), c.image_url,
	       sb.id::text, COALESCE(sb.name->>$1, sb.name->>'uz')
	FROM courses c
	LEFT JOIN subjects sb ON sb.id = c.subject_id AND sb.deleted_at = 0
	WHERE c.deleted_at = 0
	  AND (NOT $4 OR c.is_public)
	  AND COALESCE(c.name->>$1, c.name->>'uz') ILIKE $2
	ORDER BY c.order_num
	LIMIT $3`

	searchLessonsSQL = `
	SELECT l.id::text, COALESCE(l.name->>$1, l.name->>'uz'), l.type, COALESCE(l.is_public, FALSE),
	       c.id::text, COALESCE(c.name->>$1, c.name->>'uz'), COALESCE(sb.name->>$1, sb.name->>'uz')
	FROM lessons l
	JOIN modules md ON md.id = l.module_id AND md.deleted_at = 0
	JOIN courses c ON c.id = md.course_id AND c.deleted_at = 0
	LEFT JOIN subjects sb ON sb.id = c.subject_id AND sb.deleted_at = 0
	WHERE l.deleted_at = 0
	  AND (NOT $4 OR c.is_public)
	  AND COALESCE(l.name->>$1, l.name->>'uz') ILIKE $2
	ORDER BY c.order_num, md.order_num, l.order_num
	LIMIT $3`

	searchTestsSQL = `
	SELECT t.id::text, COALESCE(t.title->>$1, t.title->>'uz'), l.id::text,
	       COALESCE(l.name->>$1, l.name->>'uz'), COALESCE(c.name->>$1, c.name->>'uz')
	FROM tests t
	JOIN lessons l ON l.id = t.lesson_id AND l.deleted_at = 0
	JOIN modules md ON md.id = l.module_id AND md.deleted_at = 0
	JOIN courses c ON c.id = md.course_id AND c.deleted_at = 0
	WHERE t.deleted_at = 0
	  AND (NOT $4 OR c.is_public)
	  AND COALESCE(t.title->>$1, t.title->>'uz') ILIKE $2
	ORDER BY c.order_num, l.order_num, t.order_num
	LIMIT $3`
)

func (r *SearchRepo) Search(ctx context.Context, req *m.SearchReq) (*m.SearchRes, error) {
	res := &m.SearchRes{
		Query:    req.Query,
		Subjects: []m.SearchSubject{},
		Courses:  []m.SearchCourse{},
		Lessons:  []m.SearchLesson{},
		Tests:    []m.SearchTest{},
	}
	pattern := likePattern(req.Query)

	query := func(q string, scan func(*sql.Rows) error) error {
		args := []interface{}{req.Language, pattern, req.Limit}
		if strings.Contains(q, "$4") {
			args = append(args, req.PublicOnly)
		}
		rows, err := r.db.QueryContext(ctx, q, args...)
		if err != nil {
			return fmt.Errorf("search: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			if err := scan(rows); err != nil {
				return fmt.Errorf("search scan: %w", err)
			}
		}
		return rows.Err()
	}

	if err := query(searchSubjectsSQL, func(rows *sql.Rows) error {
		var it m.SearchSubject
		if err := rows.Scan(&it.Id, &it.Name, &it.ImageUrl); err != nil {
			return err
		}
		res.Subjects = append(res.Subjects, it)
		return nil
	}); err != nil {
		return nil, err
	}

	if err := query(searchCoursesSQL, func(rows *sql.Rows) error {
		var it m.SearchCourse
		if err := rows.Scan(&it.Id, &it.Name, &it.ImageUrl, &it.SubjectId, &it.SubjectName); err != nil {
			return err
		}
		res.Courses = append(res.Courses, it)
		return nil
	}); err != nil {
		return nil, err
	}

	if err := query(searchLessonsSQL, func(rows *sql.Rows) error {
		var it m.SearchLesson
		if err := rows.Scan(&it.Id, &it.Name, &it.Type, &it.IsPublic, &it.CourseId, &it.CourseName, &it.SubjectName); err != nil {
			return err
		}
		res.Lessons = append(res.Lessons, it)
		return nil
	}); err != nil {
		return nil, err
	}

	if err := query(searchTestsSQL, func(rows *sql.Rows) error {
		var it m.SearchTest
		if err := rows.Scan(&it.Id, &it.Title, &it.LessonId, &it.LessonName, &it.CourseName); err != nil {
			return err
		}
		res.Tests = append(res.Tests, it)
		return nil
	}); err != nil {
		return nil, err
	}

	return res, nil
}
