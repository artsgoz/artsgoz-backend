package academic

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound       = errors.New("curriculum not found")
	ErrCourseNotFound = errors.New("course not found")
	ErrUserNotFound   = errors.New("user not found")
	ErrValidation     = errors.New("validation failed")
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
		return nil, ErrValidation
	}
	item, err := s.repo.FindCurriculumByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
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
	var currID *string
	if input.CurriculumID != nil {
		trimmed := strings.TrimSpace(*input.CurriculumID)
		if trimmed != "" {
			if _, err := uuid.Parse(trimmed); err != nil {
				return nil, errors.New("invalid curriculum_id")
			}
			curr, err := s.repo.FindCurriculumByID(ctx, trimmed)
			if err != nil {
				return nil, err
			}
			if curr == nil {
				return nil, ErrNotFound
			}
			currID = &trimmed
		}
	}

	var minorID *string
	if input.MinorDepartmentID != nil {
		trimmed := strings.TrimSpace(*input.MinorDepartmentID)
		if trimmed != "" {
			if _, err := uuid.Parse(trimmed); err != nil {
				return nil, errors.New("invalid minor_department_id")
			}
			minorID = &trimmed
		}
	}

	if err := s.repo.UpdateUserAcademicProfile(ctx, userID, currID, minorID); err != nil {
		return nil, err
	}
	return s.GetStudentProfile(ctx, userID)
}

