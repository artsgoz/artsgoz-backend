package club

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
	h.list(c, false)
}

func (h *Handler) ListAdmin(c *gin.Context) {
	h.list(c, c.Query("include_inactive") == "true")
}

func (h *Handler) list(c *gin.Context, includeInactive bool) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	res, err := h.service.List(c.Request.Context(), ListFilter{
		Query:           c.Query("q"),
		Category:        c.Query("category"),
		IncludeInactive: includeInactive,
		Page:            page,
		Limit:           limit,
	})
	if err != nil {
		writeServiceError(c, err, "failed to list clubs")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    res.Items,
		"meta": gin.H{
			"page":        res.Page,
			"limit":       res.Limit,
			"total":       res.Total,
			"total_pages": res.TotalPages,
		},
	})
}

func (h *Handler) GetPublic(c *gin.Context) {
	item, err := h.service.GetPublic(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to load club")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) GetAdmin(c *gin.Context) {
	item, err := h.service.GetAdmin(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to load club")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) Create(c *gin.Context) {
	var req UpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err, "failed to create club")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) Update(c *gin.Context) {
	var req UpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		writeServiceError(c, err, "failed to update club")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		writeServiceError(c, err, "failed to delete club")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "club deleted"})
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
