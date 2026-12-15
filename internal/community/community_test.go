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

	"github.com/artsgoz/artsgoz-backend/internal/community"
	"github.com/gin-gonic/gin"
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
	if !ok {
		return nil, nil
	}
	return &c, nil
}

func (r *stubRepo) UpdateContact(ctx context.Context, id string, status string, reply *string) error {
	c, ok := r.contacts[id]
	if !ok {
		return community.ErrNotFound
	}
	c.Status = status
	if reply != nil {
		c.Reply = *reply
	}
	r.contacts[id] = c
	return nil
}

func (r *stubRepo) DeleteContact(ctx context.Context, id string) error {
	if _, ok := r.contacts[id]; !ok {
		return community.ErrNotFound
	}
	delete(r.contacts, id)
	return nil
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

	// Filter by tag
	items, err := svc.ListFAQs(ctx, "", "general", false)
	if err != nil || len(items) != 1 {
		t.Fatalf("ListFAQs tag=general got %d err=%v", len(items), err)
	}
	items, err = svc.ListFAQs(ctx, "", "tracker", false)
	if err != nil || len(items) != 0 {
		t.Fatalf("ListFAQs tag=tracker expected 0 got %d", len(items))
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

	// Contact validation & lifecycle
	if _, err := svc.SubmitContact(ctx, community.SubmitContactInput{
		Name:     "สมชาย",
		Email:    "not-an-email",
		Category: "general",
		Message:  "สอบถาม",
	}); !errors.Is(err, community.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid contact email, got %v", err)
	}

	contact, err := svc.SubmitContact(ctx, community.SubmitContactInput{
		Name:      "สมชาย",
		StudentID: "6640000022",
		Email:     "6640000022@Student.Chula.AC.TH",
		Category:  "general",
		Message:   "ขอสอบถามเวลาเปิดห้อง ก.อศ.",
	})
	if err != nil || contact.Status != "pending" || contact.Email != "6640000022@student.chula.ac.th" {
		t.Fatalf("SubmitContact got=%#v err=%v", contact, err)
	}

	if err := svc.UpdateContact(ctx, contact.ID, community.UpdateContactInput{Status: "invalid"}); !errors.Is(err, community.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid contact status, got %v", err)
	}

	reply := "เปิด 9.00-17.00 น."
	if err := svc.UpdateContact(ctx, contact.ID, community.UpdateContactInput{Status: "replied", Reply: &reply}); err != nil {
		t.Fatalf("UpdateContact error = %v", err)
	}

	// Updating status without reply MUST preserve existing reply
	if err := svc.UpdateContact(ctx, contact.ID, community.UpdateContactInput{Status: "resolved"}); err != nil {
		t.Fatalf("UpdateContact status-only error = %v", err)
	}
	got, err := svc.GetContact(ctx, contact.ID)
	if err != nil || got.Status != "resolved" || got.Reply != reply {
		t.Fatalf("GetContact got=%#v err=%v", got, err)
	}

	listRes, err := svc.ListContacts(ctx, community.ContactListFilter{Category: "general", Page: 1, Limit: 10})
	if err != nil || listRes.Total != 1 || len(listRes.Items) != 1 {
		t.Fatalf("ListContacts got=%#v err=%v", listRes, err)
	}

	if err := svc.DeleteContact(ctx, contact.ID); err != nil {
		t.Fatalf("DeleteContact error = %v", err)
	}
	if _, err := svc.GetContact(ctx, contact.ID); !errors.Is(err, community.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestCommunityHandler_ErrorMappingAndPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newStubRepo()
	handler := community.NewHandler(community.NewService(repo), nil)

	engine := gin.New()
	api := engine.Group("/api/v1")
	passThrough := func(c *gin.Context) { c.Next() }
	community.RegisterRoutes(api, handler, passThrough, passThrough)

	// 1. Validation error -> 400
	reqBad := httptest.NewRequest(http.MethodPost, "/api/v1/contacts", bytes.NewBufferString(`{"name":"A","email":"bad","category":"general","message":"hi"}`))
	reqBad.Header.Set("Content-Type", "application/json")
	recBad := httptest.NewRecorder()
	engine.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recBad.Code)
	}

	// 2. DB error -> 500 without leaking raw DB error
	repo.createErr = errors.New("pq: internal secret error")
	reqErr := httptest.NewRequest(http.MethodPost, "/api/v1/contacts", bytes.NewBufferString(`{"name":"A","email":"a@chula.ac.th","category":"general","message":"hello world"}`))
	reqErr.Header.Set("Content-Type", "application/json")
	recErr := httptest.NewRecorder()
	engine.ServeHTTP(recErr, reqErr)
	if recErr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recErr.Code)
	}
	if bytes.Contains(recErr.Body.Bytes(), []byte("internal secret error")) {
		t.Fatalf("leaked raw DB error: %s", recErr.Body.String())
	}

	// 3. List contacts returns meta pagination
	repo.createErr = nil
	reqOK := httptest.NewRequest(http.MethodGet, "/api/v1/admin/contacts?page=1&limit=10", nil)
	recOK := httptest.NewRecorder()
	engine.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recOK.Code)
	}
	var listResp struct {
		Success bool `json:"success"`
		Meta    struct {
			Page  int `json:"page"`
			Limit int `json:"limit"`
		} `json:"meta"`
	}
	if err := json.NewDecoder(recOK.Body).Decode(&listResp); err != nil {
		t.Fatalf("decode list contacts: %v", err)
	}
	if !listResp.Success || listResp.Meta.Page != 1 || listResp.Meta.Limit != 10 {
		t.Fatalf("unexpected list response: %+v", listResp)
	}
}
