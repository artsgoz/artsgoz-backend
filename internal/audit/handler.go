package audit

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	days, _ := strconv.Atoi(c.DefaultQuery("days", "0"))
	if days < 0 {
		days = 0
	}

	res, err := h.service.List(c.Request.Context(), ListFilter{
		Query:      c.Query("q"),
		Days:       days,
		Role:       c.Query("role"),
		EntityType: c.Query("entity_type"),
		Status:     c.Query("status"),
		Sort:       c.DefaultQuery("sort", "newest"),
		Page:       page,
		Limit:      limit,
	})
	if err != nil {
		server.WriteError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to list audit logs")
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

func (h *Handler) ExportAuditLogs(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "0"))
	if days < 0 {
		days = 0
	}
	csvBytes, err := h.service.ExportCSV(c.Request.Context(), ListFilter{
		Query:      c.Query("q"),
		Days:       days,
		Role:       c.Query("role"),
		EntityType: c.Query("entity_type"),
		Status:     c.Query("status"),
		Sort:       c.DefaultQuery("sort", "newest"),
	})
	if err != nil {
		server.WriteError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to export audit logs")
		return
	}
	filename := fmt.Sprintf("artsgoz-audit-logs-%s.csv", time.Now().Format("20060102-150405"))
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", csvBytes)
}

func (h *Handler) GetGozOverview(c *gin.Context) {
	overview, err := h.service.GetGozOverview(c.Request.Context())
	if err != nil {
		server.WriteError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to load GOZ overview")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": overview})
}

func (h *Handler) ExportGozOverview(c *gin.Context) {
	csvBytes, err := h.service.ExportOverviewCSV(c.Request.Context())
	if err != nil {
		server.WriteError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to export dashboard overview")
		return
	}
	filename := fmt.Sprintf("artsgoz-dashboard-overview-%s.csv", time.Now().Format("20060102-150405"))
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", csvBytes)
}
