package server

import "github.com/gin-gonic/gin"

// UserID returns the authenticated user's ID from the Gin context, if present.
func UserID(c *gin.Context) string {
	if id := c.GetString(contextKeyUserID); id != "" {
		return id
	}
	return c.GetString("uid")
}

// WriteError writes a standardized JSON error response envelope.
func WriteError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"success": false,
		"error":   gin.H{"code": code, "message": message},
		"message": message,
	})
}
