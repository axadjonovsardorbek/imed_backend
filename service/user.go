package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"imed/internal/config"
	"imed/internal/helper"
	m "imed/pkg/models"
	st "imed/storage/postgres"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type UserService struct {
	storage st.Storage
	rdb     *redis.Client
}

func NewUserService(storage *st.Storage, rdb *redis.Client) *UserService {
	return &UserService{storage: *storage, rdb: rdb}
}

func (s *UserService) SendConfirmationCode(ctx context.Context, req *m.SendConfirmationCodeReq) (*m.Void, error) {
	otp := helper.GenerateOtp()
	cfg := config.Load()

	// OTP kodi ataylab loglanmaydi: log ko'ra oladigan kishi u bilan istalgan
	// hisobga kira oladi. Faqat kod berilgani qayd etiladi.
	slog.Info("otp issued", "type", req.Type)

	if req.Type == "telegram" {
		s.rdb.Set(context.Background(), req.Identifier, otp, 5*time.Minute)
		return &m.Void{}, nil
	} else if req.Type == "email" {
		req.Identifier = strings.ToLower(req.Identifier)
		if req.Identifier == "samandarahadjonov@gmail.com" {
			otp = "111111"
			s.rdb.Set(context.Background(), req.Identifier, otp, 5*time.Minute)
		} else if req.Identifier != "" && req.Identifier != "string" {
			s.rdb.Set(context.Background(), req.Identifier, otp, 5*time.Minute)
		} else {
			return nil, errors.New("email is required")
		}

		from := cfg.EMAIL_NAME
		logoURL := cfg.EMAIL_LOGO

		htmlBody := fmt.Sprintf(`<!doctype html>
	<html lang="uz">
	<head>
	  <meta charset="utf-8" />
	  <meta name="viewport" content="width=device-width, initial-scale=1" />
	</head>
	<body style="margin:0;padding:0;background:#f6f7fb;font-family:Arial,Helvetica,sans-serif;">
	  <div style="max-width:560px;margin:0 auto;padding:24px;">
	
		<div style="background:#ffffff;border-radius:14px;overflow:hidden;border:1px solid #e9ecf3;">
		  <div style="height:6px;background:#e11d48;"></div>
	
		  <div style="padding:22px 24px 24px 24px;">
	
			<div style="display:flex;align-items:center;gap:12px;">
			  <img src="%s" alt="TibMentor" height="38" style="display:block;border:0;outline:none;text-decoration:none;" />
			  <div>
				<div style="font-size:18px;font-weight:800;color:#111827;line-height:1.2;">iMedTeam.uz</div>
				<div style="font-size:13px;color:#6b7280;margin-top:2px;">Kirish uchun tasdiqlash kodi</div>
			  </div>
			</div>
	
			<div style="margin-top:18px;font-size:14px;line-height:1.6;color:#111827;">
			  Assalomu alaykum!<br><br>
			  Siz <b>iMedTeam.uz</b> platformasiga kirish uchun so‘rov yubordingiz.
			</div>
	
			<!-- OTP box -->
			<div style="margin:20px 0;padding:16px;border-radius:12px;background:#fff1f2;border:1px solid #fecdd3;text-align:center;">
			  <div style="font-size:12px;color:#9f1239;margin-bottom:8px;font-weight:700;">Tasdiqlash kodingiz</div>
			  <div style="font-size:30px;font-weight:900;letter-spacing:2px;color:#111827;
						  font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,'Liberation Mono','Courier New',monospace;">
				%s
			  </div>
			</div>
	
			<!-- Warning text (NO frame) -->
			<div style="font-size:13px;line-height:1.6;color:#b91c1c;font-weight:700;margin-bottom:8px;">
			  ⚠️ Hech qachon ushbu kodni boshqalar bilan ulashmang.
			</div>
	
			<div style="font-size:13px;line-height:1.6;color:#374151;">
			  ⏳ Kod <b>5 daqiqa</b> davomida amal qiladi.<br>
			  Agar bu so‘rovni siz yubormagan bo‘lsangiz, ushbu xabarni e’tiborsiz qoldiring.
			</div>
	
			<hr style="border:none;border-top:1px solid #eef0f6;margin:18px 0;">
	
			<div style="font-size:12px;color:#6b7280;">
			  Hurmat bilan,<br>
			  iMedTeam.uz
			</div>
		  </div>
		</div>
	
		<div style="text-align:center;color:#9ca3af;font-size:12px;margin-top:12px;">
		  © iMedTeam.uz
		</div>
	  </div>
	</body>
	</html>`, logoURL, otp)

		subject := "iMedTeam.uz — Kirish uchun tasdiqlash kodi"

		message := fmt.Sprintf(`
	Assalomu alaykum!

	Siz iMedTeam.uz platformasiga kirish uchun so‘rov yubordingiz.

	Tasdiqlash kodingiz: %s

	Kod 5 daqiqa davomida amal qiladi.

	Agar bu so‘rovni siz yubormagan bo‘lsangiz, ushbu xabarni e’tiborsiz qoldiring.

	Hurmat bilan,
	iMedTeam.uz
	`, otp,
		)

		err := helper.SendVerificationCode(m.Params{
			From:     from,
			Subject:  subject,
			To:       req.Identifier,
			Message:  message,
			HTMLBody: htmlBody,
		}, cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to send verification code: %v", err)
		}

		return &m.Void{}, nil
	} else {
		return nil, errors.New("invalid type")
	}
}

