package internship

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrNotFound   = errors.New("record not found")
	ErrValidation = errors.New("validation failed")
	ErrConflict   = errors.New("conflict")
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

// UpdateInternshipInput supports partial updates: nil fields preserve existing values,
// while an empty string ("") explicitly clears optional text/date fields.
type UpdateInternshipInput struct {
	Company         *string `json:"company"`
	Position        *string `json:"position"`
	Detail          *string `json:"detail"`
	LanguageTag     *string `json:"language_tag"`
	LogoPlaceholder *string `json:"logo_placeholder"`
	LogoURL         *string `json:"logo_url"`
	Location        *string `json:"location"`
	ApplyURL        *string `json:"apply_url"`
	Deadline        *string `json:"deadline"` // YYYY-MM-DD or "" to clear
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

func (s *Service) ListPublicInternships(ctx context.Context, filter ListFilter, userID string) (*InternshipListResult, error) {
	filter.IncludeInactive = false
	return s.ListInternships(ctx, filter, userID)
}

func (s *Service) ListAdminInternships(ctx context.Context, filter ListFilter) (*InternshipListResult, error) {
	return s.ListInternships(ctx, filter, "")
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
	return s.GetPublicInternshipByID(ctx, id, "")
}

func (s *Service) GetPublicInternshipByID(ctx context.Context, id string, userID string) (*Internship, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid internship ID", ErrValidation)
	}
	item, err := s.repo.FindInternshipByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil || !item.IsActive {
		return nil, ErrNotFound
	}
	if userID != "" {
		if ok, err := s.repo.IsBookmarked(ctx, userID, item.ID); err == nil {
			item.IsBookmarked = ok
		}
	}
	return item, nil
}

func (s *Service) GetAdminInternshipByID(ctx context.Context, id string) (*Internship, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid internship ID", ErrValidation)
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
		return nil, fmt.Errorf("%w: company and position are required", ErrValidation)
	}
	if err := validateMaxLen("company", company, 255); err != nil {
		return nil, err
	}
	if err := validateMaxLen("position", position, 255); err != nil {
		return nil, err
	}

	deadline, err := parseDeadline(input.Deadline)
	if err != nil {
		return nil, err
	}

	langTag := normalizeLanguageTag(input.LanguageTag)
	if err := validateMaxLen("language_tag", langTag, 50); err != nil {
		return nil, err
	}
	logoPlaceholder := strings.TrimSpace(input.LogoPlaceholder)
	if logoPlaceholder == "" {
		logoPlaceholder = defaultLogo(langTag)
	}
	if err := validateMaxLen("logo_placeholder", logoPlaceholder, 16); err != nil {
		return nil, err
	}
	location := strings.TrimSpace(input.Location)
	if err := validateMaxLen("location", location, 255); err != nil {
		return nil, err
	}
	logoURL := strings.TrimSpace(input.LogoURL)
	if err := validateOptionalHTTPURL("logo_url", logoURL); err != nil {
		return nil, err
	}
	applyURL := strings.TrimSpace(input.ApplyURL)
	if err := validateOptionalHTTPURL("apply_url", applyURL); err != nil {
		return nil, err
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
		LogoURL:         logoURL,
		Location:        location,
		ApplyURL:        applyURL,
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

func (s *Service) UpdateInternship(ctx context.Context, id string, input UpdateInternshipInput) (*Internship, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid internship ID", ErrValidation)
	}
	existing, err := s.repo.FindInternshipByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}

	if input.Company != nil {
		company := strings.TrimSpace(*input.Company)
		if company == "" {
			return nil, fmt.Errorf("%w: company cannot be empty", ErrValidation)
		}
		if err := validateMaxLen("company", company, 255); err != nil {
			return nil, err
		}
		existing.Company = company
	}
	if input.Position != nil {
		position := strings.TrimSpace(*input.Position)
		if position == "" {
			return nil, fmt.Errorf("%w: position cannot be empty", ErrValidation)
		}
		if err := validateMaxLen("position", position, 255); err != nil {
			return nil, err
		}
		existing.Position = position
	}
	if input.Detail != nil {
		existing.Detail = strings.TrimSpace(*input.Detail)
	}
	if input.LanguageTag != nil {
		langTag := normalizeLanguageTag(*input.LanguageTag)
		if err := validateMaxLen("language_tag", langTag, 50); err != nil {
			return nil, err
		}
		existing.LanguageTag = langTag
	}
	if input.LogoPlaceholder != nil {
		logo := strings.TrimSpace(*input.LogoPlaceholder)
		if logo == "" {
			logo = defaultLogo(existing.LanguageTag)
		}
		if err := validateMaxLen("logo_placeholder", logo, 16); err != nil {
			return nil, err
		}
		existing.LogoPlaceholder = logo
	} else if existing.LogoPlaceholder == "" {
		existing.LogoPlaceholder = defaultLogo(existing.LanguageTag)
	}
	if input.LogoURL != nil {
		logoURL := strings.TrimSpace(*input.LogoURL)
		if err := validateOptionalHTTPURL("logo_url", logoURL); err != nil {
			return nil, err
		}
		existing.LogoURL = logoURL
	}
	if input.Location != nil {
		location := strings.TrimSpace(*input.Location)
		if err := validateMaxLen("location", location, 255); err != nil {
			return nil, err
		}
		existing.Location = location
	}
	if input.ApplyURL != nil {
		applyURL := strings.TrimSpace(*input.ApplyURL)
		if err := validateOptionalHTTPURL("apply_url", applyURL); err != nil {
			return nil, err
		}
		existing.ApplyURL = applyURL
	}
	if input.Deadline != nil {
		deadline, err := parseDeadline(input.Deadline)
		if err != nil {
			return nil, err
		}
		existing.Deadline = deadline
	}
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
		return fmt.Errorf("%w: invalid internship ID", ErrValidation)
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
		return fmt.Errorf("%w: invalid internship ID", ErrValidation)
	}
	existing, err := s.repo.FindInternshipByID(ctx, internshipID)
	if err != nil {
		return err
	}
	if existing == nil || !existing.IsActive {
		return ErrNotFound
	}
	return s.repo.AddBookmark(ctx, userID, internshipID)
}

