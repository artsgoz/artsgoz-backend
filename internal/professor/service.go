package professor

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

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
	if deptID := strings.TrimSpace(filter.DepartmentID); deptID != "" {
		if _, err := uuid.Parse(deptID); err != nil {
			return nil, fmt.Errorf("%w: invalid department_id", ErrValidation)
		}
		filter.DepartmentID = deptID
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
	return s.getByID(ctx, id, true)
}

func (s *Service) GetPublicByID(ctx context.Context, id string) (*ProfessorResponse, error) {
	return s.getByID(ctx, id, false)
}

func (s *Service) getByID(ctx context.Context, id string, includeInactive bool) (*ProfessorResponse, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid professor ID", ErrValidation)
	}
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil || (!includeInactive && !p.IsActive) {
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
		Achievements:   cleanSlice(input.Achievements),
		Qualifications: cleanSlice(input.Qualifications),
		Courses:        cleanSlice(input.Courses),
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
		return nil, fmt.Errorf("%w: invalid professor ID", ErrValidation)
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
	if input.Achievements != nil {
		existing.Achievements = cleanSlice(input.Achievements)
	}
	if input.Qualifications != nil {
		existing.Qualifications = cleanSlice(input.Qualifications)
	}
	if input.Courses != nil {
		existing.Courses = cleanSlice(input.Courses)
	}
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
		return fmt.Errorf("%w: invalid professor ID", ErrValidation)
	}
	return s.repo.SoftDelete(ctx, id)
}

func validateInput(input *UpsertInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Abbreviation = strings.TrimSpace(input.Abbreviation)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.DepartmentID = strings.TrimSpace(input.DepartmentID)
	input.Status = strings.TrimSpace(input.Status)
	input.Location = strings.TrimSpace(input.Location)

	if input.Name == "" || input.DepartmentID == "" {
		return fmt.Errorf("%w: name and department_id are required", ErrValidation)
	}
	if utf8.RuneCountInString(input.Name) > 255 {
		return fmt.Errorf("%w: name must be at most 255 characters", ErrValidation)
	}
	if utf8.RuneCountInString(input.Abbreviation) > 50 {
		return fmt.Errorf("%w: abbreviation must be at most 50 characters", ErrValidation)
	}
	if utf8.RuneCountInString(input.Status) > 100 {
		return fmt.Errorf("%w: status must be at most 100 characters", ErrValidation)
	}
	if utf8.RuneCountInString(input.Location) > 255 {
		return fmt.Errorf("%w: location must be at most 255 characters", ErrValidation)
	}
	if _, err := uuid.Parse(input.DepartmentID); err != nil {
		return fmt.Errorf("%w: invalid department_id", ErrValidation)
	}
	if input.Email != "" {
		if utf8.RuneCountInString(input.Email) > 255 {
			return fmt.Errorf("%w: email must be at most 255 characters", ErrValidation)
		}
		if addr, err := mail.ParseAddress(input.Email); err != nil || addr.Address != input.Email {
			return fmt.Errorf("%w: invalid email format", ErrValidation)
		}
	}
	return nil
}

func cleanSlice(values []string) []string {
	if len(values) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
