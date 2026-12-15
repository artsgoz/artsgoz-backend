package club

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/google/uuid"
)

var (
	ErrNotFound   = errors.New("club not found")
	ErrValidation = errors.New("validation failed")
	ErrConflict   = errors.New("club slug already exists")
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type UpsertInput struct {
	Slug           string            `json:"slug"`
	Name           string            `json:"name"`
	Category       string            `json:"category"`
	Description    string            `json:"description"`
	AboutText      string            `json:"about_text"`
	ActivitiesText string            `json:"activities_text"`
	ImageURL       string            `json:"image_url"`
	Instagram      string            `json:"instagram"`
	Facebook       string            `json:"facebook"`
	Tiktok         string            `json:"tiktok"`
	Email          string            `json:"email"`
	Phone          string            `json:"phone"`
	Building       string            `json:"building"`
	GalleryImages  []string          `json:"gallery_images"`
	Activities     []ClubActivity    `json:"activities"`
	Achievements   []ClubAchievement `json:"achievements"`
	SortOrder      int               `json:"sort_order"`
	IsActive       *bool             `json:"is_active"`
}

// UpdateInput supports partial updates: nil fields preserve existing values.
type UpdateInput struct {
	Slug           *string            `json:"slug"`
	Name           *string            `json:"name"`
	Category       *string            `json:"category"`
	Description    *string            `json:"description"`
	AboutText      *string            `json:"about_text"`
	ActivitiesText *string            `json:"activities_text"`
	ImageURL       *string            `json:"image_url"`
	Instagram      *string            `json:"instagram"`
	Facebook       *string            `json:"facebook"`
	Tiktok         *string            `json:"tiktok"`
	Email          *string            `json:"email"`
	Phone          *string            `json:"phone"`
	Building       *string            `json:"building"`
	GalleryImages  *[]string          `json:"gallery_images"`
	Activities     *[]ClubActivity    `json:"activities"`
	Achievements   *[]ClubAchievement `json:"achievements"`
	SortOrder      *int               `json:"sort_order"`
	IsActive       *bool              `json:"is_active"`
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, filter ListFilter) (*ListResult, error) {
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
		items = []Club{}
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

func (s *Service) Get(ctx context.Context, idOrSlug string) (*Club, error) {
	return s.GetPublic(ctx, idOrSlug)
}

func (s *Service) GetAdmin(ctx context.Context, idOrSlug string) (*Club, error) {
	idOrSlug = strings.TrimSpace(idOrSlug)
	if idOrSlug == "" {
		return nil, fmt.Errorf("%w: club ID or slug is required", ErrValidation)
	}
	item, err := s.repo.FindByIDOrSlug(ctx, idOrSlug)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	return item, nil
}

func (s *Service) GetPublic(ctx context.Context, idOrSlug string) (*Club, error) {
	item, err := s.GetAdmin(ctx, idOrSlug)
	if err != nil {
		return nil, err
	}
	if !item.IsActive {
		return nil, ErrNotFound
	}
	return item, nil
}

func (s *Service) Create(ctx context.Context, input UpsertInput) (*Club, error) {
	if err := validateClubInput(&input); err != nil {
		return nil, err
	}
	id := uuid.NewString()
	slug := input.Slug
	if slug == "" {
		slug = "club-" + id[:8]
	}
	category := input.Category
	if category == "" {
		category = "ทั่วไป"
	}
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	now := time.Now().UTC()
	c := &Club{
		ID:             id,
		Slug:           slug,
		Name:           input.Name,
		Category:       category,
		Description:    input.Description,
		AboutText:      input.AboutText,
		ActivitiesText: input.ActivitiesText,
		ImageURL:       input.ImageURL,
		Instagram:      input.Instagram,
		Facebook:       input.Facebook,
		Tiktok:         input.Tiktok,
		Email:          input.Email,
		Phone:          input.Phone,
		Building:       input.Building,
		GalleryImages:  nonNilStrings(input.GalleryImages),
		Activities:     nonNilActivities(input.Activities),
		Achievements:   nonNilAchievements(input.Achievements),
		SortOrder:      input.SortOrder,
		IsActive:       isActive,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) Update(ctx context.Context, idOrSlug string, input UpdateInput) (*Club, error) {
	existing, err := s.GetAdmin(ctx, idOrSlug)
	if err != nil {
		return nil, err
	}

	merged := UpsertInput{
		Slug:           existing.Slug,
		Name:           existing.Name,
		Category:       existing.Category,
		Description:    existing.Description,
		AboutText:      existing.AboutText,
		ActivitiesText: existing.ActivitiesText,
		ImageURL:       existing.ImageURL,
		Instagram:      existing.Instagram,
		Facebook:       existing.Facebook,
		Tiktok:         existing.Tiktok,
		Email:          existing.Email,
		Phone:          existing.Phone,
		Building:       existing.Building,
		GalleryImages:  existing.GalleryImages,
		Activities:     existing.Activities,
		Achievements:   existing.Achievements,
		SortOrder:      existing.SortOrder,
		IsActive:       &existing.IsActive,
	}

	if input.Slug != nil {
		if trimmed := strings.TrimSpace(*input.Slug); trimmed != "" {
			merged.Slug = trimmed
		}
	}
	if input.Name != nil {
		merged.Name = *input.Name
	}
	if input.Category != nil {
		if trimmed := strings.TrimSpace(*input.Category); trimmed != "" {
			merged.Category = trimmed
		}
	}
	if input.Description != nil {
		merged.Description = *input.Description
	}
	if input.AboutText != nil {
		merged.AboutText = *input.AboutText
	}
	if input.ActivitiesText != nil {
		merged.ActivitiesText = *input.ActivitiesText
	}
	if input.ImageURL != nil {
		merged.ImageURL = *input.ImageURL
	}
	if input.Instagram != nil {
		merged.Instagram = *input.Instagram
	}
	if input.Facebook != nil {
		merged.Facebook = *input.Facebook
	}
	if input.Tiktok != nil {
		merged.Tiktok = *input.Tiktok
	}
	if input.Email != nil {
		merged.Email = *input.Email
	}
	if input.Phone != nil {
		merged.Phone = *input.Phone
	}
	if input.Building != nil {
		merged.Building = *input.Building
	}
	if input.GalleryImages != nil {
		merged.GalleryImages = *input.GalleryImages
	}
	if input.Activities != nil {
		merged.Activities = *input.Activities
	}
	if input.Achievements != nil {
		merged.Achievements = *input.Achievements
	}
	if input.SortOrder != nil {
		merged.SortOrder = *input.SortOrder
	}
	if input.IsActive != nil {
		merged.IsActive = input.IsActive
	}

	if err := validateClubInput(&merged); err != nil {
		return nil, err
	}

	existing.Slug = merged.Slug
	existing.Name = merged.Name
	existing.Category = merged.Category
	existing.Description = merged.Description
	existing.AboutText = merged.AboutText
	existing.ActivitiesText = merged.ActivitiesText
	existing.ImageURL = merged.ImageURL
	existing.Instagram = merged.Instagram
	existing.Facebook = merged.Facebook
	existing.Tiktok = merged.Tiktok
	existing.Email = merged.Email
	existing.Phone = merged.Phone
	existing.Building = merged.Building
	existing.GalleryImages = nonNilStrings(merged.GalleryImages)
	existing.Activities = nonNilActivities(merged.Activities)
	existing.Achievements = nonNilAchievements(merged.Achievements)
	existing.SortOrder = merged.SortOrder
	existing.IsActive = *merged.IsActive

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) Delete(ctx context.Context, idOrSlug string) error {
	existing, err := s.GetAdmin(ctx, idOrSlug)
	if err != nil {
		return err
	}
	return s.repo.SoftDelete(ctx, existing.ID)
}

func validateClubInput(input *UpsertInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.ToLower(strings.TrimSpace(input.Slug))
	input.Category = strings.TrimSpace(input.Category)
	input.Description = strings.TrimSpace(input.Description)
	input.AboutText = strings.TrimSpace(input.AboutText)
	input.ActivitiesText = strings.TrimSpace(input.ActivitiesText)
	input.ImageURL = strings.TrimSpace(input.ImageURL)
	input.Instagram = strings.TrimSpace(input.Instagram)
	input.Facebook = strings.TrimSpace(input.Facebook)
	input.Tiktok = strings.TrimSpace(input.Tiktok)
	input.Email = strings.TrimSpace(input.Email)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Building = strings.TrimSpace(input.Building)

	if input.Name == "" {
		return fmt.Errorf("%w: name is required", ErrValidation)
	}
	for _, check := range []struct {
		field, val string
		max        int
	}{
		{"name", input.Name, 255},
		{"slug", input.Slug, 100},
		{"category", input.Category, 100},
		{"instagram", input.Instagram, 255},
		{"email", input.Email, 255},
		{"phone", input.Phone, 50},
		{"building", input.Building, 255},
	} {
		if err := server.ValidateMaxLen(check.field, check.val, check.max, ErrValidation); err != nil {
			return err
		}
	}
	if input.Slug != "" {
		if !slugPattern.MatchString(input.Slug) {
			return fmt.Errorf("%w: slug must contain only lowercase letters, digits, and hyphens", ErrValidation)
		}
		if _, err := uuid.Parse(input.Slug); err == nil {
			return fmt.Errorf("%w: slug must not be a UUID", ErrValidation)
		}
	}
	if input.Email != "" {
		if _, err := mail.ParseAddress(input.Email); err != nil {
			return fmt.Errorf("%w: invalid email address", ErrValidation)
		}
	}
	for label, raw := range map[string]string{
		"image_url": input.ImageURL,
		"facebook":  input.Facebook,
		"tiktok":    input.Tiktok,
	} {
		if raw != "" && !server.IsSafeHTTPURL(raw) {
			return fmt.Errorf("%w: %s must be a valid http or https URL", ErrValidation, label)
		}
	}
	if input.GalleryImages != nil {
		cleaned := make([]string, 0, len(input.GalleryImages))
		for _, img := range input.GalleryImages {
			trimmed := strings.TrimSpace(img)
			if trimmed == "" {
				continue
			}
			if !server.IsSafeHTTPURL(trimmed) {
				return fmt.Errorf("%w: gallery_images must contain valid http or https URLs", ErrValidation)
			}
			cleaned = append(cleaned, trimmed)
		}
		input.GalleryImages = cleaned
	}
	for i := range input.Activities {
		input.Activities[i].ImageURL = strings.TrimSpace(input.Activities[i].ImageURL)
		if input.Activities[i].ImageURL != "" && !server.IsSafeHTTPURL(input.Activities[i].ImageURL) {
			return fmt.Errorf("%w: activity imageUrl must be a valid http or https URL", ErrValidation)
		}
	}
	for i := range input.Achievements {
		input.Achievements[i].ImageURL = strings.TrimSpace(input.Achievements[i].ImageURL)
		if input.Achievements[i].ImageURL != "" && !server.IsSafeHTTPURL(input.Achievements[i].ImageURL) {
			return fmt.Errorf("%w: achievement imageUrl must be a valid http or https URL", ErrValidation)
		}
	}
	return nil
}

func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func nonNilActivities(v []ClubActivity) []ClubActivity {
	if v == nil {
		return []ClubActivity{}
	}
	return v
}

func nonNilAchievements(v []ClubAchievement) []ClubAchievement {
	if v == nil {
		return []ClubAchievement{}
	}
	return v
}
