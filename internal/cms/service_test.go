package cms_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/cms"
)

type stubRepo struct {
	banners map[string]cms.Banner
	events  map[string]cms.CalendarEventRecord
	configs map[string]cms.SiteConfig
}

func newStubRepo() *stubRepo {
	return &stubRepo{
		banners: map[string]cms.Banner{},
		events:  map[string]cms.CalendarEventRecord{},
		configs: map[string]cms.SiteConfig{},
	}
}

func (r *stubRepo) ListBanners(_ context.Context, includeInactive bool) ([]cms.Banner, error) {
	out := []cms.Banner{}
	for _, b := range r.banners {
		if !includeInactive && !b.IsActive {
			continue
		}
		out = append(out, b)
	}
	return out, nil
}

func (r *stubRepo) FindBannerByID(_ context.Context, id string) (*cms.Banner, error) {
	b, ok := r.banners[id]
	if !ok {
		return nil, nil
	}
	return &b, nil
}

func (r *stubRepo) CreateBanner(_ context.Context, b *cms.Banner) error {
	r.banners[b.ID] = *b
	return nil
}

func (r *stubRepo) UpdateBanner(_ context.Context, b *cms.Banner) error {
	r.banners[b.ID] = *b
	return nil
}

func (r *stubRepo) DeleteBanner(_ context.Context, id string) error {
	if _, ok := r.banners[id]; !ok {
		return cms.ErrNotFound
	}
	delete(r.banners, id)
	return nil
}

func (r *stubRepo) ListEvents(_ context.Context, filter cms.EventFilter) ([]cms.CalendarEventRecord, error) {
	out := []cms.CalendarEventRecord{}
	for _, ev := range r.events {
		if !filter.IncludeInactive && !ev.IsActive {
			continue
		}
		if filter.Tag != "" && filter.Tag != "all" && ev.Tag != filter.Tag {
			continue
		}
		out = append(out, ev)
	}
	return out, nil
}

func (r *stubRepo) FindEventByID(_ context.Context, id string) (*cms.CalendarEventRecord, error) {
	ev, ok := r.events[id]
	if !ok {
		return nil, nil
	}
	return &ev, nil
}

func (r *stubRepo) CreateEvent(_ context.Context, ev *cms.CalendarEventRecord) error {
	r.events[ev.ID] = *ev
	return nil
}

func (r *stubRepo) UpdateEvent(_ context.Context, ev *cms.CalendarEventRecord) error {
	r.events[ev.ID] = *ev
	return nil
}

func (r *stubRepo) DeleteEvent(_ context.Context, id string) error {
	if _, ok := r.events[id]; !ok {
		return cms.ErrNotFound
	}
	delete(r.events, id)
	return nil
}

func (r *stubRepo) UpsertExternalEvents(_ context.Context, events []cms.CalendarEventRecord) error {
	for _, ev := range events {
		if ev.ExternalID == nil || *ev.ExternalID == "" {
			continue
		}
		matchedID := ""
		for id, cur := range r.events {
			if cur.ExternalID != nil && *cur.ExternalID == *ev.ExternalID {
				matchedID = id
				break
			}
		}
		if matchedID != "" {
			ev.ID = matchedID
		}
		r.events[ev.ID] = ev
	}
	return nil
}

func (r *stubRepo) GetConfig(_ context.Context, key string) (*cms.SiteConfig, error) {
	cfg, ok := r.configs[key]
	if !ok {
		return nil, nil
	}
	return &cfg, nil
}

func (r *stubRepo) SaveConfig(_ context.Context, key string, value json.RawMessage, updatedBy *string) error {
	r.configs[key] = cms.SiteConfig{Key: key, Value: value, UpdatedBy: updatedBy}
	return nil
}

type stubFetcher struct {
	payload string
	err     error
	lastURL string
}

func (f *stubFetcher) Fetch(_ context.Context, rawURL string) (string, error) {
	f.lastURL = rawURL
	if f.err != nil {
		return "", f.err
	}
	return f.payload, nil
}

