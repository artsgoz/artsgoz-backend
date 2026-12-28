package internship_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/artsgoz/artsgoz-backend/internal/internship"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type failingRepo struct {
	*stubRepo
	createReviewErr error
}

func (r *failingRepo) CreateReview(ctx context.Context, rev *internship.Review) error {
	if r.createReviewErr != nil {
		return r.createReviewErr
	}
	return r.stubRepo.CreateReview(ctx, rev)
}

func setupInternshipRouter(repo internship.Repository, userID, role string, rateLimit gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api/v1")

	requireAuth := func(c *gin.Context) {
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false})
			return
		}
		c.Set("user_id", userID)
		c.Set("username", "student1")
		c.Set("user_role", role)
		c.Next()
	}
	optionalAuth := func(c *gin.Context) {
		if userID != "" {
			c.Set("user_id", userID)
			c.Set("user_role", role)
		}
		c.Next()
	}

	h := internship.NewHandler(internship.NewService(repo))
	internship.RegisterRoutes(api, h, requireAuth, internship.RouteOptions{
		OptionalAuth:     optionalAuth,
		AdminMiddlewares: []gin.HandlerFunc{requireAuth, server.RequireRoles(server.RoleAdmin, server.RoleEditor)},
		ReviewRateLimit:  rateLimit,
	})
	return r
}

