package document

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/google/uuid"
)

var (
	ErrNotFound   = errors.New("document not found")
	ErrValidation = errors.New("validation failed")
)

var validStatuses = map[string]bool{
	"failed":  true,
	"pending": true,
	"neutral": true,
	"none":    true,
}

type UpsertInput struct {
	Name     string `json:"name"`
	Details  string `json:"details"`
	Category string `json:"category"`
	Status   string `json:"status"`
	FileURL  string `json:"file_url"`
	FileName string `json:"file_name"`
	FileSize int64  `json:"file_size"`
	IsActive *bool  `json:"is_active"`
}

// UpdateInput supports partial updates: nil fields preserve existing values.
type UpdateInput struct {
	Name     *string `json:"name"`
	Details  *string `json:"details"`
	Category *string `json:"category"`
	Status   *string `json:"status"`
	FileURL  *string `json:"file_url"`
	FileName *string `json:"file_name"`
	FileSize *int64  `json:"file_size"`
	IsActive *bool   `json:"is_active"`
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, filter ListFilter, userID string) (*ListResult, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Document{}
	}
	if userID != "" && len(items) > 0 {
		if ids, err := s.repo.ListUserBookmarkIDs(ctx, userID); err == nil {
			saved := make(map[string]bool, len(ids))
			for _, id := range ids {
				saved[id] = true
			}
			for i := range items {
				items[i].IsBookmarked = saved[items[i].ID]
			}
		}
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))
	if totalPages < 1 {
		totalPages = 1
	}

	return &ListResult{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*Document, error) {
	return s.GetPublicByID(ctx, id, "")
}

func (s *Service) GetAdminByID(ctx context.Context, id string) (*Document, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid document ID", ErrValidation)
	}
	doc, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, ErrNotFound
	}
	return doc, nil
}

func (s *Service) GetPublicByID(ctx context.Context, id string, userID string) (*Document, error) {
	doc, err := s.GetAdminByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !doc.IsActive {
		return nil, ErrNotFound
	}
	if userID != "" {
		if ok, err := s.repo.IsBookmarked(ctx, userID, doc.ID); err == nil {
			doc.IsBookmarked = ok
		}
	}
	return doc, nil
}

func (s *Service) Create(ctx context.Context, input UpsertInput) (*Document, error) {
	if err := validate(&input); err != nil {
		return nil, err
	}
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	now := time.Now().UTC()
	doc := &Document{
		ID:        uuid.NewString(),
		Name:      input.Name,
		Details:   input.Details,
		Category:  input.Category,
		Status:    input.Status,
		FileURL:   input.FileURL,
		FileName:  input.FileName,
		FileSize:  input.FileSize,
		IsActive:  isActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.Create(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Service) Update(ctx context.Context, id string, input UpdateInput) (*Document, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid document ID", ErrValidation)
	}
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}

	merged := UpsertInput{
		Name:     existing.Name,
		Details:  existing.Details,
		Category: existing.Category,
		Status:   existing.Status,
		FileURL:  existing.FileURL,
		FileName: existing.FileName,
		FileSize: existing.FileSize,
		IsActive: &existing.IsActive,
	}
	if input.Name != nil {
		merged.Name = *input.Name
	}
	if input.Details != nil {
		merged.Details = *input.Details
	}
	if input.Category != nil {
		merged.Category = *input.Category
	}
	if input.Status != nil {
		merged.Status = *input.Status
	}
	if input.FileURL != nil {
		merged.FileURL = *input.FileURL
	}
	if input.FileName != nil {
		merged.FileName = *input.FileName
	}
	if input.FileSize != nil {
		merged.FileSize = *input.FileSize
	}
	if input.IsActive != nil {
		merged.IsActive = input.IsActive
	}

	if err := validate(&merged); err != nil {
		return nil, err
	}

	existing.Name = merged.Name
	existing.Details = merged.Details
	existing.Category = merged.Category
	existing.Status = merged.Status
	existing.FileURL = merged.FileURL
	existing.FileName = merged.FileName
	existing.FileSize = merged.FileSize
	existing.IsActive = *merged.IsActive

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: invalid document ID", ErrValidation)
	}
	return s.repo.SoftDelete(ctx, id)
}

func (s *Service) ListBookmarks(ctx context.Context, userID string) ([]Document, error) {
	items, err := s.repo.ListBookmarked(ctx, userID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []Document{}, nil
	}
	return items, nil
}

func (s *Service) AddBookmark(ctx context.Context, userID string, documentID string) error {
	if _, err := uuid.Parse(documentID); err != nil {
		return fmt.Errorf("%w: invalid document ID", ErrValidation)
	}
	doc, err := s.repo.FindByID(ctx, documentID)
	if err != nil {
		return err
	}
	if doc == nil || !doc.IsActive {
		return ErrNotFound
	}
	return s.repo.AddBookmark(ctx, userID, documentID)
}

func (s *Service) RemoveBookmark(ctx context.Context, userID string, documentID string) error {
	if _, err := uuid.Parse(documentID); err != nil {
		return fmt.Errorf("%w: invalid document ID", ErrValidation)
	}
	return s.repo.RemoveBookmark(ctx, userID, documentID)
}

func validate(input *UpsertInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Details = strings.TrimSpace(input.Details)
	input.Category = strings.ToLower(strings.TrimSpace(input.Category))
	input.Status = strings.ToLower(strings.TrimSpace(input.Status))
	input.FileURL = strings.TrimSpace(input.FileURL)
	input.FileName = strings.TrimSpace(input.FileName)

	if input.Name == "" || input.FileURL == "" {
		return fmt.Errorf("%w: name and file_url are required", ErrValidation)
	}
	for _, check := range []struct {
		field, val string
		max        int
	}{
		{"name", input.Name, 500},
		{"category", input.Category, 100},
		{"file_name", input.FileName, 255},
	} {
		if err := server.ValidateMaxLen(check.field, check.val, check.max, ErrValidation); err != nil {
			return err
		}
	}
	if !server.IsSafeHTTPURL(input.FileURL) {
		return fmt.Errorf("%w: file_url must be a valid http or https URL", ErrValidation)
	}
	if input.FileSize < 0 {
		return fmt.Errorf("%w: file_size must be non-negative", ErrValidation)
	}
	if input.Category == "" {
		input.Category = "others"
	}
	if input.Status == "" {
		input.Status = "none"
	}
	if !validStatuses[input.Status] {
		return fmt.Errorf("%w: invalid status; allowed: failed, pending, neutral, none", ErrValidation)
	}
	return nil
}
