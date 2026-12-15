package document

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListPublic(c *gin.Context) {
	h.list(c, false, server.UserID(c))
}

func (h *Handler) ListAdmin(c *gin.Context) {
	h.list(c, c.Query("include_inactive") == "true", "")
}

func (h *Handler) list(c *gin.Context, includeInactive bool, userID string) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	result, err := h.service.List(c.Request.Context(), ListFilter{
		Query:           c.Query("q"),
		Category:        c.Query("category"),
		IncludeInactive: includeInactive,
		Page:            page,
		Limit:           limit,
	}, userID)
	if err != nil {
		writeServiceError(c, err, "failed to list documents")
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

func (h *Handler) GetPublic(c *gin.Context) {
	doc, err := h.service.GetPublicByID(c.Request.Context(), c.Param("id"), server.UserID(c))
	if err != nil {
		writeServiceError(c, err, "failed to load document")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": doc})
}

func (h *Handler) GetAdmin(c *gin.Context) {
	doc, err := h.service.GetAdminByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to load document")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": doc})
}

func (h *Handler) Create(c *gin.Context) {
	var req UpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	doc, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err, "failed to create document")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": doc})
}

func (h *Handler) Update(c *gin.Context) {
	var req UpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	doc, err := h.service.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		writeServiceError(c, err, "failed to update document")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": doc})
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		writeServiceError(c, err, "failed to delete document")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "document deleted"})
}

func (h *Handler) ListBookmarks(c *gin.Context) {
	userID := server.UserID(c)
	if userID == "" {
		server.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	items, err := h.service.ListBookmarks(c.Request.Context(), userID)
	if err != nil {
		writeServiceError(c, err, "failed to load bookmarked documents")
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
		writeServiceError(c, err, "failed to bookmark document")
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

func writeServiceError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, ErrValidation):
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	case errors.Is(err, ErrNotFound):
		server.WriteError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	default:
		server.WriteError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", fallback)
	}
}
