package cms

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

	// Public CMS read endpoints
	router.GET("/banners", handler.ListPublicBanners)
	router.GET("/events", handler.ListPublicEvents)
	router.GET("/about", handler.GetPublicAbout)

	// Admin CMS management endpoints (fail-closed if AdminMiddlewares not supplied)
	adminMiddlewares := opt.AdminMiddlewares
	if len(adminMiddlewares) == 0 {
		adminMiddlewares = []gin.HandlerFunc{
			requireAuth,
			server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleSuperAdmin, server.RoleAdmin),
		}
	}
	admin := router.Group("/admin", adminMiddlewares...)
	{
		admin.GET("/banners", handler.ListAdminBanners)
		admin.POST("/banners", handler.CreateBanner)
		admin.PUT("/banners/:id", handler.UpdateBanner)
		admin.DELETE("/banners/:id", handler.DeleteBanner)

		admin.GET("/events", handler.ListAdminEvents)
		admin.POST("/events", handler.CreateEvent)
		admin.PUT("/events/:id", handler.UpdateEvent)
		admin.DELETE("/events/:id", handler.DeleteEvent)
		admin.POST("/events/sync-google", handler.SyncGoogleCalendar)

		admin.GET("/about", handler.GetAdminAbout)
		admin.PUT("/about", handler.SaveAdminAbout)
	}
}
