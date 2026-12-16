package user

import "time"

type User struct {
	ID                string     `json:"id" gorm:"column:id;type:uuid;primaryKey"`
	FirebaseUID       string     `json:"firebase_uid,omitempty" gorm:"column:firebase_uid;type:varchar(128);uniqueIndex"`
	Username          string     `json:"username" gorm:"column:username;type:varchar(100);uniqueIndex;not null"`
	Email             string     `json:"email" gorm:"column:email;type:varchar(255);uniqueIndex"`
	PasswordHash      string     `json:"-" gorm:"column:password_hash;default:''"`
	Role              string     `json:"role" gorm:"column:role;default:'member'"`
	AvatarURL         string     `json:"avatar_url" gorm:"column:avatar_url;type:varchar(512)"`
	FullName          string     `json:"full_name" gorm:"column:full_name;type:varchar(255);default:''"`
	Nickname          string     `json:"nickname" gorm:"column:nickname;type:varchar(100);default:''"`
	Phone             string     `json:"phone" gorm:"column:phone;type:varchar(30);default:''"`
	StudentID         *string    `json:"student_id,omitempty" gorm:"column:student_id;type:varchar(20);uniqueIndex"`
	CurriculumID      *string    `json:"curriculum_id,omitempty" gorm:"column:curriculum_id;type:uuid"`
	MinorDepartmentID *string    `json:"minor_department_id,omitempty" gorm:"column:minor_department_id;type:uuid"`
	ProfessorID       *string    `json:"professor_id,omitempty" gorm:"column:professor_id;type:uuid"`
	PDPAAgreed        bool       `json:"pdpa_agreed" gorm:"column:pdpa_agreed;not null;default:false"`
	PDPAAgreedAt      *time.Time `json:"pdpa_agreed_at,omitempty" gorm:"column:pdpa_agreed_at"`
	PDPAVersion       string     `json:"pdpa_version,omitempty" gorm:"column:pdpa_version;type:varchar(32);default:''"`
	CreatedAt         time.Time  `json:"created_at" gorm:"column:created_at"`
	UpdatedAt         time.Time  `json:"updated_at" gorm:"column:updated_at"`
}

func (User) TableName() string { return "users" }
