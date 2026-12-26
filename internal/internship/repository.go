package internship

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	ListInternships(ctx context.Context, filter ListFilter) ([]Internship, int64, error)
	FindInternshipByID(ctx context.Context, id string) (*Internship, error)
	CreateInternship(ctx context.Context, item *Internship) error
	UpdateInternship(ctx context.Context, item *Internship) error
	SoftDeleteInternship(ctx context.Context, id string) error

	ListUserBookmarkIDs(ctx context.Context, userID string) ([]string, error)
	IsBookmarked(ctx context.Context, userID string, internshipID string) (bool, error)
	ListBookmarkedInternships(ctx context.Context, userID string) ([]Internship, error)
	AddBookmark(ctx context.Context, userID string, internshipID string) error
	RemoveBookmark(ctx context.Context, userID string, internshipID string) error

	ListReviews(ctx context.Context, filter ListFilter) ([]Review, int64, error)
	ListUserReviews(ctx context.Context, userID string) ([]Review, error)
	FindReviewByID(ctx context.Context, id string) (*Review, error)
	CreateReview(ctx context.Context, review *Review) error
	UpdateReviewStatus(ctx context.Context, id string, status string, rejectReason string) error
	DeleteReview(ctx context.Context, id string) error

	ListUserReviewBookmarkIDs(ctx context.Context, userID string) ([]string, error)
	ListBookmarkedReviews(ctx context.Context, userID string) ([]Review, error)
	AddReviewBookmark(ctx context.Context, userID string, reviewID string) error
	RemoveReviewBookmark(ctx context.Context, userID string, reviewID string) error
}

type GormRepository struct {
	db *gorm.DB
}

var _ Repository = (*GormRepository)(nil)

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) ListInternships(ctx context.Context, filter ListFilter) ([]Internship, int64, error) {
	query := r.db.WithContext(ctx).Model(&Internship{})
	if !filter.IncludeInactive {
		query = query.Where("is_active = ?", true)
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		pattern := "%" + q + "%"
		query = query.Where("company ILIKE ? OR position ILIKE ? OR detail ILIKE ? OR location ILIKE ?", pattern, pattern, pattern, pattern)
	}
	if tag := strings.TrimSpace(filter.LanguageTag); tag != "" && !strings.EqualFold(tag, "all") {
		query = query.Where("LOWER(language_tag) = ?", strings.ToLower(tag))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderBy := "created_at DESC"
	if strings.EqualFold(filter.Sort, "oldest") {
		orderBy = "created_at ASC"
	}
	offset := (filter.Page - 1) * filter.Limit

	var items []Internship
	if err := query.Order(orderBy).Offset(offset).Limit(filter.Limit).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormRepository) FindInternshipByID(ctx context.Context, id string) (*Internship, error) {
	var item Internship
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) CreateInternship(ctx context.Context, item *Internship) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *GormRepository) UpdateInternship(ctx context.Context, item *Internship) error {
	item.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Save(item).Error
}

func (r *GormRepository) SoftDeleteInternship(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Model(&Internship{}).Where("id = ?", id).Updates(map[string]any{
		"is_active":  false,
		"updated_at": time.Now().UTC(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormRepository) ListUserBookmarkIDs(ctx context.Context, userID string) ([]string, error) {
	var ids []string
	err := r.db.WithContext(ctx).
		Model(&InternshipBookmark{}).
		Where("user_id = ?", userID).
		Pluck("internship_id", &ids).Error
	return ids, err
}

func (r *GormRepository) IsBookmarked(ctx context.Context, userID string, internshipID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&InternshipBookmark{}).
		Where("user_id = ? AND internship_id = ?", userID, internshipID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GormRepository) ListBookmarkedInternships(ctx context.Context, userID string) ([]Internship, error) {
	var items []Internship
	err := r.db.WithContext(ctx).
		Joins("JOIN internship_bookmarks ON internship_bookmarks.internship_id = internships.id").
		Where("internship_bookmarks.user_id = ? AND internships.is_active = ?", userID, true).
		Order("internship_bookmarks.created_at DESC").
		Find(&items).Error
	for i := range items {
		items[i].IsBookmarked = true
	}
	return items, err
}

func (r *GormRepository) AddBookmark(ctx context.Context, userID string, internshipID string) error {
	bookmark := &InternshipBookmark{
		UserID:       userID,
		InternshipID: internshipID,
		CreatedAt:    time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(bookmark).Error
}

func (r *GormRepository) RemoveBookmark(ctx context.Context, userID string, internshipID string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND internship_id = ?", userID, internshipID).
		Delete(&InternshipBookmark{}).Error
}

func (r *GormRepository) ListReviews(ctx context.Context, filter ListFilter) ([]Review, int64, error) {
	query := r.db.WithContext(ctx).Model(&Review{})
	if status := strings.TrimSpace(filter.Status); status != "" && !strings.EqualFold(status, "all") {
		query = query.Where("status = ?", strings.ToLower(status))
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		pattern := "%" + q + "%"
		query = query.Where("company ILIKE ? OR role ILIKE ? OR content ILIKE ? OR author ILIKE ?", pattern, pattern, pattern, pattern)
	}
	if tag := strings.TrimSpace(filter.LanguageTag); tag != "" && !strings.EqualFold(tag, "all") {
		query = query.Where("LOWER(language_tag) = ?", strings.ToLower(tag))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderBy := "created_at DESC"
	if strings.EqualFold(filter.Sort, "oldest") {
		orderBy = "created_at ASC"
	}
	offset := (filter.Page - 1) * filter.Limit

	var items []Review
	if err := query.Order(orderBy).Offset(offset).Limit(filter.Limit).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormRepository) FindReviewByID(ctx context.Context, id string) (*Review, error) {
	var item Review
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) CreateReview(ctx context.Context, review *Review) error {
	return r.db.WithContext(ctx).Create(review).Error
}

func (r *GormRepository) UpdateReviewStatus(ctx context.Context, id string, status string, rejectReason string) error {
	res := r.db.WithContext(ctx).Model(&Review{}).Where("id = ?", id).Updates(map[string]any{
		"status":        status,
		"reject_reason": rejectReason,
		"updated_at":    time.Now().UTC(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteReview(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&Review{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormRepository) ListUserReviews(ctx context.Context, userID string) ([]Review, error) {
	var items []Review
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *GormRepository) ListUserReviewBookmarkIDs(ctx context.Context, userID string) ([]string, error) {
	var ids []string
	err := r.db.WithContext(ctx).
		Model(&ReviewBookmark{}).
		Where("user_id = ?", userID).
		Pluck("review_id", &ids).Error
	return ids, err
}

func (r *GormRepository) ListBookmarkedReviews(ctx context.Context, userID string) ([]Review, error) {
	var items []Review
	err := r.db.WithContext(ctx).
		Joins("JOIN review_bookmarks ON review_bookmarks.review_id = reviews.id").
		Where("review_bookmarks.user_id = ? AND reviews.status = ?", userID, "approved").
		Order("review_bookmarks.created_at DESC").
		Find(&items).Error
	for i := range items {
		items[i].IsBookmarked = true
	}
	return items, err
}

func (r *GormRepository) AddReviewBookmark(ctx context.Context, userID string, reviewID string) error {
	bookmark := &ReviewBookmark{
		UserID:    userID,
		ReviewID:  reviewID,
		CreatedAt: time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(bookmark).Error
}

func (r *GormRepository) RemoveReviewBookmark(ctx context.Context, userID string, reviewID string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND review_id = ?", userID, reviewID).
		Delete(&ReviewBookmark{}).Error
}
