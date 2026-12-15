package document

import "time"

type Document struct {
	ID           string    `json:"id" gorm:"type:uuid;primaryKey"`
	Name         string    `json:"name" gorm:"type:varchar(500);not null"`
	Details      string    `json:"details" gorm:"type:text;default:''"`
	Category     string    `json:"category" gorm:"type:varchar(100);not null;default:'others';index"`
	Status       string    `json:"status" gorm:"type:varchar(20);not null;default:'none'"`
	FileURL      string    `json:"file_url" gorm:"type:text;not null"`
	FileName     string    `json:"file_name" gorm:"type:varchar(255);default:''"`
	FileSize     int64     `json:"file_size" gorm:"not null;default:0"`
	IsActive     bool      `json:"is_active" gorm:"not null;default:true;index"`
	IsBookmarked bool      `json:"is_bookmarked" gorm:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Document) TableName() string { return "documents" }

type DocumentBookmark struct {
	UserID     string    `json:"user_id" gorm:"type:uuid;primaryKey"`
	DocumentID string    `json:"document_id" gorm:"type:uuid;primaryKey"`
	CreatedAt  time.Time `json:"created_at"`
}

func (DocumentBookmark) TableName() string { return "document_bookmarks" }

type ListFilter struct {
	Query           string
	Category        string
	IncludeInactive bool
	Page            int
	Limit           int
}

type ListResult struct {
	Items      []Document `json:"items"`
	Page       int        `json:"page"`
	Limit      int        `json:"limit"`
	Total      int64      `json:"total"`
	TotalPages int        `json:"total_pages"`
}
