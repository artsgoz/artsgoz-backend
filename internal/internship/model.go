package internship

import "time"

type Internship struct {
	ID              string     `json:"id" gorm:"type:uuid;primaryKey"`
	Company         string     `json:"company" gorm:"type:varchar(255);not null"`
	Position        string     `json:"position" gorm:"type:varchar(255);not null"`
	Detail          string     `json:"detail" gorm:"type:text;default:''"`
	LanguageTag     string     `json:"language_tag" gorm:"type:varchar(50);not null;default:'english';index"`
	LogoPlaceholder string     `json:"logo_placeholder" gorm:"type:varchar(16);default:''"`
	LogoURL         string     `json:"logo_url" gorm:"type:text;default:''"`
	Location        string     `json:"location" gorm:"type:varchar(255);default:''"`
	ApplyURL        string     `json:"apply_url" gorm:"type:text;default:''"`
	Deadline        *time.Time `json:"deadline,omitempty" gorm:"type:date"`
	IsActive        bool       `json:"is_active" gorm:"not null;default:true;index"`
	IsBookmarked    bool       `json:"is_bookmarked" gorm:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (Internship) TableName() string { return "internships" }

type InternshipBookmark struct {
	UserID       string    `json:"user_id" gorm:"type:uuid;primaryKey"`
	InternshipID string    `json:"internship_id" gorm:"type:uuid;primaryKey"`
	CreatedAt    time.Time `json:"created_at"`
}

func (InternshipBookmark) TableName() string { return "internship_bookmarks" }

type Review struct {
	ID              string    `json:"id" gorm:"type:uuid;primaryKey"`
	UserID          *string   `json:"user_id,omitempty" gorm:"type:uuid;index"`
	InternshipID    *string   `json:"internship_id,omitempty" gorm:"type:uuid;index"`
	Company         string    `json:"company" gorm:"type:varchar(255);not null"`
	Role            string    `json:"role" gorm:"type:varchar(255);not null"`
	Content         string    `json:"content" gorm:"type:text;not null"`
	Rating          int       `json:"rating" gorm:"not null;default:5"`
	LanguageTag     string    `json:"language_tag" gorm:"type:varchar(50);not null;default:'english';index"`
	LogoPlaceholder string    `json:"logo_placeholder" gorm:"type:varchar(16);default:''"`
	Author          string    `json:"author" gorm:"type:varchar(255);default:''"`
	Date            string    `json:"date" gorm:"type:varchar(20);default:''"`
	Status          string    `json:"status" gorm:"type:varchar(30);not null;default:'pending';index"`
	RejectReason    string    `json:"reject_reason,omitempty" gorm:"type:text;default:''"`
	IsBookmarked    bool      `json:"is_bookmarked" gorm:"-"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (Review) TableName() string { return "reviews" }

type ReviewBookmark struct {
	UserID    string    `json:"user_id" gorm:"type:uuid;primaryKey"`
	ReviewID  string    `json:"review_id" gorm:"type:uuid;primaryKey"`
	CreatedAt time.Time `json:"created_at"`
}

func (ReviewBookmark) TableName() string { return "review_bookmarks" }

type ListFilter struct {
	Query           string
	LanguageTag     string
	Sort            string // newest | oldest
	Status          string // for reviews
	IncludeInactive bool   // for admin internships
	Page            int
	Limit           int
}

type InternshipListResult struct {
	Items      []Internship `json:"items"`
	Page       int          `json:"page"`
	Limit      int          `json:"limit"`
	Total      int64        `json:"total"`
	TotalPages int          `json:"total_pages"`
}

type ReviewListResult struct {
	Items      []Review `json:"items"`
	Page       int      `json:"page"`
	Limit      int      `json:"limit"`
	Total      int64    `json:"total"`
	TotalPages int      `json:"total_pages"`
}
