package postgres

import (
	"database/sql"
	"encoding/json"
	"fmt"
	m "imed/pkg/models"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

type BannerRepo struct {
	db *sql.DB
}

func NewBannerRepo(db *sql.DB) *BannerRepo {
	return &BannerRepo{
		db: db,
	}
}

const bannerAdminColumns = `
		id,
		title,
		description,
		image_url,
		link_url,
		order_num,
		label,
		cta_text,
		background,
		artwork_url,
		target,
		is_active,
		starts_at,
		ends_at,
		created_at,
		updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanBannerAdmin(row rowScanner, extra ...any) (*m.BannerRes, error) {
	var title, description, imageUrl, label, cta, bg, target []byte
	banner := m.BannerRes{}
	dest := append(extra,
		&banner.Id,
		&title,
		&description,
		&imageUrl,
		&banner.LinkUrl,
		&banner.OrderNum,
		&label,
		&cta,
		&bg,
		&banner.ArtworkUrl,
		&target,
		&banner.IsActive,
		&banner.StartsAt,
		&banner.EndsAt,
		&banner.CreatedAt,
		&banner.UpdatedAt,
	)
	if err := row.Scan(dest...); err != nil {
		return nil, err
	}
	m.UnmarshalIfSet(title, &banner.Title)
	m.UnmarshalIfSet(description, &banner.Description)
	m.UnmarshalIfSet(imageUrl, &banner.ImageUrl)
	m.UnmarshalIfSet(label, &banner.Label)
	m.UnmarshalIfSet(cta, &banner.CtaText)
	if len(bg) > 0 && string(bg) != "null" {
		banner.Background = &m.BannerBackground{}
		_ = json.Unmarshal(bg, banner.Background)
	}
	banner.Target = &m.BannerTarget{Type: "none"}
	m.UnmarshalIfSet(target, banner.Target)
	return &banner, nil
}

func (r *BannerRepo) Create(req *m.BannerCreateReq) (*m.ById, error) {
	id := uuid.NewString()
	query := `
	INSERT INTO banners (
		id,
		title,
		description,
		image_url,
		link_url,
		order_num,
		label,
		cta_text,
		background,
		artwork_url,
		target,
		is_active,
		starts_at,
		ends_at
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
		COALESCE($11::jsonb, '{"type":"none"}'), COALESCE($12, TRUE),
		NULLIF($13, '')::timestamptz, NULLIF($14, '')::timestamptz)
	`

	_, err := r.db.Exec(query,
		id,
		req.Title,
		req.Description,
		req.ImageUrl,
		req.LinkUrl,
		req.OrderNum,
		req.Label,
		req.CtaText,
		req.Background,
		req.ArtworkUrl,
		req.Target,
		req.IsActive,
		req.StartsAt,
		req.EndsAt,
	)

	if err != nil {
		return nil, fmt.Errorf("error while creating banner: %w", err)
	}

	return &m.ById{Id: id}, nil
}

func (r *BannerRepo) GetById(req *m.ById) (*m.BannerRes, error) {
	query := `SELECT` + bannerAdminColumns + `
	FROM
		banners
	WHERE
		deleted_at = 0
	AND
		id = $1
	`

	banner, err := scanBannerAdmin(r.db.QueryRow(query, req.Id))
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("banner not found with id: %s", req.Id)
	}
	if err != nil {
		return nil, fmt.Errorf("error while getting banner by id: %w", err)
	}

	return banner, nil
}

func (r *BannerRepo) GetAll(req *m.BannerGetListReq) (*m.PaginationResponse, *m.BannerList, error) {
	query := `
	SELECT
		COUNT(id) OVER() AS total_count,` + bannerAdminColumns + `
	FROM
		banners
	WHERE
		deleted_at = 0
	`

	var args []interface{}
	if req.Title != "" && req.Title != "string" {
		query += fmt.Sprintf(" AND title::text ILIKE $%d", len(args)+1)
		args = append(args, "%"+req.Title+"%")
	}

	query += " ORDER BY order_num ASC"

	args = append(args, req.Filter.Limit, req.Filter.Page)
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("error while getting banner: %w", err)
	}
	defer rows.Close()

	banners := m.BannerList{}

	for rows.Next() {
		var totalCount int
		banner, err := scanBannerAdmin(rows, &totalCount)
		if err != nil {
			return nil, nil, fmt.Errorf("error while scanning banner row: %w", err)
		}

		banners.Banners = append(banners.Banners, banner)
		banners.Count = totalCount
	}

	response := m.NewPaginationResponse(req.Filter, banners.Count, banners.Banners)

	return &response, &banners, nil
}

func (r *BannerRepo) Update(req *m.BannerUpdateReq) (*m.Void, error) {
	query := `
	UPDATE banners
	SET
	`

	var conditions []string
	var args []interface{}

	set := func(col, cast string, v any) {
		conditions = append(conditions, " "+col+" = $"+strconv.Itoa(len(args)+1)+cast)
		args = append(args, v)
	}

	if req.Title != "" && req.Title != "string" {
		set("title", "", req.Title)
	}
	set("description", "", req.Description)
	set("image_url", "", req.ImageUrl)
	set("link_url", "", req.LinkUrl)
	set("order_num", "", req.OrderNum)

	// Yangi maydonlar faqat yuborilganda yangilanadi: eski admin panel ularni o'chirib yubormaydi.
	if req.Label != nil {
		set("label", "::jsonb", *req.Label)
	}
	if req.CtaText != nil {
		set("cta_text", "::jsonb", *req.CtaText)
	}
	if req.Background != nil {
		set("background", "::jsonb", *req.Background)
	}
	if req.ArtworkUrl != nil {
		set("artwork_url", "", *req.ArtworkUrl)
	}
	if req.Target != nil {
		set("target", "::jsonb", *req.Target)
	}
	if req.IsActive != nil {
		set("is_active", "", *req.IsActive)
	}
	if req.StartsAt != nil {
		conditions = append(conditions, " starts_at = NULLIF($"+strconv.Itoa(len(args)+1)+", '')::timestamptz")
		args = append(args, *req.StartsAt)
	}
	if req.EndsAt != nil {
		conditions = append(conditions, " ends_at = NULLIF($"+strconv.Itoa(len(args)+1)+", '')::timestamptz")
		args = append(args, *req.EndsAt)
	}

	conditions = append(conditions, " updated_at = now()")
	query += strings.Join(conditions, ", ")
	query += " WHERE id = $" + strconv.Itoa(len(args)+1) + " AND deleted_at = 0"

	args = append(args, req.Id)

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return nil, fmt.Errorf("error while updating banner: %w", err)
	}

	if r, err := res.RowsAffected(); r == 0 {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("banner with id %s couldnt update", req.Id)
	}
	return &m.Void{}, nil
}

func (r *BannerRepo) Delete(req *m.ById) (*m.Void, error) {
	query := `
	UPDATE banners
	SET
		deleted_at = EXTRACT(EPOCH FROM NOW())
	WHERE
		id = $1
	AND
		deleted_at = 0
	`

	res, err := r.db.Exec(query, req.Id)
	if err != nil {
		return nil, fmt.Errorf("error while deleting banner: %w", err)
	}

	if r, err := res.RowsAffected(); r == 0 {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("banner with id %s couldnt delete", req.Id)
	}

	return &m.Void{}, nil
}

// bannerMobileColumns: matnlar $1 tilida. O'chirilgan kurs/dars/fanga ishora qilgan
// target "none" ga tushiriladi, ilova "Topilmadi" ga olib bormasligi uchun.
const bannerMobileColumns = `
		b.id,
		b.label->> $1,
		b.title->> $1,
		b.cta_text->> $1,
		b.background,
		b.artwork_url,
		CASE
			WHEN b.target->>'type' = 'course' AND NOT EXISTS (
				SELECT 1 FROM courses c WHERE c.id::text = b.target->>'id' AND c.deleted_at = 0) THEN '{"type":"none"}'::jsonb
			WHEN b.target->>'type' = 'lesson' AND NOT EXISTS (
				SELECT 1 FROM lessons l WHERE l.id::text = b.target->>'id' AND l.deleted_at = 0) THEN '{"type":"none"}'::jsonb
			WHEN b.target->>'type' IN ('subject', 'premium') AND b.target->>'id' IS NOT NULL AND NOT EXISTS (
				SELECT 1 FROM subjects s WHERE s.id::text = b.target->>'id' AND s.deleted_at = 0) THEN
				CASE WHEN b.target->>'type' = 'premium' THEN '{"type":"premium"}'::jsonb ELSE '{"type":"none"}'::jsonb END
			ELSE b.target
		END,
		b.order_num,
		b.description->> $1,
		b.image_url->> $1,
		b.link_url,
		b.created_at,
		b.updated_at`

// bannerMobileActive: faqat faol va muddati ichidagi bannerlar.
const bannerMobileActive = `
		b.deleted_at = 0
	AND b.is_active
	AND (b.starts_at IS NULL OR b.starts_at <= NOW())
	AND (b.ends_at IS NULL OR b.ends_at > NOW())`

func scanBannerMobile(row rowScanner, extra ...any) (*m.BannerMobileRes, error) {
	var bg, target []byte
	banner := m.BannerMobileRes{}
	dest := append(extra,
		&banner.Id,
		&banner.Label,
		&banner.Title,
		&banner.CtaText,
		&bg,
		&banner.ArtworkUrl,
		&target,
		&banner.OrderNum,
		&banner.Description,
		&banner.ImageUrl,
		&banner.LinkUrl,
		&banner.CreatedAt,
		&banner.UpdatedAt,
	)
	if err := row.Scan(dest...); err != nil {
		return nil, err
	}
	if len(bg) > 0 && string(bg) != "null" {
		banner.Background = &m.BannerBackground{}
		_ = json.Unmarshal(bg, banner.Background)
	}
	// Eski bannerda fon yo'q: rasmi image turidagi fon bo'lib beriladi, shakl doim BANNER_API.md dagidek.
	if banner.Background == nil && banner.ImageUrl != nil && *banner.ImageUrl != "" {
		banner.Background = &m.BannerBackground{Type: "image", ImageUrl: *banner.ImageUrl}
	}
	banner.Target = &m.BannerTarget{Type: "none"}
	m.UnmarshalIfSet(target, banner.Target)
	return &banner, nil
}

func (r *BannerRepo) GetByIdMobile(req *m.ByIdMobile) (*m.BannerMobileRes, error) {
	query := `SELECT` + bannerMobileColumns + `
	FROM
		banners b
	WHERE` + bannerMobileActive + `
	AND
		b.id = $2
	`

	banner, err := scanBannerMobile(r.db.QueryRow(query, req.Language, req.Id))
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("banner not found with id: %s", req.Id)
	}
	if err != nil {
		return nil, fmt.Errorf("error while getting banner by id: %w", err)
	}

	return banner, nil
}

func (r *BannerRepo) GetAllMobile(req *m.BannerGetListMobileReq) (*m.PaginationResponse, *m.BannerMobileList, error) {
	query := `
	SELECT
		COUNT(b.id) OVER() AS total_count,` + bannerMobileColumns + `
	FROM
		banners b
	WHERE` + bannerMobileActive + `
	ORDER BY b.order_num ASC`

	rows, err := r.db.Query(query, req.Language)
	if err != nil {
		return nil, nil, fmt.Errorf("error while getting banner: %w", err)
	}
	defer rows.Close()

	banners := m.BannerMobileList{}

	for rows.Next() {
		var totalCount int
		banner, err := scanBannerMobile(rows, &totalCount)
		if err != nil {
			return nil, nil, fmt.Errorf("error while scanning banner row: %w", err)
		}

		banners.Banners = append(banners.Banners, banner)
		banners.Count = totalCount
	}

	response := m.NewPaginationResponse(m.Pagination{Limit: banners.Count}, banners.Count, banners.Banners)

	return &response, &banners, nil
}
