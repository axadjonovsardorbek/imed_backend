package postgres

import (
	"context"
	"database/sql"
)

func (r *PremiumRepo) UserPhone(ctx context.Context, userId string) (string, error) {
	var phone string
	err := r.db.QueryRowContext(ctx, `SELECT phone_number FROM users WHERE id = $1`, userId).Scan(&phone)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return phone, err
}

// ContentIsFree kurs, dars yoki test bepul (is_public) kursga tegishlimi. Topilmasa false.
func (r *PremiumRepo) ContentIsFree(ctx context.Context, kind, id string) (bool, error) {
	var q string
	switch kind {
	case "course":
		q = `SELECT COALESCE(c.is_public, FALSE) FROM courses c WHERE c.id = $1 AND c.deleted_at = 0`
	case "lesson":
		q = `SELECT COALESCE(c.is_public, FALSE) FROM lessons l
		JOIN modules md ON md.id = l.module_id JOIN courses c ON c.id = md.course_id
		WHERE l.id = $1 AND c.deleted_at = 0`
	case "test":
		q = `SELECT COALESCE(c.is_public, FALSE) FROM tests t JOIN lessons l ON l.id = t.lesson_id
		JOIN modules md ON md.id = l.module_id JOIN courses c ON c.id = md.course_id
		WHERE t.id = $1 AND c.deleted_at = 0`
	default:
		return false, nil
	}
	var free bool
	err := r.db.QueryRowContext(ctx, q, id).Scan(&free)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return free, err
}
