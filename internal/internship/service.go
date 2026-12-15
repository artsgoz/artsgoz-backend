package internship

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound   = errors.New("record not found")
	ErrValidation = errors.New("validation failed")
)

var languageLogoMap = map[string]string{
	"japanese": "JP",
	"chinese":  "ZH",
	"spanish":  "ES",
	"french":   "FR",
	"korean":   "KO",
	"german":   "DE",
	"english":  "EN",
	"thai":     "TH",
}

type UpsertInternshipInput struct {
	Company         string  `json:"company"`
	Position        string  `json:"position"`
	Detail          string  `json:"detail"`
	LanguageTag     string  `json:"language_tag"`
	LogoPlaceholder string  `json:"logo_placeholder"`
	LogoURL         string  `json:"logo_url"`
	Location        string  `json:"location"`
	ApplyURL        string  `json:"apply_url"`
	Deadline        *string `json:"deadline"` // YYYY-MM-DD
	IsActive        *bool   `json:"is_active"`
}

type CreateReviewInput struct {
	InternshipID    *string `json:"internship_id"`
	Company         string  `json:"company"`
	Role            string  `json:"role"`
	Content         string  `json:"content"`
	Rating          int     `json:"rating"`
	LanguageTag     string  `json:"language_tag"`
	LogoPlaceholder string  `json:"logo_placeholder"`
}

type RejectReviewInput struct {
	Reason string `json:"reason"`
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListInternships(ctx context.Context, filter ListFilter, userID string) (*InternshipListResult, error) {
	normalizePaging(&filter)
	items, total, err := s.repo.ListInternships(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Internship{}
	}
	if userID != "" && len(items) > 0 {
		ids, err := s.repo.ListUserBookmarkIDs(ctx, userID)
		if err == nil {
			bookmarked := make(map[string]bool, len(ids))
			for _, id := range ids {
				bookmarked[id] = true
			}
			for i := range items {
				items[i].IsBookmarked = bookmarked[items[i].ID]
			}
		}
	}

	return &InternshipListResult{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: calcTotalPages(total, filter.Limit),
	}, nil
}

func (s *Service) GetInternshipByID(ctx context.Context, id string) (*Internship, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrValidation
	}
	item, err := s.repo.FindInternshipByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	return item, nil
}