func (s *Service) GetTrackingOverview(ctx context.Context, userID string, overrideCurriculumID string) (*TrackingOverviewResponse, error) {
	u, err := s.repo.GetUserProfile(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}

	curriculumID := strings.TrimSpace(overrideCurriculumID)
	if curriculumID == "" && u.CurriculumID != nil {
		curriculumID = *u.CurriculumID
	}

	var curr *Curriculum
	if curriculumID != "" {
		if _, err := uuid.Parse(curriculumID); err != nil {
			return nil, ErrValidation
		}
		curr, err = s.repo.FindCurriculumByID(ctx, curriculumID)
		if err != nil {
			return nil, err
		}
	}

	studentCourses, err := s.repo.ListStudentCourses(ctx, userID)
	if err != nil {
		return nil, err
	}
	scByCourseID := make(map[string]StudentCourse, len(studentCourses))
	for _, sc := range studentCourses {
		scByCourseID[sc.CourseID] = sc
	}

	customCourses, err := s.repo.ListCustomCourses(ctx, userID)
	if err != nil {
		return nil, err
	}

	sectionByID := map[string]SectionCurriculum{}
	progressMap := map[string]*SectionProgress{}
	progressOrder := []string{}
	subjects := []TrackedCourseItem{}
	seenCourseIDs := map[string]bool{}
	totalCompleted := 0.0
	totalRequired := 0

	if curr != nil {
		totalRequired = curr.TotalCredits
		for _, sec := range curr.Sections {
			sectionByID[sec.ID] = sec
			p := &SectionProgress{
				SectionCurriculumID: sec.ID,
				SectionType:         sec.SectionType,
				Title:               sec.Title,
				RequiredCredits:     sec.RequiredCredits,
			}
			progressMap[sec.ID] = p
			progressOrder = append(progressOrder, sec.ID)

			for _, scCourse := range sec.Courses {
				if scCourse.Course == nil {
					continue
				}
				c := scCourse.Course
				seenCourseIDs[c.ID] = true
				semester := scCourse.RecommendedSemester
				if semester < 1 {
					semester = 1
				}
				grade := ""
				completed := false
				if st, ok := scByCourseID[c.ID]; ok {
					if st.Semester > 0 {
						semester = st.Semester
					}
					grade = st.Grade
					completed = st.Completed
				}
				if completed {
					p.CompletedCredits += c.CreditCount
					totalCompleted += c.CreditCount
				}
				subjects = append(subjects, TrackedCourseItem{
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
					p := progressMap[minorSec.ID]
					for _, msec := range minorCurr.Sections {
						for _, scCourse := range msec.Courses {
							if scCourse.Course == nil || seenCourseIDs[scCourse.Course.ID] {
								continue
							}
							c := scCourse.Course
							seenCourseIDs[c.ID] = true
							semester := scCourse.RecommendedSemester
							if semester < 1 {
								semester = 4
							}
							grade := ""
							completed := false
							if st, ok := scByCourseID[c.ID]; ok {
								if st.Semester > 0 {
									semester = st.Semester
								}
								grade = st.Grade
								completed = st.Completed
							}
							if completed {
								if p != nil {
									p.CompletedCredits += c.CreditCount
								}
								totalCompleted += c.CreditCount
							}
							subjects = append(subjects, TrackedCourseItem{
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
			}
		}
	}

	// Include custom courses created by this student
	for _, c := range customCourses {
		if seenCourseIDs[c.ID] {
			continue
		}
		seenCourseIDs[c.ID] = true
		semester := 1
		grade := ""
		completed := false
		sectionID := ""
		sectionType := "FREE"
		sectionTitle := "หมวดวิชาเลือกเสรี"

		if st, ok := scByCourseID[c.ID]; ok {
			if st.Semester > 0 {
				semester = st.Semester
			}
			grade = st.Grade
			completed = st.Completed
			if st.SectionCurriculumID != nil && *st.SectionCurriculumID != "" {
				sectionID = *st.SectionCurriculumID
				if sec, exists := sectionByID[sectionID]; exists {
					sectionType = sec.SectionType
					sectionTitle = sec.Title
				}
			}
		}

		if completed {
			totalCompleted += c.CreditCount
			if p, exists := progressMap[sectionID]; exists {
				p.CompletedCredits += c.CreditCount
			} else {
				for _, pid := range progressOrder {
					if progressMap[pid].SectionType == "FREE" {
						progressMap[pid].CompletedCredits += c.CreditCount
						break
					}
				}
			}
		}

		subjects = append(subjects, TrackedCourseItem{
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

	progressList := make([]SectionProgress, 0, len(progressOrder))
	for _, pid := range progressOrder {
		progressList = append(progressList, *progressMap[pid])
	}

	return &TrackingOverviewResponse{
		Curriculum:            curr,
		MinorDepartmentID:     u.MinorDepartmentID,
		TotalCompletedCredits: totalCompleted,
		TotalRequiredCredits:  totalRequired,
		Progress:              progressList,
		Subjects:              subjects,
	}, nil
}

func (s *Service) UpsertStudentCourse(ctx context.Context, userID string, courseID string, input UpsertStudentCourseInput) (*StudentCourse, error) {
	if _, err := uuid.Parse(courseID); err != nil {
		return nil, ErrValidation
	}
	course, err := s.repo.FindCourseByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if course == nil {
		return nil, ErrCourseNotFound
	}
	semester := input.Semester
	if semester < 1 || semester > 12 {
		semester = 1
	}
	var secID *string
	if input.SectionCurriculumID != nil && strings.TrimSpace(*input.SectionCurriculumID) != "" {
		v := strings.TrimSpace(*input.SectionCurriculumID)
		if _, err := uuid.Parse(v); err != nil {
			return nil, errors.New("invalid section_curriculum_id")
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
		Grade:               strings.ToUpper(strings.TrimSpace(input.Grade)),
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
		return nil, errors.New("course_code and name are required")
	}
	credits := input.Credits
	if credits <= 0 || credits > 12 {
		return nil, errors.New("credits must be between 0.5 and 12")
	}
	semester := input.Semester
	if semester < 1 || semester > 12 {
		semester = 1
	}

	var secID *string
	if input.SectionCurriculumID != nil && strings.TrimSpace(*input.SectionCurriculumID) != "" {
		v := strings.TrimSpace(*input.SectionCurriculumID)
		if _, err := uuid.Parse(v); err != nil {
			return nil, errors.New("invalid section_curriculum_id")
		}
		secID = &v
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
		Grade:               strings.ToUpper(strings.TrimSpace(input.Grade)),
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
		SectionType:         "FREE",
		SectionTitle:        "หมวดวิชาเลือกเสรี",
		Semester:            sc.Semester,
		Grade:               sc.Grade,
		Completed:           sc.Completed,
		IsCustom:            true,
	}, nil
}

func (s *Service) DeleteCustomSubject(ctx context.Context, userID string, courseID string) error {
	if _, err := uuid.Parse(courseID); err != nil {
		return ErrValidation
	}
	return s.repo.DeleteCustomCourse(ctx, userID, courseID)
}

func (s *Service) CreateCurriculum(ctx context.Context, input CreateCurriculumInput) (*Curriculum, error) {
	code := strings.TrimSpace(input.Code)
	name := strings.TrimSpace(input.Name)
	deptID := strings.TrimSpace(input.DepartmentID)
	activeYear := strings.TrimSpace(input.ActiveYear)
	if code == "" || name == "" || deptID == "" || activeYear == "" {
		return nil, errors.New("code, name, department_id, and active_year are required")
	}
	if _, err := uuid.Parse(deptID); err != nil {
		return nil, errors.New("invalid department_id")
	}
	degree := strings.ToUpper(strings.TrimSpace(input.Degree))
	if degree == "" {
		degree = "UNDERGRADUATE"
	}
	programType := strings.ToUpper(strings.TrimSpace(input.ProgramType))
	if programType == "" {
		programType = "NORMAL"
	}
	trackType := strings.ToUpper(strings.TrimSpace(input.TrackType))
	if trackType == "" {
		trackType = "SINGLE_MAJOR"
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

func (s *Service) CreateSection(ctx context.Context, curriculumID string, input CreateSectionInput) (*SectionCurriculum, error) {
	if _, err := uuid.Parse(curriculumID); err != nil {
		return nil, ErrValidation
	}
	secType := strings.ToUpper(strings.TrimSpace(input.SectionType))
	if !validSectionTypes[secType] {
		return nil, errors.New("invalid section_type")
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, errors.New("title is required")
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
		return nil, errors.New("course_code and name are required")
	}
	credits := input.Credits
	if credits <= 0 {
		credits = 3
	}
	now := time.Now().UTC()
	course := &Course{
		ID:           uuid.NewString(),
		CourseCode:   code,
		Name:         name,
		CreditCount:  credits,
		DepartmentID: input.DepartmentID,
		IsCustom:     false,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	var sc *SectionCourse
	if input.SectionCurriculumID != nil && strings.TrimSpace(*input.SectionCurriculumID) != "" {
		secID := strings.TrimSpace(*input.SectionCurriculumID)
		if _, err := uuid.Parse(secID); err != nil {
			return nil, errors.New("invalid section_curriculum_id")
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
