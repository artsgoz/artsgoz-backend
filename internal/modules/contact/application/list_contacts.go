package application

import (
	"context"
	"math"
	"strings"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/domain"
)

const (
	defaultListPage  = 1
	defaultListLimit = 20
	maxListLimit     = 100
)

type ListContacts struct {
	repo domain.ContactSubmissionRepository
}

func NewListContacts(repo domain.ContactSubmissionRepository) *ListContacts {
	return &ListContacts{repo: repo}
}

func (uc *ListContacts) Execute(ctx context.Context, in ListContactsInput) (ListContactsOutput, error) {
	page := in.Page
	if page < 1 {
		page = defaultListPage
	}
	limit := in.Limit
	if limit < 1 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	filter := domain.ListFilter{
		Query: strings.TrimSpace(in.Query),
		Page:  page,
		Limit: limit,
	}

	if s := strings.TrimSpace(in.Status); s != "" {
		parsed, err := domain.ParseStatus(s)
		if err != nil {
			return ListContactsOutput{}, err
		}
		filter.Status = &parsed
	}

	if c := strings.TrimSpace(in.Category); c != "" {
		parsed, err := domain.ParseCategory(c)
		if err != nil {
			return ListContactsOutput{}, err
		}
		filter.Category = &parsed
	}

	submissions, total, err := uc.repo.List(ctx, filter)
	if err != nil {
		return ListContactsOutput{}, err
	}

	items := make([]ContactSubmissionOutput, 0, len(submissions))
	for _, s := range submissions {
		items = append(items, toSubmissionOutput(s))
	}

	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}

	return ListContactsOutput{
		Items:      items,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}
