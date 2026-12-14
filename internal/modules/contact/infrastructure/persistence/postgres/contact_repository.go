package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/domain"
	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
)

const selectColumns = `
	id, user_id, name, student_id, email, category, message,
	status, admin_note, reply_message, handled_by, resolved_at,
	created_at, updated_at, deleted_at
`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSubmission(row rowScanner) (*domain.ContactSubmission, error) {
	var s domain.ContactSubmission
	var category, status string
	if err := row.Scan(
		&s.ID, &s.UserID, &s.Name, &s.StudentID, &s.Email, &category, &s.Message,
		&status, &s.AdminNote, &s.ReplyMessage, &s.HandledBy, &s.ResolvedAt,
		&s.CreatedAt, &s.UpdatedAt, &s.DeletedAt,
	); err != nil {
		return nil, err
	}
	s.Category = domain.Category(category)
	s.Status = domain.Status(status)
	return &s, nil
}

type contactRepository struct {
	pool *pgxpool.Pool
}

func NewContactRepository(pool *pgxpool.Pool) domain.ContactSubmissionRepository {
	return &contactRepository{pool: pool}
}

func (r *contactRepository) Create(ctx context.Context, s *domain.ContactSubmission) error {
	const q = `
		INSERT INTO contact_submissions (` + selectColumns + `)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	_, err := r.pool.Exec(ctx, q,
		s.ID, s.UserID, s.Name, s.StudentID, s.Email, string(s.Category), s.Message,
		string(s.Status), s.AdminNote, s.ReplyMessage, s.HandledBy, s.ResolvedAt,
		s.CreatedAt, s.UpdatedAt, s.DeletedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperr.Conflict("contact submission already exists")
		}
		return apperr.Internal("create contact submission", err)
	}
	return nil
}

func (r *contactRepository) FindByID(ctx context.Context, id string) (*domain.ContactSubmission, error) {
	const q = `SELECT ` + selectColumns + ` FROM contact_submissions WHERE id = $1`

	s, err := scanSubmission(r.pool.QueryRow(ctx, q, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.NotFound("contact submission not found")
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return nil, apperr.NotFound("contact submission not found")
		}
		return nil, apperr.Internal("find contact submission", err)
	}
	return s, nil
}

func (r *contactRepository) Save(ctx context.Context, s *domain.ContactSubmission) error {
	const q = `
		UPDATE contact_submissions
		SET
			status        = $2,
			admin_note    = $3,
			reply_message = $4,
			handled_by    = $5,
			resolved_at   = $6,
			updated_at    = $7,
			deleted_at    = $8
		WHERE id = $1
	`

	tag, err := r.pool.Exec(ctx, q,
		s.ID,
		string(s.Status),
		s.AdminNote,
		s.ReplyMessage,
		s.HandledBy,
		s.ResolvedAt,
		s.UpdatedAt,
		s.DeletedAt,
	)
	if err != nil {
		return apperr.Internal("save contact submission", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("contact submission not found")
	}
	return nil
}

func (r *contactRepository) List(ctx context.Context, filter domain.ListFilter) ([]*domain.ContactSubmission, int64, error) {
	conditions := []string{"deleted_at IS NULL"}
	args := make([]any, 0, 5)
	argPos := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argPos))
		args = append(args, string(*filter.Status))
		argPos++
	}
	if filter.Category != nil {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argPos))
		args = append(args, string(*filter.Category))
		argPos++
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		conditions = append(conditions, fmt.Sprintf(
			"(name ILIKE $%d OR email ILIKE $%d OR COALESCE(student_id, '') ILIKE $%d OR message ILIKE $%d)",
			argPos, argPos, argPos, argPos,
		))
		args = append(args, "%"+q+"%")
		argPos++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	var total int64
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM contact_submissions "+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, apperr.Internal("count contact submissions", err)
	}
	if total == 0 {
		return []*domain.ContactSubmission{}, 0, nil
	}

	offset := (filter.Page - 1) * filter.Limit
	listQuery := fmt.Sprintf(
		`SELECT %s FROM contact_submissions %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		selectColumns, whereClause, argPos, argPos+1,
	)

	rows, err := r.pool.Query(ctx, listQuery, append(args, filter.Limit, offset)...)
	if err != nil {
		return nil, 0, apperr.Internal("list contact submissions", err)
	}
	defer rows.Close()

	items := make([]*domain.ContactSubmission, 0, filter.Limit)
	for rows.Next() {
		s, err := scanSubmission(rows)
		if err != nil {
			return nil, 0, apperr.Internal("scan contact submission", err)
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, apperr.Internal("iterate contact submissions", err)
	}

	return items, total, nil
}
