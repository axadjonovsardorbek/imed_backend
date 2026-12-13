package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	m "imed/pkg/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/exp/slog"
)

// Create godoc
// @Summary Create a new banner
// @Description Create a new banner with the provided details
// @Tags banner
// @Accept  json
// @Produce  json
// @Param banner body models.BannerCreateBody true "Banner Details"
// @Success 200 {object} string
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Security BearerAuth
// @Router /web/banner [post]
func (h *Handler) CreateBanner(c *gin.Context) {
	req := m.BannerCreateReq{}
	body := m.BannerCreateBody{}
	err := c.BindJSON(&body)
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		slog.Error("Error binding request body: ", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	titleJson, err := json.Marshal(body.Title)
	if err != nil {
		c.JSON(409, gin.H{"message": "failed to serialize title"})
		slog.Error("Error serializing title: ", err)
		smssender(c, err, http.StatusConflict)
		return
	}

	descriptionJson, err := json.Marshal(body.Description)
	if err != nil {
		c.JSON(409, gin.H{"message": "failed to serialize description"})
		slog.Error("Error serializing description: ", err)
		smssender(c, err, http.StatusConflict)
		return
	}
	imageurlJson, err := json.Marshal(body.ImageUrl)
	if err != nil {
		c.JSON(409, gin.H{"message": "failed to serialize image"})
		slog.Error("Error serializing image: ", err)
		smssender(c, err, http.StatusConflict)
		return
	}

	req.Title = string(titleJson)
	req.Description = string(descriptionJson)
	req.ImageUrl = string(imageurlJson)
	req.LinkUrl = body.LinkUrl
	req.OrderNum = body.OrderNum
	if req.BannerExtra, err = bannerExtra(body.BannerExtraBody, body.LinkUrl, true); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}

	slog.Info("Create banner", "Banner", req)
	res, err := h.Clients.Banner.Create(context.Background(), &req)
	slog.Info("Create banner response", "Banner", res)
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		slog.Error("Error creating banner: ", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	slog.Info("Banner created successfully")
	c.JSON(200, gin.H{
		"message": "banner created successfully",
		"Id":      res.Id,
	})
}

// GetById godoc
// @Summary Get banner by ID
// @Description Get a banner by their ID
// @Tags banner
// @Accept  json
// @Produce  json
// @Param id path string false "Banner ID"
// @Success 200 {object} models.BannerRes
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Security BearerAuth
// @Router /web/banner/{id} [get]
func (h *Handler) GetByIdBanner(c *gin.Context) {
	id := c.Param("id")

	slog.Info("Get banner with id", id)
	res, err := h.Clients.Banner.GetById(context.Background(), &m.ById{Id: id})
	slog.Info("Banner details", res)

	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		slog.Error("Error getting banner by ID: ", err.Error())
		smssender(c, err, http.StatusBadRequest)
		return
	}

	slog.Info("Banner retrieved successfully")
	c.JSON(200, res)
}

// GetAllBanners godoc
// @Summary Get all banner
// @Description Get all banner with optional filtering
// @Tags banner
// @Accept  json
// @Produce  json
// @Param title query string false "Title"
// @Param limit query int false "Limit"
// @Param page query int false "Page"
// @Success 200 {object} models.BannerList
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Security BearerAuth
// @Router /web/banner [get]
func (h *Handler) GetAllBanners(c *gin.Context) {
	title := c.Query("title")
	limit := c.Query("limit")
	page := c.Query("page")

	pagination := m.ParsePagination(limit, page)

	req := &m.BannerGetListReq{
		Title:  title,
		Filter: pagination,
	}

	slog.Info("Get all banner with filtes", req)
	data, err := h.Clients.Banner.GetAll(context.Background(), req)
	slog.Info("All banner", data)

	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		slog.Error("Error getting banner: ", err.Error())
		smssender(c, err, http.StatusBadRequest)
		return
	}

	slog.Info("Banners retrieved successfully")
	c.JSON(200, data)
}

