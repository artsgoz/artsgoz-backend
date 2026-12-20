package document

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	List(ctx context.Context, filter ListFilter) ([]Document, int64, error)
	FindByID(ctx context.Context, id string) (*Document, error)
	Create(ctx context.Context, doc *Document) error
	Update(ctx context.Context, doc *Document) error
	SoftDelete(ctx context.Context, id string) error

	ListUserBookmarkIDs(ctx context.Context, userID string) ([]string, error)
	IsBookmarked(ctx context.Context, userID string, documentID string) (bool, error)
	ListBookmarked(ctx context.Context, userID string) ([]Document, error)
	AddBookmark(ctx context.Context, userID string, documentID string) error
	RemoveBookmark(ctx context.Context, userID string, documentID string) error
}

type GormRepository struct {
	db *gorm.DB
}

var _ Repository = (*GormRepository)(nil)

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) List(ctx context.Context, filter ListFilter) ([]Document, int64, error) {
	query := r.db.WithContext(ctx).Model(&Document{})
	if !filter.IncludeInactive {
		query = query.Where("is_active = ?", true)
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		pattern := "%" + q + "%"
		query = query.Where("name ILIKE ? OR details ILIKE ? OR file_name ILIKE ?", pattern, pattern, pattern)
	}
	if cat := strings.TrimSpace(filter.Category); cat != "" && !strings.EqualFold(cat, "all") {
		query = query.Where("LOWER(category) = ?", strings.ToLower(cat))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.Limit
	var items []Document
	if err := query.Order("created_at DESC, name ASC").Offset(offset).Limit(filter.Limit).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormRepository) FindByID(ctx context.Context, id string) (*Document, error) {
	var item Document
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) Create(ctx context.Context, doc *Document) error {
	return r.db.WithContext(ctx).Create(doc).Error
}

func (r *GormRepository) Update(ctx context.Context, doc *Document) error {
	doc.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Save(doc).Error
}

func (r *GormRepository) SoftDelete(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Model(&Document{}).Where("id = ?", id).Updates(map[string]any{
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
		Model(&DocumentBookmark{}).
		Where("user_id = ?", userID).
		Pluck("document_id", &ids).Error
	return ids, err
}

func (r *GormRepository) IsBookmarked(ctx context.Context, userID string, documentID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&DocumentBookmark{}).
		Where("user_id = ? AND document_id = ?", userID, documentID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GormRepository) ListBookmarked(ctx context.Context, userID string) ([]Document, error) {
	var items []Document
	err := r.db.WithContext(ctx).
		Joins("JOIN document_bookmarks ON document_bookmarks.document_id = documents.id").
		Where("document_bookmarks.user_id = ? AND documents.is_active = ?", userID, true).
		Order("document_bookmarks.created_at DESC").
		Find(&items).Error
	for i := range items {
		items[i].IsBookmarked = true
	}
	return items, err
}

func (r *GormRepository) AddBookmark(ctx context.Context, userID string, documentID string) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&DocumentBookmark{
		UserID:     userID,
		DocumentID: documentID,
		CreatedAt:  time.Now().UTC(),
	}).Error
}

func (r *GormRepository) RemoveBookmark(ctx context.Context, userID string, documentID string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND document_id = ?", userID, documentID).
		Delete(&DocumentBookmark{}).Error
}
