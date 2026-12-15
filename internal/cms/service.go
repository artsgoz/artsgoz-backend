package cms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/google/uuid"
)

const (
	ConfigKeyAboutGOZ           = "about_goz"
	ConfigKeyGoogleCalendarSync = "google_calendar_sync"
)

var (
	ErrNotFound   = errors.New("record not found")
	ErrValidation = errors.New("validation failed")
)

var validEventTags = map[string]bool{
	"important": true,
	"activity":  true,
	"academic":  true,
	"meeting":   true,
}

type CreateBannerInput struct {
	Title           string `json:"title"`
	Subtitle        string `json:"subtitle"`
	Description     string `json:"description"`
	Tag             string `json:"tag"`
	CTALabel        string `json:"ctaLabel"`
	DesktopImageURL string `json:"desktopImageUrl"`
	MobileImageURL  string `json:"mobileImageUrl"`
	LinkURL         string `json:"linkUrl"`
	Order           int    `json:"order"`
	IsActive        *bool  `json:"isActive"`
}

type UpdateBannerInput struct {
	Title           *string `json:"title"`
	Subtitle        *string `json:"subtitle"`
	Description     *string `json:"description"`
	Tag             *string `json:"tag"`
	CTALabel        *string `json:"ctaLabel"`
	DesktopImageURL *string `json:"desktopImageUrl"`
	MobileImageURL  *string `json:"mobileImageUrl"`
	LinkURL         *string `json:"linkUrl"`
	Order           *int    `json:"order"`
	IsActive        *bool   `json:"isActive"`
}

type CreateEventInput struct {
	Title     string `json:"title"`
	TitleEn   string `json:"titleEn"`
	Date      string `json:"date"` // YYYY-MM-DD
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Location  string `json:"location"`
	Tag       string `json:"tag"`
	Source    string `json:"source"`
	IsActive  *bool  `json:"isActive"`
}

type UpdateEventInput struct {
	Title     *string `json:"title"`
	TitleEn   *string `json:"titleEn"`
	Date      *string `json:"date"`
	StartTime *string `json:"startTime"`
	EndTime   *string `json:"endTime"`
	Location  *string `json:"location"`
	Tag       *string `json:"tag"`
	IsActive  *bool   `json:"isActive"`
}

type SyncGoogleCalendarInput struct {
	CalendarID string `json:"calendarId"`
	Enabled    bool   `json:"enabled"`
}

type Service struct {
	repo    Repository
	fetcher ICalFetcher
}

func NewService(repo Repository, fetcher ...ICalFetcher) *Service {
	var f ICalFetcher = NewHTTPICalFetcher()
	if len(fetcher) > 0 && fetcher[0] != nil {
		f = fetcher[0]
	}
	return &Service{repo: repo, fetcher: f}
}

// ── Banners ──────────────────────────────────────────────────────────────────

func (s *Service) ListBanners(ctx context.Context, includeInactive bool) ([]Banner, error) {
	items, err := s.repo.ListBanners(ctx, includeInactive)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []Banner{}, nil
	}
	return items, nil
}

func (s *Service) CreateBanner(ctx context.Context, input CreateBannerInput) (*Banner, error) {
	b := &Banner{
		ID:              uuid.NewString(),
		Title:           strings.TrimSpace(input.Title),
		Subtitle:        strings.TrimSpace(input.Subtitle),
		Description:     strings.TrimSpace(input.Description),
		Tag:             strings.TrimSpace(input.Tag),
		CTALabel:        strings.TrimSpace(input.CTALabel),
		DesktopImageURL: strings.TrimSpace(input.DesktopImageURL),
		MobileImageURL:  strings.TrimSpace(input.MobileImageURL),
		LinkURL:         strings.TrimSpace(input.LinkURL),
		Order:           input.Order,
		IsActive:        true,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}
	if input.IsActive != nil {
		b.IsActive = *input.IsActive
	}
	if err := validateBanner(b); err != nil {
		return nil, err
	}
	if err := s.repo.CreateBanner(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *Service) UpdateBanner(ctx context.Context, id string, input UpdateBannerInput) (*Banner, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid banner ID", ErrValidation)
	}
	existing, err := s.repo.FindBannerByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}
	if input.Title != nil {
		existing.Title = strings.TrimSpace(*input.Title)
	}
	if input.Subtitle != nil {
		existing.Subtitle = strings.TrimSpace(*input.Subtitle)
	}
	if input.Description != nil {
		existing.Description = strings.TrimSpace(*input.Description)
	}
	if input.Tag != nil {
		existing.Tag = strings.TrimSpace(*input.Tag)
	}
	if input.CTALabel != nil {
		existing.CTALabel = strings.TrimSpace(*input.CTALabel)
	}
	if input.DesktopImageURL != nil {
		existing.DesktopImageURL = strings.TrimSpace(*input.DesktopImageURL)
	}
	if input.MobileImageURL != nil {
		existing.MobileImageURL = strings.TrimSpace(*input.MobileImageURL)
	}
	if input.LinkURL != nil {
		existing.LinkURL = strings.TrimSpace(*input.LinkURL)
	}
	if input.Order != nil {
		existing.Order = *input.Order
	}
	if input.IsActive != nil {
		existing.IsActive = *input.IsActive
	}
	if err := validateBanner(existing); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateBanner(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteBanner(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: invalid banner ID", ErrValidation)
	}
	return s.repo.DeleteBanner(ctx, id)
}

