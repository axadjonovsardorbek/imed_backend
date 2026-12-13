package handler

import (
	"net/http"
	"strconv"

	m "imed/pkg/models"

	"github.com/gin-gonic/gin"
)

// Search godoc
// @Summary Search subjects, courses, lessons and tests
// @Description Case-insensitive search by name in the Accept-Language language (falls back to uz). Queries shorter than 2 characters return empty lists. limit applies to each list (default 10, max 50). Lessons carry is_public so the app can mark free lessons
// @Tags search
// @Produce json
// @Param q query string true "Search text"
// @Param limit query int false "Max items per list"
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.SearchRes
// @Failure 400 {object} string
// @Security BearerAuth
// @Router /mobile/search [get]
func (h *Handler) Search(c *gin.Context) {
	userId := claimData(c, "user_id")
	if userId == "" {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	res, err := h.Clients.Search.Search(c.Request.Context(), &m.SearchReq{
		Query:      c.Query("q"),
		Limit:      limit,
		PublicOnly: h.isRestricted(c),
		Language:   getLanguage(c),
		UserId:     userId,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
