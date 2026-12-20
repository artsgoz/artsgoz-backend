package cms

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

// ── Banners ──────────────────────────────────────────────────────────────────

func (h *Handler) ListPublicBanners(c *gin.Context) {
	items, err := h.service.ListBanners(c.Request.Context(), false)
	if err != nil {
		writeServiceError(c, err, "failed to list banners")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

func (h *Handler) ListAdminBanners(c *gin.Context) {
	items, err := h.service.ListBanners(c.Request.Context(), true)
	if err != nil {
		writeServiceError(c, err, "failed to list banners")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

func (h *Handler) CreateBanner(c *gin.Context) {
	var req CreateBannerInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateBanner(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err, "failed to create banner")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "เพิ่มแบนเนอร์หน้าแรก", "banner", item.ID, item.Title, "approved")
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) UpdateBanner(c *gin.Context) {
	var req UpdateBannerInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.UpdateBanner(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		writeServiceError(c, err, "failed to update banner")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "แก้ไขแบนเนอร์หน้าแรก", "banner", item.ID, item.Title, "approved")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) DeleteBanner(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteBanner(c.Request.Context(), id); err != nil {
		writeServiceError(c, err, "failed to delete banner")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "ลบแบนเนอร์หน้าแรก", "banner", id, "", "approved")
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "banner deleted"})
}

// ── Calendar Events ──────────────────────────────────────────────────────────

func (h *Handler) ListPublicEvents(c *gin.Context) {
	items, err := h.service.ListEvents(c.Request.Context(), EventFilter{
		From:            c.Query("from"),
		To:              c.Query("to"),
		Tag:             c.Query("tag"),
		IncludeInactive: false,
	})
	if err != nil {
		writeServiceError(c, err, "failed to list events")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

func (h *Handler) ListAdminEvents(c *gin.Context) {
	items, err := h.service.ListEvents(c.Request.Context(), EventFilter{
		From:            c.Query("from"),
		To:              c.Query("to"),
		Tag:             c.Query("tag"),
		IncludeInactive: true,
	})
	if err != nil {
		writeServiceError(c, err, "failed to list events")
		return
	}
	googleSync, err := h.service.GetGoogleCalendarSyncConfig(c.Request.Context())
	if err != nil {
		writeServiceError(c, err, "failed to load google calendar sync config")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"data":       items,
		"googleSync": googleSync,
	})
}

func (h *Handler) CreateEvent(c *gin.Context) {
	var req CreateEventInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.CreateEvent(c.Request.Context(), req)
	if err != nil {
		writeServiceError(c, err, "failed to create event")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "เพิ่มกิจกรรมปฏิทิน", "event", item.ID, item.Title, "approved")
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}

func (h *Handler) UpdateEvent(c *gin.Context) {
	var req UpdateEventInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	item, err := h.service.UpdateEvent(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		writeServiceError(c, err, "failed to update event")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "แก้ไขกิจกรรมปฏิทิน", "event", item.ID, item.Title, "approved")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *Handler) DeleteEvent(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteEvent(c.Request.Context(), id); err != nil {
		writeServiceError(c, err, "failed to delete event")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "ลบกิจกรรมปฏิทิน", "event", id, "", "approved")
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "event deleted"})
}

func (h *Handler) SyncGoogleCalendar(c *gin.Context) {
	var req SyncGoogleCalendarInput
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	cfg, syncedCount, err := h.service.SyncGoogleCalendar(c.Request.Context(), req, server.UserID(c))
	if err != nil {
		writeServiceError(c, err, "failed to sync Google Calendar")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "ซิงก์ Google Calendar", "event", ConfigKeyGoogleCalendarSync, cfg.CalendarID, "approved")
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    cfg,
		"synced":  syncedCount,
	})
}

// ── About GOZ ────────────────────────────────────────────────────────────────

func (h *Handler) GetPublicAbout(c *gin.Context) {
	cfg, err := h.service.GetAboutConfig(c.Request.Context())
	if err != nil {
		writeServiceError(c, err, "failed to load about config")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": cfg})
}

func (h *Handler) GetAdminAbout(c *gin.Context) {
	cfg, err := h.service.GetAboutConfig(c.Request.Context())
	if err != nil {
		writeServiceError(c, err, "failed to load about config")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": cfg})
}

func (h *Handler) SaveAdminAbout(c *gin.Context) {
	var req AboutConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		server.WriteError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request payload")
		return
	}
	cfg, err := h.service.SaveAboutConfig(c.Request.Context(), req, server.UserID(c))
	if err != nil {
		writeServiceError(c, err, "failed to save about config")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "อัปเดตหน้าเกี่ยวกับ ก.อศ.", "site_config", ConfigKeyAboutGOZ, cfg.Title, "approved")
	c.JSON(http.StatusOK, gin.H{"success": true, "data": cfg})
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
