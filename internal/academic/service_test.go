package academic_test

import (
	"context"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/academic"
	"github.com/artsgoz/artsgoz-backend/internal/user"
	"github.com/google/uuid"
)

type stubRepo struct {
	users          map[string]*user.User
	curricula      map[string]*academic.Curriculum
	courses        map[string]*academic.Course
	studentCourses map[string]academic.StudentCourse // key: userID:courseID
}

func newStubRepo() (*stubRepo, string, string, string, string) {
	userID := uuid.NewString()
	currID := uuid.NewString()
	secBasicID := uuid.NewString()
	secFreeID := uuid.NewString()
	courseID := uuid.NewString()

	c := &academic.Course{
		ID:          courseID,
		CourseCode:  "2200101",
		Name:        "อารยธรรมมนุษย์",
		CreditCount: 3,
	}
	curr := &academic.Curriculum{
		ID:           currID,
		Code:         "thai-2566-normal-single",
		Name:         "หลักสูตรเอกภาษาไทย ปี 2566 โครงการปกติ เอกเดี่ยว",
		DepartmentID: uuid.NewString(),
		Degree:       "UNDERGRADUATE",
		ProgramType:  "NORMAL",
		TrackType:    "SINGLE_MAJOR",
		ActiveYear:   "2566",
		TotalCredits: 135,
		IsActive:     true,
		Sections: []academic.SectionCurriculum{
			{
				ID:              secBasicID,
				CurriculumID:    currID,
				SectionType:     "BASIC",
				Title:           "หมวดวิชาพื้นฐานคณะ",
				RequiredCredits: 27,
				SortOrder:       1,
				Courses: []academic.SectionCourse{
					{
						ID:                  uuid.NewString(),
						SectionCurriculumID: secBasicID,
						CourseID:            courseID,
						Course:              c,
						RecommendedSemester: 1,
					},
				},
			},
			{
				ID:              secFreeID,
				CurriculumID:    currID,
				SectionType:     "FREE",
				Title:           "หมวดวิชาเลือกเสรี",
				RequiredCredits: 6,
				SortOrder:       2,
			},
		},
	}

	r := &stubRepo{
		users: map[string]*user.User{
			userID: {ID: userID, Username: "student", Email: "6640000022@student.chula.ac.th"},
		},
		curricula:      map[string]*academic.Curriculum{currID: curr},
		courses:        map[string]*academic.Course{courseID: c},
		studentCourses: map[string]academic.StudentCourse{},
	}
	return r, userID, currID, secFreeID, courseID
}

func (r *stubRepo) ListCurricula(ctx context.Context, filter academic.CurriculumFilter) ([]academic.Curriculum, error) {
	out := make([]academic.Curriculum, 0, len(r.curricula))
	for _, c := range r.curricula {
		out = append(out, *c)
	}
	return out, nil
}

func (r *stubRepo) FindCurriculumByID(ctx context.Context, id string) (*academic.Curriculum, error) {
	return r.curricula[id], nil
}

func (r *stubRepo) FindMinorCurriculumByDepartmentID(ctx context.Context, departmentID string) (*academic.Curriculum, error) {
	for _, c := range r.curricula {
		if c.DepartmentID == departmentID && c.TrackType == "MINOR" {
			return c, nil
		}
	}
	return nil, nil
}

func (r *stubRepo) CreateCurriculum(ctx context.Context, c *academic.Curriculum) error {
	r.curricula[c.ID] = c
	return nil
}

func (r *stubRepo) CreateSectionCurriculum(ctx context.Context, s *academic.SectionCurriculum) error {
	return nil
}

func (r *stubRepo) CreateCourse(ctx context.Context, course *academic.Course, sc *academic.SectionCourse) error {
	r.courses[course.ID] = course
	return nil
}

func (r *stubRepo) GetUserProfile(ctx context.Context, userID string) (*user.User, error) {
	return r.users[userID], nil
}

func (r *stubRepo) UpdateUserAcademicProfile(ctx context.Context, userID string, curriculumID *string, minorDepartmentID *string) error {
	u, ok := r.users[userID]
	if !ok {
		return academic.ErrUserNotFound
	}
	u.CurriculumID = curriculumID
	u.MinorDepartmentID = minorDepartmentID
	return nil
}

func (r *stubRepo) ListStudentCourses(ctx context.Context, userID string) ([]academic.StudentCourse, error) {
	out := []academic.StudentCourse{}
	for _, sc := range r.studentCourses {
		if sc.UserID == userID {
			out = append(out, sc)
		}
	}
	return out, nil
}

