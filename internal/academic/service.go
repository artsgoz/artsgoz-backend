package academic

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrNotFound       = errors.New("curriculum not found")
	ErrCourseNotFound = errors.New("course not found")
	ErrUserNotFound   = errors.New("user not found")
	ErrValidation     = errors.New("validation failed")
	ErrConflict       = errors.New("resource already exists")
)

var validSectionTypes = map[string]bool{
	"BASIC":                true,
	"GENERAL":              true,
	"SPECIFIC_REQUIREMENT": true,
	"SPECIALIZED":          true,
	"SURVEY":               true,
	"MINOR":                true,
	"FREE":                 true,
}

var validDegrees = map[string]bool{
	"UNDERGRADUATE": true,
	"GRADUATE":      true,
	"PHD":           true,
}

var validProgramTypes = map[string]bool{
	"NORMAL": true,
	"HONORS": true,
}

var validTrackTypes = map[string]bool{
	"SINGLE_MAJOR": true,
	"MAJOR_MINOR":  true,
	"MINOR":        true,
}

var validGrades = map[string]bool{
	"":   true,
	"A":  true,
	"B+": true,
	"B":  true,
	"C+": true,
	"C":  true,
	"D+": true,
	"D":  true,
	"F":  true,
	"S":  true,
	"U":  true,
	"W":  true,
	"I":  true,
	"P":  true,
	"V":  true,
}

var nonPassingGrades = map[string]bool{
	"F": true,
	"U": true,
	"W": true,
	"I": true,
}

type UpdateProfileInput struct {
	CurriculumID      *string `json:"curriculum_id"`
	MinorDepartmentID *string `json:"minor_department_id"`
}

type UpsertStudentCourseInput struct {
	SectionCurriculumID *string `json:"section_curriculum_id"`
	Semester            int     `json:"semester"`
	Grade               string  `json:"grade"`
	Completed           bool    `json:"completed"`
}

type AddCustomSubjectInput struct {
	CourseCode          string  `json:"course_code"`
	Name                string  `json:"name"`
	Credits             float64 `json:"credits"`
	SectionCurriculumID *string `json:"section_curriculum_id"`
	Semester            int     `json:"semester"`
	Grade               string  `json:"grade"`
	Completed           bool    `json:"completed"`
}

type CreateCurriculumInput struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	DepartmentID string `json:"department_id"`
	Degree       string `json:"degree"`
	ProgramType  string `json:"program_type"`
	TrackType    string `json:"track_type"`
	ActiveYear   string `json:"active_year"`
	DueYear      string `json:"due_year"`
	TotalCredits int    `json:"total_credits"`
}

type CreateSectionInput struct {
	SectionType     string `json:"section_type"`
	Title           string `json:"title"`
	RequiredCredits int    `json:"required_credits"`
	SortOrder       int    `json:"sort_order"`
}

type CreateCourseInput struct {
	CourseCode          string  `json:"course_code"`
	Name                string  `json:"name"`
	Credits             float64 `json:"credits"`
	DepartmentID        *string `json:"department_id"`
	SectionCurriculumID *string `json:"section_curriculum_id"`
	RecommendedSemester int     `json:"recommended_semester"`
	GroupName           string  `json:"group_name"`
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListCurricula(ctx context.Context, filter CurriculumFilter) ([]Curriculum, error) {
	if v := strings.TrimSpace(filter.DepartmentID); v != "" {
		if _, err := uuid.Parse(v); err != nil {
			return nil, fmt.Errorf("%w: invalid department_id", ErrValidation)
		}
		filter.DepartmentID = v
	}
	if v := strings.ToUpper(strings.TrimSpace(filter.ProgramType)); v != "" {
		if !validProgramTypes[v] {
			return nil, fmt.Errorf("%w: invalid program_type", ErrValidation)
		}
		filter.ProgramType = v
	}
	if v := strings.ToUpper(strings.TrimSpace(filter.TrackType)); v != "" {
		if !validTrackTypes[v] {
			return nil, fmt.Errorf("%w: invalid track_type", ErrValidation)
		}
		filter.TrackType = v
	}

	items, err := s.repo.ListCurricula(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []Curriculum{}, nil
	}
	return items, nil
}

func (s *Service) GetCurriculumByID(ctx context.Context, id string) (*Curriculum, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid curriculum ID", ErrValidation)
	}
	item, err := s.repo.FindCurriculumByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil || !item.IsActive {
		return nil, ErrNotFound
	}
	return item, nil
}

