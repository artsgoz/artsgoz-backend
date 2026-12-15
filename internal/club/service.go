package club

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
	ErrNotFound   = errors.New("club not found")
	ErrValidation = errors.New("validation failed")
)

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
	return s.GetAdmin(ctx, idOrSlug)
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

func (s *Service) Update(ctx context.Context, idOrSlug string, input UpsertInput) (*Club, error) {
	existing, err := s.GetAdmin(ctx, idOrSlug)
	if err != nil {
		return nil, err
	}
	if err := validateClubInput(&input); err != nil {
		return nil, err
	}
	existing.Name = input.Name
	if input.Slug != "" {
		existing.Slug = input.Slug
	}
	if input.Category != "" {
		existing.Category = input.Category
	}
	existing.Description = input.Description
	existing.AboutText = input.AboutText
	existing.ActivitiesText = input.ActivitiesText
	existing.ImageURL = input.ImageURL
	existing.Instagram = input.Instagram
	existing.Facebook = input.Facebook
	existing.Tiktok = input.Tiktok
	existing.Email = input.Email
	existing.Phone = input.Phone
	existing.Building = input.Building
	if input.GalleryImages != nil {
		existing.GalleryImages = input.GalleryImages
	}
	if input.Activities != nil {
		existing.Activities = input.Activities
	}
	if input.Achievements != nil {
		existing.Achievements = input.Achievements
	}
	existing.SortOrder = input.SortOrder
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
		return fmt.Errorf("%w: invalid club ID", ErrValidation)
	}
	return s.repo.SoftDelete(ctx, id)
}

func validateClubInput(input *UpsertInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.TrimSpace(input.Slug)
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
	for label, raw := range map[string]string{
		"image_url": input.ImageURL,
		"facebook":  input.Facebook,
		"tiktok":    input.Tiktok,
	} {
		if raw != "" && !isSafeHTTPURL(raw) {
			return fmt.Errorf("%w: %s must be a valid http or https URL", ErrValidation, label)
		}
	}
	for i, img := range input.GalleryImages {
		trimmed := strings.TrimSpace(img)
		input.GalleryImages[i] = trimmed
		if trimmed != "" && !isSafeHTTPURL(trimmed) {
			return fmt.Errorf("%w: gallery_images must contain valid http or https URLs", ErrValidation)
		}
	}
	for i := range input.Activities {
		input.Activities[i].ImageURL = strings.TrimSpace(input.Activities[i].ImageURL)
		if input.Activities[i].ImageURL != "" && !isSafeHTTPURL(input.Activities[i].ImageURL) {
			return fmt.Errorf("%w: activity imageUrl must be a valid http or https URL", ErrValidation)
		}
	}
	for i := range input.Achievements {
		input.Achievements[i].ImageURL = strings.TrimSpace(input.Achievements[i].ImageURL)
		if input.Achievements[i].ImageURL != "" && !isSafeHTTPURL(input.Achievements[i].ImageURL) {
			return fmt.Errorf("%w: achievement imageUrl must be a valid http or https URL", ErrValidation)
		}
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