// Update godoc
// @Summary Update banner
// @Description Update banner
// @Tags banner
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string false "Banner ID"
// @Param credentials body models.BannerUpdateBody true "Banner update credentials"
// @Success 200 {object} string "Banner updated"
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /web/banner/{id}/update [put]
func (h *Handler) UpdateBanner(c *gin.Context) {
	var req m.BannerUpdateReq
	var body m.BannerUpdateBody

	id := c.Param("id")

	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error binding request body", err.Error())
		smssender(c, err, http.StatusBadRequest)
		return
	}

	titleJson, err := json.Marshal(body.Title)
	if err != nil {
		c.JSON(409, gin.H{"message": "failed to serialize title"})
		slog.Error("Error serializing title: ", err)
		smssender(c, err, http.StatusConflict)
		return
	}

	descriptionJson, err := json.Marshal(body.Description)
	if err != nil {
		c.JSON(409, gin.H{"message": "failed to serialize description"})
		slog.Error("Error serializing description: ", err)
		smssender(c, err, http.StatusConflict)
		return
	}
	imageurlJson, err := json.Marshal(body.ImageUrl)
	if err != nil {
		c.JSON(409, gin.H{"message": "failed to serialize image"})
		slog.Error("Error serializing image: ", err)
		smssender(c, err, http.StatusConflict)
		return
	}

	req.Id = id
	req.Title = string(titleJson)
	req.Description = string(descriptionJson)
	req.ImageUrl = string(imageurlJson)
	req.LinkUrl = body.LinkUrl
	req.OrderNum = body.OrderNum
	if req.BannerExtra, err = bannerExtra(body.BannerExtraBody, body.LinkUrl, false); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}

	slog.Info("Update Banner", req)
	_, err = h.Clients.Banner.Update(context.Background(), &req)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error updating Banner: ", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "banner updated"})
}

// Delete godoc
// @Summary Delete banner
// @Description Delete banner
// @Tags banner
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Id"
// @Success 200 {object} string "Banner deleted"
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /web/banner/{id}/delete [delete]
func (h *Handler) DeleteBanner(c *gin.Context) {
	var req m.ById

	id := c.Param("id")

	req.Id = id

	slog.Info("Banner delete with id", req)
	_, err := h.Clients.Banner.Delete(context.Background(), &req)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error deleting banner", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "banner deleted successfully"})
}

// GetById godoc
// @Summary Get banner by ID
// @Description Get a banner by their ID
// @Tags banner
// @Accept  json
// @Produce  json
// @Param id path string false "Banner ID"
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.BannerMobileRes
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Security BearerAuth
// @Router /mobile/banner/{id} [get]
func (h *Handler) GetByIdMobileBanner(c *gin.Context) {
	id := c.Param("id")

	lang := getLanguage(c)

	slog.Info("Get banner with id", id)
	res, err := h.Clients.Banner.GetByIdMobile(context.Background(), &m.ByIdMobile{Id: id, Language: lang})
	slog.Info("Banner details", res)

	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		slog.Error("Error getting banner by ID: ", err.Error())
		smssender(c, err, http.StatusBadRequest)
		return
	}

	slog.Info("Banner retrieved successfully")
	c.JSON(200, res)
}

// GetAllBanners godoc
// @Summary Get all banner
// @Description Get all banner with optional filtering
// @Tags banner
// @Accept  json
// @Produce  json
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.BannerMobileList
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Security BearerAuth
// @Router /mobile/banner [get]
func (h *Handler) GetAllMobileBanners(c *gin.Context) {
	if h.isRestricted(c) {
		c.JSON(200, m.PaginationResponse{Data: []interface{}{}})
		return
	}
	lang := getLanguage(c)

	req := &m.BannerGetListMobileReq{
		Language: lang,
	}

	slog.Info("Get all banner with filtes", req)
	data, err := h.Clients.Banner.GetAllMobile(context.Background(), req)
	slog.Info("All banner", data)

	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		slog.Error("Error getting banner: ", err.Error())
		smssender(c, err, http.StatusBadRequest)
		return
	}

	slog.Info("Banners retrieved successfully")
	c.JSON(200, data)
}

