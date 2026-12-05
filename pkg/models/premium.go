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
	SubjectId   string `json:"subject_id"`
	Package     string `json:"package"` // eski usul, subject_id bo'lmasa shu paketdagi fan olinadi
	PromoCodeId string `json:"promocode_id"`
}

type PremiumOrderReq struct {
	UserId      string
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
	VisibilityForeignIP          = "foreign_ip"
	VisibilityRecentForeignLogin = "recent_foreign_login"
	// VisibilityInsufficientHistory hozir qaytmaydi: kirishlar 3 tadan kam bo'lsa borlari tekshiriladi.
	VisibilityInsufficientHistory = "insufficient_history"
)
