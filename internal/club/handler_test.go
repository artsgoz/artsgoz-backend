package club_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/club"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type failingClubRepo struct {
	*stubRepo
	listErr   error
	createErr error
}

func (r *failingClubRepo) Create(ctx context.Context, c *club.Club) error {
	if r.createErr != nil {
		return r.createErr
	}
	return r.stubRepo.Create(ctx, c)
}

func (r *failingClubRepo) List(ctx context.Context, filter club.ListFilter) ([]club.Club, int64, error) {
	if r.listErr != nil {
		return nil, 0, r.listErr
	}
	return r.stubRepo.List(ctx, filter)
}

func setupClubRouter(repo club.Repository, userID, role string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api/v1")

	requireAuth := func(c *gin.Context) {
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false})
			return
		}
		c.Set("user_id", userID)
		c.Set("user_role", role)
		c.Next()
	}

	h := club.NewHandler(club.NewService(repo))
	club.RegisterRoutes(api, h, requireAuth, club.RouteOptions{
		AdminMiddlewares: []gin.HandlerFunc{requireAuth, server.RequireRoles(server.RoleAdmin, server.RoleEditor)},
	})
	return r
}

func TestClubHandler_PublicIsolationAdminAccessAndValidation(t *testing.T) {
	baseRepo := newStubRepo()
	repo := &failingClubRepo{stubRepo: baseRepo}
	svc := club.NewService(repo)
	ctx := context.Background()
	userID := uuid.NewString()

	activeClub, err := svc.Create(ctx, club.UpsertInput{
		Slug:     "club-drama",
		Name:     "ชมรมละครเวทีอักษรฯ",
		Category: "ศิลปะการแสดง",
	})
	if err != nil {
		t.Fatalf("Create active club: %v", err)
	}
	inactiveFlag := false
	inactiveClub, err := svc.Create(ctx, club.UpsertInput{
		Slug:     "club-archived",
		Name:     "ชมรมปิดตัว",
		IsActive: &inactiveFlag,
	})
	if err != nil {
		t.Fatalf("Create inactive club: %v", err)
	}

	publicRouter := setupClubRouter(repo, userID, "member")
	adminRouter := setupClubRouter(repo, userID, "admin")

	// 1. Public GET /clubs?include_inactive=true MUST NOT return inactive clubs
	rec := httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/clubs?include_inactive=true", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /clubs: got %d want 200", rec.Code)
	}
	var listResp struct {
		Data []club.Club `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(listResp.Data) != 1 || listResp.Data[0].ID != activeClub.ID {
		t.Fatalf("expected only active club, got %#v", listResp.Data)
	}

	// 2. Public GET /clubs/:id works by slug for active club, returns 404 for inactive club
	rec = httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/clubs/club-drama", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /clubs/club-drama: got %d want 200", rec.Code)
	}
	rec = httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/clubs/"+inactiveClub.Slug, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /clubs/club-archived: got %d want 404", rec.Code)
	}

	// 3. Member cannot access /admin/clubs -> 403; admin sees inactive club
	rec = httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/clubs", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("GET /admin/clubs as member: got %d want 403", rec.Code)
	}
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/clubs?include_inactive=true", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/clubs: got %d want 200", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil || len(listResp.Data) != 2 {
		t.Fatalf("expected 2 clubs for admin include_inactive, got %d err=%v", len(listResp.Data), err)
	}
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/clubs/"+inactiveClub.ID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/clubs/:id inactive: got %d want 200", rec.Code)
	}

	// 4. Unsafe URL rejected -> 400
	badPayload, _ := json.Marshal(map[string]any{
		"name":      "Bad Club",
		"image_url": "javascript:alert(1)",
	})
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/clubs", bytes.NewReader(badPayload))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /admin/clubs bad URL: got %d want 400", rec.Code)
	}

	// 5. Partial update preserves omitted fields (category, slug); duplicate slug returns 409
	patchPayload := `{"description":"Updated club description"}`
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/clubs/"+activeClub.ID, strings.NewReader(patchPayload))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /admin/clubs/:id partial: got %d want 200 body=%s", rec.Code, rec.Body.String())
	}
	var clubResp struct {
		Data club.Club `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &clubResp); err != nil ||
		clubResp.Data.Name != "ชมรมละครเวทีอักษรฯ" ||
		clubResp.Data.Description != "Updated club description" {
		t.Fatalf("partial update wiped fields: %#v err=%v", clubResp.Data, err)
	}

	// UUID-shaped slug rejected -> 400
	uuidSlugPayload, _ := json.Marshal(map[string]any{
		"name": "UUID Slug Club",
		"slug": uuid.NewString(),
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/clubs", bytes.NewReader(uuidSlugPayload))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /admin/clubs UUID slug: got %d want 400", rec.Code)
	}

	// Duplicate slug conflict -> 409
	repo.createErr = club.ErrConflict
	dupPayload, _ := json.Marshal(map[string]any{"name": "Dup Club", "slug": "club-drama"})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/clubs", bytes.NewReader(dupPayload))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("POST /admin/clubs duplicate slug: got %d want 409 body=%s", rec.Code, rec.Body.String())
	}
	repo.createErr = nil

	// 6. DB error returns 500 without leaking raw DB message
	repo.listErr = errors.New("pq: secret db error")
	rec = httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/clubs", nil))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "secret db error") {
		t.Fatalf("GET /clubs DB error: code=%d body=%s", rec.Code, rec.Body.String())
	}
}
