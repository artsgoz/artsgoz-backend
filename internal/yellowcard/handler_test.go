package yellowcard_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/artsgoz/artsgoz-backend/internal/professor"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/artsgoz/artsgoz-backend/internal/user"
	"github.com/artsgoz/artsgoz-backend/internal/yellowcard"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type stubAuditRepo struct {
	logs []audit.AuditLog
}

func (r *stubAuditRepo) Create(_ context.Context, entry *audit.AuditLog) error {
	r.logs = append(r.logs, *entry)
	return nil
}

func (r *stubAuditRepo) List(_ context.Context, _ audit.ListFilter) ([]audit.AuditLog, int64, error) {
	return r.logs, int64(len(r.logs)), nil
}

func (r *stubAuditRepo) GetOverviewCounts(_ context.Context) (*audit.GozDashboardOverview, error) {
	return &audit.GozDashboardOverview{}, nil
}

type failingRepo struct {
	*stubRepo
	listErr error
}

func (r *failingRepo) List(ctx context.Context, filter yellowcard.ListFilter) ([]yellowcard.YellowCardRequest, int64, error) {
	if r.listErr != nil {
		return nil, 0, r.listErr
	}
	return r.stubRepo.List(ctx, filter)
}

func setupYellowCardRouter(repo yellowcard.Repository, auditSvc *audit.Service, userID, username, role string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api/v1")

	requireAuth := func(c *gin.Context) {
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false})
			return
		}
		c.Set("user_id", userID)
		c.Set("username", username)
		c.Set("user_role", role)
		c.Next()
	}

	h := yellowcard.NewHandler(yellowcard.NewService(repo), auditSvc)
	yellowcard.RegisterRoutes(api, h, requireAuth, yellowcard.RouteOptions{
		AdminMiddlewares:   []gin.HandlerFunc{requireAuth, server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleAdmin, server.RoleSuperAdmin)},
		AdvisorMiddlewares: []gin.HandlerFunc{requireAuth, server.RequireRoles(server.RoleAdvisor, server.RoleAdmin, server.RoleSuperAdmin)},
	})
	return r
}

func TestYellowCardHandler_RBACModerationAuditAndErrorMapping(t *testing.T) {
	baseRepo := newStubRepo()
	repo := &failingRepo{stubRepo: baseRepo}
	auditRepo := &stubAuditRepo{}
	auditSvc := audit.NewService(auditRepo)

	studentID := uuid.NewString()
	adminID := uuid.NewString()
	advisorUserID := uuid.NewString()
	profID := uuid.NewString()
	baseRepo.professors[profID] = &professor.Professor{ID: profID, Name: "อ.ที่ปรึกษา", Email: "adv@chula.ac.th"}
	baseRepo.users[advisorUserID] = &user.User{ID: advisorUserID, Username: "adv", Email: "adv@chula.ac.th", Role: "advisor", ProfessorID: &profID}

	studentRouter := setupYellowCardRouter(repo, auditSvc, studentID, "student1", "student")
	adminRouter := setupYellowCardRouter(repo, auditSvc, adminID, "AdminName01", "admin")
	advisorRouter := setupYellowCardRouter(repo, auditSvc, advisorUserID, "อ.ที่ปรึกษา", "advisor")

	// 1. Student submits a yellow card request
	createBody, _ := json.Marshal(map[string]any{
		"card_type":  "yellow",
		"advisor_id": profID,
		"student_snapshot": map[string]any{
			"name":       "นายนันทณิต",
			"student_id": "6940204555",
			"email":      "6940204555@student.chula.ac.th",
		},
		"subjects_snapshot": []map[string]any{
			{"course_code": "2200101", "name": "อารยธรรมมนุษย์", "term": "2/67", "credits": 3, "grade": "A", "section_type": "BASIC"},
		},
		"submit": true,
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/yellow-cards", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	studentRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /yellow-cards: got %d want 201 body=%s", rec.Code, rec.Body.String())
	}
	var createdResp struct {
		Data yellowcard.YellowCardRequest `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &createdResp)
	reqID := createdResp.Data.ID

	// 2. RBAC: student blocked from admin & advisor routes -> 403; advisor blocked from admin route -> 403
	rec = httptest.NewRecorder()
	studentRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/yellow-cards", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("student GET /admin/yellow-cards: got %d want 403", rec.Code)
	}
	rec = httptest.NewRecorder()
	advisorRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/yellow-cards", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("advisor GET /admin/yellow-cards: got %d want 403", rec.Code)
	}

	// 3. Admin lists pending tab with counts
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/yellow-cards?tab=pending", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("admin GET /admin/yellow-cards: got %d want 200", rec.Code)
	}
	var listResp struct {
		Data   []yellowcard.YellowCardRequest `json:"data"`
		Counts yellowcard.TabCounts           `json:"counts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil || len(listResp.Data) != 1 || listResp.Counts.Pending != 1 || listResp.Counts.Requests != 1 {
		t.Fatalf("unexpected admin list response: %s err=%v", rec.Body.String(), err)
	}

	// 4. Admin rejects -> 200, then edits rejection -> 200, then re-approves -> 200
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/yellow-cards/"+reqID+"/reject", strings.NewReader(`{"tags":["ข้อมูลไม่ครบ"],"note":"ขาดวิชาเอก"}`))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT reject: got %d want 200 body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/admin/yellow-cards/"+reqID+"/rejection", strings.NewReader(`{"tags":["ข้อมูลไม่ครบ","อื่นๆ"],"note":"แก้หมายเหตุ"}`))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH rejection: got %d want 200 body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/v1/admin/yellow-cards/"+reqID+"/approve", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT re-approve: got %d want 200 body=%s", rec.Code, rec.Body.String())
	}

	// 5. Invalid state transition (rejecting already-approved request) -> 409 Conflict
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/yellow-cards/"+reqID+"/reject", strings.NewReader(`{"tags":["other"],"note":"late"}`))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("PUT reject on approved: got %d want 409", rec.Code)
	}

	// 6. Advisor sees approved request and approves it -> 200
	rec = httptest.NewRecorder()
	advisorRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/advisor/yellow-cards", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), reqID) {
		t.Fatalf("GET /advisor/yellow-cards: code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	advisorRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/v1/advisor/yellow-cards/"+reqID+"/approve", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /advisor/yellow-cards/:id/approve: got %d want 200 body=%s", rec.Code, rec.Body.String())
	}

	// 7. Verify 4 audit log entries were recorded (reject, edit rejection, approve, advisor approve)
	if len(auditRepo.logs) != 4 {
		t.Fatalf("expected 4 audit log entries, got %d", len(auditRepo.logs))
	}

	// 8. DB error returns 500 without leaking raw DB string
	repo.listErr = errors.New("pq: secret db failure")
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/yellow-cards", nil))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "secret db failure") {
		t.Fatalf("GET /admin/yellow-cards DB error: code=%d body=%s", rec.Code, rec.Body.String())
	}
}
