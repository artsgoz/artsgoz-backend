package domain_test

import (
	"testing"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/domain"
	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
)

func strPtr(s string) *string { return &s }

func TestParseCategory(t *testing.T) {
	tests := []struct {
		input   string
		want    domain.Category
		wantErr bool
	}{
		{"general", domain.CategoryGeneral, false},
		{"ทั่วไป", domain.CategoryGeneral, false},
		{"ลงทะเบียนเรียน", domain.CategoryRegistration, false},
		{"Academic Tracker", domain.CategoryAcademicTracker, false},
		{"เกี่ยวกับเว็บไซต์", domain.CategoryWebsite, false},
		{"อื่นๆ", domain.CategoryOther, false},
		{"unknown", "", true},
		{"   ", "", true},
	}

	for _, tc := range tests {
		got, err := domain.ParseCategory(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Errorf("ParseCategory(%q) expected error, got %q", tc.input, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseCategory(%q) unexpected error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("ParseCategory(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestNewContactSubmission_ValidAndNormalized(t *testing.T) {
	sub, err := domain.NewContactSubmission(domain.NewSubmissionParams{
		UserID:    strPtr("  uid-123  "),
		Name:      "  Somchai Jaidee  ",
		StudentID: strPtr(" 6640123422 "),
		Email:     "  SOMCHAI@Student.Chula.AC.TH ",
		Category:  domain.CategoryRegistration,
		Message:   "  สอบถามเรื่องการลงทะเบียนเรียนครับ  ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sub.ID == "" {
		t.Error("expected generated UUID")
	}
	if sub.Name != "Somchai Jaidee" {
		t.Errorf("name = %q", sub.Name)
	}
	if sub.Email != "somchai@student.chula.ac.th" {
		t.Errorf("email = %q", sub.Email)
	}
	if sub.StudentID == nil || *sub.StudentID != "6640123422" {
		t.Errorf("studentId = %v", sub.StudentID)
	}
	if sub.UserID == nil || *sub.UserID != "uid-123" {
		t.Errorf("userId = %v", sub.UserID)
	}
	if sub.Status != domain.StatusPending {
		t.Errorf("status = %q, want pending", sub.Status)
	}
	if sub.CreatedAt.Location() != time.UTC {
		t.Errorf("createdAt should be UTC, got %v", sub.CreatedAt.Location())
	}
}

func TestNewContactSubmission_EmptyStudentIDBecomesNil(t *testing.T) {
	sub, err := domain.NewContactSubmission(domain.NewSubmissionParams{
		Name:      "Guest",
		StudentID: strPtr("   "),
		Email:     "guest@example.com",
		Category:  domain.CategoryGeneral,
		Message:   "อยากทราบรายละเอียดกิจกรรมครับ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sub.StudentID != nil {
		t.Errorf("expected nil StudentID, got %q", *sub.StudentID)
	}
}

func TestNewContactSubmission_ValidationErrors(t *testing.T) {
	cases := []struct {
		name   string
		params domain.NewSubmissionParams
	}{
		{
			name: "whitespace-only name",
			params: domain.NewSubmissionParams{
				Name: "   ", Email: "a@b.com", Category: domain.CategoryGeneral, Message: "valid message",
			},
		},
		{
			name: "invalid student id",
			params: domain.NewSubmissionParams{
				Name: "A", StudentID: strPtr("12345"), Email: "a@b.com", Category: domain.CategoryGeneral, Message: "valid message",
			},
		},
		{
			name: "message too short",
			params: domain.NewSubmissionParams{
				Name: "A", Email: "a@b.com", Category: domain.CategoryGeneral, Message: "hi",
			},
		},
		{
			name: "invalid email",
			params: domain.NewSubmissionParams{
				Name: "A", Email: "not-an-email", Category: domain.CategoryGeneral, Message: "valid message",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := domain.NewContactSubmission(tc.params)
			appErr, ok := apperr.As(err)
			if !ok || appErr.Kind != apperr.KindValidation {
				t.Fatalf("want validation error, got %v", err)
			}
		})
	}
}

func TestContactSubmission_UpdateStatusAndSoftDelete(t *testing.T) {
	sub, err := domain.NewContactSubmission(domain.NewSubmissionParams{
		Name:     "Nisit",
		Email:    "nisit@chula.ac.th",
		Category: domain.CategoryWebsite,
		Message:  "เข้าหน้า Academic Tracker ไม่ได้ครับ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := sub.UpdateStatus(domain.StatusResolved, "admin-1", strPtr("checked"), strPtr("แก้ไขเรียบร้อยแล้วครับ")); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}
	if sub.Status != domain.StatusResolved || sub.ResolvedAt == nil {
		t.Fatalf("expected resolved status and ResolvedAt set")
	}
	if sub.HandledBy == nil || *sub.HandledBy != "admin-1" {
		t.Fatalf("expected HandledBy = admin-1")
	}

	// Reopening clears ResolvedAt.
	if err := sub.UpdateStatus(domain.StatusInProgress, "admin-2", nil, nil); err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	if sub.ResolvedAt != nil {
		t.Fatalf("expected ResolvedAt cleared on reopen")
	}

	// SoftDelete prevents subsequent updates.
	if err := sub.SoftDelete("admin-2"); err != nil {
		t.Fatalf("SoftDelete failed: %v", err)
	}
	err = sub.UpdateStatus(domain.StatusArchived, "admin-2", nil, nil)
	appErr, ok := apperr.As(err)
	if !ok || appErr.Kind != apperr.KindNotFound {
		t.Fatalf("expected not_found after delete, got %v", err)
	}
}
