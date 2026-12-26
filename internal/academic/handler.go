package academic

import (
	"errors"
	"net/http"

	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service  *Service
	auditSvc *audit.Service
}

func NewHandler(service *Service, auditSvc ...*audit.Service) *Handler {
	var a *audit.Service
	if len(auditSvc) > 0 {
		a = auditSvc[0]
	}
	return &Handler{service: service, auditSvc: a}
}

func (h *Handler) ListCurricula(c *gin.Context) {
	items, err := h.service.ListCurricula(c.Request.Context(), CurriculumFilter{
		DepartmentID: c.Query("department_id"),
		ProgramType:  c.Query("program_type"),
		TrackType:    c.Query("track_type"),
		ActiveYear:   c.Query("active_year"),
	})
	if err != nil {
		writeServiceError(c, err, "failed to list curricula")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

func (h *Handler) GetCurriculum(c *gin.Context) {
	item, err := h.service.GetCurriculumByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to load curriculum")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) GetProfile(c *gin.Context) {
	userID := server.UserID(c)
	if userID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	profile, err := h.service.GetStudentProfile(c.Request.Context(), userID)
	if err != nil {
		writeServiceError(c, err, "failed to load academic profile")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": profile})
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	userID := server.UserID(c)
	if userID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	var req UpdateProfileInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	profile, err := h.service.UpdateStudentProfile(c.Request.Context(), userID, req)
	if err != nil {
		writeServiceError(c, err, "failed to update academic profile")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": profile})
}

func (h *Handler) GetSubjects(c *gin.Context) {
	userID := server.UserID(c)
	if userID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	overview, err := h.service.GetTrackingOverview(c.Request.Context(), userID, c.Query("curriculum_id"))
	if err != nil {
		writeServiceError(c, err, "failed to load credit tracking subjects")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": overview})
}

func (h *Handler) UpsertStudentCourse(c *gin.Context) {
	userID := server.UserID(c)
	if userID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	var req UpsertStudentCourseInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.UpsertStudentCourse(c.Request.Context(), userID, c.Param("courseId"), req)
	if err != nil {
		writeServiceError(c, err, "failed to update student course")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) AddCustomSubject(c *gin.Context) {
	userID := server.UserID(c)
	if userID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	var req AddCustomSubjectInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.AddCustomSubject(c.Request.Context(), userID, req)
	if err != nil {
		writeServiceError(c, err, "failed to add custom subject")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) DeleteCustomSubject(c *gin.Context) {
	userID := server.UserID(c)
	if userID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if err := h.service.DeleteCustomSubject(c.Request.Context(), userID, c.Param("courseId")); err != nil {
		writeServiceError(c, err, "failed to delete custom subject")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "custom subject deleted"})
}

func (h *Handler) CreateCurriculum(c *gin.Context) {
	var req CreateCurriculumInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateCurriculum(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err, "failed to create curriculum")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "เพิ่มหลักสูตร", "curriculum", item.ID, item.Code+" - "+item.Name, "approved")
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) UpdateCurriculum(c *gin.Context) {
	var req UpdateCurriculumInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.UpdateCurriculum(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		writeServiceError(c, err, "failed to update curriculum")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "แก้ไขหลักสูตร", "curriculum", item.ID, item.Code+" - "+item.Name, "approved")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) CreateSection(c *gin.Context) {
	var req CreateSectionInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateSection(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		writeServiceError(c, err, "failed to create section")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "เพิ่มหมวดวิชาในหลักสูตร", "curriculum_section", item.ID, item.Title, "approved")
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) CreateCourse(c *gin.Context) {
	var req CreateCourseInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateCourse(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err, "failed to create course")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "เพิ่มรายวิชา", "course", item.ID, item.CourseCode+" - "+item.Name, "approved")
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func writeServiceError(c *gin.Context, err error, fallbackMessage string) {
	switch {
	case errors.Is(err, ErrValidation):
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrCourseNotFound), errors.Is(err, ErrUserNotFound):
		server.WriteError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, ErrConflict):
		server.WriteError(c, http.StatusConflict, "CONFLICT", err.Error())
	default:
		server.WriteError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", fallbackMessage)
	}
}