func TestCMSService_BannersEventsICalSyncAndAbout(t *testing.T) {
	repo := newStubRepo()
	sampleICS := "BEGIN:VCALENDAR\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:evt-100@google.com\r\n" +
		"SUMMARY:งานปฐมนิเทศนิสิตใหม่\\, คณะอักษรฯ\r\n" +
		"LOCATION:หอประชุมจุฬาฯ\r\n" +
		"DTSTART:20260801T020000Z\r\n" +
		"DTEND:20260801T050000Z\r\n" +
		"END:VEVENT\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:evt-101@google.com\r\n" +
		"SUMMARY:วันปิดรับสมัครชมรม\r\n" +
		"DTSTART;VALUE=DATE:20260815\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"

	fetcher := &stubFetcher{payload: sampleICS}
	svc := cms.NewService(repo, fetcher)
	ctx := context.Background()

	// 1. Banners validation + partial update
	if _, err := svc.CreateBanner(ctx, cms.CreateBannerInput{Title: "Bad", LinkURL: "javascript:alert(1)"}); !errors.Is(err, cms.ErrValidation) {
		t.Fatalf("expected ErrValidation for javascript linkUrl, got %v", err)
	}
	banner, err := svc.CreateBanner(ctx, cms.CreateBannerInput{
		Title:           "Welcome Arts",
		DesktopImageURL: "https://example.com/banner.jpg",
		LinkURL:         "/student-services",
		Order:           1,
	})
	if err != nil {
		t.Fatalf("CreateBanner: %v", err)
	}
	inactive := false
	updatedBanner, err := svc.UpdateBanner(ctx, banner.ID, cms.UpdateBannerInput{IsActive: &inactive})
	if err != nil || updatedBanner.Title != "Welcome Arts" || updatedBanner.IsActive {
		t.Fatalf("partial UpdateBanner failed: got=%#v err=%v", updatedBanner, err)
	}
	pubBanners, _ := svc.ListBanners(ctx, false)
	if len(pubBanners) != 0 {
		t.Fatalf("expected 0 active banners, got %d", len(pubBanners))
	}

	// 2. Manual Event + invalid date/tag checks
	if _, err := svc.CreateEvent(ctx, cms.CreateEventInput{Title: "Bad Date", Date: "not-a-date"}); !errors.Is(err, cms.ErrValidation) {
		t.Fatalf("expected ErrValidation for bad date, got %v", err)
	}
	ev, err := svc.CreateEvent(ctx, cms.CreateEventInput{
		Title:     "เปิดลงทะเบียน",
		Date:      "2026-08-10",
		StartTime: "09:00",
		Tag:       "academic",
	})
	if err != nil || ev.Date != "2026-08-10" || ev.Source != "manual" {
		t.Fatalf("CreateEvent got=%#v err=%v", ev, err)
	}

	// 3. Google Calendar iCal Sync (SSRF guard + idempotent upsert)
	if _, _, err := svc.SyncGoogleCalendar(ctx, cms.SyncGoogleCalendarInput{
		CalendarID: "https://127.0.0.1/evil.ics",
		Enabled:    true,
	}, ""); !errors.Is(err, cms.ErrValidation) {
		t.Fatalf("expected ErrValidation for loopback SSRF URL, got %v", err)
	}

	syncCfg, count, err := svc.SyncGoogleCalendar(ctx, cms.SyncGoogleCalendarInput{
		CalendarID: "artsgoz@group.calendar.google.com",
		Enabled:    true,
	}, "")
	if err != nil || count != 2 || syncCfg.LastSyncedAt == nil {
		t.Fatalf("SyncGoogleCalendar got cfg=%#v count=%d err=%v", syncCfg, count, err)
	}
	if fetcher.lastURL != "https://calendar.google.com/calendar/ical/artsgoz%40group.calendar.google.com/public/basic.ics" {
		t.Fatalf("unexpected fetched URL: %s", fetcher.lastURL)
	}
	// Sync again -> idempotent upsert, still 3 total events (1 manual + 2 google)
	_, _, err = svc.SyncGoogleCalendar(ctx, cms.SyncGoogleCalendarInput{
		CalendarID: "artsgoz@group.calendar.google.com",
		Enabled:    true,
	}, "")
	if err != nil {
		t.Fatalf("2nd SyncGoogleCalendar: %v", err)
	}
	allEvents, _ := svc.ListEvents(ctx, cms.EventFilter{IncludeInactive: true})
	if len(allEvents) != 3 {
		t.Fatalf("expected 3 events after idempotent sync, got %d", len(allEvents))
	}
	// Verify UTC -> Asia/Bangkok time conversion (02:00Z -> 09:00, 05:00Z -> 12:00)
	foundConverted := false
	for _, e := range allEvents {
		if e.Source == "google_calendar" && e.Date == "2026-08-01" && e.StartTime == "09:00" && e.EndTime == "12:00" {
			foundConverted = true
		}
	}
	if !foundConverted {
		t.Fatalf("expected UTC->Asia/Bangkok converted event (09:00-12:00), got %#v", allEvents)
	}

	// 4. About GOZ Config
	if _, err := svc.SaveAboutConfig(ctx, cms.AboutConfig{
		Title:                "ก.อศ.",
		DisbursementImageURL: "javascript:alert(1)",
	}, ""); !errors.Is(err, cms.ErrValidation) {
		t.Fatalf("expected ErrValidation for unsafe disbursementImageUrl, got %v", err)
	}
	savedAbout, err := svc.SaveAboutConfig(ctx, cms.AboutConfig{
		AcademicYear: "2569",
		Title:        "ก.อศ. 2569",
		VisionPoints: []string{"  โปร่งใส  ", ""},
		Downloads: []cms.AboutDownloadItem{
			{Name: "คู่มือ", Format: "PDF", URL: "https://example.com/guide.pdf"},
		},
	}, "")
	if err != nil || len(savedAbout.VisionPoints) != 1 || savedAbout.Downloads[0].ID != "dl-1" {
		t.Fatalf("SaveAboutConfig got=%#v err=%v", savedAbout, err)
	}
	loadedAbout, err := svc.GetAboutConfig(ctx)
	if err != nil || loadedAbout.Title != "ก.อศ. 2569" {
		t.Fatalf("GetAboutConfig got=%#v err=%v", loadedAbout, err)
	}
}
