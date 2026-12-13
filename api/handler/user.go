package handler

import (
	"context"
	"fmt"
	"net/http"
	"time"

	m "imed/pkg/models"
	"imed/storage/postgres"

	"github.com/gin-gonic/gin"
	"golang.org/x/exp/slog"
)

// Create godoc
// @Summary Create user
// @Description Create user with login and password
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param credentials body models.UserLoginReq true "User create credentials"
// @Success 200 {object} string "Created"
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /web/auth/user/create [post]
func (h *Handler) CreateUser(c *gin.Context) {
	var req m.UserLoginReq

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error binding request body", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	check := isValidPhone(req.PhoneNumber)
	if !check {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "phone number is not valid",
		})
		slog.Error("Error binding request body: Phone number is not valid")
		smssender(c, fmt.Errorf("phone number is not valid"), http.StatusBadRequest)
		return
	}

	slog.Info("User create credentials ", req)
	res, err := h.Clients.User.Create(context.Background(), &req)
	slog.Info("User create response", res)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error while creating", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "user created successfully",
		"id":      res.Id,
	})
}

// ChangePassword godoc
// @Summary Change password
// @Description Change password
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param credentials body models.ChangePasswordBody true "Change password credentials"
// @Success 200 {object} string "Password changed successfully"
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /web/auth/password/change [put]
func (h *Handler) ChangePasswordWeb(c *gin.Context) {
	var req m.ChangePasswordReq
	var body m.ChangePasswordBody

	user_id := claimData(c, "user_id")
	if user_id == "" {
		return
	}
	role := claimData(c, "role")
	if role == "" {
		return
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error binding request body", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	if body.OldPassword == body.NewPassword || body.OldPassword == body.ConfirmPassword {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "the old password must not be the same as the new password.",
		})
		slog.Error("Error changing password")
		smssender(c, fmt.Errorf("the old password same as the new password"), http.StatusBadRequest)
		return
	}
	if body.NewPassword != body.ConfirmPassword {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "the new password must not be the different as the confirm password.",
		})
		slog.Error("Error changing password")
		smssender(c, fmt.Errorf("the confirm password different as the new password"), http.StatusBadRequest)
		return
	}

	req.NewPassword = body.NewPassword
	req.OldPassword = body.OldPassword
	req.Id = user_id
	req.Role = role

	slog.Info("Change password credentials ", req)
	res, err := h.Clients.User.ChangePassword(context.Background(), &req)
	slog.Info("Change password response", res)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error while check", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password changed successfully"})
}

// ChangePassword godoc
// @Summary Change password
// @Description Change password
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param credentials body models.ChangePasswordBody true "Change password credentials"
// @Success 200 {object} string "Password changed successfully"
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /mobile/auth/password/change [put]
func (h *Handler) ChangePasswordMobile(c *gin.Context) {
	var req m.ChangePasswordReq
	var body m.ChangePasswordBody

	user_id := claimData(c, "user_id")
	if user_id == "" {
		return
	}
	role := claimData(c, "role")
	if role == "" {
		return
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error binding request body", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	if body.OldPassword == body.NewPassword || body.OldPassword == body.ConfirmPassword {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "the old password must not be the same as the new password.",
		})
		slog.Error("Error changing password")
		smssender(c, fmt.Errorf("the old password same as the new password"), http.StatusBadRequest)
		return
	}
	if body.NewPassword != body.ConfirmPassword {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "the new password must not be the different as the confirm password.",
		})
		slog.Error("Error changing password")
		smssender(c, fmt.Errorf("the confirm password different as the new password"), http.StatusBadRequest)
		return
	}

	req.NewPassword = body.NewPassword
	req.OldPassword = body.OldPassword
	req.Id = user_id
	req.Role = role

	slog.Info("Change password credentials ", req)
	res, err := h.Clients.User.ChangePassword(context.Background(), &req)
	slog.Info("Change password response", res)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error while check", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password changed successfully"})
}

// RefreshPassword godoc
// @Summary Refresh password
// @Description Refresh password
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param credentials body models.RefreshPasswordReq true "Refresh password credentials"
// @Success 200 {object} models.RefreshPassword
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /web/auth/password/refresh [put]
func (h *Handler) RefreshPassword(c *gin.Context) {

	var req m.RefreshPasswordReq

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error binding request body", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	slog.Info("Refresh password", req.UserId)
	res, err := h.Clients.User.RefreshPassword(context.Background(), &req)
	slog.Info("Refreshed password", res)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error refreshing password: ", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, res)
}

