package handler

import (
	"errors"
	"net/http"
	"strconv"

	m "imed/pkg/models"
	"imed/storage/postgres"

	"github.com/gin-gonic/gin"
)

// publicError ochiq katalog xatolarini HTTP holatiga o'giradi.
func publicError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, postgres.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	case errors.Is(err, postgres.ErrLessonPrivate):
		c.JSON(http.StatusForbidden, gin.H{"message": err.Error()})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	}
}

// GetPublicSubjects godoc
// @Summary Website: list subjects
// @Description No token. Subjects with their number of courses
// @Tags public
// @Produce json
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {array} models.PublicSubject
// @Failure 400 {object} string
// @Router /public/subjects [get]
func (h *Handler) GetPublicSubjects(c *gin.Context) {
	res, err := h.Clients.Public.Subjects(c.Request.Context(), getLanguage(c))
	if err != nil {
		publicError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetPublicSubject godoc
// @Summary Website: subject with its courses
// @Description No token. lessons_count and free_lessons_count per course
// @Tags public
// @Produce json
// @Param id path string true "Subject ID"
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.PublicSubjectRes
// @Failure 404 {object} string
// @Router /public/subjects/{id} [get]
func (h *Handler) GetPublicSubject(c *gin.Context) {
	res, err := h.Clients.Public.Subject(c.Request.Context(), c.Param("id"), getLanguage(c))
	if err != nil {
		publicError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetPublicCourse godoc
// @Summary Website: course with modules and lessons
// @Description No token. Every lesson is listed with is_public; only is_public lessons can be opened without login
// @Tags public
// @Produce json
// @Param id path string true "Course ID"
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.PublicCourseRes
// @Failure 404 {object} string
// @Router /public/courses/{id} [get]
func (h *Handler) GetPublicCourse(c *gin.Context) {
	res, err := h.Clients.Public.Course(c.Request.Context(), c.Param("id"), getLanguage(c))
	if err != nil {
		publicError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetPublicLesson godoc
// @Summary Website: content of a free lesson
// @Description No token. Same shape as GET /mobile/lesson/{id}. Lessons that are not free return 403: the user logs in and opens /mobile/lesson/{id} with a token
// @Tags public
// @Produce json
// @Param id path string true "Lesson ID"
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.SourceLessonMobileRes
// @Failure 403 {object} string "lesson is not free"
// @Failure 404 {object} string
// @Router /public/lessons/{id} [get]
func (h *Handler) GetPublicLesson(c *gin.Context) {
	res, err := h.Clients.Public.Lesson(c.Request.Context(), c.Param("id"), getLanguage(c))
	if err != nil {
		publicError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// PublicSearch godoc
// @Summary Website: search
// @Description No token. Same as GET /mobile/search
// @Tags public
// @Produce json
// @Param q query string true "Search text"
// @Param limit query int false "Max items per list"
// @Param Accept-Language header string false "Language (uz|ru|en)" default(uz)
// @Success 200 {object} models.SearchRes
// @Failure 400 {object} string
// @Router /public/search [get]
func (h *Handler) PublicSearch(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	res, err := h.Clients.Public.Search(c.Request.Context(), &m.SearchReq{
		Query:    c.Query("q"),
		Limit:    limit,
		Language: getLanguage(c),
	})
	if err != nil {
		publicError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
