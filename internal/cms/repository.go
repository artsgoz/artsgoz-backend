package cms

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	// Banners
	ListBanners(ctx context.Context, includeInactive bool) ([]Banner, error)
	FindBannerByID(ctx context.Context, id string) (*Banner, error)
	CreateBanner(ctx context.Context, b *Banner) error
	UpdateBanner(ctx context.Context, b *Banner) error
	DeleteBanner(ctx context.Context, id string) error

	// Calendar Events
	ListEvents(ctx context.Context, filter EventFilter) ([]CalendarEventRecord, error)
	FindEventByID(ctx context.Context, id string) (*CalendarEventRecord, error)
	CreateEvent(ctx context.Context, ev *CalendarEventRecord) error
	UpdateEvent(ctx context.Context, ev *CalendarEventRecord) error
	DeleteEvent(ctx context.Context, id string) error
	UpsertExternalEvents(ctx context.Context, events []CalendarEventRecord) error

	// Site Configs
	GetConfig(ctx context.Context, key string) (*SiteConfig, error)
	SaveConfig(ctx context.Context, key string, value json.RawMessage, updatedBy *string) error
}

type GormRepository struct {
	db *gorm.DB
}

var _ Repository = (*GormRepository)(nil)

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) ListBanners(ctx context.Context, includeInactive bool) ([]Banner, error) {
	q := r.db.WithContext(ctx).Model(&Banner{})
	if !includeInactive {
		q = q.Where("is_active = ?", true)
	}
	var items []Banner
	if err := q.Order("sort_order ASC, created_at ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *GormRepository) FindBannerByID(ctx context.Context, id string) (*Banner, error) {
	var item Banner
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) CreateBanner(ctx context.Context, b *Banner) error {
	return r.db.WithContext(ctx).Create(b).Error
}

func (r *GormRepository) UpdateBanner(ctx context.Context, b *Banner) error {
	b.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Save(b).Error
}

func (r *GormRepository) DeleteBanner(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&Banner{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormRepository) ListEvents(ctx context.Context, filter EventFilter) ([]CalendarEventRecord, error) {
	q := r.db.WithContext(ctx).Model(&CalendarEventRecord{})
	if !filter.IncludeInactive {
		q = q.Where("is_active = ?", true)
	}
	if from := strings.TrimSpace(filter.From); from != "" {
		q = q.Where("event_date >= ?", from)
	}
	if to := strings.TrimSpace(filter.To); to != "" {
		q = q.Where("event_date <= ?", to)
	}
	if tag := strings.ToLower(strings.TrimSpace(filter.Tag)); tag != "" && tag != "all" {
		q = q.Where("tag = ?", tag)
	}
	var items []CalendarEventRecord
	if err := q.Order("event_date ASC, start_time ASC, title ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *GormRepository) FindEventByID(ctx context.Context, id string) (*CalendarEventRecord, error) {
	var item CalendarEventRecord
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) CreateEvent(ctx context.Context, ev *CalendarEventRecord) error {
	return r.db.WithContext(ctx).Create(ev).Error
}

func (r *GormRepository) UpdateEvent(ctx context.Context, ev *CalendarEventRecord) error {
	ev.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Save(ev).Error
}

func (r *GormRepository) DeleteEvent(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&CalendarEventRecord{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormRepository) UpsertExternalEvents(ctx context.Context, events []CalendarEventRecord) error {
	if len(events) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range events {
			ev := &events[i]
			if ev.ExternalID == nil || *ev.ExternalID == "" {
				continue
			}
			var existing CalendarEventRecord
			err := tx.Where("external_id = ?", *ev.ExternalID).Take(&existing).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := tx.Create(ev).Error; err != nil {
					return err
				}
				continue
			}
			if err != nil {
				return err
			}
			existing.Title = ev.Title
			existing.TitleEn = ev.TitleEn
			existing.EventDate = ev.EventDate
			existing.StartTime = ev.StartTime
			existing.EndTime = ev.EndTime
			existing.Location = ev.Location
			existing.Source = "google_calendar"
			existing.IsActive = true
			existing.UpdatedAt = time.Now().UTC()
			if err := tx.Save(&existing).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *GormRepository) GetConfig(ctx context.Context, key string) (*SiteConfig, error) {
	var cfg SiteConfig
	err := r.db.WithContext(ctx).Where("key = ?", key).Take(&cfg).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *GormRepository) SaveConfig(ctx context.Context, key string, value json.RawMessage, updatedBy *string) error {
	now := time.Now().UTC()
	cfg := SiteConfig{
		Key:       key,
		Value:     value,
		UpdatedBy: updatedBy,
		UpdatedAt: now,
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_by", "updated_at"}),
	}).Create(&cfg).Error
}
