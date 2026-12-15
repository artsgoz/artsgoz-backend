package audit

import (
	"log"
	"strings"

	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

// RecordFromContext records an admin audit entry extracted from the current Gin request context.
// It is a no-op when svc is nil and logs persistence failures without failing the primary HTTP action.
func RecordFromContext(c *gin.Context, svc *Service, action, entityType, entityID, detail, status string) {
	if svc == nil || c == nil {
		return
	}
	actorName := strings.TrimSpace(c.GetString("username"))
	if actorName == "" {
		actorName = "Admin"
	}
	actorRole := strings.TrimSpace(c.GetString("user_role"))
	if actorRole == "" {
		actorRole = strings.TrimSpace(c.GetString("role"))
	}
	if actorRole == "" {
		actorRole = "admin"
	}
	if _, err := svc.Record(c.Request.Context(), RecordInput{
		ActorID:    server.UserID(c),
		ActorName:  actorName,
		ActorRole:  actorRole,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Detail:     detail,
		IPDevice:   c.ClientIP(),
		Status:     status,
	}); err != nil {
		log.Printf("audit record failed (%s %s/%s): %v", action, entityType, entityID, err)
	}
}
