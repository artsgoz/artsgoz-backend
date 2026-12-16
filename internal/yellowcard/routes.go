package yellowcard

import (
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

type RouteOptions struct {
	AdminMiddlewares   []gin.HandlerFunc
	AdvisorMiddlewares []gin.HandlerFunc
}

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, requireAuth gin.HandlerFunc, opts ...RouteOptions) {
	var opt RouteOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	// Authenticated student yellow/blue card endpoints
	student := router.Group("/yellow-cards", requireAuth)
	{
		student.GET("/prefill", handler.Prefill)
		student.GET("/me", handler.ListMine)
		student.GET("/:id", handler.GetMine)
		student.POST("", handler.Create)
		student.PUT("/:id", handler.UpdateMine)
		student.POST("/:id/submit", handler.SubmitMine)
	}

	// Admin Process & Approval endpoints (fail-closed if AdminMiddlewares not supplied)
	adminMiddlewares := opt.AdminMiddlewares
	if len(adminMiddlewares) == 0 {
		adminMiddlewares = []gin.HandlerFunc{
			requireAuth,
			server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleSuperAdmin, server.RoleAdmin),
		}
	}
	admin := router.Group("/admin/yellow-cards", adminMiddlewares...)
	{
		admin.GET("", handler.ListAdmin)
		admin.GET("/logs", handler.ListAdminLogs)
		admin.GET("/:id", handler.GetAdmin)
		admin.PUT("/:id/approve", handler.ApproveAdmin)
		admin.PUT("/:id/reject", handler.RejectAdmin)
		admin.PATCH("/:id/rejection", handler.UpdateRejectionAdmin)
	}

	// Advisor approval endpoints (fail-closed if AdvisorMiddlewares not supplied)
	advisorMiddlewares := opt.AdvisorMiddlewares
	if len(advisorMiddlewares) == 0 {
		advisorMiddlewares = []gin.HandlerFunc{
			requireAuth,
			server.RequireRoles(server.RoleAdvisor, server.RoleAdmin, server.RoleSuperAdmin),
		}
	}
	advisor := router.Group("/advisor/yellow-cards", advisorMiddlewares...)
	{
		advisor.GET("", handler.ListAdvisor)
		advisor.PUT("/:id/approve", handler.ApproveAdvisor)
		advisor.POST("/approve-batch", handler.ApproveAdvisorBatch)
	}
}
