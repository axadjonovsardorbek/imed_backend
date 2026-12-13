package models

type TelegramLoginReq struct {
	Phone string `json:"phone"`
	Name  string `json:"name"`
}

type SendConfirmationCodeReq struct {
	Identifier string `json:"identifier"`
	Type       string `json:"type"` // "email" or "telegram"
}

type ConfirmationReq struct {
	Identifier       string `json:"identifier"`
	ConfirmationCode string `json:"confirmation_code"`
	Type             string `json:"type"` // "email" or "telegram"
}

// SmsSendReq telefon orqali kirish/ro'yxatdan o'tish, 1-qadam: kod so'rash
// (POST /mobile/auth/user/otp/send, type "sms").
type SmsSendReq struct {
	PhoneNumber string
}

type SmsSendRes struct {
	Message        string `json:"message"`
	ResendAfterSec int    `json:"resend_after_sec"`
	ExpiresInSec   int    `json:"expires_in_sec"`
}

// SmsVerifyReq 2-qadam: raqam va kelgan kod (POST /mobile/auth/user/otp/confirm, type "sms").
type SmsVerifyReq struct {
	PhoneNumber string
	Code        string
}

// SmsLoginRes token va profil holati. is_new_user (= has_full_name emas) true bo'lsa
// ilova "Keling, tanishamiz" ekranini ochadi; ism kiritmay chiqib ketgan foydalanuvchida ham true.
type SmsLoginRes struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Id           string `json:"id"`
	Role         string `json:"role"`
	IsNewUser    bool   `json:"is_new_user"`
	HasFullName  bool   `json:"has_full_name"`
	// Restored 30 kun ichida o'chirilgan hisob shu kirishda tiklangan bo'lsa true.
	Restored bool `json:"restored"`
}

type UserCheckReq struct {
	Identifier string `json:"identifier"`
}

type UserCheckRes struct {
	HasAccount bool `json:"has_account"`
}

type UserLoginReq struct {
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password"`
	Name        string `json:"name"`
}

type UserRes struct {
	Id           string  `json:"id"`
	Name         *string `json:"name"`
	Surname      *string `json:"surname"`
	PhoneNumber  *string `json:"phone_number"`
	Email        *string `json:"email"`
	FCMToken     *string `json:"fcm_token"`
	ImageUrl     *string `json:"image_url"`
	Language     *string `json:"language"`
	CreatedAt    *string `json:"created_at"`
	UpdatedAt    *string `json:"updated_at"`
	FirstLoginAt *string `json:"first_login_at"`
	LastSeenAt   *string `json:"last_seen_at"`
	IsUstoz      bool    `json:"is_ustoz"`
	IsPremium    bool    `json:"is_premium"`
	PremiumUntil *string `json:"premium_until"`
	// Points o'tilgan mavzular uchun to'plangan ball (har mavzu +10).
	Points int `json:"points"`
	// Packages va TestsCount faqat bitta foydalanuvchi so'ralganda to'ldiriladi (T-15).
	Packages   []PackageStatus `json:"packages,omitempty"`
	TestsCount *int            `json:"tests_count,omitempty"`
}

// InactiveUser 24 soatdan beri kirmagan va eslatma olmagan foydalanuvchi (T-05).
type InactiveUser struct {
	Id       string
	FCMToken string
	Language string
}

type UserUpdateReq struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Surname     string `json:"surname"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
	ImageUrl    string `json:"image_url"`
	FCMToken    string `json:"fcm_token"`
	Language    string `json:"language"`
}

type UserUpdateBody struct {
	Name        string `json:"name"`
	Surname     string `json:"surname"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
	ImageUrl    string `json:"image_url"`
	FCMToken    string `json:"fcm_token"`
	Language    string `json:"language"`
}

type UserGetListReq struct {
	Filter      Pagination `json:"filter"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	PhoneNumber string     `json:"phone_number"`
}

type UserList struct {
	Users []UserRes `json:"users"`
	Count int       `json:"count"`
}

// DeleteProfileRes hisob o'chirilgach qaytadi: restore_until gacha shu raqam bilan kirilsa hisob tiklanadi.
type DeleteProfileRes struct {
	Message      string `json:"message" example:"profile deleted successfully"`
	RestoreUntil string `json:"restore_until" example:"2027-01-10T12:00:00+05:00"`
	RestoreDays  int    `json:"restore_days" example:"30"`
}
