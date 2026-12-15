package user

import "time"

type UpdateProfileRequest struct {
	Username          string  `json:"username"`
	Email             string  `json:"email"`
	AvatarURL         string  `json:"avatar_url"`
	FullName          *string `json:"full_name"`
	Nickname          *string `json:"nickname"`
	Phone             *string `json:"phone"`
	StudentID         *string `json:"student_id"`
	CurriculumID      *string `json:"curriculum_id"`
	MinorDepartmentID *string `json:"minor_department_id"`
}

type UpdateRoleRequest struct {
	Role string `json:"role" binding:"required"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

type UpdatePDPARequest struct {
	Agreed  bool   `json:"agreed"`
	Version string `json:"version"`
}

type PDPAStatusResponse struct {
	Agreed   bool       `json:"agreed"`
	AgreedAt *time.Time `json:"agreed_at,omitempty"`
	Version  string     `json:"version,omitempty"`
}
