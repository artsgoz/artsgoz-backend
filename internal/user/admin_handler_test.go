package user_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/artsgoz/artsgoz-backend/internal/user"
	"github.com/gin-gonic/gin"
)

type stubUserAuditRepo struct {
	logs []audit.AuditLog
}

func (s *stubUserAuditRepo) Create(_ context.Context, entry *audit.AuditLog) error {
	s.logs = append(s.logs, *entry)
	return nil
}
func (s *stubUserAuditRepo) List(_ context.Context, _ audit.ListFilter) ([]audit.AuditLog, int64, error) {
	return s.logs, int64(len(s.logs)), nil
}
func (s *stubUserAuditRepo) GetOverviewCounts(_ context.Context) (*audit.GozDashboardOverview, error) {
	return &audit.GozDashboardOverview{}, nil
}

type stubStorageProvider struct {
	lastPath        string
	lastContentType string
	urlPrefix       string
	err             error
}

func (s *stubStorageProvider) Upload(_ context.Context, path string, _ []byte, contentType string) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	s.lastPath = path
	s.lastContentType = contentType
	prefix := s.urlPrefix
	if prefix == "" {
		prefix = "https://storage.googleapis.com/test-bucket/"
	}
	return prefix + path, nil
}

func setupUserTestRouter(t *testing.T) (*gin.Engine, *mockUserRepository, *stubStorageProvider) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	repo := newMockUserRepository()
	now := time.Now().UTC()
	repo.users["u-member"] = &user.User{
		ID:        "u-member",
		Username:  "student01",
		Email:     "student01@student.chula.ac.th",
		Role:      "member",
		CreatedAt: now,
		UpdatedAt: now,
	}
	repo.users["u-admin"] = &user.User{
		ID:        "u-admin",
		Username:  "admin01",
		Email:     "admin01@artsgoz.com",
		Role:      "admin",
		CreatedAt: now,
		UpdatedAt: now,
	}

	storage := &stubStorageProvider{}
	svc := user.NewAdminService(repo)
	handler := user.NewAdminHandler(svc, storage)

	requireAuth := func(c *gin.Context) {
		uid := c.GetHeader("X-User-ID")
		role := c.GetHeader("X-User-Role")
		if uid == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Set("user_id", uid)
		c.Set("user_role", role)
		c.Set("role", role)
		c.Next()
	}

	engine := gin.New()
	api := engine.Group("/api/v1")
	user.RegisterRoutes(api, handler, requireAuth)
	return engine, repo, storage
}

func makeValidPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func makeMultipartAvatar(t *testing.T, filename string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("avatar", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return &buf, w.FormDataContentType()
}

func TestUserRoutes_AdminDashboardRBAC(t *testing.T) {
	router, _, _ := setupUserTestRouter(t)

	// Member cannot access /admin/dashboard
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
	req.Header.Set("X-User-ID", "u-member")
	req.Header.Set("X-User-Role", "member")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member on /admin/dashboard, got %d: %s", rec.Code, rec.Body.String())
	}

	// Staff/Admin can access /admin/dashboard
	req2, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
	req2.Header.Set("X-User-ID", "u-admin")
	req2.Header.Set("X-User-Role", "staff")
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 for staff on /admin/dashboard, got %d: %s", rec2.Code, rec2.Body.String())
	}

	// Member cannot access /admin/me* or /admin/avatar endpoints (defense-in-depth RBAC)
	adminProfileRoutes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/admin/me"},
		{http.MethodPut, "/api/v1/admin/me"},
		{http.MethodPut, "/api/v1/admin/me/password"},
		{http.MethodPost, "/api/v1/admin/me/avatar"},
		{http.MethodPost, "/api/v1/admin/avatar"},
	}
	for _, rt := range adminProfileRoutes {
		reqDeny, _ := http.NewRequest(rt.method, rt.path, nil)
		reqDeny.Header.Set("X-User-ID", "u-member")
		reqDeny.Header.Set("X-User-Role", "member")
		recDeny := httptest.NewRecorder()
		router.ServeHTTP(recDeny, reqDeny)
		if recDeny.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for member on %s %s, got %d: %s", rt.method, rt.path, recDeny.Code, recDeny.Body.String())
		}
	}

	// CMS roles (writer/staff/editor/admin/superadmin) can still access /admin/me
	for _, role := range []string{"writer", "staff", "editor", "admin", "superadmin"} {
		reqAllow, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/me", nil)
		reqAllow.Header.Set("X-User-ID", "u-admin")
		reqAllow.Header.Set("X-User-Role", role)
		recAllow := httptest.NewRecorder()
		router.ServeHTTP(recAllow, reqAllow)
		if recAllow.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s on GET /admin/me, got %d: %s", role, recAllow.Code, recAllow.Body.String())
		}
	}
}

