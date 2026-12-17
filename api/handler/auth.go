package handler

import (
	"context"
	"errors"
	"fmt"
	m "imed/pkg/models"
	"imed/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/exp/slog"
)

// SendConfirmation godoc
// @Summary Send confirmation code (sms, email or telegram)
// @Description type "sms": identifier is +998XXXXXXXXX, login and registration are one flow. Response has resend_after_sec and expires_in_sec. 429 "too many requests" before resend_after_sec, 429 "daily limit reached". Until an SMS provider is connected the code is SMS_DEFAULT_OTP (111111)
// @Tags auth
// @Accept  json
// @Produce  json
// @Param banner body models.SendConfirmationCodeReq true "Code Details"
// @Success 200 {object} string
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Security BearerAuth
// @Router /mobile/auth/user/otp/send [post]
func (h *Handler) SendConfirmation(c *gin.Context) {
	var req m.SendConfirmationCodeReq

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error binding request body", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	if req.Type == "sms" {
		res, err := h.Clients.User.SmsSend(context.Background(), &m.SmsSendReq{PhoneNumber: req.Identifier})
		if err != nil {
			c.JSON(smsErrorStatus(err), gin.H{"message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, res)
		return
	}

	if req.Type != "email" && req.Type != "telegram" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid type, must be 'sms', 'email' or 'telegram'"})
		slog.Error("Invalid type, must be 'sms', 'email' or 'telegram'")
		smssender(c, fmt.Errorf("invalid type, must be 'sms', 'email' or 'telegram'"), http.StatusBadRequest)
		return
	}

	check := isValidIdentifier(req.Identifier)
	if !check {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid identifier format"})
		slog.Error("Invalid identifier format")
		smssender(c, fmt.Errorf("invalid identifier format"), http.StatusBadRequest)
		return
	}

	slog.Info("Identifier:", req)
	res, err := h.Clients.User.SendConfirmationCode(context.Background(), &req)
	slog.Info("Send Confirmation res:", res)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error while sending otp", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "confirmation code sent successfully"})
}

// VerifyConfirmation godoc
// @Summary Verify confirmation code
// @Description Returns tokens. For type "sms" the user is created if the phone is new; response also has is_new_user and has_full_name (false: show "Keling, tanishamiz"). Errors: 400 "invalid code", 400 "code expired", 429 "too many attempts"
// @Tags auth
// @Accept  json
// @Produce  json
// @Param banner body models.ConfirmationReq true "Code Details"
// @Success 200 {object} string
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Security BearerAuth
// @Router /mobile/auth/user/otp/confirm [post]
func (h *Handler) VerifyConfirmation(c *gin.Context) {
	var req m.ConfirmationReq

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error binding request body", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	if req.Type == "sms" {
		res, err := h.Clients.User.SmsVerify(context.Background(), &m.SmsVerifyReq{PhoneNumber: req.Identifier, Code: req.ConfirmationCode})
		if err != nil {
			c.JSON(smsErrorStatus(err), gin.H{"message": err.Error()})
			return
		}
		h.recordLogin(c, res.Id)
		c.JSON(http.StatusOK, res)
		return
	}

	if req.Identifier != "" && req.Identifier != "string" {

		check := isValidIdentifier(req.Identifier)

		if !check {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid identifier format"})
			slog.Error("Invalid identifier format")
			smssender(c, fmt.Errorf("invalid identifier format"), http.StatusBadRequest)
			return
		}
	}

	if req.ConfirmationCode == "" || req.ConfirmationCode == "string" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "confirmation code is required"})
		slog.Error("Confirmation code is required")
		smssender(c, fmt.Errorf("confirmation code is required"), http.StatusBadRequest)
		return
	}

	if req.Type != "email" && req.Type != "telegram" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid type, must be 'sms', 'email' or 'telegram'"})
		slog.Error("Invalid type, must be 'sms', 'email' or 'telegram'")
		smssender(c, fmt.Errorf("invalid type, must be 'sms', 'email' or 'telegram'"), http.StatusBadRequest)
		return
	}

	slog.Info("Verify Confirmation Code:", req)
	res, err := h.Clients.User.Confirmation(context.Background(), &req)
	slog.Info("Verify Confirmation res:", res)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error while verifying confirmation code", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	h.recordLogin(c, res.Id)
	c.JSON(http.StatusOK, res)
}

// smsErrorStatus SMS kirish xatolarini AUTH_API.md dagi HTTP kodlarga moslaydi.
func smsErrorStatus(err error) int {
	switch {
	case errors.Is(err, service.ErrSmsTooOften), errors.Is(err, service.ErrSmsDailyLimit), errors.Is(err, service.ErrSmsTooManyAttempts):
		return http.StatusTooManyRequests
	case errors.Is(err, service.ErrInvalidPhone), errors.Is(err, service.ErrSmsCodeWrong), errors.Is(err, service.ErrSmsCodeExpired):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrSmsSendFailed):
		return http.StatusBadGateway
	}
	slog.Error("sms auth failed", "err", err)
	return http.StatusInternalServerError
}
