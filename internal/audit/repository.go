package audit

import (
	"context"
	"fmt"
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
	countTable := func(table string, where string, args ...any) (int64, error) {
		var c int64
		tx := db.Table(table)
		if where != "" {
			tx = tx.Where(where, args...)
		}
		if err := tx.Count(&c).Error; err != nil {
			return 0, fmt.Errorf("count %s: %w", table, err)
		}
		return c, nil
	}

	var err error
	if overview.TotalUsers, err = countTable("users", ""); err != nil {
		return nil, err
	}
	if overview.TotalProfessors, err = countTable("professors", "is_active = ? AND deleted_at IS NULL", true); err != nil {
		return nil, err
	}
	if overview.TotalDocuments, err = countTable("documents", "is_active = ?", true); err != nil {
		return nil, err
	}
	if overview.TotalClubs, err = countTable("clubs", "is_active = ?", true); err != nil {
		return nil, err
	}
	if overview.TotalFAQs, err = countTable("faqs", "is_active = ?", true); err != nil {
		return nil, err
	}
	if overview.TotalInternships, err = countTable("internships", "is_active = ?", true); err != nil {
		return nil, err
	}
	if overview.PendingReviews, err = countTable("reviews", "status = ?", "pending"); err != nil {
		return nil, err
	}
	if overview.ApprovedReviews, err = countTable("reviews", "status = ?", "approved"); err != nil {
		return nil, err
	}
	if overview.PendingContacts, err = countTable("contact_submissions", "status = ? AND deleted_at IS NULL", "pending"); err != nil {
		return nil, err
	}
	if overview.PublishedArticles, err = countTable("articles", "status = ? AND deleted_at IS NULL", "published"); err != nil {
		return nil, err
	}

	var totalViews struct{ Total int64 }
	if err := db.Table("articles").
		Select("COALESCE(SUM(GREATEST(COALESCE(views_count, 0), COALESCE(view_count, 0))), 0) AS total").
		Where("deleted_at IS NULL").
		Scan(&totalViews).Error; err != nil {
		return nil, fmt.Errorf("sum article views: %w", err)
	}
	overview.TotalArticleViews = totalViews.Total

	if err := db.Model(&AuditLog{}).Order("created_at DESC").Limit(5).Find(&overview.RecentAuditLogs).Error; err != nil {
		return nil, fmt.Errorf("recent audit logs: %w", err)
	}

	type artRow struct {
		ID        string
		Title     string
		Status    string
		Views     int64
		CreatedAt time.Time
	}
	var artRows []artRow
	if err := db.Table("articles").
		Select("id, title, status::text AS status, GREATEST(COALESCE(views_count, 0), COALESCE(view_count, 0)) AS views, created_at").
		Where("deleted_at IS NULL").
		Order("GREATEST(COALESCE(views_count, 0), COALESCE(view_count, 0)) DESC, created_at DESC").
		Limit(5).
		Scan(&artRows).Error; err != nil {
		return nil, fmt.Errorf("top articles: %w", err)
	}
	for _, row := range artRows {
		overview.TopArticles = append(overview.TopArticles, DashboardArticleItem{
			ID:        row.ID,
			Title:     row.Title,
			Status:    row.Status,
			Views:     row.Views,
			CreatedAt: row.CreatedAt,
		})
	}

	// Build 6-month activity trend from admin_audit_logs in a single grouped query
	now := time.Now().UTC()
	firstMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -5, 0)
	type monthRow struct {
		MonthStart time.Time
		Count      int64
	}
	var monthRows []monthRow
	if err := db.Table("admin_audit_logs").
		Select("date_trunc('month', created_at AT TIME ZONE 'UTC') AS month_start, COUNT(*) AS count").
		Where("created_at >= ?", firstMonth).
		Group("month_start").
		Scan(&monthRows).Error; err != nil {
		return nil, fmt.Errorf("monthly activity: %w", err)
	}
	countsByMonth := make(map[string]int64, len(monthRows))
	for _, mr := range monthRows {
		countsByMonth[mr.MonthStart.UTC().Format("2006-01")] = mr.Count
	}

	months := []string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}
	for i := 5; i >= 0; i-- {
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -i, 0)
		overview.MonthlyActivity = append(overview.MonthlyActivity, MonthlyBucket{
			Month: months[start.Month()-1],
			Count: countsByMonth[start.Format("2006-01")],
		})
	}

	return overview, nil
}