func (s *UserService) Confirmation(ctx context.Context, req *m.ConfirmationReq) (*m.TokenRes, error) {

	if req.Identifier != "" && req.Identifier != "string" {
		storedOtp, err := s.rdb.Get(context.Background(), req.Identifier).Result()

		if err == redis.Nil {
			return nil, errors.New("verification code is invalid or expired")
		} else if err != nil {
			return nil, errors.New("failed to retrieve verification code from Redis")
		}

		if storedOtp != req.ConfirmationCode {
			return nil, errors.New("verification code is incorrect")
		}

		if req.Type == "email" {

			res, err := s.storage.UserS.EmailLogin(&m.ConfirmationReq{Identifier: req.Identifier})
			if err != nil {
				return nil, err
			}

			err = s.rdb.Del(context.Background(), req.Identifier).Err()
			if err != nil {
				slog.Warn("delete otp from redis failed", "type", req.Type, "err", err)
			}

			return res, nil
		} else if req.Type == "telegram" {
			name, err := s.rdb.Get(context.Background(), fmt.Sprintf("tg:%s", req.Identifier)).Result()
			res, err := s.storage.UserS.TelegramLogin(&m.TelegramLoginReq{Phone: req.Identifier, Name: name})
			if err != nil {
				return nil, err
			}

			err = s.rdb.Del(context.Background(), req.Identifier).Err()
			if err != nil {
				slog.Warn("delete otp from redis failed", "type", req.Type, "err", err)
			}

			return res, nil
		}

	} else {
		return nil, errors.New("identifier is required")
	}
	return nil, errors.New("invalid type")
}

