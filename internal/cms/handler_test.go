package cms_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/cms"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type failingCMSRepo struct {
	*stubRepo
	listBannersErr error
}

func (r *failingCMSRepo) ListBanners(ctx context.Context, includeInactive bool) ([]cms.Banner, error) {
	if r.listBannersErr != nil {
		return nil, r.listBannersErr
	}
	return r.stubRepo.ListBanners(ctx, includeInactive)
}

func setupCMSRouter(repo cms.Repository, fetcher cms.ICalFetcher, userID, role string) *gin.Engine {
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

	h := cms.NewHandler(cms.NewService(repo, fetcher))
	cms.RegisterRoutes(api, h, requireAuth, cms.RouteOptions{
		AdminMiddlewares: []gin.HandlerFunc{requireAuth, server.RequireRoles(server.RoleAdmin, server.RoleEditor)},
	})
	return r
}

func TestCMSHandler_PublicAdminIsolationValidationAndSync(t *testing.T) {
	repo := &failingCMSRepo{stubRepo: newStubRepo()}
	fetcher := &stubFetcher{
		payload: "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:cal-1\nSUMMARY:Arts Open House\nDTSTART:20260910\nEND:VEVENT\nEND:VCALENDAR",
	}
	svc := cms.NewService(repo, fetcher)
	ctx := context.Background()
	uid := uuid.NewString()

	activeBanner, _ := svc.CreateBanner(ctx, cms.CreateBannerInput{Title: "Active Slide", Order: 1})
	inactiveFlag := false
	_, _ = svc.CreateBanner(ctx, cms.CreateBannerInput{Title: "Draft Slide", Order: 2, IsActive: &inactiveFlag})

	publicRouter := setupCMSRouter(repo, fetcher, uid, "member")
	adminRouter := setupCMSRouter(repo, fetcher, uid, "admin")

	// 1. Public GET /banners returns only active slides
	rec := httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/banners", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /banners: got %d want 200", rec.Code)
	}
	var bannersResp struct {
		Data []cms.Banner `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &bannersResp); err != nil || len(bannersResp.Data) != 1 || bannersResp.Data[0].ID != activeBanner.ID {
		t.Fatalf("expected 1 active banner, got %#v err=%v", bannersResp.Data, err)
	}

	// 2. Member blocked on /admin/banners (403); Admin sees both slides
	rec = httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/banners", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("GET /admin/banners as member: got %d want 403", rec.Code)
	}
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/banners", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/banners as admin: got %d want 200", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &bannersResp); err != nil || len(bannersResp.Data) != 2 {
		t.Fatalf("expected 2 banners for admin, got %d err=%v", len(bannersResp.Data), err)
	}

	// 3. Partial PUT /admin/banners/:id preserves title while changing order
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/banners/"+activeBanner.ID, strings.NewReader(`{"order":5}`))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"title":"Active Slide"`) {
		t.Fatalf("partial PUT /admin/banners/:id: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 4. POST /admin/events/sync-google syncs .ics events & GET /admin/events returns googleSync
	syncBody, _ := json.Marshal(map[string]any{
		"calendarId": "arts@group.calendar.google.com",
		"enabled":    true,
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/events/sync-google", bytes.NewReader(syncBody))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"synced":1`) {
		t.Fatalf("POST /admin/events/sync-google: code=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/events", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"googleSync"`) || !strings.Contains(rec.Body.String(), "Arts Open House") {
		t.Fatalf("GET /admin/events: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 5. PUT /admin/about & GET /about
	aboutBody := `{"academicYear":"2569","title":"ก.อศ. อักษรฯ","visionPoints":["โปร่งใส"]}`
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/about", strings.NewReader(aboutBody))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /admin/about: got %d want 200 body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/about", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ก.อศ. อักษรฯ") {
		t.Fatalf("GET /about: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 6. DB error returns 500 without leaking raw DB string
	repo.listBannersErr = errors.New("pq: confidential banner db error")
	rec = httptest.NewRecorder()
	publicRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/banners", nil))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "confidential banner db error") {
		t.Fatalf("GET /banners DB error: code=%d body=%s", rec.Code, rec.Body.String())
	}
}
