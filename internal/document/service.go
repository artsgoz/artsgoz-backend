package document

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"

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
	return s.GetAdminByID(ctx, id)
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
		if ids, err := s.repo.ListUserBookmarkIDs(ctx, userID); err == nil {
			for _, bid := range ids {
				if bid == doc.ID {
					doc.IsBookmarked = true
					break
				}
			}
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

func (s *Service) Update(ctx context.Context, id string, input UpsertInput) (*Document, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrValidation
	}
	if err := validate(&input); err != nil {
		return nil, err
	}
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}
	existing.Name = input.Name
	existing.Details = input.Details
	existing.Category = input.Category
	existing.Status = input.Status
	existing.FileURL = input.FileURL
	existing.FileName = input.FileName
	existing.FileSize = input.FileSize
	if input.IsActive != nil {
		existing.IsActive = *input.IsActive
	}
	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrValidation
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
		return ErrValidation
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
	if !isSafeHTTPURL(input.FileURL) {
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

func isSafeHTTPURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