var bannerPages = map[string]bool{
	"home": true, "my_courses": true, "rating": true, "subjects": true,
	"free_courses": true, "notifications": true, "profile": true,
}

var hexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}([0-9A-Fa-f]{2})?$`)

// bannerExtra BANNER_API.md dagi yangi maydonlarni tekshiradi va DB uchun JSON ga aylantiradi.
// Target berilmasa eski link_url dan olinadi (eski admin panel uchun): bor bo'lsa url, bo'lmasa none.
// isCreate=false bo'lsa berilmagan maydonlar nil qoladi va eski qiymat saqlanadi.
func bannerExtra(b m.BannerExtraBody, linkUrl string, isCreate bool) (m.BannerExtra, error) {
	res := m.BannerExtra{IsActive: b.IsActive, ArtworkUrl: b.ArtworkUrl, StartsAt: b.StartsAt, EndsAt: b.EndsAt}

	toJSON := func(v any) *string {
		bs, _ := json.Marshal(v)
		s := string(bs)
		return &s
	}
	if b.Label != nil {
		res.Label = toJSON(b.Label)
	}
	if b.CtaText != nil {
		res.CtaText = toJSON(b.CtaText)
	}

	if bg := b.Background; bg != nil {
		switch bg.Type {
		case "gradient":
			if len(bg.Colors) < 2 || len(bg.Colors) > 3 {
				return res, fmt.Errorf("background.colors must have 2 or 3 colors")
			}
			for _, c := range bg.Colors {
				if !hexColor.MatchString(c) {
					return res, fmt.Errorf("invalid background color: %s", c)
				}
			}
			if bg.Angle == nil {
				a := 120
				bg.Angle = &a
			}
			bg.ImageUrl = ""
		case "image":
			if bg.ImageUrl == "" {
				return res, fmt.Errorf("background.image_url is required")
			}
			bg.Colors, bg.Angle = nil, nil
		default:
			return res, fmt.Errorf("background.type must be 'gradient' or 'image'")
		}
		res.Background = toJSON(bg)
	}

	t := b.Target
	if t == nil && (isCreate || linkUrl != "") {
		t = &m.BannerTarget{Type: "none"}
		if linkUrl != "" && linkUrl != "string" {
			t = &m.BannerTarget{Type: "url", Url: linkUrl}
		}
	}
	if t != nil {
		clean := m.BannerTarget{Type: t.Type}
		switch t.Type {
		case "course", "lesson", "subject":
			if _, err := uuid.Parse(t.Id); err != nil {
				return res, fmt.Errorf("target.id is required for type %s", t.Type)
			}
			clean.Id = t.Id
		case "premium":
			if t.Id != "" {
				if _, err := uuid.Parse(t.Id); err != nil {
					return res, fmt.Errorf("invalid target.id")
				}
				clean.Id = t.Id
			}
		case "page":
			if !bannerPages[t.Page] {
				return res, fmt.Errorf("invalid target.page: %s", t.Page)
			}
			clean.Page = t.Page
		case "url":
			if !strings.HasPrefix(t.Url, "http://") && !strings.HasPrefix(t.Url, "https://") && !strings.HasPrefix(t.Url, "tg://") {
				return res, fmt.Errorf("invalid target.url")
			}
			clean.Url = t.Url
		case "none":
		default:
			return res, fmt.Errorf("invalid target.type: %s", t.Type)
		}
		res.Target = toJSON(clean)
	}

	for _, ts := range []*string{b.StartsAt, b.EndsAt} {
		if ts != nil && *ts != "" {
			if _, err := time.Parse(time.RFC3339, *ts); err != nil {
				return res, fmt.Errorf("starts_at/ends_at must be RFC3339, e.g. 2026-12-01T00:00:00+05:00")
			}
		}
	}
	return res, nil
}
