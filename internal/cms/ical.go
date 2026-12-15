package cms

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	maxICalBodyBytes = 2 << 20 // 2 MiB safety cap
	icalHTTPTimeout  = 10 * time.Second
)

// ICalFetcher fetches raw RFC 5545 .ics text for a validated URL.
type ICalFetcher interface {
	Fetch(ctx context.Context, rawURL string) (string, error)
}

type HTTPICalFetcher struct {
	client *http.Client
}

func NewHTTPICalFetcher() *HTTPICalFetcher {
	return &HTTPICalFetcher{
		client: &http.Client{Timeout: icalHTTPTimeout},
	}
}

func (f *HTTPICalFetcher) Fetch(ctx context.Context, rawURL string) (string, error) {
	if err := validatePublicICalURL(rawURL); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("%w: invalid calendar URL", ErrValidation)
	}
	req.Header.Set("Accept", "text/calendar, text/plain")
	resp, err := f.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch ical feed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("ical feed returned status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxICalBodyBytes))
	if err != nil {
		return "", fmt.Errorf("read ical feed: %w", err)
	}
	return string(data), nil
}

// BuildGoogleCalendarICalURL turns either a public HTTPS .ics URL or a Google Calendar ID
// (e.g. "xxx@group.calendar.google.com") into an HTTPS .ics URL.
func BuildGoogleCalendarICalURL(calendarID string) (string, error) {
	trimmed := strings.TrimSpace(calendarID)
	if trimmed == "" {
		return "", fmt.Errorf("%w: calendarId is required when sync is enabled", ErrValidation)
	}
	if strings.HasPrefix(strings.ToLower(trimmed), "http://") || strings.HasPrefix(strings.ToLower(trimmed), "https://") {
		if err := validatePublicICalURL(trimmed); err != nil {
			return "", err
		}
		return trimmed, nil
	}
	if strings.ContainsAny(trimmed, " \t\r\n/\\?") {
		return "", fmt.Errorf("%w: invalid Google Calendar ID", ErrValidation)
	}
	escapedID := strings.ReplaceAll(url.PathEscape(trimmed), "@", "%40")
	return fmt.Sprintf("https://calendar.google.com/calendar/ical/%s/public/basic.ics", escapedID), nil
}

func validatePublicICalURL(rawURL string) error {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("%w: calendar feed URL must use https", ErrValidation)
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return fmt.Errorf("%w: private or local calendar host is not allowed", ErrValidation)
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return fmt.Errorf("%w: private IP calendar host is not allowed", ErrValidation)
		}
	}
	return nil
}

type parsedICalEvent struct {
	UID       string
	Title     string
	Location  string
	EventDate time.Time
	StartTime string
	EndTime   string
}

var bangkokLoc = time.FixedZone("Asia/Bangkok", 7*3600)

// ParseICalEvents parses RFC 5545 VEVENT entries into CalendarEvent candidates.
func ParseICalEvents(raw string) []parsedICalEvent {
	// Unfold RFC 5545 continuation lines (CRLF/LF followed by space or tab).
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	unfolded := make([]string, 0, len(lines))
	for _, line := range lines {
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && len(unfolded) > 0 {
			unfolded[len(unfolded)-1] += line[1:]
		} else {
			unfolded = append(unfolded, line)
		}
	}

	var out []parsedICalEvent
	var inEvent bool
	var uid, summary, location, dtStart, dtEnd string

	flush := func() {
		summary = strings.TrimSpace(unescapeICalText(summary))
		if summary == "" || dtStart == "" {
			return
		}
		evDate, startTime, ok := parseICalDateTime(dtStart)
		if !ok {
			return
		}
		_, endTime, _ := parseICalDateTime(dtEnd)
		uidVal := strings.TrimSpace(uid)
		if uidVal == "" {
			uidVal = fmt.Sprintf("ical-%s-%s", evDate.Format("20060102"), summary)
		}
		out = append(out, parsedICalEvent{
			UID:       uidVal,
			Title:     summary,
			Location:  strings.TrimSpace(unescapeICalText(location)),
			EventDate: evDate,
			StartTime: startTime,
			EndTime:   endTime,
		})
	}

	for _, line := range unfolded {
		trimmed := strings.TrimSpace(line)
		switch trimmed {
		case "BEGIN:VEVENT":
			inEvent = true
			uid, summary, location, dtStart, dtEnd = "", "", "", "", ""
			continue
		case "END:VEVENT":
			if inEvent {
				flush()
			}
			inEvent = false
			continue
		}
		if !inEvent {
			continue
		}
		colon := strings.IndexByte(line, ':')
		if colon <= 0 {
			continue
		}
		keyPart := strings.ToUpper(line[:colon])
		val := line[colon+1:]
		if semi := strings.IndexByte(keyPart, ';'); semi > 0 {
			keyPart = keyPart[:semi]
		}
		switch keyPart {
		case "UID":
			uid = val
		case "SUMMARY":
			summary = val
		case "LOCATION":
			location = val
		case "DTSTART":
			dtStart = strings.TrimSpace(val)
		case "DTEND":
			dtEnd = strings.TrimSpace(val)
		}
	}
	return out
}

func parseICalDateTime(raw string) (time.Time, string, bool) {
	v := strings.TrimSpace(raw)
	if len(v) == 8 {
		t, err := time.Parse("20060102", v)
		if err != nil {
			return time.Time{}, "", false
		}
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), "", true
	}
	if strings.HasSuffix(v, "Z") {
		t, err := time.Parse("20060102T150405Z", v)
		if err != nil {
			return time.Time{}, "", false
		}
		local := t.In(bangkokLoc)
		return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC), local.Format("15:04"), true
	}
	if len(v) >= 15 {
		t, err := time.Parse("20060102T150405", v[:15])
		if err != nil {
			return time.Time{}, "", false
		}
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), t.Format("15:04"), true
	}
	return time.Time{}, "", false
}

func unescapeICalText(s string) string {
	r := strings.NewReplacer(`\,`, ",", `\;`, ";", `\n`, " ", `\N`, " ", `\\`, `\`)
	return r.Replace(s)
}