func (s *Service) GetStudentProfile(ctx context.Context, userID string) (*StudentAcademicProfile, error) {
	u, err := s.repo.GetUserProfile(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	out := &StudentAcademicProfile{
		UserID:            u.ID,
		CurriculumID:      u.CurriculumID,
		MinorDepartmentID: u.MinorDepartmentID,
		PDPAAgreed:        u.PDPAAgreed,
	}
	if u.CurriculumID != nil && *u.CurriculumID != "" {
		curr, err := s.repo.FindCurriculumByID(ctx, *u.CurriculumID)
		if err != nil {
			return nil, err
		}
		out.Curriculum = curr
	}
	return out, nil
}

func (s *Service) UpdateStudentProfile(ctx context.Context, userID string, input UpdateProfileInput) (*StudentAcademicProfile, error) {
	u, err := s.repo.GetUserProfile(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}

	// Preserve existing values for omitted (nil) fields; empty string ("") clears the field.
	currID := u.CurriculumID
	if input.CurriculumID != nil {
		trimmed := strings.TrimSpace(*input.CurriculumID)
		if trimmed == "" {
			currID = nil
		} else {
			if _, err := uuid.Parse(trimmed); err != nil {
				return nil, fmt.Errorf("%w: invalid curriculum_id", ErrValidation)
			}
			curr, err := s.repo.FindCurriculumByID(ctx, trimmed)
			if err != nil {
				return nil, err
			}
			if curr == nil || !curr.IsActive {
				return nil, ErrNotFound
			}
			if curr.TrackType == "MINOR" {
				return nil, fmt.Errorf("%w: cannot select a minor catalog as primary curriculum", ErrValidation)
			}
			currID = &trimmed
		}
	}

	minorID := u.MinorDepartmentID
	if input.MinorDepartmentID != nil {
		trimmed := strings.TrimSpace(*input.MinorDepartmentID)
		if trimmed == "" {
			minorID = nil
		} else {
			if _, err := uuid.Parse(trimmed); err != nil {
				return nil, fmt.Errorf("%w: invalid minor_department_id", ErrValidation)
			}
			exists, err := s.repo.DepartmentExists(ctx, trimmed)
			if err != nil {
				return nil, err
			}
			if !exists {
				return nil, fmt.Errorf("%w: minor department not found", ErrValidation)
			}
			minorID = &trimmed
		}
	}

	if err := s.repo.UpdateUserAcademicProfile(ctx, userID, currID, minorID); err != nil {
		return nil, err
	}
	return s.GetStudentProfile(ctx, userID)
}

type trackingAccumulator struct {
	scByCourseID   map[string]StudentCourse
	sectionByID    map[string]SectionCurriculum
	progressMap    map[string]*SectionProgress
	progressOrder  []string
	subjects       []TrackedCourseItem
	seenCourseIDs  map[string]bool
	totalCompleted float64
}

func newTrackingAccumulator(studentCourses []StudentCourse) *trackingAccumulator {
	scByCourseID := make(map[string]StudentCourse, len(studentCourses))
	for _, sc := range studentCourses {
		scByCourseID[sc.CourseID] = sc
	}
	return &trackingAccumulator{
		scByCourseID:  scByCourseID,
		sectionByID:   map[string]SectionCurriculum{},
		progressMap:   map[string]*SectionProgress{},
		progressOrder: []string{},
		subjects:      []TrackedCourseItem{},
		seenCourseIDs: map[string]bool{},
	}
}

func (a *trackingAccumulator) resolveTracking(courseID string, defaultSemester int) (int, string, bool) {
	semester := defaultSemester
	if semester < 1 {
		semester = 1
	}
	grade := ""
	completed := false
	if st, ok := a.scByCourseID[courseID]; ok {
		if st.Semester > 0 {
			semester = st.Semester
		}
		grade = st.Grade
		completed = st.Completed
	}
	return semester, grade, completed
}

func (a *trackingAccumulator) addCompletedCredits(sectionID string, credits float64) {
	a.totalCompleted += credits
	if p, exists := a.progressMap[sectionID]; exists && p != nil {
		p.CompletedCredits += credits
		return
	}
	for _, pid := range a.progressOrder {
		if a.progressMap[pid].SectionType == "FREE" {
			a.progressMap[pid].CompletedCredits += credits
			return
		}
	}
}

func (a *trackingAccumulator) appendCurriculumSections(curr *Curriculum) {
	for _, sec := range curr.Sections {
		a.sectionByID[sec.ID] = sec
		a.progressMap[sec.ID] = &SectionProgress{
			SectionCurriculumID: sec.ID,
			SectionType:         sec.SectionType,
			Title:               sec.Title,
			RequiredCredits:     sec.RequiredCredits,
		}
		a.progressOrder = append(a.progressOrder, sec.ID)

		for _, scCourse := range sec.Courses {
			if scCourse.Course == nil || a.seenCourseIDs[scCourse.Course.ID] {
				continue
			}
			c := scCourse.Course
			a.seenCourseIDs[c.ID] = true
			semester, grade, completed := a.resolveTracking(c.ID, scCourse.RecommendedSemester)
			if completed {
				a.addCompletedCredits(sec.ID, c.CreditCount)
			}
			a.subjects = append(a.subjects, TrackedCourseItem{
				CourseID:            c.ID,
				CourseCode:          c.CourseCode,
				Name:                c.Name,
				Credits:             c.CreditCount,
				SectionCurriculumID: sec.ID,
				SectionType:         sec.SectionType,
				SectionTitle:        sec.Title,
				GroupName:           scCourse.GroupName,
				Semester:            semester,
				Grade:               grade,
				Completed:           completed,
				IsCustom:            c.IsCustom,
			})
		}
	}
}

func (a *trackingAccumulator) appendMinorCourses(minorSec *SectionCurriculum, minorCurr *Curriculum) {
	for _, msec := range minorCurr.Sections {
		for _, scCourse := range msec.Courses {
			if scCourse.Course == nil || a.seenCourseIDs[scCourse.Course.ID] {
				continue
			}
			c := scCourse.Course
			a.seenCourseIDs[c.ID] = true
			defaultSem := scCourse.RecommendedSemester
			if defaultSem < 1 {
				defaultSem = 4
			}
			semester, grade, completed := a.resolveTracking(c.ID, defaultSem)
			if completed {
				a.addCompletedCredits(minorSec.ID, c.CreditCount)
			}
			a.subjects = append(a.subjects, TrackedCourseItem{
				CourseID:            c.ID,
				CourseCode:          c.CourseCode,
				Name:                c.Name,
				Credits:             c.CreditCount,
				SectionCurriculumID: minorSec.ID,
				SectionType:         minorSec.SectionType,
				SectionTitle:        minorSec.Title,
				GroupName:           scCourse.GroupName,
				Semester:            semester,
				Grade:               grade,
				Completed:           completed,
				IsCustom:            c.IsCustom,
			})
		}
	}
}

func (a *trackingAccumulator) appendCustomCourses(customCourses []Course) {
	for _, c := range customCourses {
		if a.seenCourseIDs[c.ID] {
			continue
		}
		a.seenCourseIDs[c.ID] = true
		semester, grade, completed := a.resolveTracking(c.ID, 1)
		sectionID, sectionType, sectionTitle := a.resolveStudentCourseSection(c.ID)

		if completed {
			a.addCompletedCredits(sectionID, c.CreditCount)
		}
		a.subjects = append(a.subjects, TrackedCourseItem{
			CourseID:            c.ID,
			CourseCode:          c.CourseCode,
			Name:                c.Name,
			Credits:             c.CreditCount,
			SectionCurriculumID: sectionID,
			SectionType:         sectionType,
			SectionTitle:        sectionTitle,
			Semester:            semester,
			Grade:               grade,
			Completed:           completed,
			IsCustom:            true,
		})
	}
}

func (a *trackingAccumulator) appendExtraStudentCourses(studentCourses []StudentCourse) {
	for _, st := range studentCourses {
		if st.Course == nil || a.seenCourseIDs[st.CourseID] {
			continue
		}
		c := st.Course
		a.seenCourseIDs[c.ID] = true
		semester := st.Semester
		if semester < 1 {
			semester = 1
		}
		sectionID, sectionType, sectionTitle := a.resolveStudentCourseSection(c.ID)
		if st.Completed {
			a.addCompletedCredits(sectionID, c.CreditCount)
		}
		a.subjects = append(a.subjects, TrackedCourseItem{
			CourseID:            c.ID,
			CourseCode:          c.CourseCode,
			Name:                c.Name,
			Credits:             c.CreditCount,
			SectionCurriculumID: sectionID,
			SectionType:         sectionType,
			SectionTitle:        sectionTitle,
			Semester:            semester,
			Grade:               st.Grade,
			Completed:           st.Completed,
			IsCustom:            c.IsCustom,
		})
	}
}

func (a *trackingAccumulator) resolveStudentCourseSection(courseID string) (string, string, string) {
	sectionID := ""
	sectionType := "FREE"
	sectionTitle := "หมวดวิชาเลือกเสรี"
	if st, ok := a.scByCourseID[courseID]; ok && st.SectionCurriculumID != nil && *st.SectionCurriculumID != "" {
		sectionID = *st.SectionCurriculumID
		if sec, exists := a.sectionByID[sectionID]; exists {
			sectionType = sec.SectionType
			sectionTitle = sec.Title
		}
	}
	return sectionID, sectionType, sectionTitle
}

func (s *Service) GetTrackingOverview(ctx context.Context, userID string, overrideCurriculumID string) (*TrackingOverviewResponse, error) {
	u, err := s.repo.GetUserProfile(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}

	override := strings.TrimSpace(overrideCurriculumID)
	curriculumID := override
	if curriculumID == "" && u.CurriculumID != nil {
		curriculumID = *u.CurriculumID
	}

	var curr *Curriculum
	if curriculumID != "" {
		if _, err := uuid.Parse(curriculumID); err != nil {
			return nil, fmt.Errorf("%w: invalid curriculum_id", ErrValidation)
		}
		curr, err = s.repo.FindCurriculumByID(ctx, curriculumID)
		if err != nil {
			return nil, err
		}
		if override != "" && (curr == nil || !curr.IsActive) {
			return nil, ErrNotFound
		}
	}

	studentCourses, err := s.repo.ListStudentCourses(ctx, userID)
	if err != nil {
		return nil, err
	}
	customCourses, err := s.repo.ListCustomCourses(ctx, userID)
	if err != nil {
		return nil, err
	}

	acc := newTrackingAccumulator(studentCourses)
	totalRequired := 0

	if curr != nil {
		totalRequired = curr.TotalCredits
		acc.appendCurriculumSections(curr)

		// Attach real minor catalog courses when the student has selected a minor department
		if u.MinorDepartmentID != nil && strings.TrimSpace(*u.MinorDepartmentID) != "" {
			var minorSec *SectionCurriculum
			for i := range curr.Sections {
				if curr.Sections[i].SectionType == "MINOR" {
					minorSec = &curr.Sections[i]
					break
				}
			}
			if minorSec != nil {
				minorCurr, err := s.repo.FindMinorCurriculumByDepartmentID(ctx, *u.MinorDepartmentID)
				if err != nil {
					return nil, err
				}
				if minorCurr != nil {
					acc.appendMinorCourses(minorSec, minorCurr)
				}
			}
		}
	}

	acc.appendCustomCourses(customCourses)
	acc.appendExtraStudentCourses(studentCourses)

	progressList := make([]SectionProgress, 0, len(acc.progressOrder))
	for _, pid := range acc.progressOrder {
		p := *acc.progressMap[pid]
		p.CompletedCredits = roundCredits(p.CompletedCredits)
		progressList = append(progressList, p)
	}

	return &TrackingOverviewResponse{
		Curriculum:            curr,
		MinorDepartmentID:     u.MinorDepartmentID,
		TotalCompletedCredits: roundCredits(acc.totalCompleted),
		TotalRequiredCredits:  totalRequired,
		Progress:              progressList,
		Subjects:              acc.subjects,
	}, nil
}

func (s *Service) UpsertStudentCourse(ctx context.Context, userID string, courseID string, input UpsertStudentCourseInput) (*StudentCourse, error) {
	if _, err := uuid.Parse(courseID); err != nil {
		return nil, fmt.Errorf("%w: invalid course ID", ErrValidation)
	}
	course, err := s.repo.FindCourseByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if course == nil {
		return nil, ErrCourseNotFound
	}
	// Prevent cross-user access to another student's private custom course.
	if course.IsCustom && (course.CreatedByUserID == nil || *course.CreatedByUserID != userID) {
		return nil, ErrCourseNotFound
	}

	grade, err := normalizeAndValidateGrade(input.Grade, input.Completed)
	if err != nil {
		return nil, err
	}

	semester := input.Semester
	if semester < 1 || semester > 12 {
		semester = 1
	}
	var secID *string
	if input.SectionCurriculumID != nil && strings.TrimSpace(*input.SectionCurriculumID) != "" {
		v := strings.TrimSpace(*input.SectionCurriculumID)
		if _, err := uuid.Parse(v); err != nil {
			return nil, fmt.Errorf("%w: invalid section_curriculum_id", ErrValidation)
		}
		sec, err := s.repo.FindSectionByID(ctx, v)
		if err != nil {
			return nil, err
		}
		if sec == nil {
			return nil, fmt.Errorf("%w: section_curriculum_id not found", ErrValidation)
		}
		secID = &v
	}

	now := time.Now().UTC()
	sc := &StudentCourse{
		ID:                  uuid.NewString(),
		UserID:              userID,
		CourseID:            courseID,
		SectionCurriculumID: secID,
		Semester:            semester,
		Grade:               grade,
		Completed:           input.Completed,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := s.repo.UpsertStudentCourse(ctx, sc); err != nil {
		return nil, err
	}
	sc.Course = course
	return sc, nil
}

func (s *Service) AddCustomSubject(ctx context.Context, userID string, input AddCustomSubjectInput) (*TrackedCourseItem, error) {
	code := strings.TrimSpace(input.CourseCode)
	name := strings.TrimSpace(input.Name)
	if code == "" || name == "" {
		return nil, fmt.Errorf("%w: course_code and name are required", ErrValidation)
	}
	if utf8.RuneCountInString(code) > 20 {
		return nil, fmt.Errorf("%w: course_code must be at most 20 characters", ErrValidation)
	}
	if utf8.RuneCountInString(name) > 500 {
		return nil, fmt.Errorf("%w: name must be at most 500 characters", ErrValidation)
	}
	credits := input.Credits
	if credits < 0.5 || credits > 12 {
		return nil, fmt.Errorf("%w: credits must be between 0.5 and 12", ErrValidation)
	}
	grade, err := normalizeAndValidateGrade(input.Grade, input.Completed)
	if err != nil {
		return nil, err
	}
	semester := input.Semester
	if semester < 1 || semester > 12 {
		semester = 1
	}

	var secID *string
	sectionType := "FREE"
	sectionTitle := "หมวดวิชาเลือกเสรี"
	if input.SectionCurriculumID != nil && strings.TrimSpace(*input.SectionCurriculumID) != "" {
		v := strings.TrimSpace(*input.SectionCurriculumID)
		if _, err := uuid.Parse(v); err != nil {
			return nil, fmt.Errorf("%w: invalid section_curriculum_id", ErrValidation)
		}
		sec, err := s.repo.FindSectionByID(ctx, v)
		if err != nil {
			return nil, err
		}
		if sec == nil {
			return nil, fmt.Errorf("%w: section_curriculum_id not found", ErrValidation)
		}
		secID = &v
		sectionType = sec.SectionType
		sectionTitle = sec.Title
	}

	now := time.Now().UTC()
	uid := userID
	course := &Course{
		ID:              uuid.NewString(),
		CourseCode:      code,
		Name:            name,
		CreditCount:     credits,
		IsCustom:        true,
		CreatedByUserID: &uid,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	sc := &StudentCourse{
		ID:                  uuid.NewString(),
		UserID:              userID,
		CourseID:            course.ID,
		SectionCurriculumID: secID,
		Semester:            semester,
		Grade:               grade,
		Completed:           input.Completed,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := s.repo.CreateCustomCourseWithTracking(ctx, course, sc); err != nil {
		return nil, err
	}

	secIDStr := ""
	if secID != nil {
		secIDStr = *secID
	}
	return &TrackedCourseItem{
		CourseID:            course.ID,
		CourseCode:          course.CourseCode,
		Name:                course.Name,
		Credits:             course.CreditCount,
		SectionCurriculumID: secIDStr,
		SectionType:         sectionType,
		SectionTitle:        sectionTitle,
		Semester:            sc.Semester,
		Grade:               sc.Grade,
		Completed:           sc.Completed,
		IsCustom:            true,
	}, nil
}

func (s *Service) DeleteCustomSubject(ctx context.Context, userID string, courseID string) error {
	if _, err := uuid.Parse(courseID); err != nil {
		return fmt.Errorf("%w: invalid course ID", ErrValidation)
	}
	return s.repo.DeleteCustomCourse(ctx, userID, courseID)
}

func (s *Service) CreateCurriculum(ctx context.Context, input CreateCurriculumInput) (*Curriculum, error) {
	code := strings.TrimSpace(input.Code)
	name := strings.TrimSpace(input.Name)
	deptID := strings.TrimSpace(input.DepartmentID)
	activeYear := strings.TrimSpace(input.ActiveYear)
	if code == "" || name == "" || deptID == "" || activeYear == "" {
		return nil, fmt.Errorf("%w: code, name, department_id, and active_year are required", ErrValidation)
	}
	if _, err := uuid.Parse(deptID); err != nil {
		return nil, fmt.Errorf("%w: invalid department_id", ErrValidation)
	}
	exists, err := s.repo.DepartmentExists(ctx, deptID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("%w: department not found", ErrValidation)
	}

	degree := strings.ToUpper(strings.TrimSpace(input.Degree))
	if degree == "" {
		degree = "UNDERGRADUATE"
	}
	if !validDegrees[degree] {
		return nil, fmt.Errorf("%w: invalid degree", ErrValidation)
	}
	programType := strings.ToUpper(strings.TrimSpace(input.ProgramType))
	if programType == "" {
		programType = "NORMAL"
	}
	if !validProgramTypes[programType] {
		return nil, fmt.Errorf("%w: invalid program_type", ErrValidation)
	}
	trackType := strings.ToUpper(strings.TrimSpace(input.TrackType))
	if trackType == "" {
		trackType = "SINGLE_MAJOR"
	}
	if !validTrackTypes[trackType] {
		return nil, fmt.Errorf("%w: invalid track_type", ErrValidation)
	}
	totalCredits := input.TotalCredits
	if totalCredits <= 0 {
		totalCredits = 135
	}

	now := time.Now().UTC()
	c := &Curriculum{
		ID:           uuid.NewString(),
		Code:         code,
		Name:         name,
		DepartmentID: deptID,
		Degree:       degree,
		ProgramType:  programType,
		TrackType:    trackType,
		ActiveYear:   activeYear,
		DueYear:      strings.TrimSpace(input.DueYear),
		TotalCredits: totalCredits,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateCurriculum(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

type UpdateCurriculumInput struct {
	Code         *string `json:"code"`
	Name         *string `json:"name"`
	DepartmentID *string `json:"department_id"`
	Degree       *string `json:"degree"`
	ProgramType  *string `json:"program_type"`
	TrackType    *string `json:"track_type"`
	ActiveYear   *string `json:"active_year"`
	DueYear      *string `json:"due_year"`
	TotalCredits *int    `json:"total_credits"`
	IsActive     *bool   `json:"is_active"`
}

func (s *Service) UpdateCurriculum(ctx context.Context, id string, input UpdateCurriculumInput) (*Curriculum, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("%w: invalid curriculum ID", ErrValidation)
	}
	existing, err := s.repo.FindCurriculumByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}
	if input.Code != nil {
		code := strings.TrimSpace(*input.Code)
		if code == "" {
			return nil, fmt.Errorf("%w: code cannot be empty", ErrValidation)
		}
		existing.Code = code
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: name cannot be empty", ErrValidation)
		}
		existing.Name = name
	}
	if input.DepartmentID != nil {
		deptID := strings.TrimSpace(*input.DepartmentID)
		if _, err := uuid.Parse(deptID); err != nil {
			return nil, fmt.Errorf("%w: invalid department_id", ErrValidation)
		}
		exists, err := s.repo.DepartmentExists(ctx, deptID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, fmt.Errorf("%w: department not found", ErrValidation)
		}
		existing.DepartmentID = deptID
	}
	if input.Degree != nil {
		degree := strings.ToUpper(strings.TrimSpace(*input.Degree))
		if !validDegrees[degree] {
			return nil, fmt.Errorf("%w: invalid degree", ErrValidation)
		}
		existing.Degree = degree
	}
	if input.ProgramType != nil {
		programType := strings.ToUpper(strings.TrimSpace(*input.ProgramType))
		if !validProgramTypes[programType] {
			return nil, fmt.Errorf("%w: invalid program_type", ErrValidation)
		}
		existing.ProgramType = programType
	}
	if input.TrackType != nil {
		trackType := strings.ToUpper(strings.TrimSpace(*input.TrackType))
		if !validTrackTypes[trackType] {
			return nil, fmt.Errorf("%w: invalid track_type", ErrValidation)
		}
		existing.TrackType = trackType
	}
	if input.ActiveYear != nil {
		year := strings.TrimSpace(*input.ActiveYear)
		if year == "" {
			return nil, fmt.Errorf("%w: active_year cannot be empty", ErrValidation)
		}
		existing.ActiveYear = year
	}
	if input.DueYear != nil {
		existing.DueYear = strings.TrimSpace(*input.DueYear)
	}
	if input.TotalCredits != nil {
		if *input.TotalCredits <= 0 {
			return nil, fmt.Errorf("%w: total_credits must be positive", ErrValidation)
		}
		existing.TotalCredits = *input.TotalCredits
	}
	if input.IsActive != nil {
		existing.IsActive = *input.IsActive
	}
	if err := s.repo.UpdateCurriculum(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) CreateSection(ctx context.Context, curriculumID string, input CreateSectionInput) (*SectionCurriculum, error) {
	if _, err := uuid.Parse(curriculumID); err != nil {
		return nil, fmt.Errorf("%w: invalid curriculum ID", ErrValidation)
	}
	curr, err := s.repo.FindCurriculumByID(ctx, curriculumID)
	if err != nil {
		return nil, err
	}
	if curr == nil {
		return nil, ErrNotFound
	}
	secType := strings.ToUpper(strings.TrimSpace(input.SectionType))
	if !validSectionTypes[secType] {
		return nil, fmt.Errorf("%w: invalid section_type", ErrValidation)
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrValidation)
	}
	if input.RequiredCredits < 0 {
		return nil, fmt.Errorf("%w: required_credits must be non-negative", ErrValidation)
	}
	now := time.Now().UTC()
	sec := &SectionCurriculum{
		ID:              uuid.NewString(),
		CurriculumID:    curriculumID,
		SectionType:     secType,
		Title:           title,
		RequiredCredits: input.RequiredCredits,
		SortOrder:       input.SortOrder,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateSectionCurriculum(ctx, sec); err != nil {
		return nil, err
	}
	return sec, nil
}

func (s *Service) CreateCourse(ctx context.Context, input CreateCourseInput) (*Course, error) {
	code := strings.TrimSpace(input.CourseCode)
	name := strings.TrimSpace(input.Name)
	if code == "" || name == "" {
		return nil, fmt.Errorf("%w: course_code and name are required", ErrValidation)
	}
	if utf8.RuneCountInString(code) > 20 {
		return nil, fmt.Errorf("%w: course_code must be at most 20 characters", ErrValidation)
	}
	if utf8.RuneCountInString(name) > 500 {
		return nil, fmt.Errorf("%w: name must be at most 500 characters", ErrValidation)
	}
	credits := input.Credits
	if credits == 0 {
		credits = 3
	}
	if credits < 0.5 || credits > 12 {
		return nil, fmt.Errorf("%w: credits must be between 0.5 and 12", ErrValidation)
	}

	var deptID *string
	if input.DepartmentID != nil && strings.TrimSpace(*input.DepartmentID) != "" {
		v := strings.TrimSpace(*input.DepartmentID)
		if _, err := uuid.Parse(v); err != nil {
			return nil, fmt.Errorf("%w: invalid department_id", ErrValidation)
		}
		exists, err := s.repo.DepartmentExists(ctx, v)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, fmt.Errorf("%w: department not found", ErrValidation)
		}
		deptID = &v
	}

	now := time.Now().UTC()
	course := &Course{
		ID:           uuid.NewString(),
		CourseCode:   code,
		Name:         name,
		CreditCount:  credits,
		DepartmentID: deptID,
		IsCustom:     false,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	var sc *SectionCourse
	if input.SectionCurriculumID != nil && strings.TrimSpace(*input.SectionCurriculumID) != "" {
		secID := strings.TrimSpace(*input.SectionCurriculumID)
		if _, err := uuid.Parse(secID); err != nil {
			return nil, fmt.Errorf("%w: invalid section_curriculum_id", ErrValidation)
		}
		sec, err := s.repo.FindSectionByID(ctx, secID)
		if err != nil {
			return nil, err
		}
		if sec == nil {
			return nil, fmt.Errorf("%w: section_curriculum_id not found", ErrValidation)
		}
		sem := input.RecommendedSemester
		if sem < 1 {
			sem = 1
		}
		sc = &SectionCourse{
			ID:                  uuid.NewString(),
			SectionCurriculumID: secID,
			CourseID:            course.ID,
			RecommendedSemester: sem,
			GroupName:           strings.TrimSpace(input.GroupName),
			CreatedAt:           now,
		}
	}
	if err := s.repo.CreateCourse(ctx, course, sc); err != nil {
		return nil, err
	}
	return course, nil
}

func normalizeAndValidateGrade(raw string, completed bool) (string, error) {
	grade := strings.ToUpper(strings.TrimSpace(raw))
	if !validGrades[grade] {
		return "", fmt.Errorf("%w: invalid grade %q", ErrValidation, grade)
	}
	if completed && nonPassingGrades[grade] {
		return "", fmt.Errorf("%w: cannot mark course completed with grade %s", ErrValidation, grade)
	}
	return grade, nil
}

func roundCredits(v float64) float64 {
	return math.Round(v*100) / 100
}
