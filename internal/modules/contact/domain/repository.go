package domain

import "context"

// ListFilter defines query parameters for listing contact submissions in the admin panel.
type ListFilter struct {
	Status   *Status
	Category *Category
	Query    string
	Page     int
	Limit    int
}

type ContactSubmissionRepository interface {
	Create(ctx context.Context, s *ContactSubmission) error
	FindByID(ctx context.Context, id string) (*ContactSubmission, error)
	List(ctx context.Context, filter ListFilter) ([]*ContactSubmission, int64, error)
	Save(ctx context.Context, s *ContactSubmission) error
}
