package community

import (
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RouteOptions struct {
	OptionalAuth     gin.HandlerFunc
	AdminMiddlewares []gin.HandlerFunc
	ContactRateLimit gin.HandlerFunc
}

func Register(api *gin.RouterGroup, db *gorm.DB, requireAuth gin.HandlerFunc) {
	handler := NewHandler(NewService(NewGormRepository(db)), db)
	RegisterRoutes(api, handler, requireAuth)
}

func RegisterRoutes(api *gin.RouterGroup, h *Handler, requireAuth gin.HandlerFunc, opts ...RouteOptions) {
	var opt RouteOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	adminMiddlewares := opt.AdminMiddlewares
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

	// Contact Submissions (Public Submit with rate limit + optional CU auth, Admin Management)
	rateLimit := opt.ContactRateLimit
	if rateLimit == nil {
		rateLimit = server.RateLimit(5, 10*time.Minute)
	}
	submitChain := []gin.HandlerFunc{rateLimit}
	if opt.OptionalAuth != nil {
		submitChain = append(submitChain, opt.OptionalAuth)
	}
	submitChain = append(submitChain, h.SubmitContact)
	api.POST("/contacts", submitChain...)

	admin.GET("/contacts", h.ListContacts)
	admin.GET("/contacts/:id", h.GetContact)
	admin.PUT("/contacts/:id", h.UpdateContact)
	admin.PATCH("/contacts/:id/status", h.UpdateContact)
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
