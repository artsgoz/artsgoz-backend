package yellowcard

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/academic"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/google/uuid"
)

var (
	ErrNotFound     = errors.New("yellow card request not found")
	ErrValidation   = errors.New("validation failed")
	ErrForbidden    = errors.New("forbidden")
	ErrInvalidState = errors.New("invalid request status transition")
)

// RejectionReasonMap normalizes both English slugs and Thai UI chip labels (Figma Process & Approval).
var rejectionReasonMap = map[string]string{
	"missing_info":        "missing_info",
	"ข้อมูลไม่ครบ":        "missing_info",
	"not_found_in_system": "not_found_in_system",
	"ไม่พบข้อมูลในระบบ":   "not_found_in_system",
	"other":               "other",
	"อื่นๆ":               "other",
	"อื่น ๆ":              "other",
}

// TrackingProvider allows prefilling a yellow/blue card from the student's academic tracking overview.
type TrackingProvider interface {
	GetTrackingOverview(ctx context.Context, userID string, overrideCurriculumID string) (*academic.TrackingOverviewResponse, error)
}

type ActorInfo struct {
	UserID string
	Name   string
	Role   string
}

type CreateRequestInput struct {
	CardType          string            `json:"card_type"` // yellow | blue (differ only by color)
	CurriculumID      *string           `json:"curriculum_id"`
	MinorDepartmentID *string           `json:"minor_department_id"`
	AdvisorID         *string           `json:"advisor_id"`
	StudentSnapshot   StudentSnapshot   `json:"student_snapshot"`
	SubjectsSnapshot  []SubjectSnapshot `json:"subjects_snapshot"`
	GPARecords        []GPATermRecord   `json:"gpa_records"`
	Submit            bool              `json:"submit"` // true = submit directly to pending; false = save draft
}

type UpdateRequestInput struct {
	CardType          *string            `json:"card_type"`
	CurriculumID      *string            `json:"curriculum_id"`
	MinorDepartmentID *string            `json:"minor_department_id"`
	AdvisorID         *string            `json:"advisor_id"`
	StudentSnapshot   *StudentSnapshot   `json:"student_snapshot"`
	SubjectsSnapshot  *[]SubjectSnapshot `json:"subjects_snapshot"`
	GPARecords        *[]GPATermRecord   `json:"gpa_records"`
}

// RejectInput captures rejection tags + free-text note.
// NOTE (Figma UI): On the Pending for Approval card (screen 1), the yellow button currently displays
// placeholder text "Ajayang" (TBD). It is expected to map to quick-reject / "ส่งกลับไปแก้ไข"
// calling PUT /admin/yellow-cards/:id/reject.
type RejectInput struct {
	Tags []string `json:"tags"`
	Note string   `json:"note"`
}

type BatchApproveInput struct {
	IDs []string `json:"ids"`
}

type BatchApproveResult struct {
	ApprovedIDs []string `json:"approved_ids"`
	SkippedIDs  []string `json:"skipped_ids"`
}

type Service struct {
	repo     Repository
	tracking TrackingProvider
}

func NewService(repo Repository, tracking ...TrackingProvider) *Service {
	var t TrackingProvider
	if len(tracking) > 0 {
		t = tracking[0]
	}
	return &Service{repo: repo, tracking: t}
}

// --- Student flows ---

