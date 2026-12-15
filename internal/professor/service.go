package professor

import (
	"context"
	"errors"
	"math"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound           = errors.New("professor not found")
	ErrDepartmentNotFound = errors.New("department not found")
	ErrValidation         = errors.New("validation failed")
)

type UpsertInput struct {
	Name           string   `json:"name"`
	Abbreviation   string   `json:"abbreviation"`
	Email          string   `json:"email"`
	DepartmentID   string   `json:"department_id"`
	Status         string   `json:"status"`
	Location       string   `json:"location"`
	Achievements   []string `json:"achievements"`
	Qualifications []string `json:"qualifications"`
	Courses        []string `json:"courses"`
	IsActive       *bool    `json:"is_active"`
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListDepartments(ctx context.Context) ([]Department, error) {
	items, err := s.repo.ListDepartments(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []Department{}, nil
	}
	return items, nil
}

func (s *Service) GetFilters(ctx context.Context) (*FiltersResponse, error) {
	depts, err := s.ListDepartments(ctx)
	if err != nil {
		return nil, err
	}
	statuses, err := s.repo.ListStatuses(ctx)
	if err != nil {
		return nil, err
	}
	if statuses == nil {
		statuses = []string{}
	}
	return &FiltersResponse{
		Departments: depts,
		Statuses:    statuses,
	}, nil
}

func (s *Service) List(ctx context.Context, filter ListFilter) (*ListResult, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 12
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	items, total, err := s.repo.ListProfessors(ctx, filter)
	if err != nil {
		return nil, err
	}

	responses := make([]ProfessorResponse, 0, len(items))
	for _, p := range items {
		responses = append(responses, p.ToResponse())
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))
	if totalPages < 1 {
		totalPages = 1
	}

	return &ListResult{
		Items:      responses,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*ProfessorResponse, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrValidation
	}
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrNotFound
	}
	res := p.ToResponse()
	return &res, nil
}

func (s *Service) Create(ctx context.Context, input UpsertInput) (*ProfessorResponse, error) {
	if err := validateInput(&input); err != nil {
		return nil, err
	}
	dept, err := s.repo.FindDepartmentByID(ctx, input.DepartmentID)
	if err != nil {
		return nil, err
	}
	if dept == nil {
		return nil, ErrDepartmentNotFound
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	status := input.Status
	if status == "" {
		status = "พนักงานมหาวิทยาลัย"
	}

	now := time.Now().UTC()
	p := &Professor{
		ID:             uuid.NewString(),
		Name:           input.Name,
		Abbreviation:   input.Abbreviation,
		Email:          input.Email,
		DepartmentID:   input.DepartmentID,
		Department:     dept,
		Status:         status,
		Location:       input.Location,
		Achievements:   nonNilSlice(input.Achievements),
		Qualifications: nonNilSlice(input.Qualifications),
		Courses:        nonNilSlice(input.Courses),
		IsActive:       isActive,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	res := p.ToResponse()
	return &res, nil
}

func (s *Service) Update(ctx context.Context, id string, input UpsertInput) (*ProfessorResponse, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrValidation
	}
	if err := validateInput(&input); err != nil {
		return nil, err
	}
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}
	dept, err := s.repo.FindDepartmentByID(ctx, input.DepartmentID)
	if err != nil {
		return nil, err
	}
	if dept == nil {
		return nil, ErrDepartmentNotFound
	}

	existing.Name = input.Name
	existing.Abbreviation = input.Abbreviation
	existing.Email = input.Email
	existing.DepartmentID = input.DepartmentID
	existing.Department = dept
	if input.Status != "" {
		existing.Status = input.Status
	}
	existing.Location = input.Location
	existing.Achievements = nonNilSlice(input.Achievements)
	existing.Qualifications = nonNilSlice(input.Qualifications)
	existing.Courses = nonNilSlice(input.Courses)
	if input.IsActive != nil {
		existing.IsActive = *input.IsActive
	}

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	res := existing.ToResponse()
	return &res, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrValidation
	}
	return s.repo.SoftDelete(ctx, id)
}

func validateInput(input *UpsertInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Abbreviation = strings.TrimSpace(input.Abbreviation)
	input.Email = strings.TrimSpace(input.Email)
	input.DepartmentID = strings.TrimSpace(input.DepartmentID)
	input.Status = strings.TrimSpace(input.Status)
	input.Location = strings.TrimSpace(input.Location)

	if input.Name == "" || input.DepartmentID == "" {
		return errors.New("name and department_id are required")
	}
	if _, err := uuid.Parse(input.DepartmentID); err != nil {
		return errors.New("invalid department_id")
	}
	if input.Email != "" {
		if _, err := mail.ParseAddress(input.Email); err != nil {
			return errors.New("invalid email format")
		}
	}
	return nil
}

func nonNilSlice(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
