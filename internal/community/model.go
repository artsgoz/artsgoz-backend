package community

import (
	"time"

	"gorm.io/gorm"
)

type FAQ struct {
	ID        string    `json:"id" gorm:"type:uuid;primaryKey"`
	Question  string    `json:"question" gorm:"type:text;not null"`
	Answer    string    `json:"answer" gorm:"type:text;not null"`
	Tags      []string  `json:"tags" gorm:"type:jsonb;serializer:json;default:'[]'"`
	SortOrder int       `json:"sortOrder" gorm:"column:sort_order;not null;default:0"`
	IsActive  bool      `json:"isActive" gorm:"column:is_active;not null;default:true"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

func (FAQ) TableName() string { return "faqs" }

type Contact struct {
	ID         string         `json:"id" gorm:"type:uuid;primaryKey"`
	UserID     *string        `json:"userId,omitempty" gorm:"column:user_id;type:uuid"`
	Name       string         `json:"name" gorm:"type:varchar(255);not null"`
	StudentID  string         `json:"studentId" gorm:"column:student_id;type:varchar(30);default:''"`
	Email      string         `json:"email" gorm:"type:varchar(255);not null"`
	Category   string         `json:"category" gorm:"type:varchar(100);not null"`
	Message    string         `json:"message" gorm:"type:text;not null"`
	Status     string         `json:"status" gorm:"type:varchar(30);not null;default:'pending'"`
	Reply      string         `json:"reply" gorm:"type:text;default:''"`
	AdminNote  string         `json:"adminNote" gorm:"column:admin_note;type:text;default:''"`
	HandledBy  *string        `json:"handledBy,omitempty" gorm:"column:handled_by;type:uuid"`
	ResolvedAt *time.Time     `json:"resolvedAt,omitempty" gorm:"column:resolved_at"`
	CreatedAt  time.Time      `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt  time.Time      `json:"updatedAt" gorm:"column:updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"column:deleted_at;index"`
}

func (Contact) TableName() string { return "contact_submissions" }

type Review struct {
	ID        string    `json:"id" gorm:"type:uuid;primaryKey"`
	Company   string    `json:"company" binding:"required"`
	Role      string    `json:"role" binding:"required"`
	Content   string    `json:"content" binding:"required"`
	Author    string    `json:"author"`
	Date      string    `json:"date"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Review) TableName() string { return "reviews" }

type UpsertFAQInput struct {
	Question  string   `json:"question"`
	Answer    string   `json:"answer"`
	Tags      []string `json:"tags"`
	SortOrder *int     `json:"sortOrder"`
	IsActive  *bool    `json:"isActive"`
}

type SubmitContactInput struct {
	UserID    *string `json:"-"`
	Name      string  `json:"name"`
	StudentID string  `json:"studentId"`
	Email     string  `json:"email"`
	Category  string  `json:"category"`
	Message   string  `json:"message"`
}

type UpdateContactInput struct {
	Status    string  `json:"status"`
	Reply     *string `json:"reply"`
	AdminNote *string `json:"adminNote"`
	HandledBy *string `json:"-"`
}

type ContactListFilter struct {
	Status   string
	Category string
	Query    string
	Page     int
	Limit    int
}

type ContactListResult struct {
	Items      []Contact `json:"items"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	Total      int64     `json:"total"`
	TotalPages int       `json:"total_pages"`
}
