package professor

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

func (h *Handler) ListDepartments(c *gin.Context) {
	items, err := h.service.ListDepartments(c.Request.Context())
	if err != nil {
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to load departments")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

func (h *Handler) GetFilters(c *gin.Context) {
	filters, err := h.service.GetFilters(c.Request.Context())
	if err != nil {
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to load professor filters")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": filters})
}

func (h *Handler) ListPublic(c *gin.Context) {
	h.list(c, false)
}

func (h *Handler) ListAdmin(c *gin.Context) {
	h.list(c, c.Query("include_inactive") == "true")
}

func (h *Handler) list(c *gin.Context, includeInactive bool) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "12"))

	result, err := h.service.List(c.Request.Context(), ListFilter{
		Query:           c.Query("q"),
		DepartmentID:    c.Query("department_id"),
		Department:      c.Query("department"),
		Status:          c.Query("status"),
		IncludeInactive: includeInactive,
		Page:            page,
		Limit:           limit,
	})
	if err != nil {
		if errors.Is(err, ErrValidation) {
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
			return
		}
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to list professors")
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

func (h *Handler) Get(c *gin.Context) {
	item, err := h.service.GetPublicByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to load professor")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) GetAdmin(c *gin.Context) {
	item, err := h.service.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to load professor")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) Create(c *gin.Context) {
	var req UpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	created, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err, "failed to create professor")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": created})
}

func (h *Handler) Update(c *gin.Context) {
	var req UpsertInput
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	updated, err := h.service.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		writeServiceError(c, err, "failed to update professor")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": updated})
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		writeServiceError(c, err, "failed to delete professor")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "professor deleted"})
}

func writeServiceError(c *gin.Context, err error, fallbackMessage string) {
	switch {
	case errors.Is(err, ErrValidation), errors.Is(err, ErrDepartmentNotFound):
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	case errors.Is(err, ErrNotFound):
		writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	default:
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", fallbackMessage)
	}
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"success": false,
		"error":   gin.H{"code": code, "message": message},
		"message": message,
	})
}
