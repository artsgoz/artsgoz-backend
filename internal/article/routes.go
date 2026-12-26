package article

import "github.com/gin-gonic/gin"

type RouteOptions struct {
	RequireAuth    gin.HandlerFunc
	OptionalAuth   gin.HandlerFunc
	CMSMiddlewares []gin.HandlerFunc
}

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, middleware ...gin.HandlerFunc) {
	var requireAuth gin.HandlerFunc
	if len(middleware) > 0 {
		requireAuth = middleware[0]
	}
	RegisterRoutesWithOptions(router, handler, RouteOptions{
		RequireAuth:    requireAuth,
		CMSMiddlewares: middleware,
	})
}

func RegisterRoutesWithOptions(router *gin.RouterGroup, handler *Handler, opt RouteOptions) {
	withOptionalAuth := func(h gin.HandlerFunc) []gin.HandlerFunc {
		if opt.OptionalAuth != nil {
			return []gin.HandlerFunc{opt.OptionalAuth, h}
		}
		return []gin.HandlerFunc{h}
	}
	withAuth := func(h gin.HandlerFunc) []gin.HandlerFunc {
		if opt.RequireAuth != nil {
			return []gin.HandlerFunc{opt.RequireAuth, h}
		}
		return []gin.HandlerFunc{h}
	}
	withCMS := func(h gin.HandlerFunc) []gin.HandlerFunc {
		chain := make([]gin.HandlerFunc, 0, len(opt.CMSMiddlewares)+1)
		chain = append(chain, opt.CMSMiddlewares...)
		return append(chain, h)
	}

	// Standard / legacy articles
	articles := router.Group("/articles")
	{
		articles.POST("", withCMS(handler.Create)...)
		articles.GET("", withOptionalAuth(handler.List)...)
		articles.GET("/bookmarks", withAuth(handler.ListBookmarks)...)
		articles.GET("/:id", withOptionalAuth(handler.Get)...)
		articles.POST("/:id/bookmark", withAuth(handler.AddBookmark)...)
		articles.DELETE("/:id/bookmark", withAuth(handler.RemoveBookmark)...)
		articles.PUT("/:id", withCMS(handler.Update)...)
		articles.DELETE("/:id", withCMS(handler.Delete)...)
		articles.PATCH("/:id/status", withCMS(handler.UpdateStatus)...)
		articles.POST("/:id/views", handler.IncrementViews)
		articles.GET("/:id/logs", withCMS(handler.ListActivityLogs)...)
	}

	// Public categories
	categories := router.Group("/categories")
	{
		categories.GET("", handler.ListCategories)
		categories.GET("/:id", handler.GetCategory)
	}

	// Admin Article & Category Management endpoints
	admin := router.Group("/admin", opt.CMSMiddlewares...)
	{
		adminArticles := admin.Group("/articles")
		{
			adminArticles.GET("", handler.List)
			adminArticles.POST("", handler.Create)
			adminArticles.GET("/:id", handler.Get)
			adminArticles.PUT("/:id", handler.Update)
			adminArticles.DELETE("/:id", handler.Delete)
			adminArticles.PATCH("/:id/status", handler.UpdateStatus)
			adminArticles.GET("/:id/logs", handler.ListActivityLogs)
		}

		adminCategories := admin.Group("/categories")
		{
			adminCategories.GET("", handler.ListCategories)
			adminCategories.POST("", handler.CreateCategory)
			adminCategories.GET("/:id", handler.GetCategory)
			adminCategories.PUT("/:id", handler.UpdateCategory)
			adminCategories.DELETE("/:id", handler.DeleteCategory)
		}
	}
}
