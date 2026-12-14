package apperr

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
)

func statusFor(kind Kind) int {
	switch kind {
	case KindValidation:
		return fiber.StatusBadRequest
	case KindConflict:
		return fiber.StatusConflict
	case KindNotFound:
		return fiber.StatusNotFound
	case KindUnauthorized:
		return fiber.StatusUnauthorized
	case KindForbidden:
		return fiber.StatusForbidden
	default:
		return fiber.StatusInternalServerError
	}
}

func kindForStatus(code int) Kind {
	switch code {
	case fiber.StatusBadRequest, fiber.StatusUnprocessableEntity:
		return KindValidation
	case fiber.StatusUnauthorized:
		return KindUnauthorized
	case fiber.StatusForbidden:
		return KindForbidden
	case fiber.StatusNotFound:
		return KindNotFound
	case fiber.StatusConflict:
		return KindConflict
	default:
		return KindInternal
	}
}

// FiberErrorHandler wires *apperr.Error into Fiber's centralised error pipeline.
// Plain errors fall back to 500 and are logged server-side without leaking internals.
func FiberErrorHandler(c fiber.Ctx, err error) error {
	if appErr, ok := As(err); ok {
		if appErr.Kind == KindInternal {
			log.Printf("[ERROR] %s %s: %v", c.Method(), c.Path(), appErr)
		}
		body := fiber.Map{
			"success": false,
			"kind":    string(appErr.Kind),
			"message": appErr.Message,
		}
		if appErr.Details != nil {
			body["details"] = appErr.Details
		}
		return c.Status(statusFor(appErr.Kind)).JSON(body)
	}

	var fe *fiber.Error
	if errors.As(err, &fe) {
		kind := kindForStatus(fe.Code)
		if fe.Code >= fiber.StatusInternalServerError {
			log.Printf("[ERROR] %s %s: fiber error %d: %v", c.Method(), c.Path(), fe.Code, fe)
		}
		return c.Status(fe.Code).JSON(fiber.Map{
			"success": false,
			"kind":    string(kind),
			"message": fe.Message,
		})
	}

	log.Printf("[ERROR] %s %s: unexpected error: %v", c.Method(), c.Path(), err)
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"success": false,
		"kind":    string(KindInternal),
		"message": "internal server error",
	})
}
