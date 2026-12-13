package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	m "imed/pkg/models"

	"github.com/google/uuid"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrLessonPrivate = errors.New("lesson is not free: log in to open it")
)

type PublicRepo struct {
	db *sql.DB
}

func NewPublicRepo(db *sql.DB) *PublicRepo {
	return &PublicRepo{db: db}
}

// publicCourseCols kurs kartochkasi ustunlari. $1 — til.
const publicCourseCols = `
	c.id::text,
	COALESCE(c.name->>$1, c.name->>'uz'),
	COALESCE(c.description->>$1, c.description->>'uz'),
	c.image_url,
	t.name,
	(SELECT COUNT(*) FROM lessons l JOIN modules md ON md.id = l.module_id
	 WHERE md.course_id = c.id AND md.deleted_at = 0 AND l.deleted_at = 0),
	(SELECT COUNT(*) FROM lessons l JOIN modules md ON md.id = l.module_id
	 WHERE md.course_id = c.id AND md.deleted_at = 0 AND l.deleted_at = 0 AND COALESCE(l.is_public, FALSE))`

func scanPublicCourse(row interface{ Scan(...any) error }, c *m.PublicCourse, extra ...any) error {
	return row.Scan(append([]any{&c.Id, &c.Name, &c.Description, &c.ImageUrl, &c.TeacherName,
		&c.LessonsCount, &c.FreeLessonsCount}, extra...)...)
}

func (r *PublicRepo) Subjects(ctx context.Context, lang string) ([]m.PublicSubject, error) {
	rows, err := r.db.QueryContext(ctx, `
	SELECT sb.id::text, COALESCE(sb.name->>$1, sb.name->>'uz'), sb.image_url,
	       (SELECT COUNT(*) FROM courses c WHERE c.subject_id = sb.id AND c.deleted_at = 0)
	FROM subjects sb
	WHERE sb.deleted_at = 0
	ORDER BY sb.order_num, sb.created_at
	`, lang)
	if err != nil {
		return nil, fmt.Errorf("public subjects: %w", err)
	}
	defer rows.Close()
	res := []m.PublicSubject{}
	for rows.Next() {
		var s m.PublicSubject
		if err := rows.Scan(&s.Id, &s.Name, &s.ImageUrl, &s.CoursesCount); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, rows.Err()
}

func (r *PublicRepo) Subject(ctx context.Context, id, lang string) (*m.PublicSubjectRes, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrNotFound
	}
	res := m.PublicSubjectRes{Courses: []m.PublicCourse{}}
	err := r.db.QueryRowContext(ctx, `
	SELECT sb.id::text, COALESCE(sb.name->>$1, sb.name->>'uz'), sb.image_url,
	       (SELECT COUNT(*) FROM courses c WHERE c.subject_id = sb.id AND c.deleted_at = 0)
	FROM subjects sb
	WHERE sb.id = $2 AND sb.deleted_at = 0
	`, lang, id).Scan(&res.Id, &res.Name, &res.ImageUrl, &res.CoursesCount)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("public subject: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, `
	SELECT `+publicCourseCols+`
	FROM courses c
	LEFT JOIN teachers t ON t.id = c.teacher_id
	WHERE c.subject_id = $2 AND c.deleted_at = 0
	ORDER BY c.order_num, c.created_at
	`, lang, id)
	if err != nil {
		return nil, fmt.Errorf("public subject courses: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var c m.PublicCourse
		if err := scanPublicCourse(rows, &c); err != nil {
			return nil, err
		}
		res.Courses = append(res.Courses, c)
	}
	return &res, rows.Err()
}

func (r *PublicRepo) Course(ctx context.Context, id, lang string) (*m.PublicCourseRes, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrNotFound
	}
	res := m.PublicCourseRes{Modules: []m.PublicModule{}}
	var modulesRaw []byte
	err := scanPublicCourse(r.db.QueryRowContext(ctx, `
	SELECT `+publicCourseCols+`,
	       sb.id::text,
	       COALESCE(sb.name->>$1, sb.name->>'uz'),
	       COALESCE((
	         SELECT jsonb_agg(jsonb_build_object(
	           'id', md.id,
	           'name', COALESCE(md.name->>$1, md.name->>'uz'),
	           'lessons', COALESCE((
	             SELECT jsonb_agg(jsonb_build_object(
	               'id', l.id,
	               'name', COALESCE(l.name->>$1, l.name->>'uz'),
	               'type', l.type,
	               'duration', COALESCE(l.duration, 0),
	               'is_public', COALESCE(l.is_public, FALSE)
	             ) ORDER BY l.order_num, l.created_at)
	             FROM lessons l WHERE l.module_id = md.id AND l.deleted_at = 0
	           ), '[]'::jsonb)
	         ) ORDER BY md.order_num, md.created_at)
	         FROM modules md WHERE md.course_id = c.id AND md.deleted_at = 0
	       ), '[]'::jsonb)
	FROM courses c
	LEFT JOIN teachers t ON t.id = c.teacher_id
	LEFT JOIN subjects sb ON sb.id = c.subject_id AND sb.deleted_at = 0
	WHERE c.id = $2 AND c.deleted_at = 0
	`, lang, id), &res.PublicCourse, &res.SubjectId, &res.SubjectName, &modulesRaw)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("public course: %w", err)
	}
	if err := json.Unmarshal(modulesRaw, &res.Modules); err != nil {
		return nil, err
	}
	return &res, nil
}

// LessonIsPublic dars topilmasa ErrNotFound, bepul bo'lmasa ErrLessonPrivate qaytaradi.
func (r *PublicRepo) LessonIsPublic(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrNotFound
	}
	var public bool
	err := r.db.QueryRowContext(ctx, `
	SELECT COALESCE(l.is_public, FALSE)
	FROM lessons l
	JOIN modules md ON md.id = l.module_id AND md.deleted_at = 0
	JOIN courses c ON c.id = md.course_id AND c.deleted_at = 0
	WHERE l.id = $1 AND l.deleted_at = 0
	`, id).Scan(&public)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("public lesson: %w", err)
	}
	if !public {
		return ErrLessonPrivate
	}
	return nil
}