// Check godoc
// @Summary Check user
// @Description Check user
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param credentials body models.UserCheckReq true "User check credentials"
// @Success 200 {object} models.UserCheckRes
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /mobile/auth/user/check [post]
func (h *Handler) CheckUser(c *gin.Context) {
	var req m.UserCheckReq

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error binding request body", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	check := isValidIdentifier(req.Identifier)
	if !check {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid identifier",
		})
		slog.Error("Error binding request body: Invalid identifier")
		smssender(c, fmt.Errorf("invalid identifier"), http.StatusBadRequest)
		return
	}

	slog.Info("User check credentials ", req)
	res, err := h.Clients.User.Check(context.Background(), &req)
	slog.Info("User check response", res)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error while check", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, res)
}

// Login godoc
// @Summary Login user
// @Description Authenticate user with login and password
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param credentials body models.UserLoginReq true "User login credentials"
// @Success 200 {object} models.TokenRes "JWT tokens"
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /mobile/auth/user/login [post]
func (h *Handler) LoginUser(c *gin.Context) {
	var req m.UserLoginReq

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error binding request body", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	check := isValidPhone(req.PhoneNumber)
	if !check {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "phone number is not valid",
		})
		slog.Error("Error binding request body: Phone number is not valid")
		smssender(c, fmt.Errorf("phone number is not valid"), http.StatusBadRequest)
		return
	}

	slog.Info("User login credentials ", req)
	res, err := h.Clients.User.Login(context.Background(), &req)
	slog.Info("User login response", res)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error while login", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetById godoc
// @Summary Get user by ID
// @Description Get an user by their ID
// @Tags user
// @Accept  json
// @Produce  json
// @Param id path string false "User ID"
// @Success 200 {object} models.UserRes
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Security BearerAuth
// @Router /web/user/{id} [get]
func (h *Handler) GetByIdUser(c *gin.Context) {
	id := c.Param("id")

	slog.Info("Get user with id", id)
	res, err := h.Clients.User.GetById(context.Background(), &m.ById{Id: id})
	slog.Info("User details", res)

	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		slog.Error("Error getting user by ID: ", err.Error())
		smssender(c, err, http.StatusBadRequest)
		return
	}

	slog.Info("User retrieved successfully")
	c.JSON(200, res)
}

// GetAllUsers godoc
// @Summary Get all user
// @Description Get all user with optional filtering
// @Tags user
// @Accept  json
// @Produce  json
// @Param name query string false "Name"
// @Param phone_number query string false "PhoneNumber"
// @Param limit query int false "Limit"
// @Param page query int false "Page"
// @Success 200 {object} models.UserList
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Security BearerAuth
// @Router /web/user [get]
func (h *Handler) GetAllUsers(c *gin.Context) {
	name := c.Query("name")
	phone_number := c.Query("phone_number")
	limit := c.Query("limit")
	page := c.Query("page")

	pagination := m.ParsePagination(limit, page)

	req := &m.UserGetListReq{
		Name:        name,
		PhoneNumber: phone_number,
		Filter:      pagination,
	}

	slog.Info("Get all user with filtes", req)
	data, _, err := h.Clients.User.GetAll(context.Background(), req)
	slog.Info("All user", data)

	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		slog.Error("Error getting user: ", err.Error())
		smssender(c, err, http.StatusBadRequest)
		return
	}

	slog.Info("Users retrieved successfully")
	c.JSON(200, data)
}

// Delete godoc
// @Summary Delete user
// @Description Delete user
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Id"
// @Success 200 {object} string "User deleted"
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /web/user/{id}/delete [delete]
func (h *Handler) DeleteUser(c *gin.Context) {
	var req m.ById

	id := c.Param("id")

	req.Id = id

	slog.Info("User delete with id", req)
	_, err := h.Clients.User.Delete(context.Background(), &req)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error deleting user", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user deleted successfully"})
}

// GetProfile godoc
// @Summary Get user profile
// @Description Get user profile
// @Tags profile
// @Accept  json
// @Produce  json
// @Success 200 {object} models.UserRes
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Security BearerAuth
// @Router /mobile/user/get/profile [get]
func (h *Handler) GetProfileUser(c *gin.Context) {

	user_id := claimData(c, "user_id")
	if user_id == "" {
		return
	}

	slog.Info("Get user with id", user_id)
	res, err := h.Clients.User.GetById(context.Background(), &m.ById{Id: user_id})
	slog.Info("User details", res)

	if err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		slog.Error("Error getting user by ID: ", err.Error())
		smssender(c, err, http.StatusBadRequest)
		return
	}

	slog.Info("user retrieved successfully")
	c.JSON(200, res)
}

