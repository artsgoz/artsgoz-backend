package club

import "time"

type ClubActivity struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl"`
}

type ClubAchievement struct {
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl"`
}

type Club struct {
	ID             string            `json:"id" gorm:"type:uuid;primaryKey"`
	Slug           string            `json:"slug" gorm:"type:varchar(100);uniqueIndex;not null"`
	Name           string            `json:"name" gorm:"type:varchar(255);not null"`
	Category       string            `json:"category" gorm:"type:varchar(100);not null;default:'ทั่วไป';index"`
	Description    string            `json:"description" gorm:"type:text;default:''"`
	AboutText      string            `json:"about_text" gorm:"column:about_text;type:text;default:''"`
	ActivitiesText string            `json:"activities_text" gorm:"column:activities_text;type:text;default:''"`
	ImageURL       string            `json:"image_url" gorm:"column:image_url;type:text;default:''"`
	Instagram      string            `json:"instagram" gorm:"type:varchar(255);default:''"`
	Facebook       string            `json:"facebook" gorm:"type:text;default:''"`
	Tiktok         string            `json:"tiktok" gorm:"type:text;default:''"`
	Email          string            `json:"email" gorm:"type:varchar(255);default:''"`
	Phone          string            `json:"phone" gorm:"type:varchar(50);default:''"`
	Building       string            `json:"building" gorm:"type:varchar(255);default:''"`
	GalleryImages  []string          `json:"gallery_images" gorm:"column:gallery_images;type:jsonb;serializer:json;default:'[]'"`
	Activities     []ClubActivity    `json:"activities" gorm:"type:jsonb;serializer:json;default:'[]'"`
	Achievements   []ClubAchievement `json:"achievements" gorm:"type:jsonb;serializer:json;default:'[]'"`
	SortOrder      int               `json:"sort_order" gorm:"column:sort_order;not null;default:0"`
	IsActive       bool              `json:"is_active" gorm:"not null;default:true;index"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

func (Club) TableName() string { return "clubs" }

type ListFilter struct {
	Query           string
	Category        string
	IncludeInactive bool
	Page            int
	Limit           int
}

type ListResult struct {
	Items      []Club `json:"items"`
	Page       int    `json:"page"`
	Limit      int    `json:"limit"`
	Total      int64  `json:"total"`
	TotalPages int    `json:"total_pages"`
}
