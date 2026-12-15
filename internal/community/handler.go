package community

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/article"
	"github.com/artsgoz/artsgoz-backend/internal/comment"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Handler struct {
	svc *Service
	db  *gorm.DB
}

func NewHandler(svc *Service, db *gorm.DB) *Handler {
	return &Handler{svc: svc, db: db}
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
	success(c, http.StatusOK, item)
}

func (h *Handler) DeleteFAQ(c *gin.Context) {
	if err := h.svc.DeleteFAQ(c.Request.Context(), c.Param("id")); err != nil {
		writeServiceError(c, err, "failed to delete FAQ")
		return
	}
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
	success(c, http.StatusOK, nil)
}

func (h *Handler) DeleteContact(c *gin.Context) {
	if err := h.svc.DeleteContact(c.Request.Context(), c.Param("id"), c.GetString("user_id")); err != nil {
		writeServiceError(c, err, "failed to delete contact")
		return
	}
	success(c, http.StatusOK, nil)
}

// --- Reviews (Baseline preserved until internship module migration) ---

func (h *Handler) CreateReview(c *gin.Context) {
	var input Review
	if c.ShouldBindJSON(&input) != nil {
		failure(c, http.StatusBadRequest, "company, role, and content are required")
		return
	}
	input.ID = uuid.NewString()
	input.Status = "pending"
	input.Author = c.GetString("username")
	input.Date = time.Now().UTC().Format("2006-01-02")
	input.CreatedAt = time.Now().UTC()
	input.UpdatedAt = input.CreatedAt
	if result(c, h.db.WithContext(c.Request.Context()).Create(&input)) {
		success(c, http.StatusCreated, gin.H{"id": input.ID})
	}
}

func (h *Handler) ListPublicReviews(c *gin.Context) {
	items := []Review{}
	if err := h.db.WithContext(c.Request.Context()).Where("status = ?", "approved").Find(&items).Error; err != nil {
		failure(c, http.StatusInternalServerError, "failed to list reviews")
		return
	}
	success(c, http.StatusOK, items)
}

func (h *Handler) ListAdminReviews(c *gin.Context) {
	items := []Review{}
	if err := h.db.WithContext(c.Request.Context()).Order("created_at DESC").Find(&items).Error; err != nil {
		failure(c, http.StatusInternalServerError, "failed to list reviews")
		return
	}
	success(c, http.StatusOK, items)
}

func (h *Handler) ApproveReview(c *gin.Context) {
	if !validID(c) {
		return
	}
	if result(c, h.db.WithContext(c.Request.Context()).Model(&Review{}).Where("id = ?", c.Param("id")).Update("status", "approved")) {
		success(c, http.StatusOK, nil)
	}
}

func (h *Handler) DeleteReview(c *gin.Context) {
	if !validID(c) {
		return
	}
	if result(c, h.db.WithContext(c.Request.Context()).Where("id = ?", c.Param("id")).Delete(&Review{})) {
		success(c, http.StatusOK, nil)
	}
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
		success(c, http.StatusOK, nil)
	}
}

func (h *Handler) DeleteComment(c *gin.Context) {
	if !validID(c) {
		return
	}
	if result(c, h.db.WithContext(c.Request.Context()).Where("id = ?", c.Param("id")).Delete(&comment.Comment{})) {
		success(c, http.StatusOK, nil)
	}
}
