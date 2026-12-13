package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"imed/internal/config"
	m "imed/pkg/models"

	"github.com/google/uuid"
)

var (
	ErrPremiumNotConfigured = errors.New("premium price is not configured")
	ErrInvalidPackage       = errors.New("package must be one of: fundamental, preclinical, clinical")
	ErrInvalidSubject       = errors.New("subject_id is required")
	ErrInvalidModule        = errors.New("module must be one of: fundamental, preclinical, clinical, all")
	ErrCourseNotFound       = errors.New("course not found")
	ErrSubscriptionNotFound = errors.New("subscription not found")
)

type PremiumRepo struct {
	db *sql.DB
}

func NewPremiumRepo(db *sql.DB) *PremiumRepo {
	return &PremiumRepo{db: db}
}

func settingsKey(pkg string) string {
	return "premium:" + pkg
}

func (r *PremiumRepo) GetSettings(ctx context.Context, pkg string) (*m.PremiumSettings, error) {
	if !m.IsPremiumPackage(pkg) {
		return nil, ErrInvalidPackage
	}
	res := m.PremiumSettings{Package: pkg, DurationMonths: 1}

	var raw []byte
	err := r.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = $1`, settingsKey(pkg)).Scan(&raw)
	if err == sql.ErrNoRows {
		return &res, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error while getting premium settings: %w", err)
	}

	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, err
	}
	res.Package = pkg
	if res.DurationMonths <= 0 {
		res.DurationMonths = 1
	}
	return &res, nil
}

func (r *PremiumRepo) ListSettings(ctx context.Context) ([]m.PremiumSettings, error) {
	res := make([]m.PremiumSettings, 0, len(m.PremiumPackages))
	for _, pkg := range m.PremiumPackages {
		s, err := r.GetSettings(ctx, pkg)
		if err != nil {
			return nil, err
		}
		res = append(res, *s)
	}
	return res, nil
}

func (r *PremiumRepo) UpdateSettings(ctx context.Context, req *m.PremiumSettings) (*m.Void, error) {
	if !m.IsPremiumPackage(req.Package) {
		return nil, ErrInvalidPackage
	}
	raw, _ := json.Marshal(map[string]int{"price": req.Price, "duration_months": req.DurationMonths})
	_, err := r.db.ExecContext(ctx, `
	INSERT INTO settings (key, value, updated_at) VALUES ($1, $2, now())
	ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, settingsKey(req.Package), string(raw))
	if err != nil {
		return nil, fmt.Errorf("error while updating premium settings: %w", err)
	}
	// Eski admin sahifasi uchun: paket narxi shu paketdagi fanlarga ham yoziladi.
	_, err = r.db.ExecContext(ctx, `
	UPDATE subjects SET premium_price = $2, premium_duration_months = $3, updated_at = now()
	WHERE package = $1 AND deleted_at = 0
	`, req.Package, req.Price, req.DurationMonths)
	if err != nil {
		return nil, fmt.Errorf("error while updating subjects premium price: %w", err)
	}
	return &m.Void{}, nil
}

// premiumSubjectsSQL $1 — foydalanuvchi, $2 — til. Premium fanlar (narxi 0 dan katta yoki
// foydalanuvchida shu fan bo'yicha faol obuna bor) va har biri qachongacha ochiqligi.
// Eski umumiy ('all') va paketli obunalar ham hisobga olinadi.
const premiumSubjectsSQL = `
SELECT
	sb.id::text,
	sb.name->>$2,
	sb.image_url,
	sb.package,
	COALESCE((
		SELECT jsonb_agg(c.name->>$2 ORDER BY c.created_at)
		FROM courses c WHERE c.subject_id = sb.id AND c.deleted_at = 0
	), '[]'::jsonb),
	sb.premium_price,
	sb.premium_duration_months,
	(
		SELECT MAX(us.ended_at) FROM user_subscriptions us
		WHERE us.user_id = $1 AND us.ended_at > now()
		  AND (us.subject_id = sb.id OR (us.subject_id IS NULL AND us.package IN ('all', sb.package)))
	)
FROM subjects sb
WHERE sb.deleted_at = 0
  AND (
	sb.premium_price > 0
	OR EXISTS (SELECT 1 FROM user_subscriptions us WHERE us.user_id = $1 AND us.subject_id = sb.id AND us.ended_at > now())
  )
ORDER BY sb.order_num
`