func (r *stubRepo) ListCustomCourses(ctx context.Context, userID string) ([]academic.Course, error) {
	out := []academic.Course{}
	for _, c := range r.courses {
		if c.IsCustom && c.CreatedByUserID != nil && *c.CreatedByUserID == userID {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (r *stubRepo) FindCourseByID(ctx context.Context, courseID string) (*academic.Course, error) {
	return r.courses[courseID], nil
}

func (r *stubRepo) UpsertStudentCourse(ctx context.Context, sc *academic.StudentCourse) error {
	r.studentCourses[sc.UserID+":"+sc.CourseID] = *sc
	return nil
}

func (r *stubRepo) CreateCustomCourseWithTracking(ctx context.Context, course *academic.Course, sc *academic.StudentCourse) error {
	r.courses[course.ID] = course
	r.studentCourses[sc.UserID+":"+sc.CourseID] = *sc
	return nil
}

func (r *stubRepo) DeleteCustomCourse(ctx context.Context, userID string, courseID string) error {
	c, ok := r.courses[courseID]
	if !ok || !c.IsCustom || c.CreatedByUserID == nil || *c.CreatedByUserID != userID {
		return academic.ErrCourseNotFound
	}
	delete(r.courses, courseID)
	delete(r.studentCourses, userID+":"+courseID)
	return nil
}

func TestAcademicService_TrackingAndCustomSubjects(t *testing.T) {
	repo, userID, currID, secFreeID, courseID := newStubRepo()
	svc := academic.NewService(repo)
	ctx := context.Background()

	// Set student's curriculum
	profile, err := svc.UpdateStudentProfile(ctx, userID, academic.UpdateProfileInput{
		CurriculumID: &currID,
	})
	if err != nil || profile.Curriculum == nil || profile.Curriculum.ID != currID {
		t.Fatalf("UpdateStudentProfile got=%#v err=%v", profile, err)
	}

	// Mark standard course completed
	if _, err := svc.UpsertStudentCourse(ctx, userID, courseID, academic.UpsertStudentCourseInput{
		Semester:  1,
		Grade:     "A",
		Completed: true,
	}); err != nil {
		t.Fatalf("UpsertStudentCourse error = %v", err)
	}

	// Add a custom free elective course
	custom, err := svc.AddCustomSubject(ctx, userID, academic.AddCustomSubjectInput{
		CourseCode:          "2299999",
		Name:                "วิชาเลือกเสรีพิเศษ",
		Credits:             3,
		SectionCurriculumID: &secFreeID,
		Semester:            4,
		Completed:           true,
	})
	if err != nil || !custom.IsCustom {
		t.Fatalf("AddCustomSubject got=%#v err=%v", custom, err)
	}

	// Verify overview aggregates 3 (basic) + 3 (custom free) = 6 completed credits
	overview, err := svc.GetTrackingOverview(ctx, userID, "")
	if err != nil {
		t.Fatalf("GetTrackingOverview error = %v", err)
	}
	if overview.TotalCompletedCredits != 6 {
		t.Fatalf("TotalCompletedCredits = %v, want 6", overview.TotalCompletedCredits)
	}
	if len(overview.Subjects) != 2 {
		t.Fatalf("expected 2 subjects, got %d", len(overview.Subjects))
	}

	// Delete custom subject
	if err := svc.DeleteCustomSubject(ctx, userID, custom.CourseID); err != nil {
		t.Fatalf("DeleteCustomSubject error = %v", err)
	}
	overview2, err := svc.GetTrackingOverview(ctx, userID, "")
	if err != nil || overview2.TotalCompletedCredits != 3 {
		t.Fatalf("after delete TotalCompletedCredits=%v err=%v", overview2.TotalCompletedCredits, err)
	}
}

func TestAcademicService_MinorCatalogAttachesToMinorSection(t *testing.T) {
	repo, userID, currID, _, _ := newStubRepo()
	minorDeptID := uuid.NewString()
	minorCurrID := uuid.NewString()
	minorSecID := uuid.NewString()
	minorCourseID := uuid.NewString()

	// Add a MINOR section to the major curriculum
	majorCurr := repo.curricula[currID]
	majorCurr.TrackType = "MAJOR_MINOR"
	majorCurr.Sections = append(majorCurr.Sections, academic.SectionCurriculum{
		ID:              uuid.NewString(),
		CurriculumID:    currID,
		SectionType:     "MINOR",
		Title:           "หมวดวิชาโท",
		RequiredCredits: 18,
		SortOrder:       3,
	})

	minorCourse := &academic.Course{
		ID:          minorCourseID,
		CourseCode:  "2223201",
		Name:        "ภาษาญี่ปุ่นธุรกิจ",
		CreditCount: 3,
	}
	repo.courses[minorCourseID] = minorCourse
	repo.curricula[minorCurrID] = &academic.Curriculum{
		ID:           minorCurrID,
		Code:         "japanese-2566-minor",
		Name:         "วิชาโทภาษาญี่ปุ่น ปี 2566",
		DepartmentID: minorDeptID,
		TrackType:    "MINOR",
		ActiveYear:   "2566",
		TotalCredits: 18,
		IsActive:     true,
		Sections: []academic.SectionCurriculum{
			{
				ID:              minorSecID,
				CurriculumID:    minorCurrID,
				SectionType:     "MINOR",
				Title:           "หมวดวิชาโท",
				RequiredCredits: 18,
				SortOrder:       1,
				Courses: []academic.SectionCourse{
					{
						ID:                  uuid.NewString(),
						SectionCurriculumID: minorSecID,
						CourseID:            minorCourseID,
						Course:              minorCourse,
						RecommendedSemester: 4,
						GroupName:           "minor-compulsory",
					},
				},
			},
		},
	}

	svc := academic.NewService(repo)
	ctx := context.Background()
	if _, err := svc.UpdateStudentProfile(ctx, userID, academic.UpdateProfileInput{
		CurriculumID:      &currID,
		MinorDepartmentID: &minorDeptID,
	}); err != nil {
		t.Fatalf("UpdateStudentProfile error = %v", err)
	}

	overview, err := svc.GetTrackingOverview(ctx, userID, "")
	if err != nil {
		t.Fatalf("GetTrackingOverview error = %v", err)
	}
	foundMinor := false
	for _, s := range overview.Subjects {
		if s.CourseID == minorCourseID && s.SectionType == "MINOR" && s.GroupName == "minor-compulsory" {
			foundMinor = true
		}
	}
	if !foundMinor {
		t.Fatalf("expected minor catalog course %s to be attached under MINOR section, got %#v", minorCourseID, overview.Subjects)
	}
}
