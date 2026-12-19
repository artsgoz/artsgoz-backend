package server

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

// IsSafeHTTPURL returns true if raw is a well-formed http or https URL with a non-empty host.
func IsSafeHTTPURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// ValidateMaxLen checks that val does not exceed max UTF-8 runes, wrapping baseErr on failure.
func ValidateMaxLen(field, val string, max int, baseErr error) error {
	if utf8.RuneCountInString(val) > max {
		return fmt.Errorf("%w: %s must be at most %d characters", baseErr, field, max)
	}
	return nil
}

// TruncateRunes trims val and truncates it to at most max UTF-8 runes.
func TruncateRunes(val string, max int) string {
	val = strings.TrimSpace(val)
	if max <= 0 || utf8.RuneCountInString(val) <= max {
		return val
	}
	runes := []rune(val)
	return string(runes[:max])
}
