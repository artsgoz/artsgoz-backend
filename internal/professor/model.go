package professor

import (
	"time"

	"gorm.io/gorm"
)

type Department struct {
	ID          string    `json:"id" gorm:"type:uuid;primaryKey"`
	Code        string    `json:"code" gorm:"type:varchar(64);uniqueIndex;not null"`
	Name        string    `json:"name" gorm:"type:varchar(255);uniqueIndex;not null"`
	Section     string    `json:"section" gorm:"type:varchar(30);not null;default:'GENERAL'"`
	Website     string    `json:"website" gorm:"type:text;default:''"`
	FacebookURL string    `json:"facebook_url" gorm:"type:text;default:''"`
	Phone       string    `json:"phone" gorm:"type:varchar(50);default:''"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Department) TableName() string { return "departments" }

type Professor struct {
	ID             string         `json:"id" gorm:"type:uuid;primaryKey"`
	Name           string         `json:"name" gorm:"type:varchar(255);not null"`
	Abbreviation   string         `json:"abbreviation" gorm:"type:varchar(50);default:''"`
	Email          string         `json:"email" gorm:"type:varchar(255);default:''"`
	DepartmentID   string         `json:"department_id" gorm:"type:uuid;not null;index"`
	Department     *Department    `json:"department,omitempty" gorm:"foreignKey:DepartmentID;references:ID"`
	Status         string         `json:"status" gorm:"type:varchar(100);not null;default:'พนักงานมหาวิทยาลัย'"`
	Location       string         `json:"location" gorm:"type:varchar(255);default:''"`
	Achievements   []string       `json:"achievements" gorm:"type:jsonb;serializer:json;default:'[]'"`
	Qualifications []string       `json:"qualifications" gorm:"type:jsonb;serializer:json;default:'[]'"`
	Courses        []string       `json:"courses" gorm:"type:jsonb;serializer:json;default:'[]'"`
	IsActive       bool           `json:"is_active" gorm:"not null;default:true;index"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Professor) TableName() string { return "professors" }

type ProfessorResponse struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Abbreviation   string   `json:"abbreviation"`
	Email          string   `json:"email"`
	DepartmentID   string   `json:"department_id"`
	DepartmentCode string   `json:"department_code"`
	DepartmentName string   `json:"department_name"`
	Status         string   `json:"status"`
	Location       string   `json:"location"`
	Achievements   []string `json:"achievements"`
	Qualifications []string `json:"qualifications"`
	Courses        []string `json:"courses"`
	IsActive       bool     `json:"is_active"`
}

func (p Professor) ToResponse() ProfessorResponse {
	deptCode := ""
	deptName := ""
	if p.Department != nil {
		deptCode = p.Department.Code
		deptName = p.Department.Name
	}
	achievements := p.Achievements
	if achievements == nil {
		achievements = []string{}
	}
	qualifications := p.Qualifications
	if qualifications == nil {
		qualifications = []string{}
	}
	courses := p.Courses
	if courses == nil {
		courses = []string{}
	}
	return ProfessorResponse{
		ID:             p.ID,
		Name:           p.Name,
		Abbreviation:   p.Abbreviation,
		Email:          p.Email,
		DepartmentID:   p.DepartmentID,
		DepartmentCode: deptCode,
		DepartmentName: deptName,
		Status:         p.Status,
		Location:       p.Location,
		Achievements:   achievements,
		Qualifications: qualifications,
		Courses:        courses,
		IsActive:       p.IsActive,
	}
}

type ListFilter struct {
	Query           string
	DepartmentID    string
	Department      string
	Status          string
	IncludeInactive bool
	Page            int
	Limit           int
}

type ListResult struct {
	Items      []ProfessorResponse `json:"items"`
	Page       int                 `json:"page"`
	Limit      int                 `json:"limit"`
	Total      int64               `json:"total"`
	TotalPages int                 `json:"total_pages"`
}

type FiltersResponse struct {
	Departments []Department `json:"departments"`
	Statuses    []string     `json:"statuses"`
}
