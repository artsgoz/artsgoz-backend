package community

import (
	"errors"
	"net/http"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/article"
	"github.com/artsgoz/artsgoz-backend/internal/comment"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func failure(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"success": false, "error": gin.H{"message": message}, "message": message})
}

func success(c *gin.Context, status int, value any) {
	c.JSON(status, gin.H{"success": true, "data": value})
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

func Register(api *gin.RouterGroup, db *gorm.DB, requireAuth gin.HandlerFunc) {
	svc := NewService(NewGormRepository(db))
	adminGuard := server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleSuperAdmin, server.RoleAdmin)
	admin := api.Group("/admin", requireAuth, adminGuard)

	// =========================================================================
	// FAQs (Public + Admin CRUD)
	// =========================================================================
	api.GET("/faqs", func(c *gin.Context) {
		items, err := svc.ListFAQs(c.Request.Context(), c.Query("q"), c.Query("tag"), false)
		if err != nil {
			failure(c, http.StatusInternalServerError, "failed to list FAQs")
			return
		}
		success(c, http.StatusOK, items)
	})

	createFAQ := func(c *gin.Context) {
		var input UpsertFAQInput
		if err := c.ShouldBindJSON(&input); err != nil {
			failure(c, http.StatusBadRequest, "invalid request body")
			return
		}
		item, err := svc.CreateFAQ(c.Request.Context(), input)
		if err != nil {
			failure(c, http.StatusBadRequest, err.Error())
			return
		}
		success(c, http.StatusCreated, gin.H{"id": item.ID, "faq": item})
	}
	api.POST("/faqs", requireAuth, adminGuard, createFAQ)

	admin.GET("/faqs", func(c *gin.Context) {
		items, err := svc.ListFAQs(c.Request.Context(), c.Query("q"), c.Query("tag"), true)
		if err != nil {
			failure(c, http.StatusInternalServerError, "failed to list FAQs")
			return
		}
		success(c, http.StatusOK, items)
	})
	admin.POST("/faqs", createFAQ)
	admin.PUT("/faqs/:id", func(c *gin.Context) {
		var input UpsertFAQInput
		if err := c.ShouldBindJSON(&input); err != nil {
			failure(c, http.StatusBadRequest, "invalid request body")
			return
		}
		item, err := svc.UpdateFAQ(c.Request.Context(), c.Param("id"), input)
		if err != nil {
			switch {
			case errors.Is(err, ErrNotFound):
				failure(c, http.StatusNotFound, err.Error())
			default:
				failure(c, http.StatusBadRequest, err.Error())
			}
			return
		}
		success(c, http.StatusOK, item)
	})
	admin.DELETE("/faqs/:id", func(c *gin.Context) {
		if err := svc.DeleteFAQ(c.Request.Context(), c.Param("id")); err != nil {
			switch {
			case errors.Is(err, ErrValidation):
				failure(c, http.StatusBadRequest, "invalid ID")
			case errors.Is(err, ErrNotFound):
				failure(c, http.StatusNotFound, err.Error())
			default:
				failure(c, http.StatusInternalServerError, "failed to delete FAQ")
			}
			return
		}
		success(c, http.StatusOK, nil)
	})

	// =========================================================================
	// Contact Submissions (Public Submit + Admin Management)
	// =========================================================================
	api.POST("/contacts", func(c *gin.Context) {
		var input SubmitContactInput
		if err := c.ShouldBindJSON(&input); err != nil {
			failure(c, http.StatusBadRequest, "invalid request body")
			return
		}
		item, err := svc.SubmitContact(c.Request.Context(), input)
		if err != nil {
			failure(c, http.StatusBadRequest, err.Error())
			return
		}
		success(c, http.StatusCreated, gin.H{"id": item.ID})
	})

	admin.GET("/contacts", func(c *gin.Context) {
		items, err := svc.ListContacts(c.Request.Context(), c.Query("status"), c.Query("q"))
		if err != nil {
			failure(c, http.StatusInternalServerError, "failed to list contacts")
			return
		}
		success(c, http.StatusOK, items)
	})

	admin.GET("/contacts/:id", func(c *gin.Context) {
		item, err := svc.GetContact(c.Request.Context(), c.Param("id"))
		if err != nil {
			switch {
			case errors.Is(err, ErrValidation):
				failure(c, http.StatusBadRequest, "invalid ID")
			case errors.Is(err, ErrNotFound):
				failure(c, http.StatusNotFound, err.Error())
			default:
				failure(c, http.StatusInternalServerError, "failed to get contact")
			}
			return
		}
		success(c, http.StatusOK, item)
	})

	admin.PUT("/contacts/:id", func(c *gin.Context) {
		var input UpdateContactInput
		if err := c.ShouldBindJSON(&input); err != nil {
			failure(c, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := svc.UpdateContact(c.Request.Context(), c.Param("id"), input); err != nil {
			switch {
			case errors.Is(err, ErrNotFound):
				failure(c, http.StatusNotFound, err.Error())
			default:
				failure(c, http.StatusBadRequest, err.Error())
			}
			return
		}
		success(c, http.StatusOK, nil)
	})

	admin.DELETE("/contacts/:id", func(c *gin.Context) {
		if err := svc.DeleteContact(c.Request.Context(), c.Param("id")); err != nil {
			switch {
			case errors.Is(err, ErrValidation):
				failure(c, http.StatusBadRequest, "invalid ID")
			case errors.Is(err, ErrNotFound):
				failure(c, http.StatusNotFound, err.Error())
			default:
				failure(c, http.StatusInternalServerError, "failed to delete contact")
			}
			return
		}
		success(c, http.StatusOK, nil)
	})

	// =========================================================================
	// Reviews (Baseline preserved until internship module migration)
	// =========================================================================
	api.POST("/reviews", requireAuth, func(c *gin.Context) {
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
		if result(c, db.WithContext(c.Request.Context()).Create(&input)) {
			success(c, http.StatusCreated, gin.H{"id": input.ID})
		}
	})

	api.GET("/reviews", func(c *gin.Context) {
		items := []Review{}
		if err := db.WithContext(c.Request.Context()).Where("status = ?", "approved").Find(&items).Error; err != nil {
			failure(c, http.StatusInternalServerError, "failed to list reviews")
			return
		}
		success(c, http.StatusOK, items)
	})

	admin.GET("/reviews", func(c *gin.Context) {
		items := []Review{}
		if err := db.WithContext(c.Request.Context()).Order("created_at DESC").Find(&items).Error; err != nil {
			failure(c, http.StatusInternalServerError, "failed to list reviews")
			return
		}
		success(c, http.StatusOK, items)
	})

	admin.PUT("/reviews/:id/approve", func(c *gin.Context) {
		if !validID(c) {
			return
		}
		if result(c, db.WithContext(c.Request.Context()).Model(&Review{}).Where("id = ?", c.Param("id")).Update("status", "approved")) {
			success(c, http.StatusOK, nil)
		}
	})

	admin.DELETE("/reviews/:id", func(c *gin.Context) {
		if !validID(c) {
			return
		}
		if result(c, db.WithContext(c.Request.Context()).Where("id = ?", c.Param("id")).Delete(&Review{})) {
			success(c, http.StatusOK, nil)
		}
	})

	// =========================================================================
	// Aksornsara Admin Tags & Comment Moderation (Preserved)
	// =========================================================================
	admin.GET("/tags", func(c *gin.Context) {
		items := []article.Tag{}
		query := db.WithContext(c.Request.Context())
		if q := c.Query("search"); q != "" {
			query = query.Where("name ILIKE ?", "%"+q+"%")
		}
		if err := query.Order("name").Find(&items).Error; err != nil {
			failure(c, http.StatusInternalServerError, "failed to list tags")
			return
		}
		success(c, http.StatusOK, items)
	})

	admin.GET("/comments", func(c *gin.Context) {
		items := []comment.Comment{}
		query := db.WithContext(c.Request.Context())
		if status := c.Query("status"); status != "" {
			query = query.Where("status = ?", status)
		}
		if err := query.Order("created_at DESC").Find(&items).Error; err != nil {
			failure(c, http.StatusInternalServerError, "failed to list comments")
			return
		}
		success(c, http.StatusOK, items)
	})

	admin.PATCH("/comments/:id", func(c *gin.Context) {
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
		if result(c, db.WithContext(c.Request.Context()).Model(&comment.Comment{}).Where("id = ?", c.Param("id")).Update("status", input.Status)) {
			success(c, http.StatusOK, nil)
		}
	})

	admin.DELETE("/comments/:id", func(c *gin.Context) {
		if !validID(c) {
			return
		}
		if result(c, db.WithContext(c.Request.Context()).Where("id = ?", c.Param("id")).Delete(&comment.Comment{})) {
			success(c, http.StatusOK, nil)
		}
	})
}
