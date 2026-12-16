package yellowcard

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/platform/postgres"
	"github.com/artsgoz/artsgoz-backend/internal/professor"
	"github.com/artsgoz/artsgoz-backend/internal/user"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	CreateWithLog(ctx context.Context, req *YellowCardRequest, logEntry *YellowCardLog) error
	FindByID(ctx context.Context, id string) (*YellowCardRequest, error)
	SaveWithLog(ctx context.Context, req *YellowCardRequest, expectedStatus string, logEntry *YellowCardLog) error
	HasPendingRequest(ctx context.Context, userID, cardType, excludeID string) (bool, error)
	List(ctx context.Context, filter ListFilter) ([]YellowCardRequest, int64, error)
	CountByTabs(ctx context.Context, advisorID string) (*TabCounts, error)
	ListLogs(ctx context.Context, requestID string, page, limit int) ([]YellowCardLog, int64, error)

	FindUserByID(ctx context.Context, userID string) (*user.User, error)
	FindProfessorByIDOrEmail(ctx context.Context, professorID *string, email string) (*professor.Professor, error)
}

type GormRepository struct {
	db *gorm.DB
}

var _ Repository = (*GormRepository)(nil)

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) CreateWithLog(ctx context.Context, req *YellowCardRequest, logEntry *YellowCardLog) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("RequestNo").
			Clauses(clause.Returning{Columns: []clause.Column{{Name: "request_no"}}}).
			Create(req).Error; err != nil {
			return err
		}
		if logEntry != nil {
			logEntry.RequestNo = req.RequestNo
			if err := tx.Create(logEntry).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return mapDBError(err)
}

func (r *GormRepository) FindByID(ctx context.Context, id string) (*YellowCardRequest, error) {
	var item YellowCardRequest
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) SaveWithLog(ctx context.Context, req *YellowCardRequest, expectedStatus string, logEntry *YellowCardLog) error {
	req.UpdatedAt = time.Now().UTC()
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Model(&YellowCardRequest{}).
			Select("*").
			Omit("RequestNo", "CreatedAt").
			Where("id = ?", req.ID)
		if expectedStatus != "" {
			q = q.Where("status = ?", expectedStatus)
		}
		res := q.Updates(req)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrInvalidState
		}
		if logEntry != nil {
			logEntry.RequestNo = req.RequestNo
			if err := tx.Create(logEntry).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return mapDBError(err)
}

func (r *GormRepository) HasPendingRequest(ctx context.Context, userID, cardType, excludeID string) (bool, error) {
	var count int64
	q := r.db.WithContext(ctx).Model(&YellowCardRequest{}).
		Where("user_id = ? AND card_type = ? AND status = ?", userID, cardType, StatusPending)
	if excludeID != "" {
		q = q.Where("id <> ?", excludeID)
	}
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GormRepository) List(ctx context.Context, filter ListFilter) ([]YellowCardRequest, int64, error) {
	query := r.db.WithContext(ctx).Model(&YellowCardRequest{})

	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.AdvisorID != "" {
		query = query.Where("advisor_id = ?", filter.AdvisorID)
	}

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	} else {
		switch strings.ToLower(strings.TrimSpace(filter.Tab)) {
		case "pending":
			query = query.Where("status = ?", StatusPending)
		case "approved":
			query = query.Where("status IN ?", []string{StatusApproved, StatusAdvisorApproved})
		case "rejected":
			query = query.Where("status = ?", StatusRejected)
		case "requests", "all":
			query = query.Where("status <> ?", StatusDraft)
		default:
			if filter.UserID == "" {
				query = query.Where("status <> ?", StatusDraft)
			}
		}
	}

	if ct := strings.ToLower(strings.TrimSpace(filter.CardType)); ct != "" && ct != "all" {
		query = query.Where("card_type = ?", ct)
	}
	if deptID := strings.TrimSpace(filter.DepartmentID); deptID != "" {
		query = query.Where(
			"minor_department_id = ? OR curriculum_id IN (SELECT id FROM curricula WHERE department_id = ?)",
			deptID, deptID,
		)
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		pattern := "%" + q + "%"
		query = query.Where(
			"CAST(request_no AS TEXT) ILIKE ? OR student_snapshot->>'name' ILIKE ? OR student_snapshot->>'student_id' ILIKE ? OR student_snapshot->>'email' ILIKE ? OR student_snapshot->>'major_name' ILIKE ? OR student_snapshot->>'minor_name' ILIKE ?",
			pattern, pattern, pattern, pattern, pattern, pattern,
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderBy := "COALESCE(submitted_at, created_at) DESC, created_at DESC"
	if strings.EqualFold(filter.Sort, "oldest") {
		orderBy = "COALESCE(submitted_at, created_at) ASC, created_at ASC"
	}
	offset := (filter.Page - 1) * filter.Limit

	var items []YellowCardRequest
	if err := query.Order(orderBy).Offset(offset).Limit(filter.Limit).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormRepository) CountByTabs(ctx context.Context, advisorID string) (*TabCounts, error) {
	type row struct {
		Status string
		Count  int64
	}
	query := r.db.WithContext(ctx).Model(&YellowCardRequest{}).
		Select("status, COUNT(*) AS count").
		Where("status <> ?", StatusDraft)
	if advisorID != "" {
		query = query.Where("advisor_id = ?", advisorID)
	}

	var rows []row
	if err := query.Group("status").Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := &TabCounts{}
	for _, r := range rows {
		counts.Requests += r.Count
		switch r.Status {
		case StatusPending:
			counts.Pending += r.Count
		case StatusApproved, StatusAdvisorApproved:
			counts.Approved += r.Count
		case StatusRejected:
			counts.Rejected += r.Count
		}
	}
	return counts, nil
}

func (r *GormRepository) ListLogs(ctx context.Context, requestID string, page, limit int) ([]YellowCardLog, int64, error) {
	query := r.db.WithContext(ctx).Model(&YellowCardLog{})
	if requestID != "" {
		query = query.Where("request_id = ?", requestID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * limit
	var items []YellowCardLog
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormRepository) FindUserByID(ctx context.Context, userID string) (*user.User, error) {
	var u user.User
	err := r.db.WithContext(ctx).Where("id = ?", userID).Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *GormRepository) FindProfessorByIDOrEmail(ctx context.Context, professorID *string, email string) (*professor.Professor, error) {
	var p professor.Professor
	if professorID != nil && strings.TrimSpace(*professorID) != "" {
		err := r.db.WithContext(ctx).Where("id = ?", strings.TrimSpace(*professorID)).Take(&p).Error
		if err == nil {
			return &p, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	if trimmedEmail := strings.TrimSpace(email); trimmedEmail != "" {
		err := r.db.WithContext(ctx).Where("LOWER(email) = ?", strings.ToLower(trimmedEmail)).Take(&p).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return &p, nil
	}
	return nil, nil
}

func mapDBError(err error) error {
	if err == nil {
		return nil
	}
	if postgres.IsForeignKeyViolation(err) {
		return fmt.Errorf("%w: referenced curriculum, department, or advisor not found", ErrValidation)
	}
	return err
}
