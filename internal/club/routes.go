package club

import (
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

type RouteOptions struct {
	AdminMiddlewares []gin.HandlerFunc
}

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, requireAuth gin.HandlerFunc, opts ...RouteOptions) {
	var opt RouteOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	clubs := router.Group("/clubs")
	{
		clubs.GET("", handler.ListPublic)
		clubs.GET("/:id", handler.GetPublic)
	}

	adminMiddlewares := opt.AdminMiddlewares
	if len(adminMiddlewares) == 0 {
		adminMiddlewares = []gin.HandlerFunc{
			requireAuth,
			server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleSuperAdmin, server.RoleAdmin),
		}
	}
	admin := router.Group("/admin/clubs", adminMiddlewares...)
	{
		admin.GET("", handler.ListAdmin)
		admin.GET("/:id", handler.GetAdmin)
		admin.POST("", handler.Create)
		admin.PUT("/:id", handler.Update)
		admin.DELETE("/:id", handler.Delete)
	}
}
