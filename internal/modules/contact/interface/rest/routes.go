package rest

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	"github.com/artsgoz/artsgoz-backend/internal/platform/auth"
)

func RegisterRoutes(r fiber.Router, h *ContactHandler, adminMiddlewares ...any) {
	g := r.Group("/contacts")

	// Public submission endpoint: rate limit -> optional CU login capture -> Submit.
	g.Post(
		"/",
		limiter.New(limiter.Config{
			Max:        5,
			Expiration: 10 * time.Minute,
			LimitReached: func(c fiber.Ctx) error {
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"success": false,
					"kind":    "rate_limited",
					"message": "too many submissions, please try again later",
				})
			},
		}),
		auth.OptionalAuthMiddleware(),
		h.Submit,
	)

	// Admin management endpoints.
	adminGroup := g.Group("/", adminMiddlewares...)
	adminGroup.Get("/", h.List)
	adminGroup.Get("/:id", h.Get)
	adminGroup.Patch("/:id/status", h.UpdateStatus)
	adminGroup.Delete("/:id", h.Delete)
}
