package internship_test

import (
	"context"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/internship"
	"github.com/google/uuid"
)

type stubRepo struct {
	internships     map[string]internship.Internship
	bookmarks       map[string]map[string]bool
	reviewBookmarks map[string]map[string]bool
	reviews         map[string]internship.Review
}

func newStubRepo() *stubRepo {
	return &stubRepo{
		internships:     map[string]internship.Internship{},
		bookmarks:       map[string]map[string]bool{},
		reviewBookmarks: map[string]map[string]bool{},
		reviews:         map[string]internship.Review{},
	}
}

func (r *stubRepo) ListInternships(ctx context.Context, filter internship.ListFilter) ([]internship.Internship, int64, error) {
	var out []internship.Internship
	for _, it := range r.internships {
		if !filter.IncludeInactive && !it.IsActive {
			continue
		}
		if filter.LanguageTag != "" && filter.LanguageTag != "all" && !strings.EqualFold(it.LanguageTag, filter.LanguageTag) {
			continue
		}
		out = append(out, it)
	}
	return out, int64(len(out)), nil
}

func (r *stubRepo) FindInternshipByID(ctx context.Context, id string) (*internship.Internship, error) {
	it, ok := r.internships[id]
	if !ok {
		return nil, nil
	}
	return &it, nil
}

func (r *stubRepo) CreateInternship(ctx context.Context, item *internship.Internship) error {
	r.internships[item.ID] = *item
	return nil
}

func (r *stubRepo) UpdateInternship(ctx context.Context, item *internship.Internship) error {
	r.internships[item.ID] = *item
	return nil
}

func (r *stubRepo) SoftDeleteInternship(ctx context.Context, id string) error {
	it, ok := r.internships[id]
	if !ok {
		return internship.ErrNotFound
	}
	it.IsActive = false
	r.internships[id] = it
	return nil
}

func (r *stubRepo) ListUserBookmarkIDs(ctx context.Context, userID string) ([]string, error) {
	var ids []string
	for id := range r.bookmarks[userID] {
		ids = append(ids, id)
	}
	return ids, nil
}

func (r *stubRepo) IsBookmarked(ctx context.Context, userID string, internshipID string) (bool, error) {
	return r.bookmarks[userID][internshipID], nil
}

func (r *stubRepo) ListBookmarkedInternships(ctx context.Context, userID string) ([]internship.Internship, error) {
	var out []internship.Internship
	for id := range r.bookmarks[userID] {
		if it, ok := r.internships[id]; ok {
			it.IsBookmarked = true
			out = append(out, it)
		}
	}
	return out, nil
}

func (r *stubRepo) AddBookmark(ctx context.Context, userID string, internshipID string) error {
	if r.bookmarks[userID] == nil {
		r.bookmarks[userID] = map[string]bool{}
	}
	r.bookmarks[userID][internshipID] = true
	return nil
}

func (r *stubRepo) RemoveBookmark(ctx context.Context, userID string, internshipID string) error {
	delete(r.bookmarks[userID], internshipID)
	return nil
}

func (r *stubRepo) ListReviews(ctx context.Context, filter internship.ListFilter) ([]internship.Review, int64, error) {
	var out []internship.Review
	for _, rev := range r.reviews {
		if filter.Status != "" && filter.Status != "all" && rev.Status != filter.Status {
			continue
		}
		out = append(out, rev)
	}
	return out, int64(len(out)), nil
}

func (r *stubRepo) FindReviewByID(ctx context.Context, id string) (*internship.Review, error) {
	rev, ok := r.reviews[id]
	if !ok {
		return nil, nil
	}
	return &rev, nil
}

func (r *stubRepo) CreateReview(ctx context.Context, review *internship.Review) error {
	r.reviews[review.ID] = *review
	return nil
}

func (r *stubRepo) UpdateReviewStatus(ctx context.Context, id string, status string, rejectReason string) error {
	rev, ok := r.reviews[id]
	if !ok {
		return internship.ErrNotFound
	}
	rev.Status = status
	rev.RejectReason = rejectReason
	r.reviews[id] = rev
	return nil
}

func (r *stubRepo) DeleteReview(ctx context.Context, id string) error {
	if _, ok := r.reviews[id]; !ok {
		return internship.ErrNotFound
	}
	delete(r.reviews, id)
	return nil
}

