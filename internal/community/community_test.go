package community_test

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

	"github.com/artsgoz/artsgoz-backend/internal/community"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type stubRepo struct {
	faqs      map[string]community.FAQ
	contacts  map[string]community.Contact
	createErr error
}

func newStubRepo() *stubRepo {
	return &stubRepo{
		faqs:     map[string]community.FAQ{},
		contacts: map[string]community.Contact{},
	}
}

func (r *stubRepo) ListFAQs(ctx context.Context, q string, includeInactive bool) ([]community.FAQ, error) {
	out := []community.FAQ{}
	q = strings.ToLower(strings.TrimSpace(q))
	for _, f := range r.faqs {
		if !includeInactive && !f.IsActive {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(f.Question), q) && !strings.Contains(strings.ToLower(f.Answer), q) {
			continue
		}
		out = append(out, f)
	}
	return out, nil
}

func (r *stubRepo) FindFAQByID(ctx context.Context, id string) (*community.FAQ, error) {
	f, ok := r.faqs[id]
	if !ok {
		return nil, nil
	}
	return &f, nil
}

func (r *stubRepo) CreateFAQ(ctx context.Context, faq *community.FAQ) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.faqs[faq.ID] = *faq
	return nil
}

func (r *stubRepo) UpdateFAQ(ctx context.Context, faq *community.FAQ) error {
	r.faqs[faq.ID] = *faq
	return nil
}

func (r *stubRepo) DeleteFAQ(ctx context.Context, id string) error {
	if _, ok := r.faqs[id]; !ok {
		return community.ErrNotFound
	}
	delete(r.faqs, id)
	return nil
}

func (r *stubRepo) CreateContact(ctx context.Context, contact *community.Contact) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.contacts[contact.ID] = *contact
	return nil
}

func (r *stubRepo) ListContacts(ctx context.Context, filter community.ContactListFilter) ([]community.Contact, int64, error) {
	out := []community.Contact{}
	for _, c := range r.contacts {
		if c.DeletedAt.Valid {
			continue
		}
		if filter.Status != "" && c.Status != filter.Status {
			continue
		}
		if filter.Category != "" && c.Category != filter.Category {
			continue
		}
		out = append(out, c)
	}
	return out, int64(len(out)), nil
}

func (r *stubRepo) FindContactByID(ctx context.Context, id string) (*community.Contact, error) {
	c, ok := r.contacts[id]
	if !ok || c.DeletedAt.Valid {
		return nil, nil
	}
	return &c, nil
}

func (r *stubRepo) UpdateContact(ctx context.Context, id string, params community.ContactUpdateParams) error {
	c, ok := r.contacts[id]
	if !ok || c.DeletedAt.Valid {
		return community.ErrNotFound
	}
	c.Status = params.Status
	if params.Reply != nil {
		c.Reply = *params.Reply
	}
	if params.AdminNote != nil {
		c.AdminNote = *params.AdminNote
	}
	if params.HandledBy != nil {
		c.HandledBy = params.HandledBy
	}
	if params.SetResolvedAt {
		c.ResolvedAt = params.ResolvedAt
	}
	r.contacts[id] = c
	return nil
}

func (r *stubRepo) DeleteContact(ctx context.Context, id string, handledBy *string) error {
	c, ok := r.contacts[id]
	if !ok || c.DeletedAt.Valid {
		return community.ErrNotFound
	}
	c.DeletedAt = gorm.DeletedAt{Time: time.Now().UTC(), Valid: true}
	if handledBy != nil {
		c.HandledBy = handledBy
	}
	r.contacts[id] = c
	return nil
}

