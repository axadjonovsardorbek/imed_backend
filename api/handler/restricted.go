package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// isRestricted store review akkaunti (RESTRICTED_PHONES) uchun true: unga pullik kontent
// va to'lov bilan bog'liq hech narsa ko'rsatilmaydi.
func (h *Handler) isRestricted(c *gin.Context) bool {
	if strings.TrimSpace(h.Cfg.RESTRICTED_PHONES) == "" {
		return false
	}
	claims, ok := c.Get("claims")
	if !ok {
		return false
	}
	mc, ok := claims.(jwt.MapClaims)
	if !ok {
		return false
	}
	userId, _ := mc["user_id"].(string)
	if userId == "" {
		return false
	}
	phone, err := h.Clients.Premium.UserPhone(context.Background(), userId)
	if err != nil || phone == "" {
		return false
	}
	phone = digitsOnly(phone)
	for _, p := range strings.Split(h.Cfg.RESTRICTED_PHONES, ",") {
		if d := digitsOnly(p); d != "" && d == phone {
			return true
		}
	}
	return false
}

// denyRestricted to'lov bilan bog'liq endpointlarda: review akkaunti uchun 403 qaytaradi.
func (h *Handler) denyRestricted(c *gin.Context) bool {
	if h.isRestricted(c) {
		c.JSON(http.StatusForbidden, gin.H{"message": "not available"})
		return true
	}
	return false
}

// hidePaid review akkaunti pullik kursdagi kontentni ochsa 404 qaytaradi.
func (h *Handler) hidePaid(c *gin.Context, kind, id string) bool {
	if !h.isRestricted(c) {
		return false
	}
	free, err := h.Clients.Premium.ContentIsFree(context.Background(), kind, id)
	if err == nil && free {
		return false
	}
	c.JSON(http.StatusNotFound, gin.H{"message": kind + " not found"})
	return true
}
