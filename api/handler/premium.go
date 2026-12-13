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

// GetModuleSettings godoc
// @Summary List module subscription prices
// @Description Modules: fundamental | preclinical | clinical | all. One payment opens every subject of the module (all = every subject). Price 0 hides the module from the app. Separate from per-subject premium_price
// @Tags premium
// @Produce json
// @Success 200 {array} models.ModuleSettings
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /web/premium/modules [get]
func (h *Handler) GetModuleSettings(c *gin.Context) {
	res, err := h.Clients.Premium.ListModuleSettings(c.Request.Context())
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}
	c.JSON(200, res)
}

// UpdateModuleSettings godoc
// @Summary Set price and duration of one module subscription
// @Description Does not change subjects' premium_price. Subjects belong to a module through subject.package
// @Tags premium
// @Accept json
// @Produce json
// @Param settings body models.ModuleSettings true "Module settings"
// @Success 200 {object} string
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /web/premium/modules [put]
func (h *Handler) UpdateModuleSettings(c *gin.Context) {
	body := m.ModuleSettings{}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}
	if _, err := h.Clients.Premium.UpdateModuleSettings(c.Request.Context(), &body); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "module settings updated successfully"})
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

// GetPremiumSubscription godoc
// @Summary Subscription details of one premium subject
// @Description is_active/until also count module subscriptions (all or the subject's package) that open the subject, the same rule as GET /mobile/premium. payments: paid orders only, newest first; module is set when the payment was for a module. days_left is rounded up, 0 when expired. Ustoz: is_active true, until null, can_renew false. Renewal: POST /mobile/premium/order with the same subject_id; a paid renewal always continues from the current until
// @Tags premium
// @Produce json
// @Param subject_id query string true "Subject ID from packages of GET /mobile/premium"
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.SubscriptionRes
// @Failure 400 {object} string "subject_id is required"
// @Failure 404 {object} string "subscription not found"
// @Security BearerAuth
// @Router /mobile/premium/subscription [get]
func (h *Handler) GetPremiumSubscription(c *gin.Context) {
	userId := claimData(c, "user_id")
	if userId == "" {
		return
	}
	subjectId := strings.TrimSpace(c.Query("subject_id"))
	if subjectId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "subject_id is required"})
		return
	}
	res, err := h.Clients.Premium.Subscription(context.Background(), userId, subjectId, getLanguage(c))
	if errors.Is(err, postgres.ErrSubscriptionNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		smssender(c, err, http.StatusBadRequest)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, res)
}

// GetPremiumForCourse godoc
// @Summary Which premium package contains the course
// @Description subject_id matches a card in packages of GET /mobile/premium. subject_id is null when the course is in no package (free or sold separately)
// @Tags premium
// @Produce json
// @Param course_id query string true "Course ID"
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.PremiumForCourseRes
// @Failure 400 {object} string "course_id is required"
// @Failure 404 {object} string "course not found"
// @Security BearerAuth
// @Router /mobile/premium/for-course [get]
func (h *Handler) GetPremiumForCourse(c *gin.Context) {
	if h.denyRestricted(c) {
		return
	}
	userId := claimData(c, "user_id")
	if userId == "" {
		return
	}
	courseId := strings.TrimSpace(c.Query("course_id"))
	if courseId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "course_id is required"})
		return
	}
	res, err := h.Clients.Premium.ForCourse(context.Background(), userId, courseId, getLanguage(c))
	if errors.Is(err, postgres.ErrCourseNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		smssender(c, err, http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetPremiumInfo godoc
// @Summary Premium modules (subjects with premium price) and current user status
// @Description packages: every subject whose premium_price > 0, with its courses, price and is_active/until for the user. modules: module subscriptions with a price (several subjects in one payment) and is_active/until for the user
// @Tags premium
// @Produce json
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.PremiumInfoRes
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /mobile/premium [get]
func (h *Handler) GetPremiumInfo(c *gin.Context) {
	if h.denyRestricted(c) {
		return
	}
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
// @Summary Buy premium of one subject or one module via Click
// @Description module: fundamental | preclinical | clinical | all from modules in GET /mobile/premium; when set, subject_id is ignored. Otherwise subject_id: premium subject from packages. Old field package is still accepted. Paying again extends the active subscription of that subject or module
// @Tags premium
// @Accept json
// @Produce json
// @Param body body models.PremiumOrderBody true "Package and optional promocode"
// @Param payment header string false "Dev mock only (PAYMENT_MOCK=true): success | pending | failed"
// @Success 200 {object} string
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /mobile/premium/order [post]
func (h *Handler) CreatePremiumOrder(c *gin.Context) {
	if h.denyRestricted(c) {
		return
	}
	userId := claimData(c, "user_id")
	if userId == "" {
		return
	}
	body := m.PremiumOrderBody{}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}

	res, err := h.Clients.Premium.CreateOrder(context.Background(), &m.PremiumOrderReq{UserId: userId, Module: body.Module, SubjectId: body.SubjectId, Package: body.Package, PromoCodeId: body.PromoCodeId})
	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		if !errors.Is(err, postgres.ErrPremiumNotConfigured) && !errors.Is(err, postgres.ErrInvalidPackage) && !errors.Is(err, postgres.ErrInvalidSubject) && !errors.Is(err, postgres.ErrInvalidModule) {
			slog.Error("Error creating premium order: ", err)
			smssender(c, err, http.StatusBadRequest)
		}
		return
	}

	h.mockPayment(c, res.Id)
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
	if h.isRestricted(c) {
		c.Header("Cache-Control", "no-store")
		c.JSON(200, m.PremiumVisibilityRes{ShowPremium: false, Country: requestCountry(c), Reason: m.VisibilityRestricted})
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
