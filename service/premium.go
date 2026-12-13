package service

import (
	"context"
	"fmt"

	m "imed/pkg/models"
	st "imed/storage/postgres"

	"github.com/redis/go-redis/v9"
)

type PremiumService struct {
	storage st.Storage
	rdb     *redis.Client
}

func NewPremiumService(storage *st.Storage, rdb *redis.Client) *PremiumService {
	return &PremiumService{storage: *storage, rdb: rdb}
}

func (s *PremiumService) ListSettings(ctx context.Context) ([]m.PremiumSettings, error) {
	return s.storage.PremiumS.ListSettings(ctx)
}

func (s *PremiumService) UpdateSettings(ctx context.Context, req *m.PremiumSettings) (*m.Void, error) {
	if req.Price < 0 {
		return nil, fmt.Errorf("price must not be negative")
	}
	if req.DurationMonths <= 0 {
		req.DurationMonths = 1
	}
	return s.storage.PremiumS.UpdateSettings(ctx, req)
}

func (s *PremiumService) GetInfo(ctx context.Context, userId, lang string) (*m.PremiumInfoRes, error) {
	status, err := s.storage.PremiumS.GetStatus(ctx, userId, lang)
	if err != nil {
		return nil, err
	}
	packages, err := s.storage.PremiumS.ListSubjects(ctx, userId, lang)
	if err != nil {
		return nil, err
	}
	modules, err := s.storage.PremiumS.ListModules(ctx, userId, lang)
	if err != nil {
		return nil, err
	}
	return &m.PremiumInfoRes{
		IsPremium:    status.IsPremium,
		PremiumUntil: status.PremiumUntil,
		IsUstoz:      status.IsUstoz,
		Packages:     packages,
		Modules:      modules,
	}, nil
}

func (s *PremiumService) ListModuleSettings(ctx context.Context) ([]m.ModuleSettings, error) {
	return s.storage.PremiumS.ListModuleSettings(ctx)
}

func (s *PremiumService) UpdateModuleSettings(ctx context.Context, req *m.ModuleSettings) (*m.Void, error) {
	if req.Price < 0 {
		return nil, fmt.Errorf("price must not be negative")
	}
	if req.DurationMonths <= 0 {
		req.DurationMonths = 1
	}
	return s.storage.PremiumS.UpdateModuleSettings(ctx, req)
}

func (s *PremiumService) CreateOrder(ctx context.Context, req *m.PremiumOrderReq) (*m.OrderCreateRes, error) {
	if req.PromoCodeId == "string" {
		req.PromoCodeId = ""
	}
	if req.SubjectId == "" && req.Package == "" && req.Module == "" {
		return nil, st.ErrInvalidSubject
	}
	res, err := s.storage.PremiumS.CreateOrder(ctx, req)
	if err != nil {
		return nil, err
	}
	if s.rdb != nil {
		_ = s.rdb.Incr(context.Background(), "order:version").Err()
	}
	return res, nil
}

func (s *PremiumService) SetUstoz(ctx context.Context, req *m.UstozReq) (*m.Void, error) {
	return s.storage.PremiumS.SetUstoz(ctx, req)
}

// Premium ko'rinishi qoidasi (PREMIUM_VISIBILITY_API.md):
// hozirgi so'rov O'zbekistondan va oxirgi 3 ta kirishning hammasi O'zbekistondan.
// Kirishlar 3 tadan kam bo'lsa borlari tekshiriladi, aks holda yangi foydalanuvchi premium ololmaydi.
const (
	premiumCountry      = "UZ"
	premiumLoginHistory = 3
)

func (s *PremiumService) RecordLogin(ctx context.Context, userId, ip, country string) error {
	return s.storage.PremiumS.RecordLogin(ctx, userId, ip, country)
}

func (s *PremiumService) Visibility(ctx context.Context, userId, country string) (*m.PremiumVisibilityRes, error) {
	res := &m.PremiumVisibilityRes{Country: country}
	if country != premiumCountry {
		res.Reason = m.VisibilityForeignIP
		return res, nil
	}
	countries, err := s.storage.PremiumS.RecentLoginCountries(ctx, userId, premiumLoginHistory)
	if err != nil {
		return nil, err
	}
	for _, c := range countries {
		if c != premiumCountry {
			res.Reason = m.VisibilityRecentForeignLogin
			return res, nil
		}
	}
	res.ShowPremium = true
	res.Reason = m.VisibilityOK
	return res, nil
}

// ForCourse kurs qaysi premium paketga kirishini aytadi. Paketlar GET /mobile/premium
// bilan bir xil ro'yxatdan olinadi, shuning uchun subject_id o'sha kartochkaga mos keladi.
func (s *PremiumService) ForCourse(ctx context.Context, userId, courseId, lang string) (*m.PremiumForCourseRes, error) {
	res := &m.PremiumForCourseRes{CourseId: courseId}
	subjectId, err := s.storage.PremiumS.CourseSubject(ctx, courseId)
	if err != nil || subjectId == "" {
		return res, err
	}
	packages, err := s.storage.PremiumS.ListSubjects(ctx, userId, lang)
	if err != nil {
		return nil, err
	}
	for _, p := range packages {
		if p.SubjectId == subjectId {
			id, price, active := p.SubjectId, p.Price, p.IsActive
			res.SubjectId, res.Name, res.Price, res.IsActive = &id, p.Name, &price, &active
			break
		}
	}
	return res, nil
}

// Subscription keshsiz: to'lovdan keyin darhol yangi muddat ko'rinishi kerak.
func (s *PremiumService) Subscription(ctx context.Context, userId, subjectId, lang string) (*m.SubscriptionRes, error) {
	return s.storage.PremiumS.Subscription(ctx, userId, subjectId, lang)
}

func (s *PremiumService) UserPhone(ctx context.Context, userId string) (string, error) {
	return s.storage.PremiumS.UserPhone(ctx, userId)
}

func (s *PremiumService) ContentIsFree(ctx context.Context, kind, id string) (bool, error) {
	return s.storage.PremiumS.ContentIsFree(ctx, kind, id)
}
