package community

import (
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Register(api *gin.RouterGroup, db *gorm.DB, requireAuth gin.HandlerFunc) {
	handler := NewHandler(NewService(NewGormRepository(db)), db)
	RegisterRoutes(api, handler, requireAuth)
}

func RegisterRoutes(api *gin.RouterGroup, h *Handler, requireAuth gin.HandlerFunc, adminMiddlewares ...gin.HandlerFunc) {
	if len(adminMiddlewares) == 0 {
		adminMiddlewares = []gin.HandlerFunc{
			requireAuth,
			server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleSuperAdmin, server.RoleAdmin),
		}
	}
	admin := api.Group("/admin", adminMiddlewares...)

	// FAQs (Public + Admin CRUD)
	api.GET("/faqs", h.ListPublicFAQs)
	api.POST("/faqs", append(append([]gin.HandlerFunc{}, adminMiddlewares...), h.CreateFAQ)...)
	admin.GET("/faqs", h.ListAdminFAQs)
	admin.POST("/faqs", h.CreateFAQ)
	admin.PUT("/faqs/:id", h.UpdateFAQ)
	admin.DELETE("/faqs/:id", h.DeleteFAQ)

	// Contact Submissions (Public Submit + Admin Management)
	api.POST("/contacts", h.SubmitContact)
	admin.GET("/contacts", h.ListContacts)
	admin.GET("/contacts/:id", h.GetContact)
	admin.PUT("/contacts/:id", h.UpdateContact)
	admin.DELETE("/contacts/:id", h.DeleteContact)

	// Reviews
	api.POST("/reviews", requireAuth, h.CreateReview)
	api.GET("/reviews", h.ListPublicReviews)
	admin.GET("/reviews", h.ListAdminReviews)
	admin.PUT("/reviews/:id/approve", h.ApproveReview)
	admin.DELETE("/reviews/:id", h.DeleteReview)

	// Aksornsara Admin Tags & Comment Moderation
	admin.GET("/tags", h.ListAdminTags)
	admin.GET("/comments", h.ListAdminComments)
	admin.PATCH("/comments/:id", h.ModerateComment)
	admin.DELETE("/comments/:id", h.DeleteComment)
}