func (r *stubRepo) ListUserReviews(ctx context.Context, userID string) ([]internship.Review, error) {
	var out []internship.Review
	for _, rev := range r.reviews {
		if rev.UserID != nil && *rev.UserID == userID {
			out = append(out, rev)
		}
	}
	return out, nil
}

func (r *stubRepo) ListUserReviewBookmarkIDs(ctx context.Context, userID string) ([]string, error) {
	var ids []string
	for id := range r.reviewBookmarks[userID] {
		ids = append(ids, id)
	}
	return ids, nil
}

func (r *stubRepo) ListBookmarkedReviews(ctx context.Context, userID string) ([]internship.Review, error) {
	var out []internship.Review
	for id := range r.reviewBookmarks[userID] {
		if rev, ok := r.reviews[id]; ok && rev.Status == "approved" {
			rev.IsBookmarked = true
			out = append(out, rev)
		}
	}
	return out, nil
}

func (r *stubRepo) AddReviewBookmark(ctx context.Context, userID string, reviewID string) error {
	if r.reviewBookmarks[userID] == nil {
		r.reviewBookmarks[userID] = map[string]bool{}
	}
	r.reviewBookmarks[userID][reviewID] = true
	return nil
}

func (r *stubRepo) RemoveReviewBookmark(ctx context.Context, userID string, reviewID string) error {
	delete(r.reviewBookmarks[userID], reviewID)
	return nil
}

func TestInternshipAndReviewLifecycle(t *testing.T) {
	repo := newStubRepo()
	svc := internship.NewService(repo)
	ctx := context.Background()
	userID := uuid.NewString()

	// Create open internship
	deadline := "2027-03-31"
	created, err := svc.CreateInternship(ctx, internship.UpsertInternshipInput{
		Company:     "Tokyo Media",
		Position:    "JP Translator Intern",
		LanguageTag: "japanese",
		Deadline:    &deadline,
	})
	if err != nil {
		t.Fatalf("CreateInternship error = %v", err)
	}
	if created.LogoPlaceholder != "JP" {
		t.Fatalf("expected default logo JP, got %q", created.LogoPlaceholder)
	}

	// Bookmark internship and verify flag on list
	if err := svc.AddBookmark(ctx, userID, created.ID); err != nil {
		t.Fatalf("AddBookmark error = %v", err)
	}
	list, err := svc.ListInternships(ctx, internship.ListFilter{LanguageTag: "japanese"}, userID)
	if err != nil || len(list.Items) != 1 || !list.Items[0].IsBookmarked {
		t.Fatalf("ListInternships got=%#v err=%v", list, err)
	}

	// Review rating validation
	if _, err := svc.CreateReview(ctx, userID, "student1", internship.CreateReviewInput{
		Company: "Tokyo Media", Role: "Intern", Content: "Good", Rating: 6,
	}); err == nil {
		t.Fatal("expected rating validation error")
	}

	// Create pending review -> invisible to public until approved
	rev, err := svc.CreateReview(ctx, userID, "student1", internship.CreateReviewInput{
		InternshipID: &created.ID,
		Company:      "Tokyo Media",
		Role:         "JP Intern",
		Content:      "Great experience!",
		Rating:       5,
		LanguageTag:  "japanese",
	})
	if err != nil || rev.Status != "pending" {
		t.Fatalf("CreateReview got=%#v err=%v", rev, err)
	}
	pubBefore, _ := svc.ListPublicReviews(ctx, internship.ListFilter{})
	if pubBefore.Total != 0 {
		t.Fatalf("expected 0 public reviews before approval, got %d", pubBefore.Total)
	}

	// Approve review -> visible publicly
	if err := svc.ApproveReview(ctx, rev.ID); err != nil {
		t.Fatalf("ApproveReview error = %v", err)
	}
	pubAfter, _ := svc.ListPublicReviews(ctx, internship.ListFilter{})
	if pubAfter.Total != 1 {
		t.Fatalf("expected 1 public review after approval, got %d", pubAfter.Total)
	}

	// Reject review with reason
	if err := svc.RejectReview(ctx, rev.ID, "contains personal info"); err != nil {
		t.Fatalf("RejectReview error = %v", err)
	}
	if repo.reviews[rev.ID].Status != "rejected" || repo.reviews[rev.ID].RejectReason != "contains personal info" {
		t.Fatalf("unexpected rejected review: %#v", repo.reviews[rev.ID])
	}
}
