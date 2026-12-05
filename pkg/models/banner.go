package models

import "encoding/json"

// BannerBackground: {"type":"gradient","colors":[...],"angle":120} yoki {"type":"image","image_url":"..."}.
type BannerBackground struct {
	Type     string   `json:"type"`
	Colors   []string `json:"colors,omitempty"`
	Angle    *int     `json:"angle,omitempty"`
	ImageUrl string   `json:"image_url,omitempty"`
}

// BannerTarget: bosilganda ilova qayerga o'tadi (BANNER_API.md).
// type: course | lesson | subject | page | premium | url | none.
type BannerTarget struct {
	Type string `json:"type"`
	Id   string `json:"id,omitempty"`
	Page string `json:"page,omitempty"`
	Url  string `json:"url,omitempty"`
}

type BannerCreateReq struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageUrl    string `json:"image_url"`
	LinkUrl     string `json:"link_url"`
	OrderNum    int    `json:"order_num"`
	BannerExtra
}

// BannerExtra yangi maydonlar, DB ga JSON ko'rinishida yoziladi.
// Update da nil bo'lsa eski qiymat saqlanadi; starts_at/ends_at uchun "" muddatni olib tashlaydi.
type BannerExtra struct {
	Label      *string `json:"label"`
	CtaText    *string `json:"cta_text"`
	Background *string `json:"background"`
	ArtworkUrl *string `json:"artwork_url"`
	Target     *string `json:"target"`
	IsActive   *bool   `json:"is_active"`
	StartsAt   *string `json:"starts_at"`
	EndsAt     *string `json:"ends_at"`
}

type BannerCreateBody struct {
	Title       map[string]string `json:"title"`
	Description map[string]string `json:"description"`
	ImageUrl    map[string]string `json:"image_url"`
	LinkUrl     string            `json:"link_url"`
	OrderNum    int               `json:"order_num"`
	BannerExtraBody
}

// BannerExtraBody admin formasidan keladigan yangi maydonlar.
type BannerExtraBody struct {
	Label      map[string]string `json:"label"`
	CtaText    map[string]string `json:"cta_text"`
	Background *BannerBackground `json:"background"`
	ArtworkUrl *string           `json:"artwork_url"`
	Target     *BannerTarget     `json:"target"`
	IsActive   *bool             `json:"is_active"`
	StartsAt   *string           `json:"starts_at" example:"2026-12-01T00:00:00+05:00"`
	EndsAt     *string           `json:"ends_at" example:"2026-12-31T23:59:59+05:00"`
}

type BannerRes struct {
	Id          *string           `json:"id"`
	Title       map[string]string `json:"title"`
	Description map[string]string `json:"description"`
	ImageUrl    map[string]string `json:"image_url"`
	LinkUrl     *string           `json:"link_url"`
	OrderNum    *int              `json:"order_num"`
	Label       map[string]string `json:"label"`
	CtaText     map[string]string `json:"cta_text"`
	Background  *BannerBackground `json:"background"`
	ArtworkUrl  *string           `json:"artwork_url"`
	Target      *BannerTarget     `json:"target"`
	IsActive    bool              `json:"is_active"`
	StartsAt    *string           `json:"starts_at"`
	EndsAt      *string           `json:"ends_at"`
	CreatedAt   *string           `json:"created_at"`
	UpdatedAt   *string           `json:"updated_at"`
}

type BannerList struct {
	Banners []*BannerRes `json:"banners"`
	Count   int          `json:"count"`
}

type BannerGetListReq struct {
	Title  string     `json:"title"`
	Filter Pagination `json:"filter"`
}

type BannerUpdateBody struct {
	Title       map[string]string `json:"title"`
	Description map[string]string `json:"description"`
	ImageUrl    map[string]string `json:"image_url"`
	LinkUrl     string            `json:"link_url"`
	OrderNum    int               `json:"order_num"`
	BannerExtraBody
}

type BannerUpdateReq struct {
	Id          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageUrl    string `json:"image_url"`
	LinkUrl     string `json:"link_url"`
	OrderNum    int    `json:"order_num"`
	BannerExtra
}

type BannerMobileRes struct {
	Id          *string           `json:"id"`
	Label       *string           `json:"label"`
	Title       *string           `json:"title"`
	CtaText     *string           `json:"cta_text"`
	Background  *BannerBackground `json:"background"`
	ArtworkUrl  *string           `json:"artwork_url"`
	Target      *BannerTarget     `json:"target"`
	OrderNum    *int              `json:"order_num"`
	Description *string           `json:"description"`
	ImageUrl    *string           `json:"image_url"`
	LinkUrl     *string           `json:"link_url"`
	CreatedAt   *string           `json:"created_at"`
	UpdatedAt   *string           `json:"updated_at"`
}

type BannerMobileList struct {
	Banners []*BannerMobileRes `json:"banners"`
	Count   int                `json:"count"`
}

type BannerGetListMobileReq struct {
	Language string `json:"language"`
}

// UnmarshalIfSet bo'sh bo'lmagan JSON ni dst ga yozadi.
func UnmarshalIfSet(b []byte, dst any) {
	if len(b) > 0 && string(b) != "null" {
		_ = json.Unmarshal(b, dst)
	}
}