func validateBanner(b *Banner) error {
	if b.Title == "" {
		return fmt.Errorf("%w: title is required", ErrValidation)
	}
	for field, check := range map[string]struct {
		val string
		max int
	}{
		"title":       {b.Title, 255},
		"subtitle":    {b.Subtitle, 255},
		"description": {b.Description, 2000},
		"tag":         {b.Tag, 100},
		"ctaLabel":    {b.CTALabel, 120},
	} {
		if err := server.ValidateMaxLen(field, check.val, check.max, ErrValidation); err != nil {
			return err
		}
	}
	if b.DesktopImageURL != "" && !server.IsSafeHTTPURL(b.DesktopImageURL) {
		return fmt.Errorf("%w: desktopImageUrl must be a valid http or https URL", ErrValidation)
	}
	if b.MobileImageURL != "" && !server.IsSafeHTTPURL(b.MobileImageURL) {
		return fmt.Errorf("%w: mobileImageUrl must be a valid http or https URL", ErrValidation)
	}
	if b.LinkURL != "" && !isSafeLinkURL(b.LinkURL) {
		return fmt.Errorf("%w: linkUrl must be a relative path or http/https URL", ErrValidation)
	}
	return nil
}

// ── Calendar Events & Google Calendar iCal Sync ──────────────────────────────

func (s *Service) ListEvents(ctx context.Context, filter EventFilter) ([]CalendarEvent, error) {
	if filter.From != "" {
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(filter.From)); err != nil {
			return nil, fmt.Errorf("%w: from must be YYYY-MM-DD", ErrValidation)
		}
	}
	if filter.To != "" {
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(filter.To)); err != nil {
			return nil, fmt.Errorf("%w: to must be YYYY-MM-DD", ErrValidation)
		}
	}
	rows, err := s.repo.ListEvents(ctx, filter)
	if err != nil {
		return nil, err
	}
	out := make([]CalendarEvent, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.ToDTO())
	}
	return out, nil
}

func (s *Service) CreateEvent(ctx context.Context, input CreateEventInput) (*CalendarEvent, error) {
	evDate, err := parseEventDate(input.Date)
	if err != nil {
		return nil, err
	}
	tag := normalizeEventTag(input.Tag)
	if tag == "" {
		return nil, fmt.Errorf("%w: invalid tag; allowed: important, activity, academic, meeting", ErrValidation)
	}
	source := strings.ToLower(strings.TrimSpace(input.Source))
	if source != "google_calendar" {
		source = "manual"
	}
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	now := time.Now().UTC()
	rec := &CalendarEventRecord{
		ID:        uuid.NewString(),
		Title:     strings.TrimSpace(input.Title),
		TitleEn:   strings.TrimSpace(input.TitleEn),
		EventDate: evDate,
		StartTime: strings.TrimSpace(input.StartTime),
		EndTime:   strings.TrimSpace(input.EndTime),
		Location:  strings.TrimSpace(input.Location),
		Tag:       tag,
		Source:    source,
		IsActive:  isActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := validateEventRecord(rec); err != nil {
		return nil, err
	}
	if err := s.repo.CreateEvent(ctx, rec); err != nil {
		return nil, err
	}
	dto := rec.ToDTO()
	return &dto, nil
}

func (s *Service) UpdateEvent(ctx context.Context, id string, input UpdateEventInput) (*CalendarEvent, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid event ID", ErrValidation)
	}
	existing, err := s.repo.FindEventByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}
	if input.Title != nil {
		existing.Title = strings.TrimSpace(*input.Title)
	}
	if input.TitleEn != nil {
		existing.TitleEn = strings.TrimSpace(*input.TitleEn)
	}
	if input.Date != nil {
		evDate, err := parseEventDate(*input.Date)
		if err != nil {
			return nil, err
		}
		existing.EventDate = evDate
	}
	if input.StartTime != nil {
		existing.StartTime = strings.TrimSpace(*input.StartTime)
	}
	if input.EndTime != nil {
		existing.EndTime = strings.TrimSpace(*input.EndTime)
	}
	if input.Location != nil {
		existing.Location = strings.TrimSpace(*input.Location)
	}
	if input.Tag != nil {
		tag := normalizeEventTag(*input.Tag)
		if tag == "" {
			return nil, fmt.Errorf("%w: invalid tag; allowed: important, activity, academic, meeting", ErrValidation)
		}
		existing.Tag = tag
	}
	if input.IsActive != nil {
		existing.IsActive = *input.IsActive
	}
	if err := validateEventRecord(existing); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateEvent(ctx, existing); err != nil {
		return nil, err
	}
	dto := existing.ToDTO()
	return &dto, nil
}

