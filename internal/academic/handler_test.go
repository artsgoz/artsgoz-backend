package academic_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/academic"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type errRepo struct {
	*stubRepo
	updateProfileErr    error
	createCurriculumErr error
}

func (r *errRepo) UpdateUserAcademicProfile(ctx context.Context, userID string, curriculumID *string, minorDepartmentID *string) error {
	if r.updateProfileErr != nil {
		return r.updateProfileErr
	}
	return r.stubRepo.UpdateUserAcademicProfile(ctx, userID, curriculumID, minorDepartmentID)
}

func (r *errRepo) CreateCurriculum(ctx context.Context, c *academic.Curriculum) error {
	if r.createCurriculumErr != nil {
		return r.createCurriculumErr
	}
	return r.stubRepo.CreateCurriculum(ctx, c)
}

func setupAcademicRouter(repo academic.Repository, userID, role string) *gin.Engine {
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

	h := academic.NewHandler(academic.NewService(repo))
	academic.RegisterRoutes(api, h, requireAuth, server.RequireRoles(server.RoleAdmin, server.RoleEditor))
	return r
}

func TestAcademicHandler_ValidationSecurityAndErrorMapping(t *testing.T) {
	baseRepo, userID, currID, _, _ := newStubRepo()
	repo := &errRepo{stubRepo: baseRepo}

	// Add an inactive curriculum
	inactiveCurrID := uuid.NewString()
	baseRepo.curricula[inactiveCurrID] = &academic.Curriculum{
		ID:           inactiveCurrID,
		Code:         "old-2560",
		Name:         "Old Curriculum",
		DepartmentID: uuid.NewString(),
		TrackType:    "SINGLE_MAJOR",
		ActiveYear:   "2560",
		IsActive:     false,
	}

	// Add another user's private custom course
	otherUserID := uuid.NewString()
	otherCustomID := uuid.NewString()
	baseRepo.courses[otherCustomID] = &academic.Course{
		ID:              otherCustomID,
		CourseCode:      "2299001",
		Name:            "Private Custom",
		CreditCount:     3,
		IsCustom:        true,
		CreatedByUserID: &otherUserID,
	}

	router := setupAcademicRouter(repo, userID, "member")

	// 1. Invalid department_id filter -> 400 (not 500)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/curricula?department_id=not-a-uuid", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /curricula invalid department_id: got %d want 400 body=%s", rec.Code, rec.Body.String())
	}

	// 2. Inactive curriculum detail -> 404
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/curricula/"+inactiveCurrID, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /curricula/:id inactive: got %d want 404", rec.Code)
	}

	// 3. IDOR on another student's custom course -> 404
	body := `{"semester":2,"grade":"A","completed":true}`
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/credit-tracking/subjects/"+otherCustomID, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PUT /credit-tracking/subjects/:courseId IDOR: got %d want 404 body=%s", rec.Code, rec.Body.String())
	}

	// 4. Failing grade with completed=true -> 400
	var stdCourseID string
	for id, c := range baseRepo.courses {
		if !c.IsCustom {
			stdCourseID = id
			break
		}
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/credit-tracking/subjects/"+stdCourseID, strings.NewReader(`{"semester":1,"grade":"F","completed":true}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT /credit-tracking/subjects grade F completed: got %d want 400", rec.Code)
	}

	// 5. AddCustomSubject under BASIC section returns actual SectionType "BASIC" (not hardcoded "FREE")
	basicSecID := baseRepo.curricula[currID].Sections[0].ID
	customPayload, _ := json.Marshal(map[string]any{
		"course_code":           "2200999",
		"name":                  "วิชาพื้นฐานเพิ่มเติม",
		"credits":               3,
		"section_curriculum_id": basicSecID,
		"semester":              2,
		"completed":             true,
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/credit-tracking/subjects/custom", bytes.NewReader(customPayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /credit-tracking/subjects/custom: got %d want 201 body=%s", rec.Code, rec.Body.String())
	}
	var customResp struct {
		Data academic.TrackedCourseItem `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &customResp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if customResp.Data.SectionType != "BASIC" {
		t.Fatalf("expected SectionType=BASIC, got %q", customResp.Data.SectionType)
	}

	// 6. DB error on UpdateProfile returns 500 and does NOT leak internal error string
	repo.updateProfileErr = errors.New("pq: secret internal sql error")
	profilePayload, _ := json.Marshal(map[string]any{"curriculum_id": currID})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/credit-tracking/profile", bytes.NewReader(profilePayload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("PUT /credit-tracking/profile DB error: got %d want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret internal sql error") {
		t.Fatalf("raw DB error leaked to client: %s", rec.Body.String())
	}
	repo.updateProfileErr = nil

	// 7. Member role blocked from admin POST /admin/curricula -> 403
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/curricula", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("member POST /admin/curricula: got %d want 403", rec.Code)
	}

	// 8. Admin duplicate curriculum -> 409 Conflict
	adminRouter := setupAcademicRouter(repo, userID, "admin")
	repo.createCurriculumErr = academic.ErrConflict
	deptID := baseRepo.curricula[currID].DepartmentID
	dupPayload, _ := json.Marshal(map[string]any{
		"code":          "thai-2566-normal-single",
		"name":          "Duplicate",
		"department_id": deptID,
		"active_year":   "2566",
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/curricula", bytes.NewReader(dupPayload))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("admin duplicate POST /admin/curricula: got %d want 409 body=%s", rec.Code, rec.Body.String())
	}

	// 9. Admin partial PUT /admin/curricula/:id updates name & credits while preserving code
	repo.createCurriculumErr = nil
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/curricula/"+currID, strings.NewReader(`{"name":"หลักสูตรเอกภาษาไทย ปรับปรุง","total_credits":129}`))
	req.Header.Set("Content-Type", "application/json")
	adminRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "หลักสูตรเอกภาษาไทย ปรับปรุง") || !strings.Contains(rec.Body.String(), `"total_credits":129`) {
		t.Fatalf("admin PUT /admin/curricula/:id: code=%d body=%s", rec.Code, rec.Body.String())
	}
}
