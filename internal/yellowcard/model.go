package yellowcard

import "time"

const (
	CardTypeYellow = "yellow"
	CardTypeBlue   = "blue"

	StatusDraft           = "draft"
	StatusPending         = "pending"
	StatusRejected        = "rejected"
	StatusApproved        = "approved"
	StatusAdvisorApproved = "advisor_approved"

	ActionCreated          = "created"
	ActionSubmitted        = "submitted"
	ActionResubmitted      = "resubmitted"
	ActionApproved         = "approved"
	ActionReapproved       = "reapproved"
	ActionRejected         = "rejected"
	ActionRejectionUpdated = "rejection_updated"
	ActionAdvisorApproved  = "advisor_approved"
)

type StudentSnapshot struct {
	Name           string `json:"name"`
	StudentID      string `json:"student_id"`
	Email          string `json:"email"`
	AvatarURL      string `json:"avatar_url,omitempty"`
	MajorName      string `json:"major_name"`
	MinorName      string `json:"minor_name,omitempty"`
	CurriculumName string `json:"curriculum_name,omitempty"`
	AdvisorName    string `json:"advisor_name,omitempty"`
	Address        string `json:"address,omitempty"`
	Phone          string `json:"phone,omitempty"`
}

type SubjectSnapshot struct {
	CourseID    string  `json:"course_id,omitempty"`
	CourseCode  string  `json:"course_code"`
	Name        string  `json:"name"`
	Term        string  `json:"term"` // e.g. "2/67" or "1/2567"
	Credits     float64 `json:"credits"`
	Grade       string  `json:"grade"`
	SectionType string  `json:"section_type"` // BASIC | GENERAL | SPECIFIC_REQUIREMENT | SPECIALIZED | MINOR | FREE
	GroupName   string  `json:"group_name,omitempty"`
}

type GPATermRecord struct {
	Term string  `json:"term"`
	CA   float64 `json:"ca"`
	CG   float64 `json:"cg"`
	GPA  float64 `json:"gpa"`
	CAX  float64 `json:"cax"`
	CGX  float64 `json:"cgx"`
	GPAX float64 `json:"gpax"`
	Note string  `json:"note,omitempty"`
}

type YellowCardRequest struct {
	ID                    string            `json:"id" gorm:"type:uuid;primaryKey"`
	RequestNo             int64             `json:"request_no" gorm:"column:request_no;type:bigserial;default:(-);->;uniqueIndex"`
	CardType              string            `json:"card_type" gorm:"column:card_type;type:varchar(20);not null;default:'yellow';index"`
	RevisionNo            int               `json:"revision_no" gorm:"column:revision_no;not null;default:1"`
	UserID                string            `json:"user_id" gorm:"column:user_id;type:uuid;not null;index"`
	CurriculumID          *string           `json:"curriculum_id,omitempty" gorm:"column:curriculum_id;type:uuid"`
	MinorDepartmentID     *string           `json:"minor_department_id,omitempty" gorm:"column:minor_department_id;type:uuid"`
	AdvisorID             *string           `json:"advisor_id,omitempty" gorm:"column:advisor_id;type:uuid;index"`
	StudentSnapshot       StudentSnapshot   `json:"student_snapshot" gorm:"column:student_snapshot;type:jsonb;serializer:json;default:'{}'"`
	SubjectsSnapshot      []SubjectSnapshot `json:"subjects_snapshot" gorm:"column:subjects_snapshot;type:jsonb;serializer:json;default:'[]'"`
	GPARecords            []GPATermRecord   `json:"gpa_records" gorm:"column:gpa_records;type:jsonb;serializer:json;default:'[]'"`
	Status                string            `json:"status" gorm:"column:status;type:varchar(30);not null;default:'draft';index"`
	RejectionTags         []string          `json:"rejection_tags" gorm:"column:rejection_tags;type:jsonb;serializer:json;default:'[]'"`
	RejectionNote         string            `json:"rejection_note,omitempty" gorm:"column:rejection_note;type:text;default:''"`
	ReviewedBy            *string           `json:"reviewed_by,omitempty" gorm:"column:reviewed_by;type:uuid"`
	ReviewedByName        string            `json:"reviewed_by_name,omitempty" gorm:"column:reviewed_by_name;type:varchar(255);default:''"`
	ReviewedAt            *time.Time        `json:"reviewed_at,omitempty" gorm:"column:reviewed_at"`
	AdvisorApprovedBy     *string           `json:"advisor_approved_by,omitempty" gorm:"column:advisor_approved_by;type:uuid"`
	AdvisorApprovedByName string            `json:"advisor_approved_by_name,omitempty" gorm:"column:advisor_approved_by_name;type:varchar(255);default:''"`
	AdvisorApprovedAt     *time.Time        `json:"advisor_approved_at,omitempty" gorm:"column:advisor_approved_at"`
	SubmittedAt           *time.Time        `json:"submitted_at,omitempty" gorm:"column:submitted_at;index"`
	CreatedAt             time.Time         `json:"created_at"`
	UpdatedAt             time.Time         `json:"updated_at"`
}

