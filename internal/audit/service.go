package audit

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/google/uuid"
)

type RecordInput struct {
	ActorID    string
	ActorName  string
	ActorRole  string
	Action     string
	EntityType string
	EntityID   string
	Detail     string
	IPDevice   string
	Status     string
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Record(ctx context.Context, input RecordInput) (*AuditLog, error) {
	now := time.Now().UTC()
	id := uuid.NewString()
	status := strings.ToLower(strings.TrimSpace(input.Status))
	switch status {
	case "approved", "denied", "pending", "failed":
	default:
		status = "approved"
	}
	var actorID *string
	if trimmed := strings.TrimSpace(input.ActorID); trimmed != "" {
		if _, err := uuid.Parse(trimmed); err == nil {
			actorID = &trimmed
		}
	}
	role := server.TruncateRunes(input.ActorRole, 50)
	if role == "" {
		role = "member"
	}
	action := server.TruncateRunes(input.Action, 255)
	if action == "" {
		action = "admin_action"
	}

	entry := &AuditLog{
		ID:         id,
		LogCode:    fmt.Sprintf("LOG-%s-%s", now.Format("20060102"), strings.ToUpper(id[:6])),
		ActorID:    actorID,
		ActorName:  server.TruncateRunes(input.ActorName, 255),
		ActorRole:  role,
		Action:     action,
		EntityType: server.TruncateRunes(input.EntityType, 80),
		EntityID:   server.TruncateRunes(input.EntityID, 255),
		Detail:     strings.TrimSpace(input.Detail),
		IPDevice:   server.TruncateRunes(input.IPDevice, 255),
		Status:     status,
		CreatedAt:  now,
	}
	if err := s.repo.Create(ctx, entry); err != nil {
		return nil, err
	}
	return entry, nil
}

func (s *Service) List(ctx context.Context, filter ListFilter) (*ListResult, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	}
	if filter.Limit > 200 {
		filter.Limit = 200
	}
	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []AuditLog{}
	}
	totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))
	if totalPages < 1 {
		totalPages = 1
	}
	return &ListResult{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) ExportCSV(ctx context.Context, filter ListFilter) ([]byte, error) {
	filter.Page = 1
	filter.Limit = 500
	items, _, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF") // UTF-8 BOM for Excel Thai compatibility
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Log ID", "User", "Role", "Action", "Entity", "Entity ID", "Detail", "IP/Device", "Status", "Timestamp"})
	for _, item := range items {
		_ = w.Write([]string{
			sanitizeCSVCell(item.LogCode),
			sanitizeCSVCell(item.ActorName),
			sanitizeCSVCell(item.ActorRole),
			sanitizeCSVCell(item.Action),
			sanitizeCSVCell(item.EntityType),
			sanitizeCSVCell(item.EntityID),
			sanitizeCSVCell(item.Detail),
			sanitizeCSVCell(item.IPDevice),
			sanitizeCSVCell(item.Status),
			item.CreatedAt.Format(time.RFC3339),
		})
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// sanitizeCSVCell mitigates CSV formula injection (OWASP) when opening exports in Excel/Sheets,
// including leading whitespace or newline tricks.
func sanitizeCSVCell(v string) string {
	if v == "" {
		return ""
	}
	trimmed := strings.TrimLeft(v, " ")
	if trimmed == "" {
		return v
	}
	switch v[0] {
	case '=', '+', '-', '@', '\t', '\r', '\n':
		return "'" + v
	}
	switch trimmed[0] {
	case '=', '+', '-', '@', '\t', '\r', '\n':
		return "'" + v
	default:
		return v
	}
}

func (s *Service) GetGozOverview(ctx context.Context) (*GozDashboardOverview, error) {
	return s.repo.GetOverviewCounts(ctx)
}

func (s *Service) ExportOverviewCSV(ctx context.Context) ([]byte, error) {
	ov, err := s.repo.GetOverviewCounts(ctx)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Metric", "Value"})
	rows := [][]string{
		{"Total Users", strconv.FormatInt(ov.TotalUsers, 10)},
		{"Active Professors", strconv.FormatInt(ov.TotalProfessors, 10)},
		{"Active Documents", strconv.FormatInt(ov.TotalDocuments, 10)},
		{"Active Clubs", strconv.FormatInt(ov.TotalClubs, 10)},
		{"Active FAQs", strconv.FormatInt(ov.TotalFAQs, 10)},
		{"Open Internships", strconv.FormatInt(ov.TotalInternships, 10)},
		{"Pending Reviews", strconv.FormatInt(ov.PendingReviews, 10)},
		{"Approved Reviews", strconv.FormatInt(ov.ApprovedReviews, 10)},
		{"Pending Contacts", strconv.FormatInt(ov.PendingContacts, 10)},
		{"Published Articles", strconv.FormatInt(ov.PublishedArticles, 10)},
		{"Total Article Views", strconv.FormatInt(ov.TotalArticleViews, 10)},
	}
	for _, row := range rows {
		_ = w.Write(row)
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
