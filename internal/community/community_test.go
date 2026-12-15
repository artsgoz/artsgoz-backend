package community_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/community"
)

type stubRepo struct {
	faqs     map[string]community.FAQ
	contacts map[string]community.Contact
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
	r.contacts[contact.ID] = *contact
	return nil
}

func (r *stubRepo) ListContacts(ctx context.Context, status string, q string) ([]community.Contact, error) {
	out := []community.Contact{}
	for _, c := range r.contacts {
		if status != "" && c.Status != status {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func (r *stubRepo) FindContactByID(ctx context.Context, id string) (*community.Contact, error) {
	c, ok := r.contacts[id]
	if !ok {
		return nil, nil
	}
	return &c, nil
}

func (r *stubRepo) UpdateContact(ctx context.Context, id string, status string, reply string) error {
	c, ok := r.contacts[id]
	if !ok {
		return community.ErrNotFound
	}
	c.Status = status
	c.Reply = reply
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
	if _, err := svc.CreateFAQ(ctx, community.UpsertFAQInput{Question: "Q only"}); err == nil {
		t.Fatal("expected error for missing answer")
	}

	faq, err := svc.CreateFAQ(ctx, community.UpsertFAQInput{
		Question:  "วิธีเข้าสู่ระบบ?",
		Answer:    "ใช้อีเมล @student.chula.ac.th",
		Tags:      []string{"general"},
		SortOrder: 1,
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

	// Update & Delete FAQ
	inactive := false
	updated, err := svc.UpdateFAQ(ctx, faq.ID, community.UpsertFAQInput{
		Question: "วิธีเข้าสู่ระบบ (อัปเดต)",
		Answer:   "ใช้อีเมลจุฬาฯ",
		Tags:     []string{"website"},
		IsActive: &inactive,
	})
	if err != nil || updated.IsActive {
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
	}); err == nil {
		t.Fatal("expected error for invalid contact email")
	}

	contact, err := svc.SubmitContact(ctx, community.SubmitContactInput{
		Name:      "สมชาย",
		StudentID: "6640000022",
		Email:     "6640000022@student.chula.ac.th",
		Category:  "general",
		Message:   "ขอสอบถามเวลาเปิดห้อง ก.อศ.",
	})
	if err != nil || contact.Status != "pending" {
		t.Fatalf("SubmitContact got=%#v err=%v", contact, err)
	}

	if err := svc.UpdateContact(ctx, contact.ID, community.UpdateContactInput{Status: "invalid"}); err == nil {
		t.Fatal("expected error for invalid contact status")
	}
	if err := svc.UpdateContact(ctx, contact.ID, community.UpdateContactInput{Status: "replied", Reply: "เปิด 9.00-17.00 น."}); err != nil {
		t.Fatalf("UpdateContact error = %v", err)
	}
	got, err := svc.GetContact(ctx, contact.ID)
	if err != nil || got.Status != "replied" {
		t.Fatalf("GetContact got=%#v err=%v", got, err)
	}
	if err := svc.DeleteContact(ctx, contact.ID); err != nil {
		t.Fatalf("DeleteContact error = %v", err)
	}
	if _, err := svc.GetContact(ctx, contact.ID); !errors.Is(err, community.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}
