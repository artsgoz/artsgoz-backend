package community

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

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
		return nil, errors.New("question and answer are required")
	}
	tags := input.Tags
	if tags == nil {
		tags = []string{}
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
		SortOrder: input.SortOrder,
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
		return nil, ErrValidation
	}
	question := strings.TrimSpace(input.Question)
	answer := strings.TrimSpace(input.Answer)
	if question == "" || answer == "" {
		return nil, errors.New("question and answer are required")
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
		existing.Tags = input.Tags
	}
	existing.SortOrder = input.SortOrder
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
		return ErrValidation
	}
	return s.repo.DeleteFAQ(ctx, id)
}

func (s *Service) SubmitContact(ctx context.Context, input SubmitContactInput) (*Contact, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.TrimSpace(input.Email)
	category := strings.TrimSpace(input.Category)
	message := strings.TrimSpace(input.Message)
	studentID := strings.TrimSpace(input.StudentID)

	if name == "" || email == "" || category == "" || message == "" {
		return nil, errors.New("name, email, category, and message are required")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, errors.New("invalid email address")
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

func (s *Service) ListContacts(ctx context.Context, status string, q string) ([]Contact, error) {
	items, err := s.repo.ListContacts(ctx, status, q)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []Contact{}, nil
	}
	return items, nil
}

func (s *Service) GetContact(ctx context.Context, id string) (*Contact, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrValidation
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
		return ErrValidation
	}
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if !validContactStatuses[status] {
		return errors.New("invalid status; allowed: pending, replied, resolved, closed")
	}
	return s.repo.UpdateContact(ctx, id, status, strings.TrimSpace(input.Reply))
}

func (s *Service) DeleteContact(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrValidation
	}
	return s.repo.DeleteContact(ctx, id)
}
