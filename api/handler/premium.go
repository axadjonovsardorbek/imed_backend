package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"

	m "imed/pkg/models"
	"imed/storage/postgres"

	"github.com/gin-gonic/gin"
	"golang.org/x/exp/slog"
)

// GetPremiumSettings godoc
// @Summary Get price and duration of every premium package (deprecated: set premium_price on subject)
// @Tags premium
// @Produce json
// @Success 200 {array} models.PremiumSettings
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /web/premium/settings [get]
func (h *Handler) GetPremiumSettings(c *gin.Context) {
	res, err := h.Clients.Premium.ListSettings(context.Background())
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		smssender(c, err, http.StatusBadRequest)
		return
	}
	c.JSON(200, res)
}

// UpdatePremiumSettings godoc
// @Summary Update price and duration of one premium package
// @Description Deprecated: set premium_price on subject instead. Also writes the price to every subject of this package
// @Tags premium
// @Accept json
// @Produce json
// @Param settings body models.PremiumSettings true "Premium settings"
// @Success 200 {object} string
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /web/premium/settings [put]
func (h *Handler) UpdatePremiumSettings(c *gin.Context) {
	body := m.PremiumSettings{}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}
	if _, err := h.Clients.Premium.UpdateSettings(context.Background(), &body); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "premium settings updated successfully"})
}

// SetUserUstoz godoc
// @Summary Grant or revoke "Ustoz" title
// @Description Ustoz gets permanent access to all courses
// @Tags user
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param body body models.UstozBody true "Ustoz flag"
// @Success 200 {object} string
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /web/user/{id}/ustoz [put]
func (h *Handler) SetUserUstoz(c *gin.Context) {
	body := m.UstozBody{}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}
	if _, err := h.Clients.Premium.SetUstoz(context.Background(), &m.UstozReq{UserId: c.Param("id"), IsUstoz: body.IsUstoz}); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		smssender(c, err, http.StatusBadRequest)
		return
	}
	c.JSON(200, gin.H{"message": "ustoz updated successfully"})
}

// GetPremiumInfo godoc
// @Summary Premium modules (subjects with premium price) and current user status
// @Description packages: every subject whose premium_price > 0, with its courses, price and is_active/until for the user
// @Tags premium
// @Produce json
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.PremiumInfoRes
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /mobile/premium [get]
func (h *Handler) GetPremiumInfo(c *gin.Context) {
	userId := claimData(c, "user_id")
	if userId == "" {
		return
	}
	res, err := h.Clients.Premium.GetInfo(context.Background(), userId, getLanguage(c))
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		smssender(c, err, http.StatusBadRequest)
		return
	}
	c.JSON(200, res)
}

// CreatePremiumOrder godoc
// @Summary Buy premium of one subject (module) via Click
// @Description subject_id: premium subject from GET /mobile/premium. Old field package is still accepted. Paying again extends the active subscription of that subject
// @Tags premium
// @Accept json
// @Produce json
// @Param body body models.PremiumOrderBody true "Package and optional promocode"
// @Success 200 {object} string
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /mobile/premium/order [post]
func (h *Handler) CreatePremiumOrder(c *gin.Context) {
	userId := claimData(c, "user_id")
	if userId == "" {
		return
	}
	body := m.PremiumOrderBody{}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}

	res, err := h.Clients.Premium.CreateOrder(context.Background(), &m.PremiumOrderReq{UserId: userId, SubjectId: body.SubjectId, Package: body.Package, PromoCodeId: body.PromoCodeId})
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		if !errors.Is(err, postgres.ErrPremiumNotConfigured) && !errors.Is(err, postgres.ErrInvalidPackage) && !errors.Is(err, postgres.ErrInvalidSubject) {
			slog.Error("Error creating premium order: ", err)
			smssender(c, err, http.StatusBadRequest)
		}
		return
	}

	c.JSON(200, gin.H{
		"message":  "order created successfully",
		"order_id": res.Id,
		"url":      res.Url,
	})
}

// requestCountry so'rov IP'sining davlati. Server Cloudflare ortida, u har so'rovga
// CF-IPCountry qo'yadi (ISO-3166 alpha-2; XX noma'lum, T1 Tor).
func requestCountry(c *gin.Context) string {
	return strings.ToUpper(strings.TrimSpace(c.GetHeader("CF-IPCountry")))
}

func requestIP(c *gin.Context) string {
	if ip := strings.TrimSpace(c.GetHeader("CF-Connecting-IP")); ip != "" {
		return ip
	}
	return c.ClientIP()
}

// recordLogin otp/confirm muvaffaqiyatli bo'lganda kirishni yozadi. Xato kirishni buzmaydi.
func (h *Handler) recordLogin(c *gin.Context, userId string) {
	if userId == "" {
		return
	}
	if err := h.Clients.Premium.RecordLogin(context.Background(), userId, requestIP(c), requestCountry(c)); err != nil {
		slog.Error("record login failed", "err", err)
	}
}

// GetPremiumVisibility godoc
// @Summary Should the app show premium offers to this user
// @Description show_premium is true only when the request comes from UZ and the last 3 logins (otp/confirm) were from UZ. With fewer than 3 logins the existing ones are checked. reason: ok | foreign_ip | recent_foreign_login. Not cached: depends on IP
// @Tags premium
// @Produce json
// @Success 200 {object} models.PremiumVisibilityRes
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /mobile/premium/visibility [get]
func (h *Handler) GetPremiumVisibility(c *gin.Context) {
	userId := claimData(c, "user_id")
	if userId == "" {
		return
	}
	res, err := h.Clients.Premium.Visibility(context.Background(), userId, requestCountry(c))
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		smssender(c, err, http.StatusBadRequest)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, res)
}
