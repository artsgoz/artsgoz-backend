package community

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
	ErrNotFound   = errors.New("record not found")
	ErrValidation = errors.New("validation failed")
)

var validContactStatuses = map[string]bool{
	"pending":  true,
	"replied":  true,
	"resolved": true,
	"closed":   true,
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListFAQs(ctx context.Context, q string, tag string, includeInactive bool) ([]FAQ, error) {
	items, err := s.repo.ListFAQs(ctx, q, includeInactive)
	if err != nil {
		return nil, err
	}
	tag = strings.TrimSpace(tag)
	if tag == "" || strings.EqualFold(tag, "all") {
		if items == nil {
			return []FAQ{}, nil
		}
		return items, nil
	}
	filtered := make([]FAQ, 0, len(items))
	for _, item := range items {
		for _, t := range item.Tags {
			if strings.EqualFold(strings.TrimSpace(t), tag) {
				filtered = append(filtered, item)
				break
			}
		}
	}
	return filtered, nil
}

func (s *Service) CreateFAQ(ctx context.Context, input UpsertFAQInput) (*FAQ, error) {
	question := strings.TrimSpace(input.Question)
	answer := strings.TrimSpace(input.Answer)
	if question == "" || answer == "" {
		return nil, fmt.Errorf("%w: question and answer are required", ErrValidation)
	}
	tags := cleanTags(input.Tags)
	sortOrder := 0
	if input.SortOrder != nil {
		sortOrder = *input.SortOrder
	}
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	now := time.Now().UTC()
	item := &FAQ{
		ID:        uuid.NewString(),
		Question:  question,
		Answer:    answer,
		Tags:      tags,
		SortOrder: sortOrder,
		IsActive:  isActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.CreateFAQ(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) UpdateFAQ(ctx context.Context, id string, input UpsertFAQInput) (*FAQ, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid ID", ErrValidation)
	}
	question := strings.TrimSpace(input.Question)
	answer := strings.TrimSpace(input.Answer)
	if question == "" || answer == "" {
		return nil, fmt.Errorf("%w: question and answer are required", ErrValidation)
	}
	existing, err := s.repo.FindFAQByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}
	existing.Question = question
	existing.Answer = answer
	if input.Tags != nil {
		existing.Tags = cleanTags(input.Tags)
	}
	if input.SortOrder != nil {
		existing.SortOrder = *input.SortOrder
	}
	if input.IsActive != nil {
		existing.IsActive = *input.IsActive
	}
	if err := s.repo.UpdateFAQ(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteFAQ(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: invalid ID", ErrValidation)
	}
	return s.repo.DeleteFAQ(ctx, id)
}

func (s *Service) SubmitContact(ctx context.Context, input SubmitContactInput) (*Contact, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	category := strings.TrimSpace(input.Category)
	message := strings.TrimSpace(input.Message)
	studentID := strings.TrimSpace(input.StudentID)

	if name == "" || email == "" || category == "" || message == "" {
		return nil, fmt.Errorf("%w: name, email, category, and message are required", ErrValidation)
	}
	if utf8.RuneCountInString(name) > 255 {
		return nil, fmt.Errorf("%w: name must be at most 255 characters", ErrValidation)
	}
	if utf8.RuneCountInString(studentID) > 30 {
		return nil, fmt.Errorf("%w: studentId must be at most 30 characters", ErrValidation)
	}
	if utf8.RuneCountInString(email) > 255 {
		return nil, fmt.Errorf("%w: email must be at most 255 characters", ErrValidation)
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return nil, fmt.Errorf("%w: invalid email address", ErrValidation)
	}
	if utf8.RuneCountInString(category) > 100 {
		return nil, fmt.Errorf("%w: category must be at most 100 characters", ErrValidation)
	}
	if utf8.RuneCountInString(message) > 2000 {
		return nil, fmt.Errorf("%w: message must be at most 2000 characters", ErrValidation)
	}

	now := time.Now().UTC()
	item := &Contact{
		ID:        uuid.NewString(),
		Name:      name,
		StudentID: studentID,
		Email:     email,
		Category:  category,
		Message:   message,
		Status:    "pending",
		Reply:     "",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.CreateContact(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) ListContacts(ctx context.Context, filter ContactListFilter) (*ContactListResult, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if st := strings.ToLower(strings.TrimSpace(filter.Status)); st != "" {
		if !validContactStatuses[st] {
			return nil, fmt.Errorf("%w: invalid status; allowed: pending, replied, resolved, closed", ErrValidation)
		}
		filter.Status = st
	}

	items, total, err := s.repo.ListContacts(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Contact{}
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))
	if totalPages < 1 {
		totalPages = 1
	}

	return &ContactListResult{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) GetContact(ctx context.Context, id string) (*Contact, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid ID", ErrValidation)
	}
	item, err := s.repo.FindContactByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrNotFound
	}
	return item, nil
}

func (s *Service) UpdateContact(ctx context.Context, id string, input UpdateContactInput) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: invalid ID", ErrValidation)
	}
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if !validContactStatuses[status] {
		return fmt.Errorf("%w: invalid status; allowed: pending, replied, resolved, closed", ErrValidation)
	}
	var reply *string
	if input.Reply != nil {
		trimmed := strings.TrimSpace(*input.Reply)
		if utf8.RuneCountInString(trimmed) > 4000 {
			return fmt.Errorf("%w: reply must be at most 4000 characters", ErrValidation)
		}
		reply = &trimmed
	}
	return s.repo.UpdateContact(ctx, id, status, reply)
}

func (s *Service) DeleteContact(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: invalid ID", ErrValidation)
	}
	return s.repo.DeleteContact(ctx, id)
}

func cleanTags(tags []string) []string {
	if len(tags) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		if trimmed := strings.TrimSpace(t); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
