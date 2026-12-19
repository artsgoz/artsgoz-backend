package professor

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, adminMiddleware ...gin.HandlerFunc) {
	router.GET("/departments", handler.ListDepartments)

	professors := router.Group("/professors")
	{
		professors.GET("", handler.ListPublic)
		professors.GET("/filters", handler.GetFilters)
		professors.GET("/:id", handler.Get)
	}

	admin := router.Group("/admin/professors", adminMiddleware...)
	{
		admin.GET("", handler.ListAdmin)
		admin.GET("/:id", handler.GetAdmin)
		admin.POST("", handler.Create)
		admin.PUT("/:id", handler.Update)
		admin.DELETE("/:id", handler.Delete)
	}
}
