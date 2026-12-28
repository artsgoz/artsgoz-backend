package internship

import (
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

type RouteOptions struct {
	OptionalAuth     gin.HandlerFunc
	AdminMiddlewares []gin.HandlerFunc
	ReviewRateLimit  gin.HandlerFunc
}

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, requireAuth gin.HandlerFunc, opts ...RouteOptions) {
	var opt RouteOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	withOptionalAuth := func(h gin.HandlerFunc) []gin.HandlerFunc {
		if opt.OptionalAuth != nil {
			return []gin.HandlerFunc{opt.OptionalAuth, h}
		}
		return []gin.HandlerFunc{h}
	}

	// Open Internships
	internships := router.Group("/internships")
	{
		internships.GET("", withOptionalAuth(handler.ListPublicInternships)...)
		internships.GET("/bookmarks", requireAuth, handler.ListBookmarks)
		internships.GET("/:id", withOptionalAuth(handler.GetPublicInternship)...)
		internships.POST("/:id/bookmark", requireAuth, handler.AddBookmark)
		internships.DELETE("/:id/bookmark", requireAuth, handler.RemoveBookmark)
	}

	// Reviews (public list + authenticated submit with optional rate limiting)
	createReviewHandlers := []gin.HandlerFunc{requireAuth}
	if opt.ReviewRateLimit != nil {
		createReviewHandlers = append(createReviewHandlers, opt.ReviewRateLimit)
	}
	createReviewHandlers = append(createReviewHandlers, handler.CreateReview)

	reviews := router.Group("/reviews")
	{
		reviews.GET("", withOptionalAuth(handler.ListPublicReviews)...)
		reviews.GET("/me", requireAuth, handler.ListMyReviews)
		reviews.GET("/bookmarks", requireAuth, handler.ListReviewBookmarks)
		reviews.POST("", createReviewHandlers...)
		reviews.POST("/:id/bookmark", requireAuth, handler.AddReviewBookmark)
		reviews.DELETE("/:id/bookmark", requireAuth, handler.RemoveReviewBookmark)
	}

	// Admin Internship & Review Management (fail-closed if AdminMiddlewares not specified)
	adminMiddlewares := opt.AdminMiddlewares
	if len(adminMiddlewares) == 0 {
		adminMiddlewares = []gin.HandlerFunc{
			requireAuth,
			server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleSuperAdmin, server.RoleAdmin),
		}
	}
	admin := router.Group("/admin", adminMiddlewares...)
	{
		admin.GET("/internships", handler.ListAdminInternships)
		admin.GET("/internships/:id", handler.GetAdminInternship)
		admin.POST("/internships", handler.CreateInternship)
		admin.PUT("/internships/:id", handler.UpdateInternship)
		admin.DELETE("/internships/:id", handler.DeleteInternship)

		admin.GET("/reviews", handler.ListAdminReviews)
		admin.PUT("/reviews/:id/approve", handler.ApproveReview)
		admin.PUT("/reviews/:id/reject", handler.RejectReview)
		admin.PUT("/reviews/:id/hide", handler.HideReview)
		admin.DELETE("/reviews/:id", handler.DeleteReview)
	}
}
