package auth

import (
	"context"
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
)

const LocalsUIDKey = "uid"

// TokenVerifier verifies a raw Bearer token and returns the authenticated user ID.
type TokenVerifier func(ctx context.Context, token string) (string, error)

// AdminChecker checks whether a given user ID holds administrative privileges.
type AdminChecker interface {
	IsAdmin(ctx context.Context, uid string) (bool, error)
}

func isDevAuthAllowed() bool {
	if strings.EqualFold(os.Getenv("ALLOW_DEV_AUTH"), "true") {
		return true
	}
	env := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	return env == "development" || env == "local" || env == "test"
}

func resolveUID(c fiber.Ctx, verifier TokenVerifier) (string, error) {
	authHeader := strings.TrimSpace(c.Get("Authorization"))
	if strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if token == "" {
			return "", apperr.Unauthorized("empty bearer token")
		}
		if verifier != nil {
			uid, err := verifier(c.Context(), token)
			if err != nil || strings.TrimSpace(uid) == "" {
				return "", apperr.Unauthorized("invalid authorization token")
			}
			return uid, nil
		}
		if isDevAuthAllowed() {
			return token, nil
		}
		return "", apperr.Unauthorized("token verifier not configured")
	}

	// X-User-ID fallback is strictly restricted to development/test environments.
	if isDevAuthAllowed() {
		if uid := strings.TrimSpace(c.Get("X-User-ID")); uid != "" {
			return uid, nil
		}
	}

	return "", nil
}

// FirebaseAuthMiddleware authenticates requests using a Bearer token (via an optional
// TokenVerifier) or X-User-ID in development/test environments, storing the UID in c.Locals("uid").
func FirebaseAuthMiddleware(verifiers ...TokenVerifier) fiber.Handler {
	var verifier TokenVerifier
	if len(verifiers) > 0 {
		verifier = verifiers[0]
	}

	return func(c fiber.Ctx) error {
		uid, err := resolveUID(c, verifier)
		if err != nil {
			return err
		}
		if uid == "" {
			return apperr.Unauthorized("missing authorization token")
		}

		c.Locals(LocalsUIDKey, uid)
		return c.Next()
	}
}

// OptionalAuthMiddleware attaches the authenticated UID to c.Locals("uid") when
// valid credentials are present, while allowing unauthenticated guest requests through.
func OptionalAuthMiddleware(verifiers ...TokenVerifier) fiber.Handler {
	var verifier TokenVerifier
	if len(verifiers) > 0 {
		verifier = verifiers[0]
	}

	return func(c fiber.Ctx) error {
		uid, err := resolveUID(c, verifier)
		if err == nil && uid != "" {
			c.Locals(LocalsUIDKey, uid)
		}
		return c.Next()
	}
}

// UserIDFromContext extracts the authenticated user ID stored by auth middleware.
func UserIDFromContext(c fiber.Ctx) string {
	uid, _ := c.Locals(LocalsUIDKey).(string)
	return strings.TrimSpace(uid)
}

// RequireAdminWithChecker guards routes using a pluggable AdminChecker implementation.
func RequireAdminWithChecker(checker AdminChecker) fiber.Handler {
	return func(c fiber.Ctx) error {
		uid := UserIDFromContext(c)
		if uid == "" {
			return apperr.Unauthorized("unauthorized: missing user identity context")
		}
		if checker == nil {
			return apperr.Internal("admin checker not configured", nil)
		}

		isAdmin, err := checker.IsAdmin(c.Context(), uid)
		if err != nil {
			return apperr.Unauthorized("unauthorized: administrative account verification failed")
		}
		if !isAdmin {
			return apperr.Forbidden("forbidden: administrative privileges required")
		}
		return c.Next()
	}
}

// RequireAdmin guards routes by checking if the user in c.Locals("uid") has role = 'admin' in Postgres.
func RequireAdmin(pool *pgxpool.Pool) fiber.Handler {
	return RequireAdminWithChecker(&postgresAdminChecker{pool: pool})
}

type postgresAdminChecker struct {
	pool *pgxpool.Pool
}

func (p *postgresAdminChecker) IsAdmin(ctx context.Context, uid string) (bool, error) {
	var role string
	const q = "SELECT COALESCE(role, 'student') FROM users WHERE id = $1"
	if err := p.pool.QueryRow(ctx, q, uid).Scan(&role); err != nil {
		return false, err
	}
	return role == "admin", nil
}