// UpdateProfile godoc
// @Summary Update a user profile
// @Description Updates user profile fields via multipart/form-data. Image is optional.
// @Tags profile
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param name formData string false "User name"
// @Param phone_number formData string false "Phone number"
// @Param email formData string false "Email"
// @Param fcm_token formData string false "FCM token"
// @Param surname formData string false "Surname"
// @Param language formData string false "Language (e.g. uz, ru, en)"
// @Param image formData file false "Profile image (jpg/png/webp)"
// @Success 200 {object} string "Profile updated"
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /mobile/user/update/profile [put]
func (h *Handler) UpdateProfileUser(c *gin.Context) {

	req := m.UserUpdateReq{
		Name:        formStr(c, "name"),
		Surname:     formStr(c, "surname"),
		PhoneNumber: formStr(c, "phone_number"),
		FCMToken:    formStr(c, "fcm_token"),
		Language:    formStr(c, "language"),
		Email:       formStr(c, "email"),
	}

	user_id := claimData(c, "user_id")
	if user_id == "" {
		return
	}

	req.Id = user_id

	if req.PhoneNumber != "" {
		check := isValidPhone(req.PhoneNumber)
		if !check {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "phone number is not valid",
			})
			slog.Error("Error binding request body: Phone number is not valid")
			smssender(c, fmt.Errorf("phone number is not valid"), http.StatusBadRequest)
			return
		}
	}

	fileName, tempFilePath, err := formFile(c, "image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err})
		slog.Error("Error processing image: ", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	if tempFilePath != "" && fileName != "" {
		minioURL, err := h.MinIO.Upload(fileName, tempFilePath)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "failed to upload to MinIO"})
			smssender(c, err, http.StatusBadRequest)
			return
		}
		req.ImageUrl = minioURL
	}

	slog.Info("Update User Profile", req)
	_, err = h.Clients.User.Update(context.Background(), &req)
	slog.Info("User profile updated")

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error updating user profile: ", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "profile updated"})
}

// Delete godoc
// @Summary Delete a profile
// @Description Soft-deletes the account. Logging in again with the same phone number within restore_days (30) restores it with all progress; login responds with restored true. After that a login creates a new empty account. Active subscriptions are not cancelled
// @Tags profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.DeleteProfileRes
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /mobile/user/delete/profile [delete]
func (h *Handler) DeleteProfileUser(c *gin.Context) {
	var req m.ById

	user_id := claimData(c, "user_id")
	if user_id == "" {
		return
	}

	req.Id = user_id

	slog.Info("User delete profile with id", req)
	_, err := h.Clients.User.Delete(context.Background(), &req)
	slog.Info("User profile deleted")

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error deleting user profile", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, m.DeleteProfileRes{
		Message:      "profile deleted successfully",
		RestoreUntil: time.Now().AddDate(0, 0, postgres.AccountRestoreDays).Format(time.RFC3339),
		RestoreDays:  postgres.AccountRestoreDays,
	})
}