func (s *Service) DeleteEvent(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: invalid event ID", ErrValidation)
	}
	return s.repo.DeleteEvent(ctx, id)
}

func (s *Service) GetGoogleCalendarSyncConfig(ctx context.Context) (*GoogleCalendarSyncConfig, error) {
	cfg := &GoogleCalendarSyncConfig{CalendarID: "", Enabled: false, LastSyncedAt: nil}
	row, err := s.repo.GetConfig(ctx, ConfigKeyGoogleCalendarSync)
	if err != nil {
		return nil, err
	}
	if row != nil && len(row.Value) > 0 {
		_ = json.Unmarshal(row.Value, cfg)
	}
	return cfg, nil
}

func (s *Service) SyncGoogleCalendar(ctx context.Context, input SyncGoogleCalendarInput, actorID string) (*GoogleCalendarSyncConfig, int, error) {
	calendarID := strings.TrimSpace(input.CalendarID)
	if err := server.ValidateMaxLen("calendarId", calendarID, 500, ErrValidation); err != nil {
		return nil, 0, err
	}
	existing, err := s.GetGoogleCalendarSyncConfig(ctx)
	if err != nil {
		return nil, 0, err
	}
	cfg := &GoogleCalendarSyncConfig{
		CalendarID:   calendarID,
		Enabled:      input.Enabled,
		LastSyncedAt: existing.LastSyncedAt,
	}

	syncedCount := 0
	if input.Enabled && calendarID != "" {
		feedURL, err := BuildGoogleCalendarICalURL(calendarID)
		if err != nil {
			return nil, 0, err
		}
		rawICS, err := s.fetcher.Fetch(ctx, feedURL)
		if err != nil {
			return nil, 0, err
		}
		parsed := ParseICalEvents(rawICS)
		now := time.Now().UTC()
		records := make([]CalendarEventRecord, 0, len(parsed))
		for _, item := range parsed {
			extID := server.TruncateRunes(item.UID, 250)
			records = append(records, CalendarEventRecord{
				ID:         uuid.NewString(),
				Title:      server.TruncateRunes(item.Title, 255),
				TitleEn:    server.TruncateRunes(item.Title, 255),
				EventDate:  item.EventDate,
				StartTime:  server.TruncateRunes(item.StartTime, 16),
				EndTime:    server.TruncateRunes(item.EndTime, 16),
				Location:   server.TruncateRunes(item.Location, 255),
				Tag:        "activity",
				Source:     "google_calendar",
				ExternalID: &extID,
				IsActive:   true,
				CreatedAt:  now,
				UpdatedAt:  now,
			})
		}
		if err := s.repo.UpsertExternalEvents(ctx, records); err != nil {
			return nil, 0, err
		}
		syncedCount = len(records)
		ts := now.Format(time.RFC3339)
		cfg.LastSyncedAt = &ts
	}

	rawJSON, err := json.Marshal(cfg)
	if err != nil {
		return nil, 0, err
	}
	if err := s.repo.SaveConfig(ctx, ConfigKeyGoogleCalendarSync, rawJSON, parseOptionalUUID(actorID)); err != nil {
		return nil, 0, err
	}
	return cfg, syncedCount, nil
}

// ── About GOZ Config ─────────────────────────────────────────────────────────

func defaultAboutConfig() *AboutConfig {
	return &AboutConfig{
		AcademicYear: "2569",
		Title:        "คณะกรรมการนิสิตคณะอักษรศาสตร์ (ก.อศ.)",
		Description:  "",
		VisionPoints: []string{},
		PolicyPoints: []string{},
		Downloads:    []AboutDownloadItem{},
	}
}

