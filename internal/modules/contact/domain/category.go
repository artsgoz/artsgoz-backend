package domain

import (
	"strings"

	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
)

// Category represents the topic of a contact/question submission,
// aligned with the Help/FAQ categories on the website.
type Category string

const (
	CategoryGeneral         Category = "general"
	CategoryRegistration    Category = "registration"
	CategoryAcademicTracker Category = "academic_tracker"
	CategoryWebsite         Category = "website"
	CategoryOther           Category = "other"
)

// ParseCategory normalizes either canonical slugs or UI labels (Thai/English)
// into a validated Category value object.
func ParseCategory(raw string) (Category, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	switch normalized {
	case string(CategoryGeneral), "ทั่วไป":
		return CategoryGeneral, nil
	case string(CategoryRegistration), "ลงทะเบียนเรียน":
		return CategoryRegistration, nil
	case string(CategoryAcademicTracker), "academic tracker":
		return CategoryAcademicTracker, nil
	case string(CategoryWebsite), "เกี่ยวกับเว็บไซต์":
		return CategoryWebsite, nil
	case string(CategoryOther), "อื่นๆ", "อื่น ๆ":
		return CategoryOther, nil
	default:
		return "", apperr.Validation("invalid category", map[string]string{
			"category": "must be one of: general, registration, academic_tracker, website, other",
		})
	}
}