// Activity godoc
// @Summary Activity user
// @Description Activity user
// @Tags profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param credentials body models.UserActivityCreateBody true "User activity credentials"
// @Success 200 {object} string "Activity created"
// @Failure 400 {object} string "Invalid request payload"
// @Failure 500 {object} string "Server error"
// @Router /mobile/user/activity [post]
func (h *Handler) CreateActivity(c *gin.Context) {
	var req m.UserActivityCreateReq
	var body m.UserActivityCreateBody

	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error binding request body", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	user_id := claimData(c, "user_id")
	if user_id == "" {
		return
	}

	req.UserId = user_id
	req.Activity = body.Activity

	slog.Info("Create activity ", req)
	res, err := h.Clients.User.CreateActivity(context.Background(), &req)
	slog.Info("Create activity response", res)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error while create activity", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetActivityStats godoc
// @Summary Get user activity stats
// @Description Returns user activity stats by type: day|week|month|year|range. For day: optional ?date=YYYY-MM-DD. For range: required ?from=YYYY-MM-DD&to=YYYY-MM-DD
// @Tags profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param type query string true "Stats type: day|week|month|year|range"
// @Param date query string false "For day only: YYYY-MM-DD (default: today)"
// @Param from query string false "For range only: YYYY-MM-DD"
// @Param to query string false "For range only: YYYY-MM-DD"
// @Success 200 {object} models.ActivityStatsResponse "Activity stats"
// @Failure 400 {object} string "Invalid request params"
// @Failure 500 {object} string "Server error"
// @Router /mobile/user/activity [get]
func (h *Handler) GetActivityStats(c *gin.Context) {
	userID := claimData(c, "user_id")
	if userID == "" {
		return
	}

	typ := c.Query("type")
	date := c.Query("date")
	from := c.Query("from")
	to := c.Query("to")

	if typ == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "type is required"})
		return
	}

	req := &m.UserActivityGetListReq{
		UserId: userID,
		Type:   typ,
	}

	if typ == "day" {
		if date != "" && !IsYYYYMMDD(date) {
			slog.Error("Invalid date format for day type")
			smssender(c, fmt.Errorf("invalid date format for day type"), http.StatusBadRequest)
			c.JSON(http.StatusBadRequest, gin.H{"message": "date must be YYYY-MM-DD"})
			return
		}
		req.Date = date
	}

	if typ == "range" {
		if from == "" || to == "" {
			slog.Error("from and to are required for range type")
			smssender(c, fmt.Errorf("from and to are required for range type"), http.StatusBadRequest)
			c.JSON(http.StatusBadRequest, gin.H{"message": "from and to are required for range"})
			return
		}
		if !IsYYYYMMDD(from) || !IsYYYYMMDD(to) {
			slog.Error("Invalid from/to format for range type")
			smssender(c, fmt.Errorf("invalid from/to format for range type"), http.StatusBadRequest)
			c.JSON(http.StatusBadRequest, gin.H{"message": "from/to must be YYYY-MM-DD"})
			return
		}

		req.FromDate = from
		req.ToDate = to
	}

	slog.Info("Get activity stats request", "req", req)
	statsRes, err := h.Clients.User.GetActivities(context.Background(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		slog.Error("Error while get activity stats", err)
		smssender(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, statsRes)
}

// GetRating godoc
// @Summary Reyting (leaderboard) olish
// @Description Reytingni qaytaradi: day|week|month|year|total. Default: total. 0 activity bo'lgan userlar avtomatik oxirida turadi. Response ichida TOP list va "Me" (mening o'rnim) qaytadi.
// @Tags profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param type query string false "Filter type: day|week|month|year|total (default: total)" Enums(day,week,month,year,total)
// @Param by query string false "Rating by: activity|test (default: activity). activity = time spent watching lessons and solving tests. test = average of the best percent per test in the period; only users with at least 3 finished tests are ranked, otherwise me is omitted" Enums(activity,test)
// @Param limit query int false "Top list limit (default: 10, max: 100)"
// @Success 200 {object} models.RatingResponse "Rating response"
// @Failure 400 {object} string "Invalid request params"
// @Failure 500 {object} string "Server error"
// @Router /mobile/user/rating [get]
// @Router /web/user/rating [get]
func (h *Handler) GetRating(c *gin.Context) {
	limit := c.Query("limit")
	typ := c.Query("type")

	userID := claimData(c, "user_id")
	if userID == "" {
		return
	}

	if typ == "" {
		typ = "total"
	}

	by := c.DefaultQuery("by", string(m.RatingByActivity))
	if by != string(m.RatingByActivity) && by != string(m.RatingByTest) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "by must be one of: activity|test"})
		return
	}

	switch typ {
	case "day", "week", "month", "year", "total":
	default:
		slog.Error("Invalid type parameter for rating")
		smssender(c, fmt.Errorf("invalid type parameter for rating"), http.StatusBadRequest)
		c.JSON(http.StatusBadRequest, gin.H{"message": "type must be one of: day|week|month|year|total"})
		return
	}

	pagination := m.ParsePagination(limit, "0")

	req := m.RatingRequest{
		UserId: userID,
		Type:   m.RatingType(typ),
		By:     m.RatingBy(by),
		Limit:  int(pagination.Limit),
	}

	res, err := h.Clients.User.GetRating(context.Background(), &req)
	if err != nil {
		slog.Error("Error while get rating", err)
		smssender(c, err, http.StatusBadRequest)
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}
