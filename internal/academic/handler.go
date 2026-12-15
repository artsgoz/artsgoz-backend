package academic

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListCurricula(c *gin.Context) {
	items, err := h.service.ListCurricula(c.Request.Context(), CurriculumFilter{
		DepartmentID: c.Query("department_id"),
		ProgramType:  c.Query("program_type"),
		TrackType:    c.Query("track_type"),
		ActiveYear:   c.Query("active_year"),
	})
	if err != nil {
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to list curricula")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

func (h *Handler) GetCurriculum(c *gin.Context) {
	item, err := h.service.GetCurriculumByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid curriculum ID")
		case errors.Is(err, ErrNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", "curriculum not found")
		default:
			writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to load curriculum")
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) GetProfile(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	profile, err := h.service.GetStudentProfile(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to load academic profile")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": profile})
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	var req UpdateProfileInput
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	profile, err := h.service.UpdateStudentProfile(c.Request.Context(), userID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound), errors.Is(err, ErrUserNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": profile})
}

func (h *Handler) GetSubjects(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	overview, err := h.service.GetTrackingOverview(c.Request.Context(), userID, c.Query("curriculum_id"))
	if err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid curriculum_id")
		case errors.Is(err, ErrUserNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to load credit tracking subjects")
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": overview})
}

func (h *Handler) UpsertStudentCourse(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	var req UpsertStudentCourseInput
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.UpsertStudentCourse(c.Request.Context(), userID, c.Param("courseId"), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrCourseNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) AddCustomSubject(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	var req AddCustomSubjectInput
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.AddCustomSubject(c.Request.Context(), userID, req)
	if err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) DeleteCustomSubject(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if err := h.service.DeleteCustomSubject(c.Request.Context(), userID, c.Param("courseId")); err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid course ID")
		case errors.Is(err, ErrCourseNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to delete custom subject")
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "custom subject deleted"})
}

func (h *Handler) CreateCurriculum(c *gin.Context) {
	var req CreateCurriculumInput
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateCurriculum(c.Request.Context(), req)
	if err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) CreateSection(c *gin.Context) {
	var req CreateSectionInput
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateSection(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) CreateCourse(c *gin.Context) {
	var req CreateCourseInput
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateCourse(c.Request.Context(), req)
	if err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func getUserID(c *gin.Context) string {
	if id := c.GetString("user_id"); id != "" {
		return id
	}
	return c.GetString("uid")
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"success": false,
		"error":   gin.H{"code": code, "message": message},
		"message": message,
	})
}
