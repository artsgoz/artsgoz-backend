package academic

import "github.com/gin-gonic/gin"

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

	// Admin Curriculum & Course Management
	admin := router.Group("/admin", append([]gin.HandlerFunc{requireAuth}, adminMiddleware...)...)
	{
		admin.POST("/curricula", handler.CreateCurriculum)
		admin.POST("/curricula/:id/sections", handler.CreateSection)
		admin.POST("/courses", handler.CreateCourse)
	}
}
