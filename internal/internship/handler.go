package internship

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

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

func (h *Handler) ListPublicInternships(c *gin.Context) {
	h.listInternships(c, false, server.UserID(c))
}

func (h *Handler) ListAdminInternships(c *gin.Context) {
	h.listInternships(c, c.Query("include_inactive") == "true", "")
}

func (h *Handler) listInternships(c *gin.Context, includeInactive bool, userID string) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	result, err := h.service.ListInternships(c.Request.Context(), ListFilter{
		Query:           c.Query("q"),
		LanguageTag:     c.Query("language_tag"),
		Sort:            c.DefaultQuery("sort", "newest"),
		IncludeInactive: includeInactive,
		Page:            page,
		Limit:           limit,
	}, userID)
	if err != nil {
		writeServiceError(c, err, "failed to list internships")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result.Items,
		"meta": gin.H{
			"page":        result.Page,
			"limit":       result.Limit,
			"total":       result.Total,
			"total_pages": result.TotalPages,
		},
	})
}

func (h *Handler) GetPublicInternship(c *gin.Context) {
	item, err := h.service.GetPublicInternshipByID(c.Request.Context(), c.Param("id"), server.UserID(c))
	if err != nil {
		writeServiceError(c, err, "failed to load internship")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) GetAdminInternship(c *gin.Context) {
	item, err := h.service.GetAdminInternshipByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to load internship")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) CreateInternship(c *gin.Context) {
	var req UpsertInternshipInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateInternship(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err, "failed to create internship")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) UpdateInternship(c *gin.Context) {
	var req UpdateInternshipInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.UpdateInternship(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		writeServiceError(c, err, "failed to update internship")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) DeleteInternship(c *gin.Context) {
	if err := h.service.DeleteInternship(c.Request.Context(), c.Param("id")); err != nil {
		writeServiceError(c, err, "failed to delete internship")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "internship deleted"})
}

func (h *Handler) ListBookmarks(c *gin.Context) {
	userID := server.UserID(c)
	if userID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	items, err := h.service.ListBookmarks(c.Request.Context(), userID)
	if err != nil {
		writeServiceError(c, err, "failed to load bookmarks")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

func (h *Handler) AddBookmark(c *gin.Context) {
	userID := server.UserID(c)
	if userID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if err := h.service.AddBookmark(c.Request.Context(), userID, c.Param("id")); err != nil {
		writeServiceError(c, err, "failed to bookmark internship")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "bookmarked"})
}

func (h *Handler) RemoveBookmark(c *gin.Context) {
	userID := server.UserID(c)
	if userID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if err := h.service.RemoveBookmark(c.Request.Context(), userID, c.Param("id")); err != nil {
		writeServiceError(c, err, "failed to remove bookmark")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "bookmark removed"})
}

func (h *Handler) ListPublicReviews(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	result, err := h.service.ListPublicReviews(c.Request.Context(), ListFilter{
		Query:       c.Query("q"),
		LanguageTag: c.Query("language_tag"),
		Sort:        c.DefaultQuery("sort", "newest"),
		Page:        page,
		Limit:       limit,
	})
	if err != nil {
		writeServiceError(c, err, "failed to list reviews")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result.Items,
		"meta": gin.H{
			"page":        result.Page,
			"limit":       result.Limit,
			"total":       result.Total,
			"total_pages": result.TotalPages,
		},
	})
}

func (h *Handler) ListAdminReviews(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	result, err := h.service.ListAdminReviews(c.Request.Context(), ListFilter{
		Query:       c.Query("q"),
		LanguageTag: c.Query("language_tag"),
		Status:      c.Query("status"),
		Sort:        c.DefaultQuery("sort", "newest"),
		Page:        page,
		Limit:       limit,
	})
	if err != nil {
		writeServiceError(c, err, "failed to list reviews")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result.Items,
		"meta": gin.H{
			"page":        result.Page,
			"limit":       result.Limit,
			"total":       result.Total,
			"total_pages": result.TotalPages,
		},
	})
}

func (h *Handler) CreateReview(c *gin.Context) {
	var req CreateReviewInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "company, role, and content are required")
		return
	}
	review, err := h.service.CreateReview(c.Request.Context(), server.UserID(c), c.GetString("username"), req)
	if err != nil {
		writeServiceError(c, err, "failed to create review")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": gin.H{"id": review.ID, "review": review}})
}

func (h *Handler) ApproveReview(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.ApproveReview(c.Request.Context(), id); err != nil {
		writeServiceError(c, err, "failed to approve review")
		return
	}
	h.recordAudit(c, "อนุมัติรีวิวฝึกงาน", id, "อนุมัติเผยแพร่รีวิวฝึกงาน", "approved")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
}

func (h *Handler) RejectReview(c *gin.Context) {
	id := c.Param("id")
	var req RejectReviewInput
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	if err := h.service.RejectReview(c.Request.Context(), id, req.Reason); err != nil {
		writeServiceError(c, err, "failed to reject review")
		return
	}
	detail := strings.TrimSpace(req.Reason)
	if detail == "" {
		detail = "ปฏิเสธการเผยแพร่รีวิวฝึกงาน"
	}
	h.recordAudit(c, "ปฏิเสธรีวิวฝึกงาน", id, detail, "denied")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
}

func (h *Handler) DeleteReview(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteReview(c.Request.Context(), id); err != nil {
		writeServiceError(c, err, "failed to delete review")
		return
	}
	h.recordAudit(c, "ลบรีวิวฝึกงาน", id, "ลบรีวิวฝึกงานออกจากระบบ", "approved")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
}

func (h *Handler) recordAudit(c *gin.Context, action, entityID, detail, status string) {
	if h.auditSvc == nil {
		return
	}
	actorName := strings.TrimSpace(c.GetString("username"))
	if actorName == "" {
		actorName = "Admin"
	}
	actorRole := strings.TrimSpace(c.GetString("user_role"))
	if actorRole == "" {
		actorRole = strings.TrimSpace(c.GetString("role"))
	}
	if actorRole == "" {
		actorRole = "admin"
	}
	_, _ = h.auditSvc.Record(c.Request.Context(), audit.RecordInput{
		ActorID:    server.UserID(c),
		ActorName:  actorName,
		ActorRole:  actorRole,
		Action:     action,
		EntityType: "review",
		EntityID:   entityID,
		Detail:     detail,
		IPDevice:   c.ClientIP(),
		Status:     status,
	})
}

func writeServiceError(c *gin.Context, err error, fallbackMessage string) {
	switch {
	case errors.Is(err, ErrValidation):
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	case errors.Is(err, ErrNotFound):
		server.WriteError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	default:
		server.WriteError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", fallbackMessage)
	}
}