func (s *Service) RemoveBookmark(ctx context.Context, userID string, internshipID string) error {
	if _, err := uuid.Parse(internshipID); err != nil {
		return fmt.Errorf("%w: invalid internship ID", ErrValidation)
	}
	return s.repo.RemoveBookmark(ctx, userID, internshipID)
}

func (s *Service) ListPublicReviews(ctx context.Context, filter ListFilter, userID ...string) (*ReviewListResult, error) {
	filter.Status = "approved"
	res, err := s.listReviews(ctx, filter)
	if err != nil {
		return nil, err
	}
	if len(userID) > 0 && strings.TrimSpace(userID[0]) != "" && len(res.Items) > 0 {
		ids, bmErr := s.repo.ListUserReviewBookmarkIDs(ctx, strings.TrimSpace(userID[0]))
		if bmErr == nil {
			bookmarked := make(map[string]bool, len(ids))
			for _, id := range ids {
				bookmarked[id] = true
			}
			for i := range res.Items {
				res.Items[i].IsBookmarked = bookmarked[res.Items[i].ID]
			}
		}
	}
	return res, nil
}

func (s *Service) ListMyReviews(ctx context.Context, userID string) ([]Review, error) {
	items, err := s.repo.ListUserReviews(ctx, userID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []Review{}, nil
	}
	return items, nil
}

func (s *Service) ListReviewBookmarks(ctx context.Context, userID string) ([]Review, error) {
	items, err := s.repo.ListBookmarkedReviews(ctx, userID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []Review{}, nil
	}
	return items, nil
}

