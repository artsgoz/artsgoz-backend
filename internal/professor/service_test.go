package professor_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/professor"
	"github.com/google/uuid"
)

type stubRepo struct {
	departments map[string]professor.Department
	professors  map[string]professor.Professor
}

func newStubRepo() *stubRepo {
	deptID := uuid.NewString()
	return &stubRepo{
		departments: map[string]professor.Department{
			deptID: {ID: deptID, Code: "thai", Name: "ภาควิชาภาษาไทย", Section: "GENERAL"},
		},
		professors: map[string]professor.Professor{},
	}
}

func (r *stubRepo) firstDeptID() string {
	for id := range r.departments {
		return id
	}
	return ""
}

func (r *stubRepo) ListDepartments(ctx context.Context) ([]professor.Department, error) {
	out := make([]professor.Department, 0, len(r.departments))
	for _, d := range r.departments {
		out = append(out, d)
	}
	return out, nil
}

func (r *stubRepo) FindDepartmentByID(ctx context.Context, id string) (*professor.Department, error) {
	d, ok := r.departments[id]
	if !ok {
		return nil, nil
	}
	return &d, nil
}

func (r *stubRepo) ListProfessors(ctx context.Context, filter professor.ListFilter) ([]professor.Professor, int64, error) {
	var matched []professor.Professor
	q := strings.ToLower(strings.TrimSpace(filter.Query))
	for _, p := range r.professors {
		if !filter.IncludeInactive && !p.IsActive {
			continue
		}
		if filter.DepartmentID != "" && p.DepartmentID != filter.DepartmentID {
			continue
		}
		if filter.Status != "" && p.Status != filter.Status {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(p.Name), q) && !strings.Contains(strings.ToLower(p.Email), q) {
			continue
		}
		matched = append(matched, p)
	}
	return matched, int64(len(matched)), nil
}

func (r *stubRepo) ListStatuses(ctx context.Context) ([]string, error) {
	return []string{"พนักงานมหาวิทยาลัย", "ข้าราชการ"}, nil
}

func (r *stubRepo) FindByID(ctx context.Context, id string) (*professor.Professor, error) {
	p, ok := r.professors[id]
	if !ok {
		return nil, nil
	}
	return &p, nil
}

func (r *stubRepo) Create(ctx context.Context, p *professor.Professor) error {
	r.professors[p.ID] = *p
	return nil
}

func (r *stubRepo) Update(ctx context.Context, p *professor.Professor) error {
	r.professors[p.ID] = *p
	return nil
}

func (r *stubRepo) SoftDelete(ctx context.Context, id string) error {
	p, ok := r.professors[id]
	if !ok {
		return professor.ErrNotFound
	}
	p.IsActive = false
	r.professors[id] = p
	return nil
}

func TestProfessorService_CRUDAndSearch(t *testing.T) {
	repo := newStubRepo()
	deptID := repo.firstDeptID()
	svc := professor.NewService(repo)
	ctx := context.Background()

	// Validation error on missing name
	if _, err := svc.Create(ctx, professor.UpsertInput{DepartmentID: deptID}); err == nil {
		t.Fatal("expected validation error when name is empty")
	}

	// Validation error on bad email
	if _, err := svc.Create(ctx, professor.UpsertInput{Name: "อ.ทดสอบ", DepartmentID: deptID, Email: "bad-email"}); err == nil {
		t.Fatal("expected validation error for invalid email")
	}

	// Create valid professor
	created, err := svc.Create(ctx, professor.UpsertInput{
		Name:         "ศ. ดร.สมชาย ใจภาษา",
		Abbreviation: "สช.",
		Email:        "somchai@chula.ac.th",
		DepartmentID: deptID,
		Status:       "ข้าราชการ",
		Courses:      []string{"2201101 ภาษาไทยเพื่อการสื่อสาร"},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.DepartmentCode != "thai" || len(created.Courses) != 1 {
		t.Fatalf("unexpected created professor: %#v", created)
	}

	// Search by query
	list, err := svc.List(ctx, professor.ListFilter{Query: "สมชาย"})
	if err != nil || list.Total != 1 {
		t.Fatalf("List() got total=%d err=%v", list.Total, err)
	}

	// Update
	updated, err := svc.Update(ctx, created.ID, professor.UpsertInput{
		Name:         "ศ. ดร.สมชาย อัปเดต",
		DepartmentID: deptID,
		Status:       "พนักงานมหาวิทยาลัย",
	})
	if err != nil || updated.Name != "ศ. ดร.สมชาย อัปเดต" {
		t.Fatalf("Update() got=%#v err=%v", updated, err)
	}

	// SoftDelete
	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	afterDelete, err := svc.List(ctx, professor.ListFilter{})
	if err != nil || afterDelete.Total != 0 {
		t.Fatalf("expected 0 active professors after soft delete, got %d (err=%v)", afterDelete.Total, err)
	}

	// NotFound on nonexistent UUID
	if _, err := svc.GetByID(ctx, uuid.NewString()); !errors.Is(err, professor.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
