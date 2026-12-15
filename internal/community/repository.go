package community

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ContactUpdateParams struct {
	Status          string
	Reply           *string
	AdminNote       *string
	HandledBy       *string
	SetResolvedAt   bool
	ResolvedAt      *time.Time
}

type Repository interface {
	ListFAQs(ctx context.Context, query string, includeInactive bool) ([]FAQ, error)
	FindFAQByID(ctx context.Context, id string) (*FAQ, error)
	CreateFAQ(ctx context.Context, faq *FAQ) error
	UpdateFAQ(ctx context.Context, faq *FAQ) error
	DeleteFAQ(ctx context.Context, id string) error

	CreateContact(ctx context.Context, contact *Contact) error
	ListContacts(ctx context.Context, filter ContactListFilter) ([]Contact, int64, error)
	FindContactByID(ctx context.Context, id string) (*Contact, error)
	UpdateContact(ctx context.Context, id string, params ContactUpdateParams) error
	DeleteContact(ctx context.Context, id string, handledBy *string) error
}

type GormRepository struct {
	db *gorm.DB
}

var _ Repository = (*GormRepository)(nil)

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) ListFAQs(ctx context.Context, q string, includeInactive bool) ([]FAQ, error) {
	items := []FAQ{}
	tx := r.db.WithContext(ctx).Order("sort_order ASC, id ASC")
	if !includeInactive {
		tx = tx.Where("is_active = ?", true)
	}
	if q = strings.TrimSpace(q); q != "" {
		pattern := "%" + q + "%"
		tx = tx.Where("question ILIKE ? OR answer ILIKE ?", pattern, pattern)
	}
	if err := tx.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *GormRepository) FindFAQByID(ctx context.Context, id string) (*FAQ, error) {
	var item FAQ
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) CreateFAQ(ctx context.Context, faq *FAQ) error {
	return r.db.WithContext(ctx).Create(faq).Error
}

func (r *GormRepository) UpdateFAQ(ctx context.Context, faq *FAQ) error {
	faq.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Save(faq).Error
}

func (r *GormRepository) DeleteFAQ(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&FAQ{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormRepository) CreateContact(ctx context.Context, contact *Contact) error {
	return r.db.WithContext(ctx).Create(contact).Error
}

func (r *GormRepository) ListContacts(ctx context.Context, filter ContactListFilter) ([]Contact, int64, error) {
	tx := r.db.WithContext(ctx).Model(&Contact{})
	if status := strings.TrimSpace(filter.Status); status != "" {
		tx = tx.Where("status = ?", status)
	}
	if category := strings.TrimSpace(filter.Category); category != "" {
		tx = tx.Where("category = ?", category)
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		pattern := "%" + q + "%"
		tx = tx.Where("name ILIKE ? OR email ILIKE ? OR message ILIKE ? OR student_id ILIKE ?", pattern, pattern, pattern, pattern)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	items := []Contact{}
	offset := (filter.Page - 1) * filter.Limit
	if err := tx.Order("created_at DESC").Offset(offset).Limit(filter.Limit).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormRepository) FindContactByID(ctx context.Context, id string) (*Contact, error) {
	var item Contact
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) UpdateContact(ctx context.Context, id string, params ContactUpdateParams) error {
	updates := map[string]any{
		"status":     params.Status,
		"updated_at": time.Now().UTC(),
	}
	if params.Reply != nil {
		updates["reply"] = *params.Reply
	}
	if params.AdminNote != nil {
		updates["admin_note"] = *params.AdminNote
	}
	if params.HandledBy != nil {
		updates["handled_by"] = *params.HandledBy
	}
	if params.SetResolvedAt {
		updates["resolved_at"] = params.ResolvedAt
	}
	res := r.db.WithContext(ctx).Model(&Contact{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteContact(ctx context.Context, id string, handledBy *string) error {
	now := time.Now().UTC()
	updates := map[string]any{
		"deleted_at": now,
		"updated_at": now,
	}
	if handledBy != nil {
		updates["handled_by"] = *handledBy
	}
	res := r.db.WithContext(ctx).Model(&Contact{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