func (s *Service) AddReviewBookmark(ctx context.Context, userID string, reviewID string) error {
	if _, err := uuid.Parse(reviewID); err != nil {
		return fmt.Errorf("%w: invalid review ID", ErrValidation)
	}
	existing, err := s.repo.FindReviewByID(ctx, reviewID)
	if err != nil {
		return err
	}
	if existing == nil || existing.Status != "approved" {
		return ErrNotFound
	}
	return s.repo.AddReviewBookmark(ctx, userID, reviewID)
}

func (s *Service) RemoveReviewBookmark(ctx context.Context, userID string, reviewID string) error {
	if _, err := uuid.Parse(reviewID); err != nil {
		return fmt.Errorf("%w: invalid review ID", ErrValidation)
	}
	return s.repo.RemoveReviewBookmark(ctx, userID, reviewID)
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
		return nil, fmt.Errorf("%w: company, role, and content are required", ErrValidation)
	}
	if err := validateMaxLen("company", company, 255); err != nil {
		return nil, err
	}
	if err := validateMaxLen("role", role, 255); err != nil {
		return nil, err
	}

	rating := input.Rating
	if rating == 0 {
		rating = 5
	}
	if rating < 1 || rating > 5 {
		return nil, fmt.Errorf("%w: rating must be between 1 and 5", ErrValidation)
	}

	var internshipID *string
	if input.InternshipID != nil && strings.TrimSpace(*input.InternshipID) != "" {
		v := strings.TrimSpace(*input.InternshipID)
		if _, err := uuid.Parse(v); err != nil {
			return nil, fmt.Errorf("%w: invalid internship_id", ErrValidation)
		}
		existing, err := s.repo.FindInternshipByID(ctx, v)
		if err != nil {
			return nil, err
		}
		if existing == nil {
			return nil, fmt.Errorf("%w: internship not found", ErrValidation)
		}
		internshipID = &v
	}

	langTag := normalizeLanguageTag(input.LanguageTag)
	if err := validateMaxLen("language_tag", langTag, 50); err != nil {
		return nil, err
	}
	logo := strings.TrimSpace(input.LogoPlaceholder)
	if logo == "" {
		logo = defaultLogo(langTag)
	}
	if err := validateMaxLen("logo_placeholder", logo, 16); err != nil {
		return nil, err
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
		return fmt.Errorf("%w: invalid review ID", ErrValidation)
	}
	existing, err := s.repo.FindReviewByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	if existing.Status == "approved" {
		return fmt.Errorf("%w: review is already approved", ErrConflict)
	}
	return s.repo.UpdateReviewStatus(ctx, id, "approved", "")
}

func (s *Service) RejectReview(ctx context.Context, id string, reason string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: invalid review ID", ErrValidation)
	}
	existing, err := s.repo.FindReviewByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	if existing.Status == "rejected" {
		return fmt.Errorf("%w: review is already rejected", ErrConflict)
	}
	return s.repo.UpdateReviewStatus(ctx, id, "rejected", strings.TrimSpace(reason))
}

func (s *Service) HideReview(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: invalid review ID", ErrValidation)
	}
	existing, err := s.repo.FindReviewByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	if existing.Status == "hidden" {
		return fmt.Errorf("%w: review is already hidden", ErrConflict)
	}
	if existing.Status != "approved" {
		return fmt.Errorf("%w: only approved reviews can be hidden", ErrValidation)
	}
	return s.repo.UpdateReviewStatus(ctx, id, "hidden", "")
}

func (s *Service) DeleteReview(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: invalid review ID", ErrValidation)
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
		return nil, fmt.Errorf("%w: deadline must be formatted as YYYY-MM-DD", ErrValidation)
	}
	return &t, nil
}

func validateMaxLen(field, val string, max int) error {
	if utf8.RuneCountInString(val) > max {
		return fmt.Errorf("%w: %s must be at most %d characters", ErrValidation, field, max)
	}
	return nil
}

func validateOptionalHTTPURL(field, raw string) error {
	if raw == "" {
		return nil
	}
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("%w: %s must be a valid http or https URL", ErrValidation, field)
	}
	return nil
}
