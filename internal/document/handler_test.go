package document_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/document"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type failingDocRepo struct {
	*stubRepo
	listErr error
}

func (r *failingDocRepo) List(ctx context.Context, filter document.ListFilter) ([]document.Document, int64, error) {
	if r.listErr != nil {
		return nil, 0, r.listErr
	}
	return r.stubRepo.List(ctx, filter)
}

func setupDocumentRouter(repo document.Repository, userID, role string) *gin.Engine {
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
	optionalAuth := func(c *gin.Context) {
		if userID != "" {
			c.Set("user_id", userID)
			c.Set("user_role", role)
		}
		c.Next()
	}

	h := document.NewHandler(document.NewService(repo))
	document.RegisterRoutes(api, h, requireAuth, document.RouteOptions{
		OptionalAuth:     optionalAuth,
		AdminMiddlewares: []gin.HandlerFunc{requireAuth, server.RequireRoles(server.RoleAdmin, server.RoleEditor)},
	})
	return r
}

func TestDocumentHandler_PublicIsolationOptionalAuthAndValidation(t *testing.T) {
	baseRepo := newStubRepo()
	repo := &failingDocRepo{stubRepo: baseRepo}
	svc := document.NewService(repo)
	ctx := context.Background()
	userID := uuid.NewString()

	activeDoc, err := svc.Create(ctx, document.UpsertInput{
		Name:     "คำร้อง จท.26",
		Category: "courses",
		FileURL:  "https://example.com/jt26.pdf",
	})
	if err != nil {
		t.Fatalf("Create active doc: %v", err)
	}
	inactiveFlag := false
	inactiveDoc, err := svc.Create(ctx, document.UpsertInput{
		Name:     "เอกสารเก่า",
		Category: "others",
		FileURL:  "https://example.com/old.pdf",
		IsActive: &inactiveFlag,
	})
	if err != nil {
		t.Fatalf("Create inactive doc: %v", err)
	}
	if err := svc.AddBookmark(ctx, userID, activeDoc.ID); err != nil {
		t.Fatalf("AddBookmark: %v", err)
	}

	memberRouter := setupDocumentRouter(repo, userID, "member")
	anonRouter := setupDocumentRouter(repo, "", "")
	adminRouter := setupDocumentRouter(repo, userID, "admin")

	// 1. Public GET /documents?include_inactive=true MUST ignore include_inactive
	rec := httptest.NewRecorder()
	memberRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/documents?include_inactive=true", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /documents: got %d want 200", rec.Code)
	}
	var listResp struct {
		Data []document.Document `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(listResp.Data) != 1 || listResp.Data[0].ID != activeDoc.ID || !listResp.Data[0].IsBookmarked {
		t.Fatalf("expected only active bookmarked doc, got %#v", listResp.Data)
	}

	// 2. Public GET /documents/:id populates is_bookmarked via OptionalAuth
	rec = httptest.NewRecorder()
	memberRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/documents/"+activeDoc.ID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /documents/:id active: got %d want 200", rec.Code)
	}
	var detailResp struct {
		Data document.Document `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &detailResp); err != nil || !detailResp.Data.IsBookmarked {
		t.Fatalf("expected is_bookmarked=true on GET /documents/:id, got %#v err=%v", detailResp.Data, err)
	}

	// 3. Public GET /documents/:id and POST bookmark on inactive doc -> 404
	rec = httptest.NewRecorder()
	memberRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/documents/"+inactiveDoc.ID, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /documents/:id inactive: got %d want 404", rec.Code)
	}
	rec = httptest.NewRecorder()
	memberRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/documents/"+inactiveDoc.ID+"/bookmark", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("POST bookmark inactive: got %d want 404", rec.Code)
	}

	// 4. Unauthenticated bookmark routes -> 401; non-admin on /admin/documents -> 403
	rec = httptest.NewRecorder()
	anonRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/documents/bookmarks", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /documents/bookmarks unauth: got %d want 401", rec.Code)
	}
	rec = httptest.NewRecorder()
	memberRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/documents", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("GET /admin/documents as member: got %d want 403", rec.Code)
	}

	// 5. Admin sees inactive items via GET /admin/documents?include_inactive=true & GET /admin/documents/:id
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/documents?include_inactive=true", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/documents: got %d want 200", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil || len(listResp.Data) != 2 {
		t.Fatalf("expected 2 docs for admin include_inactive, got %d err=%v", len(listResp.Data), err)
	}
	rec = httptest.NewRecorder()
	adminRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/documents/"+inactiveDoc.ID, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin/documents/:id inactive: got %d want 200", rec.Code)
	}

	// 6. Invalid URL scheme rejected -> 400
	badPayload, _ := json.Marshal(map[string]any{
		"name":     "XSS Doc",
		"file_url": "javascript:alert(1)",
	})
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/documents", bytes.NewReader(badPayload))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /admin/documents bad URL: got %d want 400", rec.Code)
	}

	// 7. Partial update preserves omitted fields (details, category, file_url)
	patchBody := `{"name":"คำร้อง จท.26 (ฉบับปรับปรุง)"}`
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/documents/"+activeDoc.ID, strings.NewReader(patchBody))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /admin/documents/:id partial: got %d want 200 body=%s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &detailResp); err != nil ||
		detailResp.Data.Name != "คำร้อง จท.26 (ฉบับปรับปรุง)" ||
		detailResp.Data.Category != "courses" ||
		detailResp.Data.FileURL != "https://example.com/jt26.pdf" {
		t.Fatalf("partial update wiped fields: %#v err=%v", detailResp.Data, err)
	}

	// 8. DB error returns 500 without leaking raw DB error string
	repo.listErr = errors.New("pq: internal connection detail")
	rec = httptest.NewRecorder()
	memberRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/documents", nil))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "internal connection detail") {
		t.Fatalf("GET /documents DB error: code=%d body=%s", rec.Code, rec.Body.String())
	}
}
