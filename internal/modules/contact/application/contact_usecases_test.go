package application_test

import (
	"context"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/application"
	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/domain"
	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
)

type fakeRepo struct {
	items map[string]*domain.ContactSubmission
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{items: make(map[string]*domain.ContactSubmission)}
}

func (f *fakeRepo) Create(_ context.Context, s *domain.ContactSubmission) error {
	f.items[s.ID] = s
	return nil
}

func (f *fakeRepo) FindByID(_ context.Context, id string) (*domain.ContactSubmission, error) {
	s, ok := f.items[id]
	if !ok {
		return nil, apperr.NotFound("contact submission not found")
	}
	return s, nil
}

func (f *fakeRepo) Save(_ context.Context, s *domain.ContactSubmission) error {
	f.items[s.ID] = s
	return nil
}

func (f *fakeRepo) List(_ context.Context, filter domain.ListFilter) ([]*domain.ContactSubmission, int64, error) {
	var matched []*domain.ContactSubmission
	for _, s := range f.items {
		if s.DeletedAt != nil {
			continue
		}
		if filter.Status != nil && s.Status != *filter.Status {
			continue
		}
		if filter.Category != nil && s.Category != *filter.Category {
			continue
		}
		matched = append(matched, s)
	}
	return matched, int64(len(matched)), nil
}

func TestSubmitContact_Success(t *testing.T) {
	repo := newFakeRepo()
	uc := application.NewSubmitContact(repo)

	out, err := uc.Execute(context.Background(), application.SubmitContactInput{
		Name:     "Nisit Arts",
		Email:    "nisit@chula.ac.th",
		Category: "ลงทะเบียนเรียน",
		Message:  "สอบถามเรื่องเพิ่ม-ลดรายวิชาครับ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ID == "" || out.Status != "pending" {
		t.Fatalf("unexpected output: %+v", out)
	}
	if len(repo.items) != 1 {
		t.Fatalf("expected 1 saved item, got %d", len(repo.items))
	}
}

func TestAdminWorkflow_ListGetUpdateDelete(t *testing.T) {
	repo := newFakeRepo()
	submitUC := application.NewSubmitContact(repo)
	listUC := application.NewListContacts(repo)
	getUC := application.NewGetContact(repo)
	updateUC := application.NewUpdateContactStatus(repo)
	deleteUC := application.NewDeleteContact(repo)

	created, err := submitUC.Execute(context.Background(), application.SubmitContactInput{
		Name:     "Nisit",
		Email:    "nisit@chula.ac.th",
		Category: "academic_tracker",
		Message:  "หน่วยกิตแสดงไม่ครบครับ",
	})
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}

	listOut, err := listUC.Execute(context.Background(), application.ListContactsInput{
		Status:   "pending",
		Category: "Academic Tracker",
	})
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if listOut.Total != 1 || len(listOut.Items) != 1 {
		t.Fatalf("expected 1 item, got total=%d len=%d", listOut.Total, len(listOut.Items))
	}

	got, err := getUC.Execute(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("got ID %q, want %q", got.ID, created.ID)
	}

	note := "ตรวจสอบแล้ว"
	reply := "อัปเดตข้อมูลให้แล้วครับ"
	updated, err := updateUC.Execute(context.Background(), application.UpdateContactStatusInput{
		ID:           created.ID,
		AdminID:      "admin-uid",
		Status:       "resolved",
		AdminNote:    &note,
		ReplyMessage: &reply,
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if updated.Status != "resolved" || updated.ResolvedAt == nil {
		t.Fatalf("expected resolved status with ResolvedAt")
	}

	if err := deleteUC.Execute(context.Background(), application.DeleteContactInput{
		ID:      created.ID,
		AdminID: "admin-uid",
	}); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	_, err = getUC.Execute(context.Background(), created.ID)
	appErr, ok := apperr.As(err)
	if !ok || appErr.Kind != apperr.KindNotFound {
		t.Fatalf("expected not_found after delete, got %v", err)
	}
}