func (r *PremiumRepo) ListSubjects(ctx context.Context, userId, lang string) ([]m.PremiumPackageInfo, error) {
	rows, err := r.db.QueryContext(ctx, premiumSubjectsSQL, userId, lang)
	if err != nil {
		return nil, fmt.Errorf("error while getting premium subjects: %w", err)
	}
	defer rows.Close()

	res := []m.PremiumPackageInfo{}
	for rows.Next() {
		var (
			info       m.PremiumPackageInfo
			coursesRaw []byte
			until      sql.NullTime
		)
		if err := rows.Scan(&info.SubjectId, &info.Name, &info.ImageUrl, &info.Package, &coursesRaw,
			&info.Price, &info.DurationMonths, &until); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(coursesRaw, &info.Courses); err != nil {
			return nil, err
		}
		if until.Valid {
			info.IsActive = true
			v := until.Time.Format(time.RFC3339)
			info.Until = &v
		}
		res = append(res, info)
	}
	return res, rows.Err()
}

// GetStatus har premium fan bo'yicha faol obuna tugash vaqtini qaytaradi.
// is_premium istalgan faol obuna bo'yicha (premium fan qolmagan bo'lsa ham eski umumiy obuna sanaladi).
func (r *PremiumRepo) GetStatus(ctx context.Context, userId, lang string) (*m.AccessStatus, error) {
	res := m.AccessStatus{Packages: []m.PackageStatus{}}
	var latest sql.NullTime
	err := r.db.QueryRowContext(ctx, `
	SELECT
		u.is_ustoz,
		(SELECT MAX(us.ended_at) FROM user_subscriptions us WHERE us.user_id = u.id AND us.ended_at > now())
	FROM users u WHERE u.id = $1 AND u.deleted_at = 0
	`, userId).Scan(&res.IsUstoz, &latest)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found with id: %s", userId)
	}
	if err != nil {
		return nil, fmt.Errorf("error while getting premium status: %w", err)
	}
	if latest.Valid {
		res.IsPremium = true
		v := latest.Time.Format(time.RFC3339)
		res.PremiumUntil = &v
	}

	subjects, err := r.ListSubjects(ctx, userId, lang)
	if err != nil {
		return nil, err
	}
	for _, s := range subjects {
		res.Packages = append(res.Packages, m.PackageStatus{
			SubjectId: s.SubjectId, Name: s.Name, Package: s.Package, IsActive: s.IsActive, Until: s.Until,
		})
	}
	return &res, nil
}

// SubjectPrice premium fan narxi va muddati. subjectId bo'sh bo'lsa eski paket nomi bo'yicha
// shu paketdagi birinchi premium fan olinadi.
func (r *PremiumRepo) SubjectPrice(ctx context.Context, subjectId, pkg string) (id string, price, months int, err error) {
	if subjectId == "" {
		if !m.IsPremiumPackage(pkg) {
			return "", 0, 0, ErrInvalidSubject
		}
		err = r.db.QueryRowContext(ctx, `
		SELECT id::text, premium_price, premium_duration_months FROM subjects
		WHERE package = $1 AND deleted_at = 0 AND premium_price > 0
		ORDER BY order_num LIMIT 1
		`, pkg).Scan(&id, &price, &months)
	} else {
		if _, perr := uuid.Parse(subjectId); perr != nil {
			return "", 0, 0, ErrInvalidSubject
		}
		err = r.db.QueryRowContext(ctx, `
		SELECT id::text, premium_price, premium_duration_months FROM subjects WHERE id = $1 AND deleted_at = 0
		`, subjectId).Scan(&id, &price, &months)
	}
	if err == sql.ErrNoRows {
		return "", 0, 0, ErrPremiumNotConfigured
	}
	if err != nil {
		return "", 0, 0, fmt.Errorf("error while getting subject premium price: %w", err)
	}
	if price <= 0 {
		return "", 0, 0, ErrPremiumNotConfigured
	}
	if months <= 0 {
		months = 1
	}
	return id, price, months, nil
}