func (s *Service) PrefillFromTracking(ctx context.Context, userID string, cardType string) (*PrefillResponse, error) {
	ct, err := normalizeCardType(cardType)
	if err != nil {
		return nil, err
	}
	u, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrNotFound
	}

	studentID := ""
	if u.StudentID != nil {
		studentID = *u.StudentID
	}
	name := strings.TrimSpace(u.FullName)
	if name == "" {
		name = u.Username
	}
	snap := StudentSnapshot{
		Name:      name,
		StudentID: studentID,
		Email:     u.Email,
		AvatarURL: u.AvatarURL,
		Phone:     u.Phone,
	}

	out := &PrefillResponse{
		CardType:          ct,
		CurriculumID:      u.CurriculumID,
		MinorDepartmentID: u.MinorDepartmentID,
		StudentSnapshot:   snap,
		SubjectsSnapshot:  []SubjectSnapshot{},
	}

	if s.tracking != nil {
		if ov, err := s.tracking.GetTrackingOverview(ctx, userID, ""); err == nil && ov != nil {
			if ov.Curriculum != nil {
				out.StudentSnapshot.CurriculumName = ov.Curriculum.Name
				if ov.Curriculum.Department != nil {
					out.StudentSnapshot.MajorName = ov.Curriculum.Department.Name
				}
			}
			for _, subj := range ov.Subjects {
				if !subj.Completed && strings.TrimSpace(subj.Grade) == "" {
					continue
				}
				out.SubjectsSnapshot = append(out.SubjectsSnapshot, SubjectSnapshot{
					CourseID:    subj.CourseID,
					CourseCode:  subj.CourseCode,
					Name:        subj.Name,
					Term:        strconv.Itoa(subj.Semester),
					Credits:     subj.Credits,
					Grade:       subj.Grade,
					SectionType: subj.SectionType,
					GroupName:   subj.GroupName,
				})
			}
		}
	}

	return out, nil
}

func (s *Service) ListMyRequests(ctx context.Context, userID string, page, limit int) (*ListResult, error) {
	filter := ListFilter{UserID: userID, Page: page, Limit: limit, Sort: "newest"}
	normalizePaging(&filter)
	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []YellowCardRequest{}
	}
	return &ListResult{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: calcTotalPages(total, filter.Limit),
	}, nil
}

