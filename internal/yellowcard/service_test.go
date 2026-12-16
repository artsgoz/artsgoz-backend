package yellowcard_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/professor"
	"github.com/artsgoz/artsgoz-backend/internal/user"
	"github.com/artsgoz/artsgoz-backend/internal/yellowcard"
	"github.com/google/uuid"
)

type stubRepo struct {
	seq        int64
	requests   map[string]yellowcard.YellowCardRequest
	logs       []yellowcard.YellowCardLog
	users      map[string]*user.User
	professors map[string]*professor.Professor
}

func newStubRepo() *stubRepo {
	return &stubRepo{
		seq:        6766,
		requests:   map[string]yellowcard.YellowCardRequest{},
		logs:       []yellowcard.YellowCardLog{},
		users:      map[string]*user.User{},
		professors: map[string]*professor.Professor{},
	}
}

func (r *stubRepo) CreateWithLog(_ context.Context, req *yellowcard.YellowCardRequest, logEntry *yellowcard.YellowCardLog) error {
	r.seq++
	req.RequestNo = r.seq
	r.requests[req.ID] = *req
	if logEntry != nil {
		logEntry.RequestNo = req.RequestNo
		r.logs = append(r.logs, *logEntry)
	}
	return nil
}

func (r *stubRepo) FindByID(_ context.Context, id string) (*yellowcard.YellowCardRequest, error) {
	item, ok := r.requests[id]
	if !ok {
		return nil, nil
	}
	return &item, nil
}

func (r *stubRepo) SaveWithLog(_ context.Context, req *yellowcard.YellowCardRequest, expectedStatus string, logEntry *yellowcard.YellowCardLog) error {
	cur, ok := r.requests[req.ID]
	if !ok || (expectedStatus != "" && cur.Status != expectedStatus) {
		return yellowcard.ErrInvalidState
	}
	r.requests[req.ID] = *req
	if logEntry != nil {
		logEntry.RequestNo = req.RequestNo
		r.logs = append(r.logs, *logEntry)
	}
	return nil
}