func (s *Service) GetAboutConfig(ctx context.Context) (*AboutConfig, error) {
	cfg := defaultAboutConfig()
	row, err := s.repo.GetConfig(ctx, ConfigKeyAboutGOZ)
	if err != nil {
		return nil, err
	}
	if row != nil && len(row.Value) > 0 {
		if err := json.Unmarshal(row.Value, cfg); err != nil {
			return nil, err
		}
	}
	if cfg.VisionPoints == nil {
		cfg.VisionPoints = []string{}
	}
	if cfg.PolicyPoints == nil {
		cfg.PolicyPoints = []string{}
	}
	if cfg.Downloads == nil {
		cfg.Downloads = []AboutDownloadItem{}
	}
	return cfg, nil
}

func (s *Service) SaveAboutConfig(ctx context.Context, input AboutConfig, actorID string) (*AboutConfig, error) {
	input.AcademicYear = strings.TrimSpace(input.AcademicYear)
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.DisbursementImageURL = strings.TrimSpace(input.DisbursementImageURL)

	if input.Title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrValidation)
	}
	if err := server.ValidateMaxLen("academicYear", input.AcademicYear, 32, ErrValidation); err != nil {
		return nil, err
	}
	if err := server.ValidateMaxLen("title", input.Title, 255, ErrValidation); err != nil {
		return nil, err
	}
	if err := server.ValidateMaxLen("description", input.Description, 4000, ErrValidation); err != nil {
		return nil, err
	}
	if input.DisbursementImageURL != "" && !server.IsSafeHTTPURL(input.DisbursementImageURL) {
		return nil, fmt.Errorf("%w: disbursementImageUrl must be a valid http or https URL", ErrValidation)
	}

	vision := make([]string, 0, len(input.VisionPoints))
	for _, p := range input.VisionPoints {
		if t := strings.TrimSpace(p); t != "" {
			vision = append(vision, t)
		}
	}
	policy := make([]string, 0, len(input.PolicyPoints))
	for _, p := range input.PolicyPoints {
		if t := strings.TrimSpace(p); t != "" {
			policy = append(policy, t)
		}
	}
	downloads := make([]AboutDownloadItem, 0, len(input.Downloads))
	for i, d := range input.Downloads {
		d.ID = strings.TrimSpace(d.ID)
		if d.ID == "" {
			d.ID = fmt.Sprintf("dl-%d", i+1)
		}
		d.Name = strings.TrimSpace(d.Name)
		d.Desc = strings.TrimSpace(d.Desc)
		d.Format = strings.TrimSpace(d.Format)
		d.URL = strings.TrimSpace(d.URL)
		if d.URL != "" && !isSafeLinkURL(d.URL) {
			return nil, fmt.Errorf("%w: download url must be a relative path or http/https URL", ErrValidation)
		}
		if d.Name != "" || d.URL != "" {
			downloads = append(downloads, d)
		}
	}
	input.VisionPoints = vision
	input.PolicyPoints = policy
	input.Downloads = downloads

	rawJSON, err := json.Marshal(&input)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SaveConfig(ctx, ConfigKeyAboutGOZ, rawJSON, parseOptionalUUID(actorID)); err != nil {
		return nil, err
	}
	return &input, nil
}

// ── Validation helpers ───────────────────────────────────────────────────────

func parseEventDate(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, fmt.Errorf("%w: date is required (YYYY-MM-DD)", ErrValidation)
	}
	if len(trimmed) > 10 {
		trimmed = trimmed[:10]
	}
	t, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: date must be YYYY-MM-DD", ErrValidation)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
}

func normalizeEventTag(raw string) string {
	t := strings.ToLower(strings.TrimSpace(raw))
	if t == "" {
		return "activity"
	}
	if validEventTags[t] {
		return t
	}
	return ""
}

func validateEventRecord(rec *CalendarEventRecord) error {
	if rec.Title == "" {
		return fmt.Errorf("%w: title is required", ErrValidation)
	}
	for field, check := range map[string]struct {
		val string
		max int
	}{
		"title":     {rec.Title, 255},
		"titleEn":   {rec.TitleEn, 255},
		"startTime": {rec.StartTime, 16},
		"endTime":   {rec.EndTime, 16},
		"location":  {rec.Location, 255},
	} {
		if err := server.ValidateMaxLen(field, check.val, check.max, ErrValidation); err != nil {
			return err
		}
	}
	return nil
}

func isSafeLinkURL(raw string) bool {
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		return true
	}
	return server.IsSafeHTTPURL(raw)
}

func parseOptionalUUID(raw string) *string {
	trimmed := strings.TrimSpace(raw)
	if _, err := uuid.Parse(trimmed); err != nil {
		return nil
	}
	return &trimmed
}
