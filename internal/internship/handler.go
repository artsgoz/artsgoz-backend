package internship

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) recordAudit(c *gin.Context, action, entityType, entityID, detail, status string) {
	// Wired to audit service in PR #3 (M7)
}

func (h *Handler) ListInternships(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	result, err := h.service.ListInternships(c.Request.Context(), ListFilter{
		Query:           c.Query("q"),
		LanguageTag:     c.Query("language_tag"),
		Sort:            c.DefaultQuery("sort", "newest"),
		IncludeInactive: c.Query("include_inactive") == "true",
		Page:            page,
		Limit:           limit,
	}, getUserID(c))
	if err != nil {
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to list internships")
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

func (h *Handler) GetInternship(c *gin.Context) {
	item, err := h.service.GetInternshipByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid internship ID")
		case errors.Is(err, ErrNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", "internship not found")
		default:
			writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to load internship")
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) CreateInternship(c *gin.Context) {
	var req UpsertInternshipInput
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateInternship(c.Request.Context(), req)
	if err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) UpdateInternship(c *gin.Context) {
	var req UpsertInternshipInput
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.UpdateInternship(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) DeleteInternship(c *gin.Context) {
	if err := h.service.DeleteInternship(c.Request.Context(), c.Param("id")); err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid internship ID")
		case errors.Is(err, ErrNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to delete internship")
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "internship deleted"})
}

func (h *Handler) ListBookmarks(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	items, err := h.service.ListBookmarks(c.Request.Context(), userID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to load bookmarks")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

func (h *Handler) AddBookmark(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if err := h.service.AddBookmark(c.Request.Context(), userID, c.Param("id")); err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid internship ID")
		case errors.Is(err, ErrNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to bookmark internship")
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "bookmarked"})
}

func (h *Handler) RemoveBookmark(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if err := h.service.RemoveBookmark(c.Request.Context(), userID, c.Param("id")); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid internship ID")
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
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to list reviews")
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
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to list reviews")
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
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "company, role, and content are required")
		return
	}
	review, err := h.service.CreateReview(c.Request.Context(), getUserID(c), c.GetString("username"), req)
	if err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": gin.H{"id": review.ID, "review": review}})
}

func (h *Handler) ApproveReview(c *gin.Context) {
	if err := h.service.ApproveReview(c.Request.Context(), c.Param("id")); err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid ID")
		case errors.Is(err, ErrNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to approve review")
		}
		return
	}
	h.recordAudit(c, "อนุมัติรีวิวฝึกงาน", "review", c.Param("id"), "", "approved")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
}

func (h *Handler) RejectReview(c *gin.Context) {
	var req RejectReviewInput
	_ = c.ShouldBindJSON(&req)
	if err := h.service.RejectReview(c.Request.Context(), c.Param("id"), req.Reason); err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid ID")
		case errors.Is(err, ErrNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to reject review")
		}
		return
	}
	h.recordAudit(c, "ปฏิเสธรีวิวฝึกงาน", "review", c.Param("id"), req.Reason, "denied")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
}

func (h *Handler) DeleteReview(c *gin.Context) {
	if err := h.service.DeleteReview(c.Request.Context(), c.Param("id")); err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid ID")
		case errors.Is(err, ErrNotFound):
			writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to delete review")
		}
		return
	}
	h.recordAudit(c, "ลบรีวิวฝึกงาน", "review", c.Param("id"), "", "approved")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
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