func TestUserRoutes_AdminUsersAndRoleEscalationGuard(t *testing.T) {
	router, repo, _ := setupUserTestRouter(t)

	// 1. Member cannot list users
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	req.Header.Set("X-User-ID", "u-member")
	req.Header.Set("X-User-Role", "member")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member listing users, got %d", rec.Code)
	}

	// 2. Admin can list users
	reqList, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	reqList.Header.Set("X-User-ID", "u-admin")
	reqList.Header.Set("X-User-Role", "admin")
	recList := httptest.NewRecorder()
	router.ServeHTTP(recList, reqList)
	if recList.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin listing users, got %d", recList.Code)
	}

	// 3. Admin CANNOT escalate a user to superadmin -> 403
	bodySuper, _ := json.Marshal(map[string]string{"role": "superadmin"})
	reqEsc, _ := http.NewRequest(http.MethodPut, "/api/v1/admin/users/u-member/role", bytes.NewReader(bodySuper))
	reqEsc.Header.Set("Content-Type", "application/json")
	reqEsc.Header.Set("X-User-ID", "u-admin")
	reqEsc.Header.Set("X-User-Role", "admin")
	recEsc := httptest.NewRecorder()
	router.ServeHTTP(recEsc, reqEsc)
	if recEsc.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when admin tries to assign superadmin, got %d: %s", recEsc.Code, recEsc.Body.String())
	}

	// 3b. Admin CANNOT modify their own role -> 403
	bodySelf, _ := json.Marshal(map[string]string{"role": "editor"})
	reqSelf, _ := http.NewRequest(http.MethodPut, "/api/v1/admin/users/u-admin/role", bytes.NewReader(bodySelf))
	reqSelf.Header.Set("Content-Type", "application/json")
	reqSelf.Header.Set("X-User-ID", "u-admin")
	reqSelf.Header.Set("X-User-Role", "admin")
	recSelf := httptest.NewRecorder()
	router.ServeHTTP(recSelf, reqSelf)
	if recSelf.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when admin tries to modify own role, got %d: %s", recSelf.Code, recSelf.Body.String())
	}

	// 4. Superadmin CAN assign superadmin -> 200
	reqSuper, _ := http.NewRequest(http.MethodPut, "/api/v1/admin/users/u-member/role", bytes.NewReader(bodySuper))
	reqSuper.Header.Set("Content-Type", "application/json")
	reqSuper.Header.Set("X-User-ID", "u-super")
	reqSuper.Header.Set("X-User-Role", "superadmin")
	recSuper := httptest.NewRecorder()
	router.ServeHTTP(recSuper, reqSuper)
	if recSuper.Code != http.StatusOK {
		t.Fatalf("expected 200 when superadmin assigns superadmin, got %d: %s", recSuper.Code, recSuper.Body.String())
	}
	if repo.users["u-member"].Role != "superadmin" {
		t.Fatalf("expected role updated to superadmin, got %q", repo.users["u-member"].Role)
	}

	// 5. Admin CANNOT modify an existing superadmin user -> 403
	bodyEd, _ := json.Marshal(map[string]string{"role": "editor"})
	reqDemoteSuper, _ := http.NewRequest(http.MethodPut, "/api/v1/admin/users/u-member/role", bytes.NewReader(bodyEd))
	reqDemoteSuper.Header.Set("Content-Type", "application/json")
	reqDemoteSuper.Header.Set("X-User-ID", "u-admin")
	reqDemoteSuper.Header.Set("X-User-Role", "admin")
	recDemoteSuper := httptest.NewRecorder()
	router.ServeHTTP(recDemoteSuper, reqDemoteSuper)
	if recDemoteSuper.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when admin tries to demote superadmin, got %d: %s", recDemoteSuper.Code, recDemoteSuper.Body.String())
	}

	// 6. Superadmin demotes u-member back to member, then Admin assigns editor -> 200
	bodyMem, _ := json.Marshal(map[string]string{"role": "member"})
	reqReset, _ := http.NewRequest(http.MethodPut, "/api/v1/admin/users/u-member/role", bytes.NewReader(bodyMem))
	reqReset.Header.Set("Content-Type", "application/json")
	reqReset.Header.Set("X-User-ID", "u-super")
	reqReset.Header.Set("X-User-Role", "superadmin")
	recReset := httptest.NewRecorder()
	router.ServeHTTP(recReset, reqReset)
	if recReset.Code != http.StatusOK {
		t.Fatalf("expected 200 when superadmin resets role, got %d", recReset.Code)
	}

	reqEd, _ := http.NewRequest(http.MethodPut, "/api/v1/admin/users/u-member/role", bytes.NewReader(bodyEd))
	reqEd.Header.Set("Content-Type", "application/json")
	reqEd.Header.Set("X-User-ID", "u-admin")
	reqEd.Header.Set("X-User-Role", "admin")
	recEd := httptest.NewRecorder()
	router.ServeHTTP(recEd, reqEd)
	if recEd.Code != http.StatusOK {
		t.Fatalf("expected 200 when admin assigns editor to member, got %d", recEd.Code)
	}
}