func (s *Service) GetMyRequest(ctx context.Context, userID string, id string) (*DetailResult, error) {
	req, err := s.findByIDValidated(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.UserID != userID {
		return nil, ErrNotFound
	}
	logs, _, err := s.repo.ListLogs(ctx, req.ID, 1, 50)
	if err != nil {
		return nil, err
	}
	if logs == nil {
		logs = []YellowCardLog{}
	}
	return &DetailResult{Request: *req, Logs: logs}, nil
}

func (s *Service) CreateRequest(ctx context.Context, actor ActorInfo, input CreateRequestInput) (*YellowCardRequest, error) {
	ct, err := normalizeCardType(input.CardType)
	if err != nil {
		return nil, err
	}
	currID, err := validateOptionalUUID("curriculum_id", input.CurriculumID)
	if err != nil {
		return nil, err
	}
	minorID, err := validateOptionalUUID("minor_department_id", input.MinorDepartmentID)
	if err != nil {
		return nil, err
	}
	advisorID, err := validateOptionalUUID("advisor_id", input.AdvisorID)
	if err != nil {
		return nil, err
	}

	studentSnap := cleanStudentSnapshot(input.StudentSnapshot)
	subjects := cleanSubjects(input.SubjectsSnapshot)
	gpas := nonNilGPA(input.GPARecords)

	now := time.Now().UTC()
	status := StatusDraft
	var submittedAt *time.Time
	action := ActionCreated
	if input.Submit {
		if err := validateForSubmission(studentSnap, subjects); err != nil {
			return nil, err
		}
		status = StatusPending
		submittedAt = &now
		action = ActionSubmitted
	}

	req := &YellowCardRequest{
		ID:                uuid.NewString(),
		CardType:          ct,
		RevisionNo:        1,
		UserID:            actor.UserID,
		CurriculumID:      currID,
		MinorDepartmentID: minorID,
		AdvisorID:         advisorID,
		StudentSnapshot:   studentSnap,
		SubjectsSnapshot:  subjects,
		GPARecords:        gpas,
		Status:            status,
		RejectionTags:     []string{},
		SubmittedAt:       submittedAt,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := s.repo.Create(ctx, req); err != nil {
		return nil, err
	}

	_ = s.appendLog(ctx, req, actor, action, "", status, nil, "")
	return req, nil
}

func (s *Service) UpdateMyRequest(ctx context.Context, userID string, id string, input UpdateRequestInput) (*YellowCardRequest, error) {
	req, err := s.findByIDValidated(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.UserID != userID {
		return nil, ErrNotFound
	}
	if req.Status != StatusDraft && req.Status != StatusRejected {
		return nil, fmt.Errorf("%w: only draft or rejected requests can be edited", ErrInvalidState)
	}

	if input.CardType != nil {
		ct, err := normalizeCardType(*input.CardType)
		if err != nil {
			return nil, err
		}
		req.CardType = ct
	}
	if input.CurriculumID != nil {
		v, err := validateOptionalUUID("curriculum_id", input.CurriculumID)
		if err != nil {
			return nil, err
		}
		req.CurriculumID = v
	}
	if input.MinorDepartmentID != nil {
		v, err := validateOptionalUUID("minor_department_id", input.MinorDepartmentID)
		if err != nil {
			return nil, err
		}
		req.MinorDepartmentID = v
	}
	if input.AdvisorID != nil {
		v, err := validateOptionalUUID("advisor_id", input.AdvisorID)
		if err != nil {
			return nil, err
		}
		req.AdvisorID = v
	}
	if input.StudentSnapshot != nil {
		req.StudentSnapshot = cleanStudentSnapshot(*input.StudentSnapshot)
	}
	if input.SubjectsSnapshot != nil {
		req.SubjectsSnapshot = cleanSubjects(*input.SubjectsSnapshot)
	}
	if input.GPARecords != nil {
		req.GPARecords = nonNilGPA(*input.GPARecords)
	}

	if err := s.repo.Update(ctx, req); err != nil {
		return nil, err
	}
	return req, nil
}

func (s *Service) SubmitMyRequest(ctx context.Context, actor ActorInfo, id string) (*YellowCardRequest, error) {
	req, err := s.findByIDValidated(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.UserID != actor.UserID {
		return nil, ErrNotFound
	}
	if req.Status != StatusDraft && req.Status != StatusRejected {
		return nil, fmt.Errorf("%w: only draft or rejected requests can be submitted", ErrInvalidState)
	}
	if err := validateForSubmission(req.StudentSnapshot, req.SubjectsSnapshot); err != nil {
		return nil, err
	}

	fromStatus := req.Status
	action := ActionSubmitted
	if fromStatus == StatusRejected {
		req.RevisionNo++
		req.RejectionTags = []string{}
		req.RejectionNote = ""
		action = ActionResubmitted
	}
	now := time.Now().UTC()
	req.Status = StatusPending
	req.SubmittedAt = &now

	if err := s.repo.Update(ctx, req); err != nil {
		return nil, err
	}
	_ = s.appendLog(ctx, req, actor, action, fromStatus, StatusPending, nil, "")
	return req, nil
}

// --- Admin flows (Figma Process & Approval screens) ---

func (s *Service) ListAdminRequests(ctx context.Context, filter ListFilter) (*ListResult, error) {
	if filter.Tab == "" && filter.Status == "" {
		filter.Tab = "pending"
	}
	if filter.CardType != "" && !strings.EqualFold(filter.CardType, "all") {
		ct, err := normalizeCardType(filter.CardType)
		if err != nil {
			return nil, err
		}
		filter.CardType = ct
	}
	if dept := strings.TrimSpace(filter.DepartmentID); dept != "" {
		if _, err := uuid.Parse(dept); err != nil {
			return nil, fmt.Errorf("%w: invalid department_id", ErrValidation)
		}
		filter.DepartmentID = dept
	}
	normalizePaging(&filter)

	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []YellowCardRequest{}
	}
	counts, err := s.repo.CountByTabs(ctx, "")
	if err != nil {
		return nil, err
	}
	return &ListResult{
		Items:      items,
		Counts:     counts,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: calcTotalPages(total, filter.Limit),
	}, nil
}

func (s *Service) GetAdminRequest(ctx context.Context, id string) (*DetailResult, error) {
	req, err := s.findByIDValidated(ctx, id)
	if err != nil {
		return nil, err
	}
	logs, _, err := s.repo.ListLogs(ctx, req.ID, 1, 100)
	if err != nil {
		return nil, err
	}
	if logs == nil {
		logs = []YellowCardLog{}
	}
	return &DetailResult{Request: *req, Logs: logs}, nil
}

// ApproveRequest approves a pending request (or re-approves a rejected request from Rejection History Recheck).
func (s *Service) ApproveRequest(ctx context.Context, id string, actor ActorInfo) (*YellowCardRequest, error) {
	req, err := s.findByIDValidated(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Status != StatusPending && req.Status != StatusRejected {
		return nil, fmt.Errorf("%w: only pending or rejected requests can be approved", ErrInvalidState)
	}

	fromStatus := req.Status
	action := ActionApproved
	if fromStatus == StatusRejected {
		action = ActionReapproved
	}
	now := time.Now().UTC()
	req.Status = StatusApproved
	req.RejectionTags = []string{}
	req.RejectionNote = ""
	req.ReviewedBy = optionalUUIDPtr(actor.UserID)
	req.ReviewedByName = actorDisplayName(actor)
	req.ReviewedAt = &now

	if err := s.repo.Update(ctx, req); err != nil {
		return nil, err
	}
	_ = s.appendLog(ctx, req, actor, action, fromStatus, StatusApproved, nil, "อนุมัติและส่งให้อาจารย์")
	return req, nil
}

// RejectRequest sends a pending request back for revision with preset reason tags and/or note.
func (s *Service) RejectRequest(ctx context.Context, id string, actor ActorInfo, input RejectInput) (*YellowCardRequest, error) {
	req, err := s.findByIDValidated(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Status != StatusPending {
		return nil, fmt.Errorf("%w: only pending requests can be rejected", ErrInvalidState)
	}

	tags, note, err := normalizeRejectionInput(input)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	req.Status = StatusRejected
	req.RejectionTags = tags
	req.RejectionNote = note
	req.ReviewedBy = optionalUUIDPtr(actor.UserID)
	req.ReviewedByName = actorDisplayName(actor)
	req.ReviewedAt = &now

	if err := s.repo.Update(ctx, req); err != nil {
		return nil, err
	}
	_ = s.appendLog(ctx, req, actor, ActionRejected, StatusPending, StatusRejected, tags, note)
	return req, nil
}

// UpdateRejection edits the rejection tags/note on an already-rejected request (Figma screen 4 "แก้ไข").
func (s *Service) UpdateRejection(ctx context.Context, id string, actor ActorInfo, input RejectInput) (*YellowCardRequest, error) {
	req, err := s.findByIDValidated(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Status != StatusRejected {
		return nil, fmt.Errorf("%w: only rejected requests can update rejection reason", ErrInvalidState)
	}

	tags, note, err := normalizeRejectionInput(input)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	req.RejectionTags = tags
	req.RejectionNote = note
	req.ReviewedBy = optionalUUIDPtr(actor.UserID)
	req.ReviewedByName = actorDisplayName(actor)
	req.ReviewedAt = &now

	if err := s.repo.Update(ctx, req); err != nil {
		return nil, err
	}
	_ = s.appendLog(ctx, req, actor, ActionRejectionUpdated, StatusRejected, StatusRejected, tags, note)
	return req, nil
}

func (s *Service) ListLogs(ctx context.Context, requestID string, page, limit int) (*LogListResult, error) {
	if trimmed := strings.TrimSpace(requestID); trimmed != "" {
		if _, err := uuid.Parse(trimmed); err != nil {
			return nil, fmt.Errorf("%w: invalid request_id", ErrValidation)
		}
		requestID = trimmed
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	items, total, err := s.repo.ListLogs(ctx, requestID, page, limit)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []YellowCardLog{}
	}
	return &LogListResult{
		Items:      items,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: calcTotalPages(total, limit),
	}, nil
}

// --- Advisor flows (YellowCardBackofficePage.tsx) ---

func (s *Service) ListAdvisorRequests(ctx context.Context, actor ActorInfo, filter ListFilter) (*ListResult, error) {
	advisorProfID, isPrivileged, err := s.resolveAdvisorScope(ctx, actor)
	if err != nil {
		return nil, err
	}
	if !isPrivileged && advisorProfID == "" {
		return &ListResult{
			Items:      []YellowCardRequest{},
			Counts:     &TabCounts{},
			Page:       1,
			Limit:      20,
			Total:      0,
			TotalPages: 1,
		}, nil
	}

	filter.AdvisorID = advisorProfID
	if filter.Status == "" {
		filter.Tab = "approved" // approved + advisor_approved
	}
	normalizePaging(&filter)

	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []YellowCardRequest{}
	}
	counts, err := s.repo.CountByTabs(ctx, advisorProfID)
	if err != nil {
		return nil, err
	}
	return &ListResult{
		Items:      items,
		Counts:     counts,
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: calcTotalPages(total, filter.Limit),
	}, nil
}

func (s *Service) AdvisorApprove(ctx context.Context, actor ActorInfo, id string) (*YellowCardRequest, error) {
	advisorProfID, isPrivileged, err := s.resolveAdvisorScope(ctx, actor)
	if err != nil {
		return nil, err
	}
	req, err := s.findByIDValidated(ctx, id)
	if err != nil {
		return nil, err
	}
	if !isPrivileged {
		if advisorProfID == "" || req.AdvisorID == nil || *req.AdvisorID != advisorProfID {
			return nil, ErrForbidden
		}
	}
	if req.Status != StatusApproved {
		return nil, fmt.Errorf("%w: only admin-approved requests can be approved by advisor", ErrInvalidState)
	}

	now := time.Now().UTC()
	req.Status = StatusAdvisorApproved
	req.AdvisorApprovedBy = optionalUUIDPtr(actor.UserID)
	req.AdvisorApprovedByName = actorDisplayName(actor)
	req.AdvisorApprovedAt = &now

	if err := s.repo.Update(ctx, req); err != nil {
		return nil, err
	}
	_ = s.appendLog(ctx, req, actor, ActionAdvisorApproved, StatusApproved, StatusAdvisorApproved, nil, "อาจารย์ที่ปรึกษาอนุมัติแล้ว")
	return req, nil
}

func (s *Service) AdvisorApproveBatch(ctx context.Context, actor ActorInfo, ids []string) (*BatchApproveResult, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("%w: ids are required", ErrValidation)
	}
	if len(ids) > 100 {
		return nil, fmt.Errorf("%w: at most 100 ids per batch", ErrValidation)
	}
	res := &BatchApproveResult{
		ApprovedIDs: []string{},
		SkippedIDs:  []string{},
	}
	for _, rawID := range ids {
		id := strings.TrimSpace(rawID)
		if id == "" {
			continue
		}
		if _, err := s.AdvisorApprove(ctx, actor, id); err != nil {
			res.SkippedIDs = append(res.SkippedIDs, id)
			continue
		}
		res.ApprovedIDs = append(res.ApprovedIDs, id)
	}
	return res, nil
}

// --- Internal helpers ---

func (s *Service) resolveAdvisorScope(ctx context.Context, actor ActorInfo) (professorID string, isPrivileged bool, err error) {
	role := strings.ToLower(strings.TrimSpace(actor.Role))
	if role == string(server.RoleAdmin) || role == string(server.RoleSuperAdmin) {
		return "", true, nil
	}
	u, err := s.repo.FindUserByID(ctx, actor.UserID)
	if err != nil {
		return "", false, err
	}
	if u == nil {
		return "", false, nil
	}
	prof, err := s.repo.FindProfessorByIDOrEmail(ctx, u.ProfessorID, u.Email)
	if err != nil {
		return "", false, err
	}
	if prof == nil {
		return "", false, nil
	}
	return prof.ID, false, nil
}

func (s *Service) findByIDValidated(ctx context.Context, id string) (*YellowCardRequest, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid request ID", ErrValidation)
	}
	req, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, ErrNotFound
	}
	return req, nil
}

func (s *Service) appendLog(ctx context.Context, req *YellowCardRequest, actor ActorInfo, action, fromStatus, toStatus string, tags []string, note string) error {
	if tags == nil {
		tags = []string{}
	}
	entry := &YellowCardLog{
		ID:            uuid.NewString(),
		RequestID:     req.ID,
		RequestNo:     req.RequestNo,
		RevisionNo:    req.RevisionNo,
		ActorID:       optionalUUIDPtr(actor.UserID),
		ActorName:     server.TruncateRunes(actorDisplayName(actor), 255),
		ActorRole:     server.TruncateRunes(actor.Role, 50),
		Action:        action,
		FromStatus:    fromStatus,
		ToStatus:      toStatus,
		RejectionTags: tags,
		Note:          strings.TrimSpace(note),
		CreatedAt:     time.Now().UTC(),
	}
	return s.repo.CreateLog(ctx, entry)
}

func normalizeCardType(raw string) (string, error) {
	ct := strings.ToLower(strings.TrimSpace(raw))
	if ct == "" {
		return CardTypeYellow, nil
	}
	if ct != CardTypeYellow && ct != CardTypeBlue {
		return "", fmt.Errorf("%w: card_type must be yellow or blue", ErrValidation)
	}
	return ct, nil
}

func normalizeRejectionInput(input RejectInput) ([]string, string, error) {
	seen := map[string]bool{}
	tags := []string{}
	for _, raw := range input.Tags {
		key := strings.ToLower(strings.TrimSpace(raw))
		if key == "" {
			continue
		}
		norm, ok := rejectionReasonMap[key]
		if !ok {
			return nil, "", fmt.Errorf("%w: invalid rejection tag %q", ErrValidation, raw)
		}
		if !seen[norm] {
			seen[norm] = true
			tags = append(tags, norm)
		}
	}
	note := strings.TrimSpace(input.Note)
	if len(tags) == 0 && note == "" {
		return nil, "", fmt.Errorf("%w: at least one rejection tag or note is required", ErrValidation)
	}
	return tags, note, nil
}

func validateForSubmission(snap StudentSnapshot, subjects []SubjectSnapshot) error {
	if strings.TrimSpace(snap.Name) == "" {
		return fmt.Errorf("%w: student_snapshot.name is required to submit", ErrValidation)
	}
	if strings.TrimSpace(snap.StudentID) == "" {
		return fmt.Errorf("%w: student_snapshot.student_id is required to submit", ErrValidation)
	}
	if len(subjects) == 0 {
		return fmt.Errorf("%w: at least one subject is required to submit", ErrValidation)
	}
	return nil
}

func cleanStudentSnapshot(s StudentSnapshot) StudentSnapshot {
	return StudentSnapshot{
		Name:           strings.TrimSpace(s.Name),
		StudentID:      strings.TrimSpace(s.StudentID),
		Email:          strings.TrimSpace(s.Email),
		AvatarURL:      strings.TrimSpace(s.AvatarURL),
		MajorName:      strings.TrimSpace(s.MajorName),
		MinorName:      strings.TrimSpace(s.MinorName),
		CurriculumName: strings.TrimSpace(s.CurriculumName),
		AdvisorName:    strings.TrimSpace(s.AdvisorName),
		Address:        strings.TrimSpace(s.Address),
		Phone:          strings.TrimSpace(s.Phone),
	}
}

func cleanSubjects(items []SubjectSnapshot) []SubjectSnapshot {
	if items == nil {
		return []SubjectSnapshot{}
	}
	out := make([]SubjectSnapshot, 0, len(items))
	for _, it := range items {
		code := strings.TrimSpace(it.CourseCode)
		name := strings.TrimSpace(it.Name)
		if code == "" && name == "" {
			continue
		}
		out = append(out, SubjectSnapshot{
			CourseID:    strings.TrimSpace(it.CourseID),
			CourseCode:  code,
			Name:        name,
			Term:        strings.TrimSpace(it.Term),
			Credits:     it.Credits,
			Grade:       strings.ToUpper(strings.TrimSpace(it.Grade)),
			SectionType: strings.ToUpper(strings.TrimSpace(it.SectionType)),
			GroupName:   strings.TrimSpace(it.GroupName),
		})
	}
	return out
}

func nonNilGPA(items []GPATermRecord) []GPATermRecord {
	if items == nil {
		return []GPATermRecord{}
	}
	return items
}

func validateOptionalUUID(field string, raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if _, err := uuid.Parse(trimmed); err != nil {
		return nil, fmt.Errorf("%w: invalid %s", ErrValidation, field)
	}
	return &trimmed, nil
}

func optionalUUIDPtr(raw string) *string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if _, err := uuid.Parse(trimmed); err != nil {
		return nil
	}
	return &trimmed
}

func actorDisplayName(actor ActorInfo) string {
	if name := strings.TrimSpace(actor.Name); name != "" {
		return name
	}
	return "User"
}

func normalizePaging(filter *ListFilter) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
}

func calcTotalPages(total int64, limit int) int {
	pages := int(math.Ceil(float64(total) / float64(limit)))
	if pages < 1 {
		return 1
	}
	return pages
}
