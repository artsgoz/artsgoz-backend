package academic

import (
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, requireAuth gin.HandlerFunc, adminMiddleware ...gin.HandlerFunc) {
	// Public Curricula endpoints
	curricula := router.Group("/curricula")
	{
		curricula.GET("", handler.ListCurricula)
		curricula.GET("/:id", handler.GetCurriculum)
	}

	// Authenticated Student Credit Tracking endpoints
	tracking := router.Group("/credit-tracking", requireAuth)
	{
		tracking.GET("/profile", handler.GetProfile)
		tracking.PUT("/profile", handler.UpdateProfile)
		tracking.GET("/subjects", handler.GetSubjects)
		tracking.PUT("/subjects/:courseId", handler.UpsertStudentCourse)
		tracking.POST("/subjects/custom", handler.AddCustomSubject)
		tracking.DELETE("/subjects/custom/:courseId", handler.DeleteCustomSubject)
	}

	// Admin Curriculum & Course Management (fail-closed if no role middleware supplied)
	adminMiddlewares := []gin.HandlerFunc{requireAuth}
	if len(adminMiddleware) > 0 {
		adminMiddlewares = append(adminMiddlewares, adminMiddleware...)
	} else {
		adminMiddlewares = append(adminMiddlewares, server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleSuperAdmin, server.RoleAdmin))
	}
	admin := router.Group("/admin", adminMiddlewares...)
	{
		admin.POST("/curricula", handler.CreateCurriculum)
		admin.PUT("/curricula/:id", handler.UpdateCurriculum)
		admin.POST("/curricula/:id/sections", handler.CreateSection)
		admin.POST("/courses", handler.CreateCourse)
	}
}