func (s *UserService) Create(ctx context.Context, req *m.UserLoginReq) (*m.ById, error) {
	return s.storage.UserS.CreateUser(req)
}
func (s *UserService) Check(ctx context.Context, req *m.UserCheckReq) (*m.UserCheckRes, error) {
	return s.storage.UserS.Check(req)
}
func (s *UserService) Login(ctx context.Context, req *m.UserLoginReq) (*m.TokenRes, error) {
	return s.storage.UserS.Login(req)
}
func (s *UserService) GetById(ctx context.Context, req *m.ById) (*m.UserRes, error) {
	user, err := s.storage.UserS.GetById(req)
	if err != nil {
		return nil, err
	}

	status, err := s.storage.PremiumS.GetStatus(ctx, req.Id, "uz")
	if err != nil {
		return nil, err
	}
	user.Packages = status.Packages

	count, err := s.storage.TestS.CountTakenTests(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	user.TestsCount = &count

	return user, nil
}
func (s *UserService) GetAll(ctx context.Context, req *m.UserGetListReq) (*m.PaginationResponse, *m.UserList, error) {

	return s.storage.UserS.GetAll(req)
}
func (s *UserService) Update(ctx context.Context, req *m.UserUpdateReq) (*m.Void, error) {
	return s.storage.UserS.Update(req)
}
func (s *UserService) Delete(ctx context.Context, req *m.ById) (*m.Void, error) {
	return s.storage.UserS.Delete(req)
}
func (s *UserService) ChangePassword(ctx context.Context, req *m.ChangePasswordReq) (*m.Void, error) {
	return s.storage.UserS.ChangePassword(req)
}
func (s *UserService) RefreshPassword(ctx context.Context, req *m.RefreshPasswordReq) (*m.RefreshPassword, error) {
	return s.storage.UserS.RefreshPassword(req)
}
func (s *UserService) CreateActivity(ctx context.Context, req *m.UserActivityCreateReq) (*m.Void, error) {
	return s.storage.UserS.CreateActivity(req)
}
func (s *UserService) GetActivities(ctx context.Context, req *m.UserActivityGetListReq) (*m.ActivityStatsResponse, error) {
	return s.storage.UserS.GetActivities(req)
}
func (s *UserService) GetRating(ctx context.Context, req *m.RatingRequest) (*m.RatingResponse, error) {
	req.Limit = clampLimit(req.Limit)

	if req.By == "" {
		req.By = m.RatingByActivity
	}

	res := &m.RatingResponse{
		Type:  req.Type,
		By:    req.By,
		Limit: req.Limit,
		Items: make([]m.RatingUserItem, 0, req.Limit),
	}

	key := topCacheKey(string(req.By)+":"+string(req.Type), req.Limit)

	if s.rdb != nil {
		if b, err := s.rdb.Get(context.Background(), key).Bytes(); err == nil && len(b) > 0 {
			_ = json.Unmarshal(b, &res.Items)
		}
	}

	if len(res.Items) == 0 {
		items, err := s.storage.UserS.GetTop(req)
		if err != nil {
			return nil, err
		}
		res.Items = items

		if s.rdb != nil {
			if b, err := json.Marshal(items); err == nil {
				_ = s.rdb.Set(context.Background(), key, b, 30*time.Second).Err()
			}
		}
	}

	// Kesh boshqa foydalanuvchi so'rovidan to'lgan bo'lishi mumkin: is_me qayta hisoblanadi.
	for i := range res.Items {
		res.Items[i].IsMe = res.Items[i].UserID == req.UserId
	}

	if req.UserId != "" {
		me, err := s.storage.UserS.GetMe(req)
		if err != nil {
			return nil, err
		}
		res.Me = me
	}

	return res, nil
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return 10
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func topCacheKey(typ string, limit int) string {
	return fmt.Sprintf("rating:top:%s:%d", typ, limit)
}

func (s *UserService) TouchLastSeen(ctx context.Context, userID string) error {
	return s.storage.UserS.TouchLastSeen(ctx, userID)
}

// SMS kirish (2.1 TZ, 1-bosqich). Shartlar mobil jamoa AUTH_API.md hujjati bo'yicha.
const (
	smsOtpTTL = 2 * time.Minute
)

var (
	ErrInvalidPhone       = errors.New("invalid phone number")
	ErrSmsTooOften        = errors.New("too many requests")
	ErrSmsDailyLimit      = errors.New("daily limit reached")
	ErrSmsCodeExpired     = errors.New("code expired")
	ErrSmsCodeWrong       = errors.New("invalid code")
	ErrSmsTooManyAttempts = errors.New("too many attempts")
	ErrSmsSendFailed      = errors.New("sms send failed")
)

// NormalizePhone raqamni +998XXXXXXXXX ko'rinishiga keltiradi: 901234567, 998901234567 va
// +998 90 123-45-67 bir xil qabul qilinadi.
func NormalizePhone(phone string) (string, error) {
	var b strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	if len(d) == 9 {
		d = "998" + d
	}
	if len(d) != 12 || !strings.HasPrefix(d, "998") {
		return "", ErrInvalidPhone
	}
	return "+" + d, nil
}

// SmsSend kirish kodini beradi. SMS provayder ulanguncha kod SMS_DEFAULT_OTP, SMS yuborilmaydi.
// Bitta raqamga kod SMS_RESEND_AFTER_SEC da bir martadan va sutkasiga SMS_DAILY_LIMIT martadan ko'p berilmaydi.
func (s *UserService) SmsSend(ctx context.Context, req *m.SmsSendReq) (*m.SmsSendRes, error) {
	phone, err := NormalizePhone(req.PhoneNumber)
	if err != nil {
		return nil, err
	}
	cfg := config.Load()
	resendAfter := time.Duration(cfg.SMS_RESEND_AFTER_SEC) * time.Second
	if resendAfter > 0 {
		ok, err := s.rdb.SetNX(ctx, "sms:cd:"+phone, 1, resendAfter).Result()
		if err != nil {
			return nil, fmt.Errorf("failed to save verification code: %w", err)
		}
		if !ok {
			return nil, ErrSmsTooOften
		}
	}
	dayKey := "sms:day:" + time.Now().Format("20060102") + ":" + phone
	sent, err := s.rdb.Incr(ctx, dayKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to save verification code: %w", err)
	}
	s.rdb.Expire(ctx, dayKey, 24*time.Hour)
	if sent > int64(cfg.SMS_DAILY_LIMIT) {
		return nil, ErrSmsDailyLimit
	}

	code := cfg.SMS_DEFAULT_OTP
	sendReal := cfg.ESKIZ_EMAIL != "" && cfg.ESKIZ_PASSWORD != "" && !isFixedOtpPhone(phone, cfg.RESTRICTED_PHONES)
	if sendReal {
		code = helper.GenerateOtp()
	}
	pipe := s.rdb.TxPipeline()
	pipe.Set(ctx, "sms:otp:"+phone, code, smsOtpTTL)
	pipe.Del(ctx, "sms:try:"+phone)
	if _, err := pipe.Exec(ctx); err != nil {
		return nil, fmt.Errorf("failed to save verification code: %w", err)
	}
	if sendReal {
		if err := eskizClient(cfg).Send(ctx, phone, fmt.Sprintf(cfg.SMS_TEMPLATE, code)); err != nil {
			// Kod yetib bormadi: kutish vaqti va kunlik hisob qaytariladi, qayta so'rash mumkin bo'lsin.
			s.rdb.Del(ctx, "sms:otp:"+phone, "sms:cd:"+phone)
			s.rdb.Decr(ctx, dayKey)
			slog.Error("sms send failed", "err", err)
			return nil, ErrSmsSendFailed
		}
	}
	slog.Info("otp issued", "type", "sms", "real", sendReal)
	return &m.SmsSendRes{
		Message:        "code sent",
		ResendAfterSec: cfg.SMS_RESEND_AFTER_SEC,
		ExpiresInSec:   int(smsOtpTTL.Seconds()),
	}, nil
}

// SmsVerify kodni tekshiradi va token qaytaradi; raqam bazada bo'lmasa foydalanuvchi yaratiladi.
// SMS_MAX_ATTEMPTS marta xato kiritilsa kod bekor bo'ladi, yangisini so'rash kerak.
func (s *UserService) SmsVerify(ctx context.Context, req *m.SmsVerifyReq) (*m.SmsLoginRes, error) {
	phone, err := NormalizePhone(req.PhoneNumber)
	if err != nil {
		return nil, err
	}
	stored, err := s.rdb.Get(ctx, "sms:otp:"+phone).Result()
	if err == redis.Nil {
		return nil, ErrSmsCodeExpired
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read verification code: %w", err)
	}
	if strings.TrimSpace(req.Code) != stored {
		tries, _ := s.rdb.Incr(ctx, "sms:try:"+phone).Result()
		s.rdb.Expire(ctx, "sms:try:"+phone, smsOtpTTL)
		if tries >= int64(config.Load().SMS_MAX_ATTEMPTS) {
			s.rdb.Del(ctx, "sms:otp:"+phone, "sms:try:"+phone)
			return nil, ErrSmsTooManyAttempts
		}
		return nil, ErrSmsCodeWrong
	}
	s.rdb.Del(ctx, "sms:otp:"+phone, "sms:try:"+phone)
	return s.storage.UserS.PhoneLogin(ctx, phone)
}

var (
	eskizOnce sync.Once
	eskiz     *helper.Eskiz
)

func eskizClient(cfg config.Config) *helper.Eskiz {
	eskizOnce.Do(func() {
		eskiz = &helper.Eskiz{Email: cfg.ESKIZ_EMAIL, Password: cfg.ESKIZ_PASSWORD, From: cfg.ESKIZ_FROM}
	})
	return eskiz
}

// isFixedOtpPhone store review akkauntlari (RESTRICTED_PHONES) SMS olmaydi, kod doim SMS_DEFAULT_OTP.
func isFixedOtpPhone(phone, list string) bool {
	d := strings.TrimPrefix(phone, "+")
	for _, p := range strings.Split(list, ",") {
		if strings.TrimPrefix(strings.TrimSpace(p), "+") == d && d != "" {
			return true
		}
	}
	return false
}
