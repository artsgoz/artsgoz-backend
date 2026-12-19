package document

import (
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

type RouteOptions struct {
	OptionalAuth     gin.HandlerFunc
	AdminMiddlewares []gin.HandlerFunc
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

	docs := router.Group("/documents")
	{
		docs.GET("", withOptionalAuth(handler.ListPublic)...)
		docs.GET("/bookmarks", requireAuth, handler.ListBookmarks)
		docs.GET("/:id", withOptionalAuth(handler.GetPublic)...)
		docs.POST("/:id/bookmark", requireAuth, handler.AddBookmark)
		docs.DELETE("/:id/bookmark", requireAuth, handler.RemoveBookmark)
	}

	adminMiddlewares := opt.AdminMiddlewares
	if len(adminMiddlewares) == 0 {
		adminMiddlewares = []gin.HandlerFunc{
			requireAuth,
			server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleSuperAdmin, server.RoleAdmin),
		}
	}
	admin := router.Group("/admin/documents", adminMiddlewares...)
	{
		admin.GET("", handler.ListAdmin)
		admin.GET("/:id", handler.GetAdmin)
		admin.POST("", handler.Create)
		admin.PUT("/:id", handler.Update)
		admin.DELETE("/:id", handler.Delete)
	}
}