func TestParseContactCategory(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"ทั่วไป", "general", false},
		{"ลงทะเบียนเรียน", "registration", false},
		{"Academic Tracker", "academic_tracker", false},
		{"tracker", "academic_tracker", false},
		{"เกี่ยวกับเว็บไซต์", "website", false},
		{"อื่นๆ", "other", false},
		{"invalid-cat", "", true},
	}
	for _, tc := range tests {
		got, err := community.ParseContactCategory(tc.in)
		if tc.wantErr {
			if !errors.Is(err, community.ErrValidation) {
				t.Errorf("ParseContactCategory(%q) expected ErrValidation, got %v", tc.in, err)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("ParseContactCategory(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
	}
}

func TestCommunityService_FAQAndContactLifecycle(t *testing.T) {
	repo := newStubRepo()
	svc := community.NewService(repo)
	ctx := context.Background()

	// FAQ validation
	if _, err := svc.CreateFAQ(ctx, community.UpsertFAQInput{Question: "Q only"}); !errors.Is(err, community.ErrValidation) {
		t.Fatalf("expected ErrValidation for missing answer, got %v", err)
	}

	sortOrder := 5
	faq, err := svc.CreateFAQ(ctx, community.UpsertFAQInput{
		Question:  "วิธีเข้าสู่ระบบ?",
		Answer:    "ใช้อีเมล @student.chula.ac.th",
		Tags:      []string{"general"},
		SortOrder: &sortOrder,
	})
	if err != nil {
		t.Fatalf("CreateFAQ error = %v", err)
	}

	// Update FAQ without sortOrder MUST preserve existing sortOrder (5)
	inactive := false
	updated, err := svc.UpdateFAQ(ctx, faq.ID, community.UpsertFAQInput{
		Question: "วิธีเข้าสู่ระบบ (อัปเดต)",
		Answer:   "ใช้อีเมลจุฬาฯ",
		Tags:     []string{"website"},
		IsActive: &inactive,
	})
	if err != nil || updated.IsActive || updated.SortOrder != 5 {
		t.Fatalf("UpdateFAQ got=%#v err=%v", updated, err)
	}
	if err := svc.DeleteFAQ(ctx, faq.ID); err != nil {
		t.Fatalf("DeleteFAQ error = %v", err)
	}

	// Contact validation: invalid category rejected
	if _, err := svc.SubmitContact(ctx, community.SubmitContactInput{
		Name:     "สมชาย",
		Email:    "a@chula.ac.th",
		Category: "not-a-category",
		Message:  "สอบถาม",
	}); !errors.Is(err, community.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid category, got %v", err)
	}

	// Contact submit: Thai category normalized, free-form studentId allowed, optional userId recorded
	userID := uuid.NewString()
	contact, err := svc.SubmitContact(ctx, community.SubmitContactInput{
		UserID:    &userID,
		Name:      "สมชาย",
		StudentID: "6640-custom",
		Email:     "6640000022@Student.Chula.AC.TH",
		Category:  "ลงทะเบียนเรียน",
		Message:   "ขอสอบถามเวลาเปิดห้อง ก.อศ.",
	})
	if err != nil || contact.Status != "pending" || contact.Category != "registration" || contact.UserID == nil || *contact.UserID != userID {
		t.Fatalf("SubmitContact got=%#v err=%v", contact, err)
	}

	// Update contact with reply + adminNote + handledBy -> resolved sets ResolvedAt
	adminID := uuid.NewString()
	reply := "เปิด 9.00-17.00 น."
	note := "ตรวจสอบกับฝ่ายทะเบียนแล้ว"
	if err := svc.UpdateContact(ctx, contact.ID, community.UpdateContactInput{
		Status:    "resolved",
		Reply:     &reply,
		AdminNote: &note,
		HandledBy: &adminID,
	}); err != nil {
		t.Fatalf("UpdateContact resolved error = %v", err)
	}
	got, err := svc.GetContact(ctx, contact.ID)
	if err != nil || got.Status != "resolved" || got.Reply != reply || got.AdminNote != note || got.ResolvedAt == nil || got.HandledBy == nil || *got.HandledBy != adminID {
		t.Fatalf("GetContact after resolved got=%#v err=%v", got, err)
	}

	// Reopen to in_progress without reply/adminNote preserves both and clears ResolvedAt
	if err := svc.UpdateContact(ctx, contact.ID, community.UpdateContactInput{Status: "in_progress", HandledBy: &adminID}); err != nil {
		t.Fatalf("UpdateContact reopen error = %v", err)
	}
	reopened, err := svc.GetContact(ctx, contact.ID)
	if err != nil || reopened.Status != "in_progress" || reopened.Reply != reply || reopened.AdminNote != note || reopened.ResolvedAt != nil {
		t.Fatalf("GetContact after reopen got=%#v err=%v", reopened, err)
	}

	// ListContacts normalizes category filter
	listRes, err := svc.ListContacts(ctx, community.ContactListFilter{Category: "ลงทะเบียนเรียน", Page: 1, Limit: 10})
	if err != nil || listRes.Total != 1 || len(listRes.Items) != 1 {
		t.Fatalf("ListContacts got=%#v err=%v", listRes, err)
	}

	// SoftDelete hides record from GetContact and ListContacts
	if err := svc.DeleteContact(ctx, contact.ID, adminID); err != nil {
		t.Fatalf("DeleteContact error = %v", err)
	}
	if _, err := svc.GetContact(ctx, contact.ID); !errors.Is(err, community.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after soft delete, got %v", err)
	}
}

func TestCommunityHandler_ErrorMappingOptionalAuthAndRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newStubRepo()
	handler := community.NewHandler(community.NewService(repo), nil)

	userID := uuid.NewString()
	adminID := uuid.NewString()

	engine := gin.New()
	api := engine.Group("/api/v1")
	passAdmin := func(c *gin.Context) {
		c.Set("user_id", adminID)
		c.Next()
	}
	fakeOptionalAuth := func(c *gin.Context) {
		if c.GetHeader("Authorization") == "Bearer valid-user" {
			c.Set("user_id", userID)
		}
		c.Next()
	}
	community.RegisterRoutes(api, handler, passAdmin, community.RouteOptions{
		OptionalAuth:     fakeOptionalAuth,
		AdminMiddlewares: []gin.HandlerFunc{passAdmin},
		ContactRateLimit: server.RateLimit(2, time.Minute),
	})

	// 1. Authenticated submit captures user_id (count 1/2)
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/contacts", bytes.NewBufferString(`{"name":"A","email":"a@chula.ac.th","category":"ทั่วไป","message":"hello world"}`))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Authorization", "Bearer valid-user")
	rec1 := httptest.NewRecorder()
	engine.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", rec1.Code, rec1.Body.String())
	}
	var created struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec1.Body).Decode(&created); err != nil {
		t.Fatalf("decode created: %v", err)
	}

	// Verify userId was saved
	saved, _ := repo.FindContactByID(context.Background(), created.Data.ID)
	if saved == nil || saved.UserID == nil || *saved.UserID != userID {
		t.Fatalf("expected saved contact with userId=%s, got %#v", userID, saved)
	}

	// 2. Guest submit works without Authorization header (count 2/2)
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/contacts", bytes.NewBufferString(`{"name":"Guest","email":"guest@chula.ac.th","category":"website","message":"guest question"}`))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	engine.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("expected 201 for guest, got %d", rec2.Code)
	}

	// 3. 3rd submit within window hits rate limit -> 429
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/contacts", bytes.NewBufferString(`{"name":"Spam","email":"spam@chula.ac.th","category":"other","message":"spam message"}`))
	req3.Header.Set("Content-Type", "application/json")
	rec3 := httptest.NewRecorder()
	engine.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 3rd request, got %d", rec3.Code)
	}

	// 4. PATCH /admin/contacts/:id/status updates status and records handledBy
	reqPatch := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/contacts/"+created.Data.ID+"/status", bytes.NewBufferString(`{"status":"resolved","adminNote":"ok"}`))
	reqPatch.Header.Set("Content-Type", "application/json")
	recPatch := httptest.NewRecorder()
	engine.ServeHTTP(recPatch, reqPatch)
	if recPatch.Code != http.StatusOK {
		t.Fatalf("expected 200 on PATCH status, got %d (%s)", recPatch.Code, recPatch.Body.String())
	}
	updated, _ := repo.FindContactByID(context.Background(), created.Data.ID)
	if updated == nil || updated.Status != "resolved" || updated.HandledBy == nil || *updated.HandledBy != adminID {
		t.Fatalf("expected resolved by %s, got %#v", adminID, updated)
	}
}
