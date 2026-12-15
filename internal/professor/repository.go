package professor

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	ListDepartments(ctx context.Context) ([]Department, error)
	FindDepartmentByID(ctx context.Context, id string) (*Department, error)
	ListProfessors(ctx context.Context, filter ListFilter) ([]Professor, int64, error)
	ListStatuses(ctx context.Context) ([]string, error)
	FindByID(ctx context.Context, id string) (*Professor, error)
	Create(ctx context.Context, p *Professor) error
	Update(ctx context.Context, p *Professor) error
	SoftDelete(ctx context.Context, id string) error
}

type GormRepository struct {
	db *gorm.DB
}

var _ Repository = (*GormRepository)(nil)

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) ListDepartments(ctx context.Context) ([]Department, error) {
	var items []Department
	if err := r.db.WithContext(ctx).Order("name ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *GormRepository) FindDepartmentByID(ctx context.Context, id string) (*Department, error) {
	var item Department
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) ListProfessors(ctx context.Context, filter ListFilter) ([]Professor, int64, error) {
	query := r.db.WithContext(ctx).
		Model(&Professor{}).
		Joins("LEFT JOIN departments ON departments.id = professors.department_id")

	if !filter.IncludeInactive {
		query = query.Where("professors.is_active = ?", true)
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		pattern := "%" + q + "%"
		query = query.Where(
			"professors.name ILIKE ? OR professors.abbreviation ILIKE ? OR professors.email ILIKE ? OR departments.name ILIKE ?",
			pattern, pattern, pattern, pattern,
		)
	}
	if deptID := strings.TrimSpace(filter.DepartmentID); deptID != "" {
		query = query.Where("professors.department_id = ?", deptID)
	}
	if dept := strings.TrimSpace(filter.Department); dept != "" {
		query = query.Where("departments.code = ? OR departments.name = ?", dept, dept)
	}
	if status := strings.TrimSpace(filter.Status); status != "" {
		query = query.Where("professors.status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.Limit
	var items []Professor
	if err := query.
		Preload("Department").
		Order("professors.name ASC").
		Offset(offset).
		Limit(filter.Limit).
		Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormRepository) ListStatuses(ctx context.Context) ([]string, error) {
	var statuses []string
	err := r.db.WithContext(ctx).
		Model(&Professor{}).
		Where("is_active = ? AND status <> ''", true).
		Distinct("status").
		Order("status ASC").
		Pluck("status", &statuses).Error
	if err != nil {
		return nil, err
	}
	return statuses, nil
}

func (r *GormRepository) FindByID(ctx context.Context, id string) (*Professor, error) {
	var item Professor
	err := r.db.WithContext(ctx).Preload("Department").Where("id = ?", id).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) Create(ctx context.Context, p *Professor) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(p).Error
}

func (r *GormRepository) Update(ctx context.Context, p *Professor) error {
	p.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Omit(clause.Associations).Save(p).Error
}

func (r *GormRepository) SoftDelete(ctx context.Context, id string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Model(&Professor{}).Where("id = ?", id).Updates(map[string]any{
		"is_active":  false,
		"updated_at": now,
		"deleted_at": now,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
