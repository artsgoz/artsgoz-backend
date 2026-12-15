package audit

import "time"

type AuditLog struct {
	ID         string    `json:"id" gorm:"type:uuid;primaryKey"`
	LogCode    string    `json:"log_code" gorm:"column:log_code;type:varchar(32);not null"`
	ActorID    *string   `json:"actor_id,omitempty" gorm:"column:actor_id;type:uuid"`
	ActorName  string    `json:"actor_name" gorm:"column:actor_name;type:varchar(255);default:''"`
	ActorRole  string    `json:"actor_role" gorm:"column:actor_role;type:varchar(50);default:'member';index"`
	Action     string    `json:"action" gorm:"type:varchar(255);not null"`
	EntityType string    `json:"entity_type" gorm:"column:entity_type;type:varchar(80);default:''"`
	EntityID   string    `json:"entity_id" gorm:"column:entity_id;type:varchar(255);default:''"`
	Detail     string    `json:"detail" gorm:"type:text;default:''"`
	IPDevice   string    `json:"ip_device" gorm:"column:ip_device;type:varchar(255);default:''"`
	Status     string    `json:"status" gorm:"type:varchar(30);not null;default:'approved';index"`
	CreatedAt  time.Time `json:"created_at" gorm:"column:created_at;index"`
}

func (AuditLog) TableName() string { return "admin_audit_logs" }

type ListFilter struct {
	Query      string
	Days       int
	Role       string // all | admin | user
	EntityType string
	Status     string // approved | denied | pending | failed
	Sort       string // newest | oldest
	Page       int
	Limit      int
}

type ListResult struct {
	Items      []AuditLog `json:"items"`
	Page       int        `json:"page"`
	Limit      int        `json:"limit"`
	Total      int64      `json:"total"`
	TotalPages int        `json:"total_pages"`
}

type DashboardArticleItem struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	Views     int64     `json:"views"`
	CreatedAt time.Time `json:"created_at"`
}

type MonthlyBucket struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

type GozDashboardOverview struct {
	TotalUsers        int64                  `json:"total_users"`
	TotalProfessors   int64                  `json:"total_professors"`
	TotalDocuments    int64                  `json:"total_documents"`
	TotalClubs        int64                  `json:"total_clubs"`
	TotalFAQs         int64                  `json:"total_faqs"`
	TotalInternships  int64                  `json:"total_internships"`
	PendingReviews    int64                  `json:"pending_reviews"`
	ApprovedReviews   int64                  `json:"approved_reviews"`
	PendingContacts   int64                  `json:"pending_contacts"`
	PublishedArticles int64                  `json:"published_articles"`
	TotalArticleViews int64                  `json:"total_article_views"`
	RecentAuditLogs   []AuditLog             `json:"recent_audit_logs"`
	TopArticles       []DashboardArticleItem `json:"top_articles"`
	MonthlyActivity   []MonthlyBucket        `json:"monthly_activity"`
}
