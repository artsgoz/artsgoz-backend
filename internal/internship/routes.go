package internship

import "github.com/gin-gonic/gin"

type RouteOptions struct {
	OptionalAuth     gin.HandlerFunc
	AdminMiddlewares []gin.HandlerFunc
}

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, requireAuth gin.HandlerFunc, opts ...RouteOptions) {
	var opt RouteOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	listHandlers := []gin.HandlerFunc{}
	if opt.OptionalAuth != nil {
		listHandlers = append(listHandlers, opt.OptionalAuth)
	}
	listHandlers = append(listHandlers, handler.ListInternships)

	// Open Internships
	internships := router.Group("/internships")
	{
		internships.GET("", listHandlers...)
		internships.GET("/bookmarks", requireAuth, handler.ListBookmarks)
		internships.GET("/:id", handler.GetInternship)
		internships.POST("/:id/bookmark", requireAuth, handler.AddBookmark)
		internships.DELETE("/:id/bookmark", requireAuth, handler.RemoveBookmark)
	}

	// Reviews (public list + authenticated submit)
	reviews := router.Group("/reviews")
	{
		reviews.GET("", handler.ListPublicReviews)
		reviews.POST("", requireAuth, handler.CreateReview)
	}

	// Admin Internship & Review Management
	adminMiddlewares := opt.AdminMiddlewares
	if len(adminMiddlewares) == 0 {
		adminMiddlewares = []gin.HandlerFunc{requireAuth}
	}
	admin := router.Group("/admin", adminMiddlewares...)
	{
		admin.GET("/internships", handler.ListInternships)
		admin.POST("/internships", handler.CreateInternship)
		admin.PUT("/internships/:id", handler.UpdateInternship)
		admin.DELETE("/internships/:id", handler.DeleteInternship)

		admin.GET("/reviews", handler.ListAdminReviews)
		admin.PUT("/reviews/:id/approve", handler.ApproveReview)
		admin.PUT("/reviews/:id/reject", handler.RejectReview)
		admin.DELETE("/reviews/:id", handler.DeleteReview)
	}
}
