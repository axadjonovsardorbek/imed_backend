package models

const (
	OrderTypeCourse  = "course"
	OrderTypePremium = "premium"
)

// Premium paketlari (T-11, T-12). Fan (subject) shulardan biriga tegishli bo'ladi.
const (
	PackageFundamental = "fundamental"
	PackagePreclinical = "preclinical"
	PackageClinical    = "clinical"
	// PackageAll paketlarga bo'linishdan oldingi umumiy premium, faqat eski obunalarda uchraydi.
	PackageAll = "all"
)

var PremiumPackages = []string{PackageFundamental, PackagePreclinical, PackageClinical}

func IsPremiumPackage(p string) bool {
	for _, v := range PremiumPackages {
		if v == p {
			return true
		}
	}
	return false
}

type PremiumSettings struct {
	Package        string `json:"package"`
	Price          int    `json:"price"`
	DurationMonths int    `json:"duration_months"`
}

type PremiumOrderBody struct {
	// Module modul obunasi: fundamental | preclinical | clinical | all. Berilsa subject_id e'tiborga olinmaydi.
	Module      string `json:"module"`
	SubjectId   string `json:"subject_id"`
	Package     string `json:"package"` // eski usul, subject_id bo'lmasa shu paketdagi fan olinadi
	PromoCodeId string `json:"promocode_id"`
}

type PremiumOrderReq struct {
	UserId      string
	Module      string
	SubjectId   string
	Package     string
	PromoCodeId string
}

// PackageStatus bitta premium fan (modul) bo'yicha obuna holati.
type PackageStatus struct {
	SubjectId string  `json:"subject_id"`
	Name      *string `json:"name"`
	Package   *string `json:"package"`
	IsActive  bool    `json:"is_active"`
	Until     *string `json:"until"`
}

// AccessStatus foydalanuvchining premium va ustoz holati (T-12, T-15, T-16).
// is_premium va premium_until istalgan premium fan bo'yicha; fanma-fan holat packages ichida.
type AccessStatus struct {
	IsPremium    bool            `json:"is_premium"`
	PremiumUntil *string         `json:"premium_until"`
	IsUstoz      bool            `json:"is_ustoz"`
	Packages     []PackageStatus `json:"packages"`
}

// PremiumPackageInfo Premium ekranidagi bitta modul kartochkasi: fan, ichidagi kurslar, narx va holat.
type PremiumPackageInfo struct {
	SubjectId      string   `json:"subject_id"`
	Name           *string  `json:"name"`
	ImageUrl       *string  `json:"image_url"`
	Package        *string  `json:"package"`
	Courses        []string `json:"courses"`
	Price          int      `json:"price"`
	DurationMonths int      `json:"duration_months"`
	IsActive       bool     `json:"is_active"`
	Until          *string  `json:"until"`
}

type PremiumInfoRes struct {
	IsPremium    bool                 `json:"is_premium"`
	PremiumUntil *string              `json:"premium_until"`
	IsUstoz      bool                 `json:"is_ustoz"`
	Packages     []PremiumPackageInfo `json:"packages"`
	// Modules narxi belgilangan modullar (bir nechta fan bitta obunada).
	Modules []PremiumModuleInfo `json:"modules"`
}

type UstozBody struct {
	IsUstoz bool `json:"is_ustoz"`
}

type UstozReq struct {
	UserId  string
	IsUstoz bool
}

type PremiumVisibilityRes struct {
	ShowPremium bool   `json:"show_premium"`
	Country     string `json:"country" example:"UZ"`
	Reason      string `json:"reason" example:"ok"`
}

const (
	VisibilityOK                 = "ok"
	VisibilityRestricted         = "restricted"
	VisibilityForeignIP          = "foreign_ip"
	VisibilityRecentForeignLogin = "recent_foreign_login"
	// VisibilityInsufficientHistory hozir qaytmaydi: kirishlar 3 tadan kam bo'lsa borlari tekshiriladi.
	VisibilityInsufficientHistory = "insufficient_history"
)

// Modul obunasi (TZ 2.1, 3-bosqich): bitta to'lov bilan paketdagi barcha fanlar ochiladi.
// "all" — barcha fanlar bitta obunada. To'lov Click orqali, muddat tugagach qayta to'lanadi.
const ModuleAll = PackageAll

var ModulePackages = []string{PackageFundamental, PackagePreclinical, PackageClinical, ModuleAll}

func IsModulePackage(p string) bool {
	for _, v := range ModulePackages {
		if v == p {
			return true
		}
	}
	return false
}

// ModuleSettings admin belgilaydigan modul narxi. Price 0 bo'lsa modul sotuvda ko'rinmaydi.
type ModuleSettings struct {
	Module         string `json:"module" example:"fundamental"`
	Price          int    `json:"price" example:"110000"`
	DurationMonths int    `json:"duration_months" example:"1"`
}

// PremiumModuleInfo Premium ekranidagi modul kartochkasi.
type PremiumModuleInfo struct {
	Module         string   `json:"module" example:"fundamental"`
	SubjectsCount  int      `json:"subjects_count" example:"6"`
	Subjects       []string `json:"subjects"`
	Price          int      `json:"price" example:"110000"`
	DurationMonths int      `json:"duration_months" example:"1"`
	IsActive       bool     `json:"is_active"`
	Until          *string  `json:"until"`
}

// PremiumForCourseRes kurs qaysi premium paketga (fanga) kiradi. Kurs hech qaysi paketga
// kirmasa SubjectId null, qolgan maydonlar yuborilmaydi.
type PremiumForCourseRes struct {
	CourseId  string  `json:"course_id"`
	SubjectId *string `json:"subject_id"`
	Name      *string `json:"name,omitempty"`
	Price     *int    `json:"price,omitempty"`
	IsActive  *bool   `json:"is_active,omitempty"`
}

// SubscriptionPayment obunaga olib kelgan to'langan buyurtma. Module modul obunasi
// (fundamental | preclinical | clinical | all) bo'lsa beriladi, fanning o'zi uchun bo'sh.
type SubscriptionPayment struct {
	Id     string  `json:"id"`
	PaidAt *string `json:"paid_at"`
	Amount float64 `json:"amount"`
	Months int     `json:"months"`
	Status string  `json:"status"`
	Module *string `json:"module,omitempty"`
}

// SubscriptionRes bitta premium fan bo'yicha obuna tafsiloti (GET /mobile/premium/subscription).
type SubscriptionRes struct {
	SubjectId      string                `json:"subject_id"`
	Name           *string               `json:"name"`
	IsActive       bool                  `json:"is_active"`
	IsUstoz        bool                  `json:"is_ustoz"`
	StartedAt      *string               `json:"started_at"`
	Until          *string               `json:"until"`
	DaysLeft       int                   `json:"days_left"`
	DurationMonths int                   `json:"duration_months"`
	RenewPrice     int                   `json:"renew_price"`
	CanRenew       bool                  `json:"can_renew"`
	Payments       []SubscriptionPayment `json:"payments"`
}
