package academic

import (
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/professor"
)

type Curriculum struct {
	ID           string                `json:"id" gorm:"type:uuid;primaryKey"`
	Code         string                `json:"code" gorm:"type:varchar(100);uniqueIndex;not null"`
	Name         string                `json:"name" gorm:"type:varchar(500);not null"`
	DepartmentID string                `json:"department_id" gorm:"type:uuid;not null;index"`
	Department   *professor.Department `json:"department,omitempty" gorm:"foreignKey:DepartmentID;references:ID"`
	Degree       string                `json:"degree" gorm:"type:varchar(30);not null;default:'UNDERGRADUATE'"`
	ProgramType  string                `json:"program_type" gorm:"type:varchar(30);not null;default:'NORMAL'"`
	TrackType    string                `json:"track_type" gorm:"type:varchar(30);not null;default:'SINGLE_MAJOR'"`
	ActiveYear   string                `json:"active_year" gorm:"type:varchar(10);not null"`
	DueYear      string                `json:"due_year" gorm:"type:varchar(10);default:''"`
	TotalCredits int                   `json:"total_credits" gorm:"not null;default:135"`
	IsActive     bool                  `json:"is_active" gorm:"not null;default:true"`
	Sections     []SectionCurriculum   `json:"sections,omitempty" gorm:"foreignKey:CurriculumID;references:ID"`
	CreatedAt    time.Time             `json:"created_at"`
	UpdatedAt    time.Time             `json:"updated_at"`
}

func (Curriculum) TableName() string { return "curricula" }

type SectionCurriculum struct {
	ID              string          `json:"id" gorm:"type:uuid;primaryKey"`
	CurriculumID    string          `json:"curriculum_id" gorm:"type:uuid;not null;index"`
	SectionType     string          `json:"section_type" gorm:"type:varchar(40);not null"`
	Title           string          `json:"title" gorm:"type:varchar(255);not null"`
	RequiredCredits int             `json:"required_credits" gorm:"not null;default:0"`
	SortOrder       int             `json:"sort_order" gorm:"not null;default:0"`
	Courses         []SectionCourse `json:"courses,omitempty" gorm:"foreignKey:SectionCurriculumID;references:ID"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func (SectionCurriculum) TableName() string { return "section_curricula" }

type Course struct {
	ID              string    `json:"id" gorm:"type:uuid;primaryKey"`
	CourseCode      string    `json:"course_code" gorm:"type:varchar(20);not null"`
	Name            string    `json:"name" gorm:"type:varchar(500);not null"`
	CreditCount     float64   `json:"credit_count" gorm:"type:numeric(4,2);not null;default:3"`
	DepartmentID    *string   `json:"department_id,omitempty" gorm:"type:uuid"`
	IsCustom        bool      `json:"is_custom" gorm:"not null;default:false"`
	CreatedByUserID *string   `json:"created_by_user_id,omitempty" gorm:"type:uuid;index"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (Course) TableName() string { return "courses" }

type SectionCourse struct {
	ID                  string    `json:"id" gorm:"type:uuid;primaryKey"`
	SectionCurriculumID string    `json:"section_curriculum_id" gorm:"type:uuid;not null;index"`
	CourseID            string    `json:"course_id" gorm:"type:uuid;not null;index"`
	Course              *Course   `json:"course,omitempty" gorm:"foreignKey:CourseID;references:ID"`
	RecommendedSemester int       `json:"recommended_semester" gorm:"not null;default:1"`
	GroupName           string    `json:"group_name" gorm:"type:varchar(255);default:''"`
	CreatedAt           time.Time `json:"created_at"`
}

func (SectionCourse) TableName() string { return "section_courses" }

type StudentCourse struct {
	ID                  string    `json:"id" gorm:"type:uuid;primaryKey"`
	UserID              string    `json:"user_id" gorm:"type:uuid;not null;index"`
	CourseID            string    `json:"course_id" gorm:"type:uuid;not null;index"`
	Course              *Course   `json:"course,omitempty" gorm:"foreignKey:CourseID;references:ID"`
	SectionCurriculumID *string   `json:"section_curriculum_id,omitempty" gorm:"type:uuid"`
	Semester            int       `json:"semester" gorm:"not null;default:1"`
	Grade               string    `json:"grade" gorm:"type:varchar(10);default:''"`
	Completed           bool      `json:"completed" gorm:"not null;default:false"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (StudentCourse) TableName() string { return "student_courses" }

type CurriculumFilter struct {
	DepartmentID string
	ProgramType  string
	TrackType    string
	ActiveYear   string
}

type StudentAcademicProfile struct {
	UserID            string      `json:"user_id"`
	CurriculumID      *string     `json:"curriculum_id,omitempty"`
	MinorDepartmentID *string     `json:"minor_department_id,omitempty"`
	PDPAAgreed        bool        `json:"pdpa_agreed"`
	Curriculum        *Curriculum `json:"curriculum,omitempty"`
}

type TrackedCourseItem struct {
	CourseID            string  `json:"course_id"`
	CourseCode          string  `json:"course_code"`
	Name                string  `json:"name"`
	Credits             float64 `json:"credits"`
	SectionCurriculumID string  `json:"section_curriculum_id,omitempty"`
	SectionType         string  `json:"section_type"`
	SectionTitle        string  `json:"section_title"`
	GroupName           string  `json:"group_name,omitempty"`
	Semester            int     `json:"semester"`
	Grade               string  `json:"grade,omitempty"`
	Completed           bool    `json:"completed"`
	IsCustom            bool    `json:"is_custom"`
}

type SectionProgress struct {
	SectionCurriculumID string  `json:"section_curriculum_id,omitempty"`
	SectionType         string  `json:"section_type"`
	Title               string  `json:"title"`
	CompletedCredits    float64 `json:"completed_credits"`
	RequiredCredits     int     `json:"required_credits"`
}

type TrackingOverviewResponse struct {
	Curriculum            *Curriculum         `json:"curriculum,omitempty"`
	MinorDepartmentID     *string             `json:"minor_department_id,omitempty"`
	TotalCompletedCredits float64             `json:"total_completed_credits"`
	TotalRequiredCredits  int                 `json:"total_required_credits"`
	Progress              []SectionProgress   `json:"progress"`
	Subjects              []TrackedCourseItem `json:"subjects"`
}