func (r *stubRepo) HasPendingRequest(_ context.Context, userID, cardType, excludeID string) (bool, error) {
	for _, it := range r.requests {
		if it.UserID == userID && it.CardType == cardType && it.Status == yellowcard.StatusPending && it.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

func (r *stubRepo) List(_ context.Context, filter yellowcard.ListFilter) ([]yellowcard.YellowCardRequest, int64, error) {
	out := []yellowcard.YellowCardRequest{}
	for _, it := range r.requests {
		if filter.UserID != "" && it.UserID != filter.UserID {
			continue
		}
		if filter.AdvisorID != "" && (it.AdvisorID == nil || *it.AdvisorID != filter.AdvisorID) {
			continue
		}
		if filter.Status != "" {
			if it.Status != filter.Status {
				continue
			}
		} else {
			switch strings.ToLower(filter.Tab) {
			case "pending":
				if it.Status != yellowcard.StatusPending {
					continue
				}
			case "approved":
				if it.Status != yellowcard.StatusApproved && it.Status != yellowcard.StatusAdvisorApproved {
					continue
				}
			case "rejected":
				if it.Status != yellowcard.StatusRejected {
					continue
				}
			case "requests", "all":
				if it.Status == yellowcard.StatusDraft {
					continue
				}
			}
		}
		if filter.CardType != "" && filter.CardType != "all" && it.CardType != filter.CardType {
			continue
		}
		out = append(out, it)
	}
	return out, int64(len(out)), nil
}

func (r *stubRepo) CountByTabs(_ context.Context, advisorID string) (*yellowcard.TabCounts, error) {
	c := &yellowcard.TabCounts{}
	for _, it := range r.requests {
		if it.Status == yellowcard.StatusDraft {
			continue
		}
		if advisorID != "" && (it.AdvisorID == nil || *it.AdvisorID != advisorID) {
			continue
		}
		c.Requests++
		switch it.Status {
		case yellowcard.StatusPending:
			c.Pending++
		case yellowcard.StatusApproved, yellowcard.StatusAdvisorApproved:
			c.Approved++
		case yellowcard.StatusRejected:
			c.Rejected++
		}
	}
	return c, nil
}

func (r *stubRepo) ListLogs(_ context.Context, requestID string, _, _ int) ([]yellowcard.YellowCardLog, int64, error) {
	out := []yellowcard.YellowCardLog{}
	for _, l := range r.logs {
		if requestID != "" && l.RequestID != requestID {
			continue
		}
		out = append(out, l)
	}
	return out, int64(len(out)), nil
}

func (r *stubRepo) FindUserByID(_ context.Context, userID string) (*user.User, error) {
	return r.users[userID], nil
}

func (r *stubRepo) FindProfessorByIDOrEmail(_ context.Context, professorID *string, email string) (*professor.Professor, error) {
	if professorID != nil {
		if p, ok := r.professors[*professorID]; ok {
			return p, nil
		}
	}
	for _, p := range r.professors {
		if strings.EqualFold(p.Email, email) {
			return p, nil
		}
	}
	return nil, nil
}

func TestYellowCardService_FullLifecycleResubmissionAndAdvisorApproval(t *testing.T) {
	repo := newStubRepo()
	svc := yellowcard.NewService(repo)
	ctx := context.Background()

	studentID := uuid.NewString()
	otherStudentID := uuid.NewString()
	adminID := uuid.NewString()
	advisorUserID := uuid.NewString()
	otherAdvisorUserID := uuid.NewString()
	profID := uuid.NewString()
	otherProfID := uuid.NewString()

	repo.professors[profID] = &professor.Professor{ID: profID, Name: "รศ. ดร.อิ่มจัง", Email: "advisor@chula.ac.th"}
	repo.professors[otherProfID] = &professor.Professor{ID: otherProfID, Name: "อ.อีกท่าน", Email: "other@chula.ac.th"}
	repo.users[advisorUserID] = &user.User{ID: advisorUserID, Username: "advisor1", Email: "advisor@chula.ac.th", Role: "advisor", ProfessorID: &profID}
	repo.users[otherAdvisorUserID] = &user.User{ID: otherAdvisorUserID, Username: "advisor2", Email: "other@chula.ac.th", Role: "advisor", ProfessorID: &otherProfID}

	studentActor := yellowcard.ActorInfo{UserID: studentID, Name: "นิสิตทดสอบ", Role: "student"}
	adminActor := yellowcard.ActorInfo{UserID: adminID, Name: "AdminName01", Role: "admin"}
	advisorActor := yellowcard.ActorInfo{UserID: advisorUserID, Name: "รศ. ดร.อิ่มจัง", Role: "advisor"}
	otherAdvisorActor := yellowcard.ActorInfo{UserID: otherAdvisorUserID, Name: "อ.อีกท่าน", Role: "advisor"}

	// 1. Create draft (blue card)
	draft, err := svc.CreateRequest(ctx, studentActor, yellowcard.CreateRequestInput{
		CardType:  yellowcard.CardTypeBlue,
		AdvisorID: &profID,
		StudentSnapshot: yellowcard.StudentSnapshot{
			Name:      "นายนันทณิต วารีรักษ์",
			StudentID: "6940204555",
			Email:     "6940204555@student.chula.ac.th",
			MajorName: "บรรณารักษศาสตร์",
			MinorName: "ภาษาจีน",
		},
		SubjectsSnapshot: []yellowcard.SubjectSnapshot{
			{CourseCode: "2200101", Name: "อารยธรรมมนุษย์", Term: "1/67", Credits: 3, Grade: "A", SectionType: "BASIC"},
		},
		Submit: false,
	})
	if err != nil || draft.Status != yellowcard.StatusDraft || draft.CardType != yellowcard.CardTypeBlue {
		t.Fatalf("CreateRequest draft: got=%#v err=%v", draft, err)
	}

	// IDOR: another student cannot view or submit this request
	if _, err := svc.GetMyRequest(ctx, otherStudentID, draft.ID); !errors.Is(err, yellowcard.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for IDOR GetMyRequest, got %v", err)
	}

	// 2. Submit draft -> pending (request_no preserved, revision 1)
	submitted, err := svc.SubmitMyRequest(ctx, studentActor, draft.ID)
	if err != nil || submitted.Status != yellowcard.StatusPending || submitted.RevisionNo != 1 {
		t.Fatalf("SubmitMyRequest: got=%#v err=%v", submitted, err)
	}

	// 3. Admin rejects with Thai reason tags + note
	rejected, err := svc.RejectRequest(ctx, submitted.ID, adminActor, yellowcard.RejectInput{
		Tags: []string{"ข้อมูลไม่ครบ", "อื่นๆ"},
		Note: "กรุณาเพิ่มรายวิชาหมวดศึกษาทั่วไป",
	})
	if err != nil || rejected.Status != yellowcard.StatusRejected || len(rejected.RejectionTags) != 2 || rejected.RejectionTags[0] != "missing_info" {
		t.Fatalf("RejectRequest: got=%#v err=%v", rejected, err)
	}

	// 4. Admin edits rejection reason (Figma screen 4 "แก้ไข")
	updatedRej, err := svc.UpdateRejection(ctx, rejected.ID, adminActor, yellowcard.RejectInput{
		Tags: []string{"ข้อมูลไม่ครบ", "ไม่พบข้อมูลในระบบ"},
		Note: "อัปเดตเหตุผล: ไม่พบวิชา 2200101 ในใบเกรด",
	})
	if err != nil || len(updatedRej.RejectionTags) != 2 || updatedRej.RejectionTags[1] != "not_found_in_system" {
		t.Fatalf("UpdateRejection: got=%#v err=%v", updatedRej, err)
	}

	// 5. Student updates and resubmits -> same request_no, revision_no = 2, status = pending
	newSubjects := append(updatedRej.SubjectsSnapshot, yellowcard.SubjectSnapshot{
		CourseCode: "5500111", Name: "English I", Term: "1/67", Credits: 3, Grade: "A", SectionType: "GENERAL",
	})
	if _, err := svc.UpdateMyRequest(ctx, studentID, rejected.ID, yellowcard.UpdateRequestInput{
		SubjectsSnapshot: &newSubjects,
	}); err != nil {
		t.Fatalf("UpdateMyRequest after reject: %v", err)
	}
	resubmitted, err := svc.SubmitMyRequest(ctx, studentActor, rejected.ID)
	if err != nil || resubmitted.Status != yellowcard.StatusPending || resubmitted.RevisionNo != 2 || resubmitted.RequestNo != draft.RequestNo {
		t.Fatalf("resubmit: got=%#v err=%v", resubmitted, err)
	}

	// 6. Admin approves & forwards to advisor
	approved, err := svc.ApproveRequest(ctx, resubmitted.ID, adminActor)
	if err != nil || approved.Status != yellowcard.StatusApproved || approved.ReviewedByName != "AdminName01" {
		t.Fatalf("ApproveRequest: got=%#v err=%v", approved, err)
	}

	// 7. Unassigned advisor gets ErrForbidden; assigned advisor approves successfully
	if _, err := svc.AdvisorApprove(ctx, otherAdvisorActor, approved.ID); !errors.Is(err, yellowcard.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for unassigned advisor, got %v", err)
	}
	finalReq, err := svc.AdvisorApprove(ctx, advisorActor, approved.ID)
	if err != nil || finalReq.Status != yellowcard.StatusAdvisorApproved {
		t.Fatalf("AdvisorApprove: got=%#v err=%v", finalReq, err)
	}

	// 8. Verify logs recorded all transitions
	logsRes, err := svc.ListLogs(ctx, draft.ID, 1, 50)
	if err != nil || logsRes.Total != 7 {
		t.Fatalf("expected 7 history log entries, got total=%d err=%v", logsRes.Total, err)
	}
}

func TestYellowCardService_ReapproveFromRejectionHistoryAndBatchApprove(t *testing.T) {
	repo := newStubRepo()
	svc := yellowcard.NewService(repo)
	ctx := context.Background()

	profID := uuid.NewString()
	advisorUserID := uuid.NewString()
	repo.professors[profID] = &professor.Professor{ID: profID, Name: "อ.ที่ปรึกษา", Email: "adv@chula.ac.th"}
	repo.users[advisorUserID] = &user.User{ID: advisorUserID, Username: "adv", Email: "adv@chula.ac.th", Role: "advisor", ProfessorID: &profID}

	studentActor := yellowcard.ActorInfo{UserID: uuid.NewString(), Name: "นิสิต", Role: "student"}
	adminActor := yellowcard.ActorInfo{UserID: uuid.NewString(), Name: "Admin", Role: "admin"}
	advisorActor := yellowcard.ActorInfo{UserID: advisorUserID, Name: "อ.ที่ปรึกษา", Role: "advisor"}

	req, err := svc.CreateRequest(ctx, studentActor, yellowcard.CreateRequestInput{
		CardType:  yellowcard.CardTypeYellow,
		AdvisorID: &profID,
		StudentSnapshot: yellowcard.StudentSnapshot{
			Name:      "นิสิต A",
			StudentID: "6640000122",
		},
		SubjectsSnapshot: []yellowcard.SubjectSnapshot{
			{CourseCode: "2201101", Name: "ภาษาไทย", Term: "1/66", Credits: 3, Grade: "A", SectionType: "BASIC"},
		},
		Submit: true,
	})
	if err != nil {
		t.Fatalf("CreateRequest submit: %v", err)
	}

	if _, err := svc.RejectRequest(ctx, req.ID, adminActor, yellowcard.RejectInput{Tags: []string{"missing_info"}}); err != nil {
		t.Fatalf("RejectRequest: %v", err)
	}

	// Re-approve directly from Rejection History (Figma screen 4 Recheck)
	reapproved, err := svc.ApproveRequest(ctx, req.ID, adminActor)
	if err != nil || reapproved.Status != yellowcard.StatusApproved || len(reapproved.RejectionTags) != 0 {
		t.Fatalf("Reapprove from rejected: got=%#v err=%v", reapproved, err)
	}

	// Batch approve by advisor
	batchRes, err := svc.AdvisorApproveBatch(ctx, advisorActor, []string{req.ID, uuid.NewString()})
	if err != nil || len(batchRes.ApprovedIDs) != 1 || len(batchRes.SkippedIDs) != 1 {
		t.Fatalf("AdvisorApproveBatch: got=%#v err=%v", batchRes, err)
	}
}

func TestYellowCardService_SafeguardsDuplicatePendingDraftIsolationAndValidation(t *testing.T) {
	repo := newStubRepo()
	svc := yellowcard.NewService(repo)
	ctx := context.Background()

	studentActor := yellowcard.ActorInfo{UserID: uuid.NewString(), Name: "นิสิต B", Role: "student"}

	// Invalid avatar_url rejected
	if _, err := svc.CreateRequest(ctx, studentActor, yellowcard.CreateRequestInput{
		StudentSnapshot: yellowcard.StudentSnapshot{Name: "B", StudentID: "6640000222", AvatarURL: "javascript:alert(1)"},
	}); !errors.Is(err, yellowcard.ErrValidation) {
		t.Fatalf("expected ErrValidation for unsafe avatar_url, got %v", err)
	}

	// Invalid GPA > 4.0 rejected
	if _, err := svc.CreateRequest(ctx, studentActor, yellowcard.CreateRequestInput{
		StudentSnapshot: yellowcard.StudentSnapshot{Name: "B", StudentID: "6640000222"},
		GPARecords:      []yellowcard.GPATermRecord{{Term: "1/67", GPA: 4.5}},
	}); !errors.Is(err, yellowcard.ErrValidation) {
		t.Fatalf("expected ErrValidation for GPA > 4.0, got %v", err)
	}

	// Draft is hidden from admin GetAdminRequest and ListAdminRequests
	draft, err := svc.CreateRequest(ctx, studentActor, yellowcard.CreateRequestInput{
		CardType:        yellowcard.CardTypeYellow,
		StudentSnapshot: yellowcard.StudentSnapshot{Name: "B", StudentID: "6640000222"},
		SubjectsSnapshot: []yellowcard.SubjectSnapshot{
			{CourseCode: "2200101", Name: "อารยธรรม", Credits: 3, Grade: "A", SectionType: "BASIC"},
		},
		Submit: false,
	})
	if err != nil {
		t.Fatalf("CreateRequest draft: %v", err)
	}
	if _, err := svc.GetAdminRequest(ctx, draft.ID); !errors.Is(err, yellowcard.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for draft on GetAdminRequest, got %v", err)
	}
	if _, err := svc.ListAdminRequests(ctx, yellowcard.ListFilter{Tab: "invalid-tab"}); !errors.Is(err, yellowcard.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid tab, got %v", err)
	}
	if _, err := svc.ListAdminRequests(ctx, yellowcard.ListFilter{Status: yellowcard.StatusDraft}); !errors.Is(err, yellowcard.ErrValidation) {
		t.Fatalf("expected ErrValidation for status=draft on admin list, got %v", err)
	}

	// Submitting a second pending request of the same card_type is blocked with ErrInvalidState
	if _, err := svc.SubmitMyRequest(ctx, studentActor, draft.ID); err != nil {
		t.Fatalf("first submit: %v", err)
	}
	if _, err := svc.CreateRequest(ctx, studentActor, yellowcard.CreateRequestInput{
		CardType:        yellowcard.CardTypeYellow,
		StudentSnapshot: yellowcard.StudentSnapshot{Name: "B", StudentID: "6640000222"},
		SubjectsSnapshot: []yellowcard.SubjectSnapshot{
			{CourseCode: "2200101", Name: "อารยธรรม", Credits: 3, Grade: "A", SectionType: "BASIC"},
		},
		Submit: true,
	}); !errors.Is(err, yellowcard.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for duplicate pending yellow card, got %v", err)
	}
}
