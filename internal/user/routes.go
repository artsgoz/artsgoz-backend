package user

import (
	"net/http"

	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Register(router *gin.RouterGroup, db *gorm.DB, requireAuth gin.HandlerFunc) {
	repository := NewUserRepository(db)
	handler := NewAdminHandler(NewAdminService(repository))
	RegisterAdminRoutes(router, handler, requireAuth, db)
}

func RegisterRoutes(router *gin.RouterGroup, adminHandler *AdminHandler, requireAuth gin.HandlerFunc) {
	RegisterAdminRoutes(router, adminHandler, requireAuth, nil)
}

func RegisterAdminRoutes(router *gin.RouterGroup, adminHandler *AdminHandler, requireAuth gin.HandlerFunc, _ *gorm.DB) {
	// Admin backoffice group
	adminGroup := router.Group("/admin", requireAuth)
	adminDashboardRoles := server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleSuperAdmin, server.RoleAdmin)
	adminCMSRoles := server.RequireRoles(server.RoleWriter, server.RoleStaff, server.RoleEditor, server.RoleSuperAdmin, server.RoleAdmin)
	adminGroup.GET("/dashboard", adminDashboardRoles, func(c *gin.Context) {
		role, _ := c.Get("role")
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to admin dashboard",
			"role":    role,
		})
	})
	adminGroup.GET("/users", adminDashboardRoles, adminHandler.GetAllUsers)
	adminGroup.PUT("/users/:id/role", server.RequireRoles(server.RoleSuperAdmin, server.RoleAdmin), adminHandler.UpdateUserRole)
	adminGroup.GET("/me", adminCMSRoles, adminHandler.GetProfile)
	adminGroup.PUT("/me", adminCMSRoles, adminHandler.UpdateProfile)
	adminGroup.PUT("/me/password", adminCMSRoles, adminHandler.ChangePassword)
	adminGroup.POST("/me/avatar", adminCMSRoles, adminHandler.UploadAvatar)
	adminGroup.POST("/avatar", adminCMSRoles, adminHandler.UploadAvatar)

	// User routes and aliases for personal profile
	userGroup := router.Group("/user", requireAuth)
	{
		userGroup.GET("/me", adminHandler.GetProfile)
		userGroup.PUT("/me", adminHandler.UpdateProfile)
		userGroup.PUT("/password", adminHandler.ChangePassword)
		userGroup.POST("/avatar", adminHandler.UploadAvatar)
		userGroup.GET("/pdpa", adminHandler.GetPDPA)
		userGroup.POST("/pdpa", adminHandler.RecordPDPA)
	}

	// Direct user profile aliases (GET /me is registered by auth.Register)
	router.PUT("/me", requireAuth, adminHandler.UpdateProfile)
	router.PUT("/me/password", requireAuth, adminHandler.ChangePassword)
	router.POST("/me/avatar", requireAuth, adminHandler.UploadAvatar)
	router.GET("/me/pdpa", requireAuth, adminHandler.GetPDPA)
	router.POST("/me/pdpa", requireAuth, adminHandler.RecordPDPA)
}
