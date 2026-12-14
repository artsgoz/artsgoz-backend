package rest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/application"
	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/domain"
	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/interface/rest"
	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
	"github.com/artsgoz/artsgoz-backend/internal/platform/auth"
	"github.com/artsgoz/artsgoz-backend/internal/platform/httpserver"
)

type memRepo struct {
	items map[string]*domain.ContactSubmission
}

func (m *memRepo) Create(_ context.Context, s *domain.ContactSubmission) error {
	m.items[s.ID] = s
	return nil
}

func (m *memRepo) FindByID(_ context.Context, id string) (*domain.ContactSubmission, error) {
	s, ok := m.items[id]
	if !ok {
		return nil, apperr.NotFound("contact submission not found")
	}
	return s, nil
}

func (m *memRepo) Save(_ context.Context, s *domain.ContactSubmission) error {
	m.items[s.ID] = s
	return nil
}

func (m *memRepo) List(_ context.Context, _ domain.ListFilter) ([]*domain.ContactSubmission, int64, error) {
	out := make([]*domain.ContactSubmission, 0, len(m.items))
	for _, s := range m.items {
		if s.DeletedAt == nil {
			out = append(out, s)
		}
	}
	return out, int64(len(out)), nil
}

type fakeAdminChecker struct {
	admins map[string]bool
}

func (c *fakeAdminChecker) IsAdmin(_ context.Context, uid string) (bool, error) {
	return c.admins[uid], nil
}

func TestContactRoutes_PublicAndAdminAuth(t *testing.T) {
	t.Setenv("ALLOW_DEV_AUTH", "true")

	repo := &memRepo{items: make(map[string]*domain.ContactSubmission)}
	handler := rest.NewContactHandler(
		application.NewSubmitContact(repo),
		application.NewListContacts(repo),
		application.NewGetContact(repo),
		application.NewUpdateContactStatus(repo),
		application.NewDeleteContact(repo),
	)

	app := httpserver.New()
	api := app.Group("/api/v1")
	rest.RegisterRoutes(
		api,
		handler,
		auth.FirebaseAuthMiddleware(),
		auth.RequireAdminWithChecker(&fakeAdminChecker{admins: map[string]bool{"admin-1": true}}),
	)

	// 1. Public submit works without auth
	payload := `{"name":"Nisit","email":"nisit@chula.ac.th","category":"ทั่วไป","message":"สอบถามข้อมูลเพิ่มเติมครับ"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/contacts/", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("post test failed: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var submitResp struct {
		Success bool `json:"success"`
		Data    struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&submitResp); err != nil {
		t.Fatalf("decode submit resp: %v", err)
	}
	if !submitResp.Success || submitResp.Data.ID == "" {
		t.Fatalf("unexpected submit resp: %+v", submitResp)
	}

	// 2. Admin list without auth -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/contacts/", nil)
	respUnauth, err := app.Test(reqUnauth)
	if err != nil {
		t.Fatalf("unauth list test failed: %v", err)
	}
	if respUnauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", respUnauth.StatusCode)
	}

	// 3. Admin list with non-admin -> 403
	reqStudent := httptest.NewRequest(http.MethodGet, "/api/v1/contacts/", nil)
	reqStudent.Header.Set("X-User-ID", "student-1")
	respStudent, err := app.Test(reqStudent)
	if err != nil {
		t.Fatalf("student list test failed: %v", err)
	}
	if respStudent.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", respStudent.StatusCode)
	}

	// 4. Admin list with admin -> 200
	reqAdmin := httptest.NewRequest(http.MethodGet, "/api/v1/contacts/", nil)
	reqAdmin.Header.Set("X-User-ID", "admin-1")
	respAdmin, err := app.Test(reqAdmin)
	if err != nil {
		t.Fatalf("admin list test failed: %v", err)
	}
	if respAdmin.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", respAdmin.StatusCode)
	}

	// 5. Admin PATCH status -> 200
	patchBody := `{"status":"resolved","adminNote":"done","replyMessage":"ตอบกลับแล้ว"}`
	reqPatch := httptest.NewRequest(http.MethodPatch, "/api/v1/contacts/"+submitResp.Data.ID+"/status", bytes.NewBufferString(patchBody))
	reqPatch.Header.Set("Content-Type", "application/json")
	reqPatch.Header.Set("X-User-ID", "admin-1")
	respPatch, err := app.Test(reqPatch)
	if err != nil {
		t.Fatalf("patch test failed: %v", err)
	}
	if respPatch.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", respPatch.StatusCode)
	}
}