func (YellowCardRequest) TableName() string { return "yellow_card_requests" }

type YellowCardLog struct {
	ID            string    `json:"id" gorm:"type:uuid;primaryKey"`
	RequestID     string    `json:"request_id" gorm:"column:request_id;type:uuid;not null;index"`
	RequestNo     int64     `json:"request_no" gorm:"column:request_no;not null;default:0"`
	RevisionNo    int       `json:"revision_no" gorm:"column:revision_no;not null;default:1"`
	ActorID       *string   `json:"actor_id,omitempty" gorm:"column:actor_id;type:uuid"`
	ActorName     string    `json:"actor_name" gorm:"column:actor_name;type:varchar(255);default:''"`
	ActorRole     string    `json:"actor_role" gorm:"column:actor_role;type:varchar(50);default:'member'"`
	Action        string    `json:"action" gorm:"column:action;type:varchar(50);not null"`
	FromStatus    string    `json:"from_status" gorm:"column:from_status;type:varchar(30);default:''"`
	ToStatus      string    `json:"to_status" gorm:"column:to_status;type:varchar(30);default:''"`
	RejectionTags []string  `json:"rejection_tags" gorm:"column:rejection_tags;type:jsonb;serializer:json;default:'[]'"`
	Note          string    `json:"note,omitempty" gorm:"column:note;type:text;default:''"`
	CreatedAt     time.Time `json:"created_at"`
}

func (YellowCardLog) TableName() string { return "yellow_card_logs" }

type TabCounts struct {
	Pending  int64 `json:"pending"`
	Approved int64 `json:"approved"`
	Rejected int64 `json:"rejected"`
	Requests int64 `json:"requests"`
}

type ListFilter struct {
	UserID       string
	AdvisorID    string
	Tab          string // pending | approved | rejected | requests (all submitted)
	Status       string
	CardType     string // yellow | blue
	DepartmentID string
	Query        string
	Sort         string // newest | oldest
	Page         int
	Limit        int
}

type ListResult struct {
	Items      []YellowCardRequest `json:"items"`
	Counts     *TabCounts          `json:"counts,omitempty"`
	Page       int                 `json:"page"`
	Limit      int                 `json:"limit"`
	Total      int64               `json:"total"`
	TotalPages int                 `json:"total_pages"`
}

type DetailResult struct {
	Request YellowCardRequest `json:"request"`
	Logs    []YellowCardLog   `json:"logs"`
}

type LogListResult struct {
	Items      []YellowCardLog `json:"items"`
	Page       int             `json:"page"`
	Limit      int             `json:"limit"`
	Total      int64           `json:"total"`
	TotalPages int             `json:"total_pages"`
}

type PrefillResponse struct {
	CardType          string            `json:"card_type"`
	CurriculumID      *string           `json:"curriculum_id,omitempty"`
	MinorDepartmentID *string           `json:"minor_department_id,omitempty"`
	StudentSnapshot   StudentSnapshot   `json:"student_snapshot"`
	SubjectsSnapshot  []SubjectSnapshot `json:"subjects_snapshot"`
}
