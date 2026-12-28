package community

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/artsgoz/artsgoz-backend/internal/article"
	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/artsgoz/artsgoz-backend/internal/comment"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Handler struct {
	svc      *Service
	db       *gorm.DB
	auditSvc *audit.Service
}

func NewHandler(svc *Service, db *gorm.DB, auditSvc ...*audit.Service) *Handler {
	var a *audit.Service
	if len(auditSvc) > 0 {
		a = auditSvc[0]
	}
	return &Handler{svc: svc, db: db, auditSvc: a}
}

func failure(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"success": false, "error": gin.H{"message": message}, "message": message})
}

func success(c *gin.Context, status int, value any) {
	c.JSON(status, gin.H{"success": true, "data": value})
}

func writeServiceError(c *gin.Context, err error, fallbackMessage string) {
	switch {
	case errors.Is(err, ErrValidation):
		failure(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		failure(c, http.StatusNotFound, err.Error())
	default:
		failure(c, http.StatusInternalServerError, fallbackMessage)
	}
}

func result(c *gin.Context, tx *gorm.DB) bool {
	if tx.Error != nil {
		failure(c, http.StatusInternalServerError, "database operation failed")
		return false
	}
	if tx.RowsAffected == 0 {
		failure(c, http.StatusNotFound, "record not found")
		return false
	}
	return true
}

func validID(c *gin.Context) bool {
	if _, err := uuid.Parse(c.Param("id")); err != nil {
		failure(c, http.StatusBadRequest, "invalid ID")
		return false
	}
	return true
}

// --- FAQs ---

func (h *Handler) ListPublicFAQs(c *gin.Context) {
	items, err := h.svc.ListFAQs(c.Request.Context(), c.Query("q"), c.Query("tag"), false)
	if err != nil {
		failure(c, http.StatusInternalServerError, "failed to list FAQs")
		return
	}
	success(c, http.StatusOK, items)
}

func (h *Handler) ListAdminFAQs(c *gin.Context) {
	items, err := h.svc.ListFAQs(c.Request.Context(), c.Query("q"), c.Query("tag"), true)
	if err != nil {
		failure(c, http.StatusInternalServerError, "failed to list FAQs")
		return
	}
	success(c, http.StatusOK, items)
}

func (h *Handler) CreateFAQ(c *gin.Context) {
	var input UpsertFAQInput
	if err := c.ShouldBindJSON(&input); err != nil {
		failure(c, http.StatusBadRequest, "invalid request body")
		return
	}
	item, err := h.svc.CreateFAQ(c.Request.Context(), input)
	if err != nil {
		writeServiceError(c, err, "failed to create FAQ")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "เพิ่มคำถามที่พบบ่อย (FAQ)", "faq", item.ID, item.Question, "approved")
	success(c, http.StatusCreated, gin.H{"id": item.ID, "faq": item})
}

func (h *Handler) UpdateFAQ(c *gin.Context) {
	var input UpsertFAQInput
	if err := c.ShouldBindJSON(&input); err != nil {
		failure(c, http.StatusBadRequest, "invalid request body")
		return
	}
	item, err := h.svc.UpdateFAQ(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		writeServiceError(c, err, "failed to update FAQ")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "แก้ไขคำถามที่พบบ่อย (FAQ)", "faq", item.ID, item.Question, "approved")
	success(c, http.StatusOK, item)
}

func (h *Handler) DeleteFAQ(c *gin.Context) {
	if err := h.svc.DeleteFAQ(c.Request.Context(), c.Param("id")); err != nil {
		writeServiceError(c, err, "failed to delete FAQ")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "ลบคำถามที่พบบ่อย (FAQ)", "faq", c.Param("id"), "", "approved")
	success(c, http.StatusOK, nil)
}

// --- Contacts ---

func (h *Handler) SubmitContact(c *gin.Context) {
	var input SubmitContactInput
	if err := c.ShouldBindJSON(&input); err != nil {
		failure(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if uid := c.GetString("user_id"); uid != "" {
		input.UserID = &uid
	}
	item, err := h.svc.SubmitContact(c.Request.Context(), input)
	if err != nil {
		writeServiceError(c, err, "failed to submit contact")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "ส่งเรื่องติดต่อสอบถาม", "contact", item.ID, item.Category+": "+item.Name, "pending")
	success(c, http.StatusCreated, gin.H{"id": item.ID})
}

func (h *Handler) ListContacts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	res, err := h.svc.ListContacts(c.Request.Context(), ContactListFilter{
		Status:   c.Query("status"),
		Category: c.Query("category"),
		Query:    c.Query("q"),
		Page:     page,
		Limit:    limit,
	})
	if err != nil {
		writeServiceError(c, err, "failed to list contacts")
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

func (h *Handler) GetContact(c *gin.Context) {
	item, err := h.svc.GetContact(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeServiceError(c, err, "failed to get contact")
		return
	}
	success(c, http.StatusOK, item)
}

func (h *Handler) UpdateContact(c *gin.Context) {
	var input UpdateContactInput
	if err := c.ShouldBindJSON(&input); err != nil {
		failure(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if uid := c.GetString("user_id"); uid != "" {
		input.HandledBy = &uid
	}
	if err := h.svc.UpdateContact(c.Request.Context(), c.Param("id"), input); err != nil {
		writeServiceError(c, err, "failed to update contact")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "อัปเดตสถานะเรื่องติดต่อ", "contact", c.Param("id"), input.Status, "approved")
	success(c, http.StatusOK, nil)
}

func (h *Handler) DeleteContact(c *gin.Context) {
	if err := h.svc.DeleteContact(c.Request.Context(), c.Param("id"), c.GetString("user_id")); err != nil {
		writeServiceError(c, err, "failed to delete contact")
		return
	}
	audit.RecordFromContext(c, h.auditSvc, "ลบเรื่องติดต่อ", "contact", c.Param("id"), "", "approved")
	success(c, http.StatusOK, nil)
}

// --- Aksornsara Admin Tags & Comment Moderation (Preserved) ---

func (h *Handler) ListAdminTags(c *gin.Context) {
	items := []article.Tag{}
	query := h.db.WithContext(c.Request.Context())
	if q := c.Query("search"); q != "" {
		query = query.Where("name ILIKE ?", "%"+q+"%")
	}
	if err := query.Order("name").Find(&items).Error; err != nil {
		failure(c, http.StatusInternalServerError, "failed to list tags")
		return
	}
	success(c, http.StatusOK, items)
}

func (h *Handler) ListAdminComments(c *gin.Context) {
	items := []comment.Comment{}
	query := h.db.WithContext(c.Request.Context())
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Order("created_at DESC").Find(&items).Error; err != nil {
		failure(c, http.StatusInternalServerError, "failed to list comments")
		return
	}
	success(c, http.StatusOK, items)
}

func (h *Handler) ModerateComment(c *gin.Context) {
	if !validID(c) {
		return
	}
	var input struct {
		Status string `json:"status" binding:"required,oneof=approved rejected spam pending"`
	}
	if c.ShouldBindJSON(&input) != nil {
		failure(c, http.StatusBadRequest, "invalid comment status")
		return
	}
	if result(c, h.db.WithContext(c.Request.Context()).Model(&comment.Comment{}).Where("id = ?", c.Param("id")).Update("status", input.Status)) {
		auditStatus := "approved"
		if input.Status == "rejected" || input.Status == "spam" {
			auditStatus = "denied"
		}
		audit.RecordFromContext(c, h.auditSvc, "ตรวจสอบความคิดเห็น", "comment", c.Param("id"), input.Status, auditStatus)
		success(c, http.StatusOK, nil)
	}
}

func (h *Handler) DeleteComment(c *gin.Context) {
	if !validID(c) {
		return
	}
	if result(c, h.db.WithContext(c.Request.Context()).Where("id = ?", c.Param("id")).Delete(&comment.Comment{})) {
		audit.RecordFromContext(c, h.auditSvc, "ลบความคิดเห็น", "comment", c.Param("id"), "", "approved")
		success(c, http.StatusOK, nil)
	}
}
