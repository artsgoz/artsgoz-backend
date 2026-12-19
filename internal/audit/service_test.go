package audit_test

import (
	"context"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/audit"
)

type stubRepo struct {
	logs []audit.AuditLog
}

func (r *stubRepo) Create(ctx context.Context, entry *audit.AuditLog) error {
	r.logs = append(r.logs, *entry)
	return nil
}

func (r *stubRepo) List(ctx context.Context, filter audit.ListFilter) ([]audit.AuditLog, int64, error) {
	out := []audit.AuditLog{}
	for _, l := range r.logs {
		if filter.Status != "" && l.Status != filter.Status {
			continue
		}
		out = append(out, l)
	}
	return out, int64(len(out)), nil
}

func (r *stubRepo) GetOverviewCounts(ctx context.Context) (*audit.GozDashboardOverview, error) {
	return &audit.GozDashboardOverview{
		TotalUsers:       42,
		TotalProfessors:  10,
		TotalDocuments:   8,
		TotalClubs:       5,
		PendingReviews:   2,
		ApprovedReviews:  6,
		RecentAuditLogs:  r.logs,
		MonthlyActivity:  []audit.MonthlyBucket{{Month: "DEC", Count: int64(len(r.logs))}},
	}, nil
}

func TestAuditService_RecordListExportAndOverview(t *testing.T) {
	repo := &stubRepo{}
	svc := audit.NewService(repo)
	ctx := context.Background()

	entry, err := svc.Record(ctx, audit.RecordInput{
		ActorName:  "Admin One",
		ActorRole:  "admin",
		Action:     "อนุมัติรีวิวฝึกงาน",
		EntityType: "review",
		Detail:     "=CMD|' /C calc'!A0",
		Status:     "approved",
		IPDevice:   "127.0.0.1",
	})
	if err != nil || !strings.HasPrefix(entry.LogCode, "LOG-") {
		t.Fatalf("Record got=%#v err=%v", entry, err)
	}

	res, err := svc.List(ctx, audit.ListFilter{Status: "approved"})
	if err != nil || res.Total != 1 {
		t.Fatalf("List got=%#v err=%v", res, err)
	}

	csvData, err := svc.ExportCSV(ctx, audit.ListFilter{})
	csvStr := string(csvData)
	if err != nil || !strings.HasPrefix(csvStr, "\xEF\xBB\xBF") || !strings.Contains(csvStr, "Admin One") {
		t.Fatalf("ExportCSV unexpected output: %q err=%v", csvStr, err)
	}
	if !strings.Contains(csvStr, "'=CMD|' /C calc'!A0") {
		t.Fatalf("ExportCSV did not neutralize formula cell: %q", csvStr)
	}

	ov, err := svc.GetGozOverview(ctx)
	if err != nil || ov.TotalUsers != 42 || ov.TotalDocuments != 8 || ov.TotalClubs != 5 {
		t.Fatalf("GetGozOverview got=%#v err=%v", ov, err)
	}
}
