package validator

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	v10 "github.com/go-playground/validator/v10"

	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
)

var (
	once     sync.Once
	instance *v10.Validate
)

func get() *v10.Validate {
	once.Do(func() {
		instance = v10.New(v10.WithRequiredStructEnabled())
		instance.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "" || name == "-" {
				name = strings.SplitN(fld.Tag.Get("query"), ",", 2)[0]
			}
			if name == "" || name == "-" {
				return fld.Name
			}
			return name
		})
	})
	return instance
}

// Struct validates v against its `validate:` tags. On failure it returns an
// *apperr.Error of kind validation with per-field details keyed by JSON/query
// field name so the HTTP layer can render a structured 400.
func Struct(v any) error {
	if err := get().Struct(v); err != nil {
		if ve, ok := err.(v10.ValidationErrors); ok {
			details := make(map[string]string, len(ve))
			for _, fe := range ve {
				if fe.Param() != "" {
					details[fe.Field()] = fmt.Sprintf("failed on '%s=%s'", fe.Tag(), fe.Param())
				} else {
					details[fe.Field()] = fmt.Sprintf("failed on '%s'", fe.Tag())
				}
			}
			return apperr.Validation("validation failed", details)
		}
		return apperr.Validation(err.Error(), nil)
	}
	return nil
}