func (s *Service) CreateInternship(ctx context.Context, input UpsertInternshipInput) (*Internship, error) {
	company := strings.TrimSpace(input.Company)
	position := strings.TrimSpace(input.Position)
	if company == "" || position == "" {
		return nil, errors.New("company and position are required")
	}

	deadline, err := parseDeadline(input.Deadline)
	if err != nil {
		return nil, err
	}

	langTag := normalizeLanguageTag(input.LanguageTag)
	logoPlaceholder := strings.TrimSpace(input.LogoPlaceholder)
	if logoPlaceholder == "" {
		logoPlaceholder = defaultLogo(langTag)
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	now := time.Now().UTC()
	item := &Internship{
		ID:              uuid.NewString(),
		Company:         company,
		Position:        position,
		Detail:          strings.TrimSpace(input.Detail),
		LanguageTag:     langTag,
		LogoPlaceholder: logoPlaceholder,
		LogoURL:         strings.TrimSpace(input.LogoURL),
		Location:        strings.TrimSpace(input.Location),
		ApplyURL:        strings.TrimSpace(input.ApplyURL),
		Deadline:        deadline,
		IsActive:        isActive,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateInternship(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) UpdateInternship(ctx context.Context, id string, input UpsertInternshipInput) (*Internship, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrValidation
	}
	company := strings.TrimSpace(input.Company)
	position := strings.TrimSpace(input.Position)
	if company == "" || position == "" {
		return nil, errors.New("company and position are required")
	}
	existing, err := s.repo.FindInternshipByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}
	deadline, err := parseDeadline(input.Deadline)
	if err != nil {
		return nil, err
	}

	langTag := normalizeLanguageTag(input.LanguageTag)
	existing.Company = company
	existing.Position = position
	existing.Detail = strings.TrimSpace(input.Detail)
	existing.LanguageTag = langTag
	if logo := strings.TrimSpace(input.LogoPlaceholder); logo != "" {
		existing.LogoPlaceholder = logo
	} else if existing.LogoPlaceholder == "" {
		existing.LogoPlaceholder = defaultLogo(langTag)
	}
	existing.LogoURL = strings.TrimSpace(input.LogoURL)
	existing.Location = strings.TrimSpace(input.Location)
	existing.ApplyURL = strings.TrimSpace(input.ApplyURL)
	existing.Deadline = deadline
	if input.IsActive != nil {
		existing.IsActive = *input.IsActive
	}

	if err := s.repo.UpdateInternship(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteInternship(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrValidation
	}
	return s.repo.SoftDeleteInternship(ctx, id)
}

func (s *Service) ListBookmarks(ctx context.Context, userID string) ([]Internship, error) {
	items, err := s.repo.ListBookmarkedInternships(ctx, userID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []Internship{}, nil
	}
	return items, nil
}

func (s *Service) AddBookmark(ctx context.Context, userID string, internshipID string) error {
	if _, err := uuid.Parse(internshipID); err != nil {
		return ErrValidation
	}
	existing, err := s.repo.FindInternshipByID(ctx, internshipID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	return s.repo.AddBookmark(ctx, userID, internshipID)
}

func (s *Service) RemoveBookmark(ctx context.Context, userID string, internshipID string) error {
	if _, err := uuid.Parse(internshipID); err != nil {
		return ErrValidation
	}
	return s.repo.RemoveBookmark(ctx, userID, internshipID)
}

func (s *Service) ListPublicReviews(ctx context.Context, filter ListFilter) (*ReviewListResult, error) {
	filter.Status = "approved"
	return s.listReviews(ctx, filter)
}

func (s *Service) ListAdminReviews(ctx context.Context, filter ListFilter) (*ReviewListResult, error) {
	return s.listReviews(ctx, filter)
}

func (s *Service) listReviews(ctx context.Context, filter ListFilter) (*ReviewListResult, error) {
	normalizePaging(&filter)
	items, total, err := s.repo.ListReviews(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Review{}
	}
	return &ReviewListResult{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: calcTotalPages(total, filter.Limit),
	}, nil
}

func (s *Service) CreateReview(ctx context.Context, userID string, author string, input CreateReviewInput) (*Review, error) {
	company := strings.TrimSpace(input.Company)
	role := strings.TrimSpace(input.Role)
	content := strings.TrimSpace(input.Content)
	if company == "" || role == "" || content == "" {
		return nil, errors.New("company, role, and content are required")
	}

	rating := input.Rating
	if rating == 0 {
		rating = 5
	}
	if rating < 1 || rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}

	var internshipID *string
	if input.InternshipID != nil && strings.TrimSpace(*input.InternshipID) != "" {
		v := strings.TrimSpace(*input.InternshipID)
		if _, err := uuid.Parse(v); err != nil {
			return nil, errors.New("invalid internship_id")
		}
		internshipID = &v
	}

	langTag := normalizeLanguageTag(input.LanguageTag)
	logo := strings.TrimSpace(input.LogoPlaceholder)
	if logo == "" {
		logo = defaultLogo(langTag)
	}

	var uid *string
	if strings.TrimSpace(userID) != "" {
		u := strings.TrimSpace(userID)
		uid = &u
	}

	now := time.Now().UTC()
	review := &Review{
		ID:              uuid.NewString(),
		UserID:          uid,
		InternshipID:    internshipID,
		Company:         company,
		Role:            role,
		Content:         content,
		Rating:          rating,
		LanguageTag:     langTag,
		LogoPlaceholder: logo,
		Author:          strings.TrimSpace(author),
		Date:            now.Format("2006-01-02"),
		Status:          "pending",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateReview(ctx, review); err != nil {
		return nil, err
	}
	return review, nil
}

func (s *Service) ApproveReview(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrValidation
	}
	return s.repo.UpdateReviewStatus(ctx, id, "approved", "")
}

func (s *Service) RejectReview(ctx context.Context, id string, reason string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrValidation
	}
	return s.repo.UpdateReviewStatus(ctx, id, "rejected", strings.TrimSpace(reason))
}

func (s *Service) DeleteReview(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrValidation
	}
	return s.repo.DeleteReview(ctx, id)
}

func normalizePaging(filter *ListFilter) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
}

func calcTotalPages(total int64, limit int) int {
	pages := int(math.Ceil(float64(total) / float64(limit)))
	if pages < 1 {
		return 1
	}
	return pages
}

func normalizeLanguageTag(tag string) string {
	tag = strings.ToLower(strings.TrimSpace(tag))
	if tag == "" {
		return "english"
	}
	return tag
}

func defaultLogo(langTag string) string {
	if code, ok := languageLogoMap[langTag]; ok {
		return code
	}
	return "CU"
}

func parseDeadline(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", strings.TrimSpace(*raw))
	if err != nil {
		return nil, errors.New("deadline must be formatted as YYYY-MM-DD")
	}
	return &t, nil
}
