package server

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// New creates the Gin engine. Feature routes are registered by their modules.
func New(mode string, allowedOrigins ...string) *gin.Engine {
	gin.SetMode(mode)
	engine := gin.New()
	registerMiddleware(engine, allowedOrigins)

	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return engine
}

func RegisterHealthz(engine *gin.Engine, check func(ctx context.Context) error) {
	engine.GET("/healthz", func(c *gin.Context) {
		if check == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()
		if err := check(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}
