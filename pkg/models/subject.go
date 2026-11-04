package models

type SubjectCreateReq struct {
	Name     string `json:"name"`
	ImageUrl string `json:"image_url"`
	OrderNum int    `json:"order_num"`
	Package  string `json:"package"`

	PremiumPrice          int `json:"premium_price"`
	PremiumDurationMonths int `json:"premium_duration_months"`
}

type SubjectCreateBody struct {
	Name     map[string]string `json:"name"`
	ImageUrl string            `json:"image_url"`
	OrderNum int               `json:"order_num"`
	Package  string            `json:"package"` // fundamental, preclinical, clinical yoki bo'sh

	PremiumPrice          int `json:"premium_price"`           // 0 dan katta bo'lsa fan premium modul
	PremiumDurationMonths int `json:"premium_duration_months"` // bo'sh bo'lsa 1 oy
}

type SubjectRes struct {
	Id       *string           `json:"id"`
	Name     map[string]string `json:"name"`
	ImageUrl *string           `json:"image_url"`
	OrderNum *int              `json:"order_num"`
	Package  *string           `json:"package"`

	PremiumPrice          *int `json:"premium_price"`
	PremiumDurationMonths *int `json:"premium_duration_months"`

	TotalCourses *int    `json:"total_courses"`
	CreatedAt    *string `json:"created_at"`
	UpdatedAt    *string `json:"updated_at"`
}

type SubjectList struct {
	Subjects []*SubjectRes `json:"subjects"`
	Count    int           `json:"count"`
}

type SubjectGetListReq struct {
	Name   string     `json:"name"`
	Filter Pagination `json:"filter"`
}

type SubjectUpdateBody struct {
	Name     map[string]string `json:"name"`
	ImageUrl string            `json:"image_url"`
	OrderNum int               `json:"order_num"`
	Package  string            `json:"package"` // fundamental, preclinical, clinical yoki bo'sh

	// Yuborilmasa eski qiymat qoladi.
	PremiumPrice          *int `json:"premium_price"`           // 0 dan katta bo'lsa fan premium modul
	PremiumDurationMonths *int `json:"premium_duration_months"` // 0 dan katta bo'lishi kerak
}

type SubjectUpdateReq struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	ImageUrl string `json:"image_url"`
	OrderNum int    `json:"order_num"`
	Package  string `json:"package"`

	PremiumPrice          *int `json:"premium_price"`
	PremiumDurationMonths *int `json:"premium_duration_months"`
}

type SubjectMobileRes struct {
	Id       *string `json:"id"`
	Name     *string `json:"name"`
	ImageUrl *string `json:"image_url"`
	OrderNum *int    `json:"order_num"`
	Package  *string `json:"package"`

	PremiumPrice          *int `json:"premium_price"`
	PremiumDurationMonths *int `json:"premium_duration_months"`

	TotalCourses *int    `json:"total_courses"`
	CreatedAt    *string `json:"created_at"`
	UpdatedAt    *string `json:"updated_at"`
}

type SubjectMobileList struct {
	Subjects []*SubjectMobileRes `json:"subjects"`
	Count    int                 `json:"count"`
}

type SubjectGetListMobileReq struct {
	Name     string `json:"name"`
	Language string `json:"language"`
}
