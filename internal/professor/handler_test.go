package professor_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/professor"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type errRepo struct {
	*stubRepo
	createErr error
}

func (r *errRepo) Create(ctx context.Context, p *professor.Professor) error {
	if r.createErr != nil {
		return r.createErr
	}
	return r.stubRepo.Create(ctx, p)
}

func TestProfessorHandler_PublicVsAdminInactiveAndErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &errRepo{stubRepo: newStubRepo()}
	deptID := repo.firstDeptID()
	svc := professor.NewService(repo)
	handler := professor.NewHandler(svc)

	inactive := false
	hidden, err := svc.Create(context.Background(), professor.UpsertInput{
		Name:         "อ.ปิดการแสดงผล",
		DepartmentID: deptID,
		IsActive:     &inactive,
	})
	if err != nil {
		t.Fatalf("seed inactive professor failed: %v", err)
	}

	engine := gin.New()
	api := engine.Group("/api/v1")
	professor.RegisterRoutes(api, handler)

	// 1. Public list MUST ignore include_inactive=true
	req := httptest.NewRequest(http.MethodGet, "/api/v1/professors?include_inactive=true", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("public list status = %d, want 200", rec.Code)
	}
	var listResp struct {
		Data []professor.ProfessorResponse `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&listResp); err != nil {
		t.Fatalf("decode public list: %v", err)
	}
	if len(listResp.Data) != 0 {
		t.Fatalf("public list leaked inactive professor: got %d", len(listResp.Data))
	}

	// 2. Public GET /:id on inactive professor -> 404
	reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/professors/"+hidden.ID, nil)
	recGet := httptest.NewRecorder()
	engine.ServeHTTP(recGet, reqGet)
	if recGet.Code != http.StatusNotFound {
		t.Fatalf("public get inactive status = %d, want 404", recGet.Code)
	}

	// 3. Admin list WITH include_inactive=true sees inactive professor
	reqAdmin := httptest.NewRequest(http.MethodGet, "/api/v1/admin/professors?include_inactive=true", nil)
	recAdmin := httptest.NewRecorder()
	engine.ServeHTTP(recAdmin, reqAdmin)
	if recAdmin.Code != http.StatusOK {
		t.Fatalf("admin list status = %d, want 200", recAdmin.Code)
	}
	var adminResp struct {
		Data []professor.ProfessorResponse `json:"data"`
	}
	if err := json.NewDecoder(recAdmin.Body).Decode(&adminResp); err != nil {
		t.Fatalf("decode admin list: %v", err)
	}
	if len(adminResp.Data) != 1 {
		t.Fatalf("admin list expected 1 inactive professor, got %d", len(adminResp.Data))
	}

	// 4. Invalid department_id filter -> 400 (not 500)
	reqBadDept := httptest.NewRequest(http.MethodGet, "/api/v1/professors?department_id=not-a-uuid", nil)
	recBadDept := httptest.NewRecorder()
	engine.ServeHTTP(recBadDept, reqBadDept)
	if recBadDept.Code != http.StatusBadRequest {
		t.Fatalf("bad department_id status = %d, want 400", recBadDept.Code)
	}

	// 5. Internal DB error on Create -> 500 without leaking raw DB error
	repo.createErr = errors.New("pq: secret internal db error")
	body := `{"name":"อ.ทดสอบ","department_id":"` + deptID + `"}`
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/v1/admin/professors", bytes.NewBufferString(body))
	reqCreate.Header.Set("Content-Type", "application/json")
	recCreate := httptest.NewRecorder()
	engine.ServeHTTP(recCreate, reqCreate)
	if recCreate.Code != http.StatusInternalServerError {
		t.Fatalf("db error create status = %d, want 500", recCreate.Code)
	}
	if bytes.Contains(recCreate.Body.Bytes(), []byte("secret internal db error")) {
		t.Fatalf("response leaked raw DB error: %s", recCreate.Body.String())
	}

	// 6. Admin GET /:id on nonexistent UUID -> 404
	reqMiss := httptest.NewRequest(http.MethodGet, "/api/v1/admin/professors/"+uuid.NewString(), nil)
	recMiss := httptest.NewRecorder()
	engine.ServeHTTP(recMiss, reqMiss)
	if recMiss.Code != http.StatusNotFound {
		t.Fatalf("missing professor status = %d, want 404", recMiss.Code)
	}
}
