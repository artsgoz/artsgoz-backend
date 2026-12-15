package cms

import (
	"encoding/json"
	"time"
)

type Banner struct {
	ID              string    `json:"id" gorm:"type:uuid;primaryKey"`
	Title           string    `json:"title" gorm:"type:varchar(255);not null"`
	Subtitle        string    `json:"subtitle" gorm:"type:varchar(255);not null;default:''"`
	Description     string    `json:"description" gorm:"type:text;not null;default:''"`
	Tag             string    `json:"tag" gorm:"type:varchar(100);not null;default:''"`
	CTALabel        string    `json:"ctaLabel" gorm:"column:cta_label;type:varchar(120);not null;default:''"`
	DesktopImageURL string    `json:"desktopImageUrl" gorm:"column:desktop_image_url;type:text;not null;default:''"`
	MobileImageURL  string    `json:"mobileImageUrl" gorm:"column:mobile_image_url;type:text;not null;default:''"`
	LinkURL         string    `json:"linkUrl" gorm:"column:link_url;type:text;not null;default:''"`
	Order           int       `json:"order" gorm:"column:sort_order;not null;default:0"`
	IsActive        bool      `json:"isActive" gorm:"column:is_active;not null;default:true;index"`
	CreatedAt       time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt       time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

func (Banner) TableName() string { return "home_banners" }

type CalendarEventRecord struct {
	ID         string    `gorm:"type:uuid;primaryKey"`
	Title      string    `gorm:"type:varchar(255);not null"`
	TitleEn    string    `gorm:"column:title_en;type:varchar(255);not null;default:''"`
	EventDate  time.Time `gorm:"column:event_date;type:date;not null"`
	StartTime  string    `gorm:"column:start_time;type:varchar(16);not null;default:''"`
	EndTime    string    `gorm:"column:end_time;type:varchar(16);not null;default:''"`
	Location   string    `gorm:"type:varchar(255);not null;default:''"`
	Tag        string    `gorm:"type:varchar(32);not null;default:'activity'"`
	Source     string    `gorm:"type:varchar(32);not null;default:'manual'"`
	ExternalID *string   `gorm:"column:external_id;type:varchar(255)"`
	IsActive   bool      `gorm:"column:is_active;not null;default:true"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

func (CalendarEventRecord) TableName() string { return "calendar_events" }

type CalendarEvent struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	TitleEn   string    `json:"titleEn"`
	Date      string    `json:"date"` // YYYY-MM-DD
	StartTime string    `json:"startTime"`
	EndTime   string    `json:"endTime"`
	Location  string    `json:"location"`
	Tag       string    `json:"tag"`    // important | activity | academic | meeting
	Source    string    `json:"source"` // manual | google_calendar
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (r CalendarEventRecord) ToDTO() CalendarEvent {
	return CalendarEvent{
		ID:        r.ID,
		Title:     r.Title,
		TitleEn:   r.TitleEn,
		Date:      r.EventDate.Format("2006-01-02"),
		StartTime: r.StartTime,
		EndTime:   r.EndTime,
		Location:  r.Location,
		Tag:       r.Tag,
		Source:    r.Source,
		IsActive:  r.IsActive,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

type SiteConfig struct {
	Key       string          `gorm:"type:varchar(100);primaryKey"`
	Value     json.RawMessage `gorm:"type:jsonb;not null;default:'{}'"`
	UpdatedBy *string         `gorm:"column:updated_by;type:uuid"`
	UpdatedAt time.Time       `gorm:"column:updated_at"`
}

func (SiteConfig) TableName() string { return "site_configs" }

type GoogleCalendarSyncConfig struct {
	CalendarID   string  `json:"calendarId"`
	Enabled      bool    `json:"enabled"`
	LastSyncedAt *string `json:"lastSyncedAt"`
}

type AboutDownloadItem struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Desc   string `json:"desc"`
	Format string `json:"format"`
	URL    string `json:"url"`
}

type AboutConfig struct {
	AcademicYear         string              `json:"academicYear"`
	Title                string              `json:"title"`
	Description          string              `json:"description"`
	VisionPoints         []string            `json:"visionPoints"`
	PolicyPoints         []string            `json:"policyPoints"`
	DisbursementImageURL string              `json:"disbursementImageUrl"`
	Downloads            []AboutDownloadItem `json:"downloads"`
}

type EventFilter struct {
	From            string
	To              string
	Tag             string
	IncludeInactive bool
}