// CreateOrder tanlangan premium fan uchun Click buyurtma yaratadi (T-12).
func (r *PremiumRepo) CreateOrder(ctx context.Context, req *m.PremiumOrderReq) (res *m.OrderCreateRes, err error) {
	cfg := config.Load()

	// Modul buyurtmasida fan bo'lmaydi (subject_id NULL), obuna orders.package bo'yicha ochiladi.
	var (
		subjectId     *string
		module        *string
		price, months int
	)
	if req.Module != "" {
		s, err := r.moduleSettings(ctx, req.Module)
		if err != nil {
			return nil, err
		}
		if s.Price <= 0 {
			return nil, ErrPremiumNotConfigured
		}
		module, price, months = &s.Module, s.Price, s.DurationMonths
	} else {
		id, p, mo, err := r.SubjectPrice(ctx, req.SubjectId, req.Package)
		if err != nil {
			return nil, err
		}
		subjectId, price, months = &id, p, mo
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	payURL := func(id string, amount float64) string {
		return fmt.Sprintf(
			"https://my.click.uz/services/pay?merchant_id=%d&service_id=%d&amount=%.2f&transaction_param=%s",
			cfg.CLICK_MERCHANT_ID,
			cfg.CLICK_SERVICE_ID,
			amount,
			id,
		)
	}

	// Oxirgi 1 kun ichidagi to'lanmagan xuddi shunday buyurtma qayta ishlatiladi.
	var (
		existingId     string
		existingAmount float64
	)
	_ = tx.QueryRowContext(ctx, `
	SELECT id, amount
	FROM orders
	WHERE user_id = $1
	  AND type = 'premium'
	  AND CASE WHEN $4::uuid IS NULL THEN subject_id IS NULL AND package = $5 ELSE subject_id = $4::uuid END
	  AND COALESCE(promo_id::text, '') = $2
	  AND course_amount = $3
	  AND status = 'NEW'
	  AND created_at >= now() - interval '1 days'
	ORDER BY created_at DESC
	LIMIT 1
	`, req.UserId, req.PromoCodeId, price, subjectId, module).Scan(&existingId, &existingAmount)
	if existingId != "" && existingAmount > 0 {
		return &m.OrderCreateRes{Id: existingId, Url: payURL(existingId, existingAmount)}, nil
	}

	var (
		promoID  *string
		discount float64
		amount   = float64(price)
	)
	if req.PromoCodeId != "" {
		promoID, discount, err = applyPromo(tx, req.PromoCodeId, req.UserId, "", amount)
		if err != nil {
			return nil, err
		}
	}
	total := amount - discount
	if total <= 0 {
		return nil, fmt.Errorf("order amount must be greater than 0")
	}

	id := uuid.NewString()
	_, err = tx.ExecContext(ctx, `
	INSERT INTO orders (
		id, user_id, type, subject_id, package, duration, amount, promo_id, discount_amount, course_amount, meta
	) VALUES ($1, $2, 'premium', $8, COALESCE($9, (SELECT package FROM subjects WHERE id = $8::uuid)), $3, $4, $5, $6, $7, '{"created_from": "api"}'::jsonb)
	`, id, req.UserId, months, total, promoID, discount, amount, subjectId, module)
	if err != nil {
		return nil, fmt.Errorf("error while creating premium order: %w", err)
	}

	if promoID != nil && discount > 0 {
		_, err = tx.ExecContext(ctx, `
		INSERT INTO promo_redemptions (
			promo_id, user_id, order_id, order_amount, discount_amount, course_amount, is_active
		) VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, TRUE)
		`, *promoID, req.UserId, id, total, discount, amount)
		if err != nil {
			return nil, fmt.Errorf("error while creating promo redemption: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &m.OrderCreateRes{Id: id, Url: payURL(id, total)}, nil
}

// SetUstoz ustoz unvonini beradi yoki oladi (T-16).
func (r *PremiumRepo) SetUstoz(ctx context.Context, req *m.UstozReq) (*m.Void, error) {
	res, err := r.db.ExecContext(ctx, `
	UPDATE users
	SET
		is_ustoz = $2,
		ustoz_granted_at = CASE WHEN $2 THEN COALESCE(ustoz_granted_at, now()) ELSE NULL END,
		updated_at = now()
	WHERE id = $1 AND deleted_at = 0
	`, req.UserId, req.IsUstoz)
	if err != nil {
		return nil, fmt.Errorf("error while updating ustoz: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("user not found with id: %s", req.UserId)
	}
	return &m.Void{}, nil
}

// RecordLogin otp/confirm orqali ochilgan sessiyani yozadi (PREMIUM_VISIBILITY_API.md).
func (r *PremiumRepo) RecordLogin(ctx context.Context, userId, ip, country string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO user_logins (user_id, ip, country) VALUES ($1, $2, $3)`,
		userId, ip, country)
	if err != nil {
		return fmt.Errorf("error while recording login: %w", err)
	}
	return nil
}

// RecentLoginCountries oxirgi limit ta kirishning davlat kodlari, yangisidan eskisiga.
func (r *PremiumRepo) RecentLoginCountries(ctx context.Context, userId string, limit int) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT country FROM user_logins WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`,
		userId, limit)
	if err != nil {
		return nil, fmt.Errorf("error while getting logins: %w", err)
	}
	defer rows.Close()
	var res []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		res = append(res, c)
	}
	return res, rows.Err()
}

func moduleSettingsKey(module string) string {
	return "module:" + module
}

func (r *PremiumRepo) moduleSettings(ctx context.Context, module string) (*m.ModuleSettings, error) {
	if !m.IsModulePackage(module) {
		return nil, ErrInvalidModule
	}
	res := m.ModuleSettings{Module: module, DurationMonths: 1}
	var raw []byte
	err := r.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = $1`, moduleSettingsKey(module)).Scan(&raw)
	if err == sql.ErrNoRows {
		return &res, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error while getting module settings: %w", err)
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, err
	}
	res.Module = module
	if res.DurationMonths <= 0 {
		res.DurationMonths = 1
	}
	return &res, nil
}

func (r *PremiumRepo) ListModuleSettings(ctx context.Context) ([]m.ModuleSettings, error) {
	res := make([]m.ModuleSettings, 0, len(m.ModulePackages))
	for _, module := range m.ModulePackages {
		s, err := r.moduleSettings(ctx, module)
		if err != nil {
			return nil, err
		}
		res = append(res, *s)
	}
	return res, nil
}

// UpdateModuleSettings faqat modul narxini yozadi; fanlarning premium_price qiymatiga tegmaydi.
func (r *PremiumRepo) UpdateModuleSettings(ctx context.Context, req *m.ModuleSettings) (*m.Void, error) {
	if !m.IsModulePackage(req.Module) {
		return nil, ErrInvalidModule
	}
	raw, _ := json.Marshal(map[string]int{"price": req.Price, "duration_months": req.DurationMonths})
	_, err := r.db.ExecContext(ctx, `
	INSERT INTO settings (key, value, updated_at) VALUES ($1, $2, now())
	ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, moduleSettingsKey(req.Module), string(raw))
	if err != nil {
		return nil, fmt.Errorf("error while updating module settings: %w", err)
	}
	return &m.Void{}, nil
}

// ListModules narxi belgilangan modullar, ichidagi fanlar va foydalanuvchining shu modul bo'yicha obunasi.
// "all" moduliga barcha fanlar kiradi, qolganlariga subjects.package shu modul bo'lgan fanlar.
func (r *PremiumRepo) ListModules(ctx context.Context, userId, lang string) ([]m.PremiumModuleInfo, error) {
	settings, err := r.ListModuleSettings(ctx)
	if err != nil {
		return nil, err
	}
	res := []m.PremiumModuleInfo{}
	for _, s := range settings {
		var (
			raw   []byte
			until sql.NullTime
		)
		err := r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE((
				SELECT jsonb_agg(COALESCE(sb.name->>$3, sb.name->>'uz') ORDER BY sb.order_num)
				FROM subjects sb
				WHERE sb.deleted_at = 0 AND ($1 = 'all' OR sb.package = $1)
			), '[]'::jsonb),
			(
				SELECT MAX(us.ended_at) FROM user_subscriptions us
				WHERE us.user_id = $2 AND us.ended_at > now()
				  AND us.subject_id IS NULL AND us.package = $1
			)
		`, s.Module, userId, lang).Scan(&raw, &until)
		if err != nil {
			return nil, fmt.Errorf("error while getting module %s: %w", s.Module, err)
		}
		if s.Price <= 0 && !until.Valid {
			continue
		}
		info := m.PremiumModuleInfo{
			Module:         s.Module,
			Price:          s.Price,
			DurationMonths: s.DurationMonths,
			Subjects:       []string{},
		}
		if err := json.Unmarshal(raw, &info.Subjects); err != nil {
			return nil, err
		}
		info.SubjectsCount = len(info.Subjects)
		if until.Valid {
			info.IsActive = true
			v := until.Time.Format(time.RFC3339)
			info.Until = &v
		}
		res = append(res, info)
	}
	return res, nil
}

// CourseSubject kursning fani. Kurs yo'q bo'lsa ErrCourseNotFound, fani bo'lmasa bo'sh satr.
func (r *PremiumRepo) CourseSubject(ctx context.Context, courseId string) (string, error) {
	if _, err := uuid.Parse(courseId); err != nil {
		return "", ErrCourseNotFound
	}
	var subjectId sql.NullString
	err := r.db.QueryRowContext(ctx, `
	SELECT subject_id::text FROM courses WHERE id = $1 AND deleted_at = 0
	`, courseId).Scan(&subjectId)
	if err == sql.ErrNoRows {
		return "", ErrCourseNotFound
	}
	if err != nil {
		return "", fmt.Errorf("error while getting course subject: %w", err)
	}
	return subjectId.String, nil
}

// subscriptionMatchSQL shu fanni ochadigan obuna: fanning o'zi yoki modul ('all' / fan paketi).
// GET /mobile/premium dagi qoida bilan bir xil.
const subscriptionMatchSQL = `(us.subject_id = sb.id OR (us.subject_id IS NULL AND us.package IN ('all', sb.package)))`

// Subscription fan bo'yicha obuna tafsiloti. Obuna ham, ustozlik ham bo'lmasa ErrSubscriptionNotFound.
func (r *PremiumRepo) Subscription(ctx context.Context, userId, subjectId, lang string) (*m.SubscriptionRes, error) {
	if _, err := uuid.Parse(subjectId); err != nil {
		return nil, ErrSubscriptionNotFound
	}
	var (
		res            = m.SubscriptionRes{SubjectId: subjectId, Payments: []m.SubscriptionPayment{}}
		started, until sql.NullTime
		subs           int
	)
	err := r.db.QueryRowContext(ctx, `
	SELECT
		sb.name->>$3,
		sb.premium_price,
		sb.premium_duration_months,
		COALESCE((SELECT u.is_ustoz FROM users u WHERE u.id = $1), false),
		(SELECT COUNT(*) FROM user_subscriptions us WHERE us.user_id = $1 AND `+subscriptionMatchSQL+`),
		(SELECT MIN(us.started_at) FROM user_subscriptions us WHERE us.user_id = $1 AND `+subscriptionMatchSQL+`),
		(SELECT MAX(us.ended_at) FROM user_subscriptions us WHERE us.user_id = $1 AND `+subscriptionMatchSQL+`)
	FROM subjects sb
	WHERE sb.id = $2 AND sb.deleted_at = 0
	`, userId, subjectId, lang).Scan(&res.Name, &res.RenewPrice, &res.DurationMonths, &res.IsUstoz, &subs, &started, &until)
	if err == sql.ErrNoRows {
		return nil, ErrSubscriptionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("error while getting subscription: %w", err)
	}
	if subs == 0 && !res.IsUstoz {
		return nil, ErrSubscriptionNotFound
	}
	if res.DurationMonths <= 0 {
		res.DurationMonths = 1
	}
	res.CanRenew = res.RenewPrice > 0
	now := time.Now()
	if started.Valid {
		v := started.Time.UTC().Format(time.RFC3339)
		res.StartedAt = &v
	}
	if until.Valid {
		v := until.Time.UTC().Format(time.RFC3339)
		res.Until = &v
		if left := until.Time.Sub(now); left > 0 {
			res.IsActive = true
			res.DaysLeft = int((left + 24*time.Hour - time.Nanosecond) / (24 * time.Hour))
		}
	}
	if res.IsUstoz {
		// Ustozga hammasi obunasiz ochiq: muddat yo'q, uzaytirish kerak emas.
		res.IsActive = true
		res.CanRenew = false
	}

	rows, err := r.db.QueryContext(ctx, `
	SELECT o.id::text, o.paid_at, o.amount::float8, COALESCE(o.duration, 0), CASE WHEN us.subject_id IS NULL THEN us.package END
	FROM user_subscriptions us
	JOIN subjects sb ON sb.id = $2
	JOIN orders o ON o.id = us.order_id AND o.status = 'PAID'
	WHERE us.user_id = $1 AND `+subscriptionMatchSQL+`
	ORDER BY o.paid_at DESC NULLS LAST
	`, userId, subjectId)
	if err != nil {
		return nil, fmt.Errorf("error while getting subscription payments: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			p      = m.SubscriptionPayment{Status: m.PaymentSuccess}
			paidAt sql.NullTime
			module sql.NullString
		)
		if err := rows.Scan(&p.Id, &paidAt, &p.Amount, &p.Months, &module); err != nil {
			return nil, err
		}
		if paidAt.Valid {
			v := paidAt.Time.UTC().Format(time.RFC3339)
			p.PaidAt = &v
		}
		if module.Valid {
			p.Module = &module.String
		}
		res.Payments = append(res.Payments, p)
	}
	return &res, rows.Err()
}
