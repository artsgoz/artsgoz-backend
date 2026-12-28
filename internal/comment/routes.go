package comment

import "github.com/gin-gonic/gin"

type RouteOptions struct {
	AdminMiddlewares []gin.HandlerFunc
	CreateRateLimit  gin.HandlerFunc
}

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, opts ...RouteOptions) {
	var opt RouteOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	createChain := []gin.HandlerFunc{}
	if opt.CreateRateLimit != nil {
		createChain = append(createChain, opt.CreateRateLimit)
	}
	createChain = append(createChain, handler.Create)

	deleteChain := append([]gin.HandlerFunc{}, opt.AdminMiddlewares...)
	deleteChain = append(deleteChain, handler.Delete)

	comments := router.Group("/comments")
	{
		comments.GET("", handler.List)
		comments.POST("", createChain...)
		comments.DELETE("/:id", deleteChain...)
	}

	articles := router.Group("/articles/:id/comments")
	{
		articles.GET("", handler.List)
		articles.POST("", createChain...)
	}
}
