package audit

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, entry *AuditLog) error
	List(ctx context.Context, filter ListFilter) ([]AuditLog, int64, error)
	GetOverviewCounts(ctx context.Context) (*GozDashboardOverview, error)
}

type GormRepository struct {
	db *gorm.DB
}

var _ Repository = (*GormRepository)(nil)

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) Create(ctx context.Context, entry *AuditLog) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *GormRepository) List(ctx context.Context, filter ListFilter) ([]AuditLog, int64, error) {
	query := r.db.WithContext(ctx).Model(&AuditLog{})

	if q := strings.TrimSpace(filter.Query); q != "" {
		pattern := "%" + q + "%"
		query = query.Where(
			"log_code ILIKE ? OR actor_name ILIKE ? OR action ILIKE ? OR detail ILIKE ? OR entity_type ILIKE ?",
			pattern, pattern, pattern, pattern, pattern,
		)
	}
	if filter.Days > 0 {
		since := time.Now().UTC().AddDate(0, 0, -filter.Days)
		query = query.Where("created_at >= ?", since)
	}
	switch strings.ToLower(strings.TrimSpace(filter.Role)) {
	case "admin":
		query = query.Where("LOWER(actor_role) IN ?", []string{"admin", "superadmin", "editor", "staff"})
	case "user", "member", "student":
		query = query.Where("LOWER(actor_role) IN ?", []string{"member", "student", "user", "writer"})
	}
	if et := strings.TrimSpace(filter.EntityType); et != "" && !strings.EqualFold(et, "all") {
		query = query.Where("LOWER(entity_type) = ?", strings.ToLower(et))
	}
	if st := strings.TrimSpace(filter.Status); st != "" && !strings.EqualFold(st, "all") {
		query = query.Where("LOWER(status) = ?", strings.ToLower(st))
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

	var items []AuditLog
	if err := query.Order(orderBy).Offset(offset).Limit(filter.Limit).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *GormRepository) GetOverviewCounts(ctx context.Context) (*GozDashboardOverview, error) {
	overview := &GozDashboardOverview{
		RecentAuditLogs: []AuditLog{},
		TopArticles:     []DashboardArticleItem{},
		MonthlyActivity: []MonthlyBucket{},
	}

	db := r.db.WithContext(ctx)
	countTable := func(table string, where string, args ...any) int64 {
		var c int64
		tx := db.Table(table)
		if where != "" {
			tx = tx.Where(where, args...)
		}
		_ = tx.Count(&c).Error
		return c
	}

	overview.TotalUsers = countTable("users", "")
	overview.TotalProfessors = countTable("professors", "is_active = ?", true)
	overview.TotalDocuments = countTable("documents", "is_active = ?", true)
	overview.TotalClubs = countTable("clubs", "is_active = ?", true)
	overview.TotalFAQs = countTable("faqs", "is_active = ?", true)
	overview.TotalInternships = countTable("internships", "is_active = ?", true)
	overview.PendingReviews = countTable("reviews", "status = ?", "pending")
	overview.ApprovedReviews = countTable("reviews", "status = ?", "approved")
	overview.PendingContacts = countTable("contact_submissions", "status = ? AND deleted_at IS NULL", "pending")
	overview.PublishedArticles = countTable("articles", "status = ? AND deleted_at IS NULL", "published")

	var totalViews struct{ Total int64 }
	_ = db.Table("articles").Select("COALESCE(SUM(GREATEST(views_count, view_count)), 0) AS total").Where("deleted_at IS NULL").Scan(&totalViews).Error
	overview.TotalArticleViews = totalViews.Total

	_ = db.Model(&AuditLog{}).Order("created_at DESC").Limit(5).Find(&overview.RecentAuditLogs).Error

	type artRow struct {
		ID        string
		Title     string
		Status    string
		Views     int64
		CreatedAt time.Time
	}
	var artRows []artRow
	_ = db.Table("articles").
		Select("id, title, status::text AS status, GREATEST(views_count, view_count) AS views, created_at").
		Where("deleted_at IS NULL").
		Order("GREATEST(views_count, view_count) DESC, created_at DESC").
		Limit(5).
		Scan(&artRows).Error
	for _, row := range artRows {
		overview.TopArticles = append(overview.TopArticles, DashboardArticleItem{
			ID:        row.ID,
			Title:     row.Title,
			Status:    row.Status,
			Views:     row.Views,
			CreatedAt: row.CreatedAt,
		})
	}

	// Build 6-month activity trend from admin_audit_logs
	now := time.Now().UTC()
	months := []string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}
	for i := 5; i >= 0; i-- {
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -i, 0)
		end := start.AddDate(0, 1, 0)
		cnt := countTable("admin_audit_logs", "created_at >= ? AND created_at < ?", start, end)
		overview.MonthlyActivity = append(overview.MonthlyActivity, MonthlyBucket{
			Month: months[start.Month()-1],
			Count: cnt,
		})
	}

	return overview, nil
}
