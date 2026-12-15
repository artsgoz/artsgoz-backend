package academic

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/professor"
	"github.com/artsgoz/artsgoz-backend/internal/user"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	ListCurricula(ctx context.Context, filter CurriculumFilter) ([]Curriculum, error)
	FindCurriculumByID(ctx context.Context, id string) (*Curriculum, error)
	FindMinorCurriculumByDepartmentID(ctx context.Context, departmentID string) (*Curriculum, error)
	FindSectionByID(ctx context.Context, sectionID string) (*SectionCurriculum, error)
	DepartmentExists(ctx context.Context, departmentID string) (bool, error)
	CreateCurriculum(ctx context.Context, c *Curriculum) error
	UpdateCurriculum(ctx context.Context, c *Curriculum) error
	CreateSectionCurriculum(ctx context.Context, s *SectionCurriculum) error
	CreateCourse(ctx context.Context, course *Course, sc *SectionCourse) error

	GetUserProfile(ctx context.Context, userID string) (*user.User, error)
	UpdateUserAcademicProfile(ctx context.Context, userID string, curriculumID *string, minorDepartmentID *string) error

	ListStudentCourses(ctx context.Context, userID string) ([]StudentCourse, error)
	ListCustomCourses(ctx context.Context, userID string) ([]Course, error)
	FindCourseByID(ctx context.Context, courseID string) (*Course, error)
	UpsertStudentCourse(ctx context.Context, sc *StudentCourse) error
	CreateCustomCourseWithTracking(ctx context.Context, course *Course, sc *StudentCourse) error
	DeleteCustomCourse(ctx context.Context, userID string, courseID string) error
}

type GormRepository struct {
	db *gorm.DB
}

var _ Repository = (*GormRepository)(nil)

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) ListCurricula(ctx context.Context, filter CurriculumFilter) ([]Curriculum, error) {
	query := r.db.WithContext(ctx).
		Model(&Curriculum{}).
		Where("is_active = ?", true).
		Preload("Department").
		Preload("Sections", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		})

	if v := strings.TrimSpace(filter.DepartmentID); v != "" {
		query = query.Where("department_id = ?", v)
	}
	if v := strings.TrimSpace(filter.ProgramType); v != "" {
		query = query.Where("program_type = ?", strings.ToUpper(v))
	}
	if v := strings.TrimSpace(filter.TrackType); v != "" {
		query = query.Where("track_type = ?", strings.ToUpper(v))
	}
	if v := strings.TrimSpace(filter.ActiveYear); v != "" {
		query = query.Where("active_year = ?", v)
	}

	var items []Curriculum
	if err := query.Order("active_year DESC, name ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *GormRepository) FindCurriculumByID(ctx context.Context, id string) (*Curriculum, error) {
	var item Curriculum
	err := r.db.WithContext(ctx).
		Preload("Department").
		Preload("Sections", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).
		Preload("Sections.Courses", func(db *gorm.DB) *gorm.DB {
			return db.Order("recommended_semester ASC")
		}).
		Preload("Sections.Courses.Course").
		Where("id = ?", id).
		Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) FindMinorCurriculumByDepartmentID(ctx context.Context, departmentID string) (*Curriculum, error) {
	var item Curriculum
	err := r.db.WithContext(ctx).
		Preload("Department").
		Preload("Sections", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).
		Preload("Sections.Courses", func(db *gorm.DB) *gorm.DB {
			return db.Order("recommended_semester ASC")
		}).
		Preload("Sections.Courses.Course").
		Where("department_id = ? AND track_type = ? AND is_active = ?", departmentID, "MINOR", true).
		Order("active_year DESC").
		Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) FindSectionByID(ctx context.Context, sectionID string) (*SectionCurriculum, error) {
	var item SectionCurriculum
	err := r.db.WithContext(ctx).Where("id = ?", sectionID).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *GormRepository) DepartmentExists(ctx context.Context, departmentID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&professor.Department{}).Where("id = ?", departmentID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *GormRepository) CreateCurriculum(ctx context.Context, c *Curriculum) error {
	if err := r.db.WithContext(ctx).Create(c).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (r *GormRepository) UpdateCurriculum(ctx context.Context, c *Curriculum) error {
	c.UpdatedAt = time.Now().UTC()
	if err := r.db.WithContext(ctx).Save(c).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (r *GormRepository) CreateSectionCurriculum(ctx context.Context, s *SectionCurriculum) error {
	if err := r.db.WithContext(ctx).Create(s).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (r *GormRepository) CreateCourse(ctx context.Context, course *Course, sc *SectionCourse) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(course).Error; err != nil {
			return err
		}
		if sc != nil {
			if err := tx.Create(sc).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if isUniqueViolation(err) {
		return ErrConflict
	}
	return err
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *GormRepository) GetUserProfile(ctx context.Context, userID string) (*user.User, error) {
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

func (r *GormRepository) UpdateUserAcademicProfile(ctx context.Context, userID string, curriculumID *string, minorDepartmentID *string) error {
	res := r.db.WithContext(ctx).Model(&user.User{}).Where("id = ?", userID).Updates(map[string]any{
		"curriculum_id":       curriculumID,
		"minor_department_id": minorDepartmentID,
		"updated_at":          time.Now().UTC(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *GormRepository) ListStudentCourses(ctx context.Context, userID string) ([]StudentCourse, error) {
	var items []StudentCourse
	err := r.db.WithContext(ctx).Preload("Course").Where("user_id = ?", userID).Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *GormRepository) ListCustomCourses(ctx context.Context, userID string) ([]Course, error) {
	var items []Course
	err := r.db.WithContext(ctx).
		Where("is_custom = ? AND created_by_user_id = ?", true, userID).
		Order("created_at ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *GormRepository) FindCourseByID(ctx context.Context, courseID string) (*Course, error) {
	var c Course
	err := r.db.WithContext(ctx).Where("id = ?", courseID).Take(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *GormRepository) UpsertStudentCourse(ctx context.Context, sc *StudentCourse) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "course_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"section_curriculum_id": sc.SectionCurriculumID,
			"semester":              sc.Semester,
			"grade":                 sc.Grade,
			"completed":             sc.Completed,
			"updated_at":            time.Now().UTC(),
		}),
	}).Create(sc).Error
}

func (r *GormRepository) CreateCustomCourseWithTracking(ctx context.Context, course *Course, sc *StudentCourse) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(course).Error; err != nil {
			return err
		}
		return tx.Create(sc).Error
	})
}

func (r *GormRepository) DeleteCustomCourse(ctx context.Context, userID string, courseID string) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND is_custom = ? AND created_by_user_id = ?", courseID, true, userID).
		Delete(&Course{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrCourseNotFound
	}
	return nil
}
