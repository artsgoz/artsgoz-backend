package audit_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
)

type failingAuditRepo struct {
	*stubRepo
	listErr     error
	overviewErr error
}

func (r *failingAuditRepo) List(ctx context.Context, filter audit.ListFilter) ([]audit.AuditLog, int64, error) {
	if r.listErr != nil {
		return nil, 0, r.listErr
	}
	return r.stubRepo.List(ctx, filter)
}

func (r *failingAuditRepo) GetOverviewCounts(ctx context.Context) (*audit.GozDashboardOverview, error) {
	if r.overviewErr != nil {
		return nil, r.overviewErr
	}
	return r.stubRepo.GetOverviewCounts(ctx)
}

func setupAuditRouter(repo audit.Repository, role string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	requireAuth := func(c *gin.Context) {
		if role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false})
			return
		}
		c.Set("user_id", "00000000-0000-0000-0000-000000000001")
		c.Set("user_role", role)
		c.Next()
	}
	admin := r.Group("/api/v1/admin", requireAuth, server.RequireRoles(server.RoleAdmin, server.RoleEditor))
	audit.RegisterAdminRoutes(admin, audit.NewHandler(audit.NewService(repo)))
	return r
}

func TestAuditHandler_LogsOverviewCSVAndErrors(t *testing.T) {
	repo := &failingAuditRepo{stubRepo: &stubRepo{}}
	svc := audit.NewService(repo)
	_, err := svc.Record(context.Background(), audit.RecordInput{
		ActorName:  "Admin One",
		ActorRole:  "admin",
		Action:     "อนุมัติรีวิวฝึกงาน",
		EntityType: "review",
		Detail:     "=HYPERLINK(\"http://evil\")",
		Status:     "approved",
		IPDevice:   "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}

	_, err = svc.Record(context.Background(), audit.RecordInput{
		ActorName:  "Admin Two",
		ActorRole:  "admin",
		Action:     "  +cmd|' /C calc'!A0",
		EntityType: "document",
		EntityID:   "doc-123",
		Detail:     "\n=1+1",
		Status:     "approved",
		IPDevice:   "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("Record 2: %v", err)
	}

	adminRouter := setupAuditRouter(repo, "admin")
	memberRouter := setupAuditRouter(repo, "member")

	// 1. Member cannot access admin audit endpoints -> 403
	rec := httptest.NewRecorder()
	memberRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit-logs", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("GET /admin/audit-logs as member: got %d want 403", rec.Code)
	}

	// 2. GET /admin/audit-logs returns recorded entry
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit-logs?days=-5", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/audit-logs: got %d want 200", rec.Code)
	}
	var listResp struct {
		Success bool             `json:"success"`
		Data    []audit.AuditLog `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil || !listResp.Success || len(listResp.Data) != 2 {
		t.Fatalf("unexpected audit logs response: %s err=%v", rec.Body.String(), err)
	}

	// 3. GET /admin/audit-logs/export returns UTF-8 BOM CSV with formula neutralization
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit-logs/export", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/audit-logs/export: got %d want 200", rec.Code)
	}
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/csv") ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), "artsgoz-audit-logs-") {
		t.Fatalf("unexpected CSV headers: %v", rec.Header())
	}
	body := rec.Body.String()
	if !strings.HasPrefix(body, "\xEF\xBB\xBF") ||
		!strings.Contains(body, "'=HYPERLINK") ||
		!strings.Contains(body, "doc-123") ||
		!strings.Contains(body, "'+cmd") {
		t.Fatalf("expected BOM, Entity ID, and neutralized formulas in CSV, got: %q", body)
	}

	// 4. GET /admin/goz-overview & /export
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/goz-overview", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/goz-overview: got %d want 200", rec.Code)
	}
	var ovResp struct {
		Data audit.GozDashboardOverview `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &ovResp); err != nil || ovResp.Data.TotalUsers != 42 {
		t.Fatalf("unexpected goz-overview response: %s err=%v", rec.Body.String(), err)
	}

	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/goz-overview/export", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Total Users,42") {
		t.Fatalf("GET /admin/goz-overview/export: code=%d body=%q", rec.Code, rec.Body.String())
	}

	// 5. DB error returns 500 without leaking raw DB message
	repo.overviewErr = errors.New("pq: internal overview error")
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/goz-overview", nil))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "internal overview error") {
		t.Fatalf("GET /admin/goz-overview error: code=%d body=%s", rec.Code, rec.Body.String())
	}
}