func TestInternshipHandler_PublicIsolationOptionalAuthAndPartialUpdate(t *testing.T) {
	baseRepo := newStubRepo()
	repo := &failingRepo{stubRepo: baseRepo}
	svc := internship.NewService(repo)
	ctx := context.Background()
	userID := uuid.NewString()

	deadline := "2027-06-30"
	activeItem, err := svc.CreateInternship(ctx, internship.UpsertInternshipInput{
		Company:     "Active Co",
		Position:    "Translator",
		Detail:      "Initial detail",
		Location:    "Bangkok",
		ApplyURL:    "https://example.com/apply",
		LanguageTag: "japanese",
		Deadline:    &deadline,
	})
	if err != nil {
		t.Fatalf("CreateInternship active: %v", err)
	}
	inactiveFlag := false
	inactiveItem, err := svc.CreateInternship(ctx, internship.UpsertInternshipInput{
		Company:     "Closed Co",
		Position:    "Old Intern",
		LanguageTag: "english",
		IsActive:    &inactiveFlag,
	})
	if err != nil {
		t.Fatalf("CreateInternship inactive: %v", err)
	}
	if err := svc.AddBookmark(ctx, userID, activeItem.ID); err != nil {
		t.Fatalf("AddBookmark: %v", err)
	}

	publicRouter := setupInternshipRouter(repo, userID, "member", server.RateLimit(2, time.Minute))

	// 1. Public GET /internships?include_inactive=true MUST NOT return inactive items
	rec := httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/internships?include_inactive=true", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /internships: got %d want 200", rec.Code)
	}
	var listResp struct {
		Data []internship.Internship `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(listResp.Data) != 1 || listResp.Data[0].ID != activeItem.ID {
		t.Fatalf("expected only active item, got %#v", listResp.Data)
	}

	// 2. Public GET /internships/:id populates is_bookmarked via OptionalAuth
	rec = httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/internships/"+activeItem.ID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /internships/:id active: got %d want 200", rec.Code)
	}
	var detailResp struct {
		Data internship.Internship `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &detailResp); err != nil {
		t.Fatalf("unmarshal detail: %v", err)
	}
	if !detailResp.Data.IsBookmarked {
		t.Fatalf("expected is_bookmarked=true on public detail for bookmarked user")
	}

	// 3. Public GET /internships/:id and POST bookmark on inactive item -> 404
	rec = httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/internships/"+inactiveItem.ID, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /internships/:id inactive: got %d want 404", rec.Code)
	}
	rec = httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/internships/"+inactiveItem.ID+"/bookmark", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("POST bookmark inactive: got %d want 404", rec.Code)
	}

	// 4. Admin GET /admin/internships?include_inactive=true & GET /admin/internships/:id see inactive items
	adminRouter := setupInternshipRouter(repo, userID, "admin", nil)
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/internships?include_inactive=true", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/internships: got %d want 200", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil || len(listResp.Data) != 2 {
		t.Fatalf("expected 2 items for admin include_inactive, got %d err=%v", len(listResp.Data), err)
	}
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/internships/"+inactiveItem.ID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/internships/:id inactive: got %d want 200", rec.Code)
	}

	// 5. Partial update on PUT /admin/internships/:id preserves omitted fields (detail, location, deadline)
	patchPayload := `{"position":"Senior Translator Intern"}`
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/internships/"+activeItem.ID, strings.NewReader(patchPayload))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /admin/internships/:id partial: got %d want 200 body=%s", rec.Code, rec.Body.String())
	}
	var updatedResp struct {
		Data internship.Internship `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &updatedResp)
	if updatedResp.Data.Position != "Senior Translator Intern" || updatedResp.Data.Detail != "Initial detail" || updatedResp.Data.Deadline == nil {
		t.Fatalf("partial update wiped fields: %#v", updatedResp.Data)
	}

	// 6. Invalid URL scheme rejected -> 400
	badURLPayload, _ := json.Marshal(map[string]any{
		"company":   "Bad Co",
		"position":  "Intern",
		"apply_url": "javascript:alert(1)",
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/internships", bytes.NewReader(badURLPayload))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /admin/internships javascript URL: got %d want 400", rec.Code)
	}

	// 7. DB error on POST /reviews -> 500 without leaking raw error; rate limit -> 429 on 3rd request
	repo.createReviewErr = errors.New("pq: confidential db failure")
	revPayload := `{"company":"Active Co","role":"Intern","content":"Great!","rating":5}`
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/reviews", strings.NewReader(revPayload))
	req.Header.Set("Content-Type", "application/json")
	publicRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "confidential db failure") {
		t.Fatalf("POST /reviews DB error: code=%d body=%s", rec.Code, rec.Body.String())
	}
	repo.createReviewErr = nil

	// 2nd request succeeds (201), 3rd request hits rate limit (429)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/reviews", strings.NewReader(revPayload))
	req.Header.Set("Content-Type", "application/json")
	publicRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("2nd POST /reviews: got %d want 201", rec.Code)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/reviews", strings.NewReader(revPayload))
	req.Header.Set("Content-Type", "application/json")
	publicRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("3rd POST /reviews rate limit: got %d want 429", rec.Code)
	}
}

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

func TestInternshipHandler_RecordsAuditLogsOnModeration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newStubRepo()
	svc := internship.NewService(repo)
	auditRepo := &stubAuditRepo{}
	auditSvc := audit.NewService(auditRepo)

	userID := uuid.NewString()
	rev, err := svc.CreateReview(context.Background(), userID, "student1", internship.CreateReviewInput{
		Company: "Audit Co",
		Role:    "Intern",
		Content: "Great mentorship!",
		Rating:  5,
	})
	if err != nil {
		t.Fatalf("CreateReview: %v", err)
	}

	r := gin.New()
	api := r.Group("/api/v1")
	requireAuth := func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Set("username", "admin1")
		c.Set("user_role", "admin")
		c.Next()
	}
	h := internship.NewHandler(svc, auditSvc)
	internship.RegisterRoutes(api, h, requireAuth, internship.RouteOptions{
		AdminMiddlewares: []gin.HandlerFunc{requireAuth, server.RequireRoles(server.RoleAdmin)},
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/v1/admin/reviews/"+rev.ID+"/approve", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("approve review: got %d want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/reviews/"+rev.ID+"/reject", strings.NewReader(`{"reason":"ข้อมูลไม่ครบ"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("reject review: got %d want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/admin/reviews/"+rev.ID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("delete review: got %d want 200", rec.Code)
	}

	if len(auditRepo.logs) != 3 {
		t.Fatalf("expected 3 audit logs (approve, reject, delete), got %d", len(auditRepo.logs))
	}
	if auditRepo.logs[0].Status != "approved" || auditRepo.logs[1].Status != "denied" || auditRepo.logs[1].Detail != "ข้อมูลไม่ครบ" || auditRepo.logs[2].EntityType != "review" {
		t.Fatalf("unexpected audit log entries: %#v", auditRepo.logs)
	}
}

func TestInternshipHandler_ReviewBookmarksMyReviewsHideAndIdempotency(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newStubRepo()
	svc := internship.NewService(repo)
	auditRepo := &stubAuditRepo{}
	auditSvc := audit.NewService(auditRepo)

	studentID := uuid.NewString()
	adminID := uuid.NewString()

	r := gin.New()
	api := r.Group("/api/v1")
	requireAuth := func(c *gin.Context) {
		uid := c.GetHeader("X-User-ID")
		role := c.GetHeader("X-User-Role")
		if uid == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Set("user_id", uid)
		c.Set("username", "tester")
		c.Set("user_role", role)
		c.Next()
	}
	optionalAuth := func(c *gin.Context) {
		if uid := c.GetHeader("X-User-ID"); uid != "" {
			c.Set("user_id", uid)
			c.Set("user_role", c.GetHeader("X-User-Role"))
		}
		c.Next()
	}
	h := internship.NewHandler(svc, auditSvc)
	internship.RegisterRoutes(api, h, requireAuth, internship.RouteOptions{
		OptionalAuth:     optionalAuth,
		AdminMiddlewares: []gin.HandlerFunc{requireAuth, server.RequireRoles(server.RoleAdmin)},
	})

	// 1. Student submits review -> 201 and creates pending audit log
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/v1/reviews", strings.NewReader(`{"company":"Bookmark Co","role":"Intern","content":"Helpful team","rating":5}`))
	reqCreate.Header.Set("Content-Type", "application/json")
	reqCreate.Header.Set("X-User-ID", studentID)
	reqCreate.Header.Set("X-User-Role", "member")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, reqCreate)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /reviews expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var createRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &createRes)
	revID := createRes.Data.ID

	if len(auditRepo.logs) != 1 || auditRepo.logs[0].Status != "pending" {
		t.Fatalf("expected pending audit log on POST /reviews, got %#v", auditRepo.logs)
	}

	// 2. Student can view own pending review via GET /reviews/me
	reqMe := httptest.NewRequest(http.MethodGet, "/api/v1/reviews/me", nil)
	reqMe.Header.Set("X-User-ID", studentID)
	reqMe.Header.Set("X-User-Role", "member")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqMe)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /reviews/me expected 200, got %d", rec.Code)
	}
	var myReviews struct {
		Data []internship.Review `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &myReviews)
	if len(myReviews.Data) != 1 || myReviews.Data[0].Status != "pending" {
		t.Fatalf("unexpected /reviews/me: %#v", myReviews.Data)
	}

	// 3. Cannot bookmark a pending review -> 404
	reqBMPending := httptest.NewRequest(http.MethodPost, "/api/v1/reviews/"+revID+"/bookmark", nil)
	reqBMPending.Header.Set("X-User-ID", studentID)
	reqBMPending.Header.Set("X-User-Role", "member")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqBMPending)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("bookmark pending review expected 404, got %d", rec.Code)
	}

	// 4. Admin approves review -> 200; duplicate approve -> 409 Conflict
	reqApp := httptest.NewRequest(http.MethodPut, "/api/v1/admin/reviews/"+revID+"/approve", nil)
	reqApp.Header.Set("X-User-ID", adminID)
	reqApp.Header.Set("X-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqApp)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve expected 200, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqApp)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate approve expected 409, got %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Bookmark approved review, verify GET /reviews and GET /reviews/bookmarks
	reqBM := httptest.NewRequest(http.MethodPost, "/api/v1/reviews/"+revID+"/bookmark", nil)
	reqBM.Header.Set("X-User-ID", studentID)
	reqBM.Header.Set("X-User-Role", "member")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqBM)
	if rec.Code != http.StatusOK {
		t.Fatalf("bookmark approved review expected 200, got %d", rec.Code)
	}

	reqList := httptest.NewRequest(http.MethodGet, "/api/v1/reviews", nil)
	reqList.Header.Set("X-User-ID", studentID)
	reqList.Header.Set("X-User-Role", "member")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqList)
	var pubList struct {
		Data []internship.Review `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &pubList)
	if len(pubList.Data) != 1 || !pubList.Data[0].IsBookmarked {
		t.Fatalf("expected is_bookmarked=true on public list, got %#v", pubList.Data)
	}

	reqBMList := httptest.NewRequest(http.MethodGet, "/api/v1/reviews/bookmarks", nil)
	reqBMList.Header.Set("X-User-ID", studentID)
	reqBMList.Header.Set("X-User-Role", "member")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqBMList)
	var bmList struct {
		Data []internship.Review `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &bmList)
	if len(bmList.Data) != 1 || bmList.Data[0].ID != revID {
		t.Fatalf("expected 1 bookmarked review, got %#v", bmList.Data)
	}

	// 6. Admin hides approved review -> 200; duplicate hide -> 409 Conflict
	reqHide := httptest.NewRequest(http.MethodPut, "/api/v1/admin/reviews/"+revID+"/hide", nil)
	reqHide.Header.Set("X-User-ID", adminID)
	reqHide.Header.Set("X-User-Role", "admin")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqHide)
	if rec.Code != http.StatusOK {
		t.Fatalf("hide expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqHide)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate hide expected 409, got %d", rec.Code)
	}

	// Hidden review disappears from public list and bookmarks
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqList)
	pubList.Data = nil
	_ = json.Unmarshal(rec.Body.Bytes(), &pubList)
	if len(pubList.Data) != 0 {
		t.Fatalf("expected hidden review excluded from public list, got %#v", pubList.Data)
	}
}