func TestUserRoutes_AuditLogAndRequireRoleMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMockUserRepository()
	repo.users["u-member"] = &user.User{ID: "u-member", Username: "student01", Role: "member"}
	auditRepo := &stubUserAuditRepo{}
	auditSvc := audit.NewService(auditRepo)
	handler := user.NewAdminHandler(user.NewAdminService(repo), &stubStorageProvider{}).SetAuditService(auditSvc)

	engine := gin.New()
	api := engine.Group("/api/v1")
	authMW := func(c *gin.Context) {
		c.Set("user_id", c.GetHeader("X-User-ID"))
		c.Set("username", "superadmin")
		c.Set("user_role", c.GetHeader("X-User-Role"))
		c.Set("role", c.GetHeader("X-User-Role"))
		c.Next()
	}
	user.RegisterRoutes(api, handler, authMW)
	api.GET("/restricted", authMW, user.RequireRole(nil, "admin"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// UpdateUserRole records audit log
	req, _ := http.NewRequest(http.MethodPut, "/api/v1/admin/users/u-member/role", strings.NewReader(`{"role":"staff"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "u-super")
	req.Header.Set("X-User-Role", "superadmin")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if len(auditRepo.logs) != 1 || auditRepo.logs[0].EntityType != "user" || auditRepo.logs[0].Detail != "member -> staff" {
		t.Fatalf("unexpected audit logs: %#v", auditRepo.logs)
	}

	// user.RequireRole blocks unauthorized roles (fail-closed)
	reqDeny, _ := http.NewRequest(http.MethodGet, "/api/v1/restricted", nil)
	reqDeny.Header.Set("X-User-ID", "u-member")
	reqDeny.Header.Set("X-User-Role", "member")
	recDeny := httptest.NewRecorder()
	engine.ServeHTTP(recDeny, reqDeny)
	if recDeny.Code != http.StatusForbidden {
		t.Fatalf("expected 403 from user.RequireRole, got %d", recDeny.Code)
	}
}

func TestUserRoutes_ProfilePDPAAndValidation(t *testing.T) {
	router, _, _ := setupUserTestRouter(t)

	// GetProfile
	reqGet, _ := http.NewRequest(http.MethodGet, "/api/v1/user/me", nil)
	reqGet.Header.Set("X-User-ID", "u-member")
	reqGet.Header.Set("X-User-Role", "member")
	recGet := httptest.NewRecorder()
	router.ServeHTTP(recGet, reqGet)
	if recGet.Code != http.StatusOK {
		t.Fatalf("expected 200 for GET /user/me, got %d", recGet.Code)
	}

	// Reject javascript: avatar_url even when !hasExtra
	badAvatar, _ := json.Marshal(map[string]string{"avatar_url": "javascript:alert(1)"})
	reqBadAv, _ := http.NewRequest(http.MethodPut, "/api/v1/user/me", bytes.NewReader(badAvatar))
	reqBadAv.Header.Set("Content-Type", "application/json")
	reqBadAv.Header.Set("X-User-ID", "u-member")
	reqBadAv.Header.Set("X-User-Role", "member")
	recBadAv := httptest.NewRecorder()
	router.ServeHTTP(recBadAv, reqBadAv)
	if recBadAv.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for javascript: avatar_url, got %d: %s", recBadAv.Code, recBadAv.Body.String())
	}

	// Reject >100 char username even when !hasExtra
	longUser, _ := json.Marshal(map[string]string{"username": strings.Repeat("a", 101)})
	reqLong, _ := http.NewRequest(http.MethodPut, "/api/v1/user/me", bytes.NewReader(longUser))
	reqLong.Header.Set("Content-Type", "application/json")
	reqLong.Header.Set("X-User-ID", "u-member")
	reqLong.Header.Set("X-User-Role", "member")
	recLong := httptest.NewRecorder()
	router.ServeHTTP(recLong, reqLong)
	if recLong.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for >100 char username, got %d", recLong.Code)
	}

	// Valid profile update
	okBody, _ := json.Marshal(map[string]string{"username": "new_student", "avatar_url": "https://cdn.artsgoz.com/u.png"})
	reqOk, _ := http.NewRequest(http.MethodPut, "/api/v1/user/me", bytes.NewReader(okBody))
	reqOk.Header.Set("Content-Type", "application/json")
	reqOk.Header.Set("X-User-ID", "u-member")
	reqOk.Header.Set("X-User-Role", "member")
	recOk := httptest.NewRecorder()
	router.ServeHTTP(recOk, reqOk)
	if recOk.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid profile update, got %d: %s", recOk.Code, recOk.Body.String())
	}

	// ChangePassword returns 410 Gone (Firebase managed)
	reqPw, _ := http.NewRequest(http.MethodPut, "/api/v1/user/password", nil)
	reqPw.Header.Set("X-User-ID", "u-member")
	reqPw.Header.Set("X-User-Role", "member")
	recPw := httptest.NewRecorder()
	router.ServeHTTP(recPw, reqPw)
	if recPw.Code != http.StatusGone {
		t.Fatalf("expected 410 Gone for password change, got %d", recPw.Code)
	}

	// PDPA GET & POST
	pdpaBody, _ := json.Marshal(map[string]any{"agreed": true, "version": "1.0"})
	reqPdpaPost, _ := http.NewRequest(http.MethodPost, "/api/v1/user/pdpa", bytes.NewReader(pdpaBody))
	reqPdpaPost.Header.Set("Content-Type", "application/json")
	reqPdpaPost.Header.Set("X-User-ID", "u-member")
	reqPdpaPost.Header.Set("X-User-Role", "member")
	recPdpaPost := httptest.NewRecorder()
	router.ServeHTTP(recPdpaPost, reqPdpaPost)
	if recPdpaPost.Code != http.StatusOK {
		t.Fatalf("expected 200 for POST /user/pdpa, got %d: %s", recPdpaPost.Code, recPdpaPost.Body.String())
	}

	reqPdpaGet, _ := http.NewRequest(http.MethodGet, "/api/v1/user/pdpa", nil)
	reqPdpaGet.Header.Set("X-User-ID", "u-member")
	reqPdpaGet.Header.Set("X-User-Role", "member")
	recPdpaGet := httptest.NewRecorder()
	router.ServeHTTP(recPdpaGet, reqPdpaGet)
	if recPdpaGet.Code != http.StatusOK {
		t.Fatalf("expected 200 for GET /user/pdpa, got %d", recPdpaGet.Code)
	}
}

func TestUserRoutes_UploadAvatarHardening(t *testing.T) {
	router, _, storage := setupUserTestRouter(t)

	// 1. Valid PNG upload via "avatar" field -> 200
	pngBuf, ct := makeMultipartAvatar(t, "me.png", makeValidPNG(t))
	reqOk, _ := http.NewRequest(http.MethodPost, "/api/v1/user/avatar", pngBuf)
	reqOk.Header.Set("Content-Type", ct)
	reqOk.Header.Set("X-User-ID", "u-member")
	reqOk.Header.Set("X-User-Role", "member")
	recOk := httptest.NewRecorder()
	router.ServeHTTP(recOk, reqOk)
	if recOk.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid PNG avatar upload, got %d: %s", recOk.Code, recOk.Body.String())
	}
	if storage.lastContentType != "image/png" {
		t.Fatalf("expected image/png uploaded to storage, got %q", storage.lastContentType)
	}

	// 1b. Valid PNG upload via "file" fallback field (used by AccountSettingsPage) -> 200
	var fileBuf bytes.Buffer
	fw := multipart.NewWriter(&fileBuf)
	fp, err := fw.CreateFormFile("file", "profile.png")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	_, _ = fp.Write(makeValidPNG(t))
	_ = fw.Close()
	reqFile, _ := http.NewRequest(http.MethodPost, "/api/v1/me/avatar", &fileBuf)
	reqFile.Header.Set("Content-Type", fw.FormDataContentType())
	reqFile.Header.Set("X-User-ID", "u-member")
	reqFile.Header.Set("X-User-Role", "member")
	recFile := httptest.NewRecorder()
	router.ServeHTTP(recFile, reqFile)
	if recFile.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid PNG upload via 'file' field, got %d: %s", recFile.Code, recFile.Body.String())
	}

	// 2. Spoofed HTML file disguised as .jpg -> 400
	htmlBuf, htmlCT := makeMultipartAvatar(t, "evil.jpg", []byte("<html><script>alert(1)</script></html>"))
	reqSpoof, _ := http.NewRequest(http.MethodPost, "/api/v1/user/avatar", htmlBuf)
	reqSpoof.Header.Set("Content-Type", htmlCT)
	reqSpoof.Header.Set("X-User-ID", "u-member")
	reqSpoof.Header.Set("X-User-Role", "member")
	recSpoof := httptest.NewRecorder()
	router.ServeHTTP(recSpoof, reqSpoof)
	if recSpoof.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for spoofed HTML avatar, got %d: %s", recSpoof.Code, recSpoof.Body.String())
	}

	// 3. Disallowed SVG extension -> 400
	svgBuf, svgCT := makeMultipartAvatar(t, "icon.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`))
	reqSvg, _ := http.NewRequest(http.MethodPost, "/api/v1/user/avatar", svgBuf)
	reqSvg.Header.Set("Content-Type", svgCT)
	reqSvg.Header.Set("X-User-ID", "u-member")
	reqSvg.Header.Set("X-User-Role", "member")
	recSvg := httptest.NewRecorder()
	router.ServeHTTP(recSvg, reqSvg)
	if recSvg.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for SVG avatar, got %d: %s", recSvg.Code, recSvg.Body.String())
	}
}
