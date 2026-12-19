package audit

import "github.com/gin-gonic/gin"

func RegisterAdminRoutes(admin *gin.RouterGroup, handler *Handler) {
	admin.GET("/audit-logs", handler.ListAuditLogs)
	admin.GET("/audit-logs/export", handler.ExportAuditLogs)
	admin.GET("/goz-overview", handler.GetGozOverview)
	admin.GET("/goz-overview/export", handler.ExportGozOverview)
}
