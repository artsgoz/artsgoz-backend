package user

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrFirebaseCredentialsManaged = errors.New("manage email and password through Firebase Authentication")

const DefaultPDPAVersion = "1.0"

var allowedRoles = map[string]bool{
	"member":     true,
	"student":    true,
	"writer":     true,
	"staff":      true,
	"editor":     true,
	"admin":      true,
	"superadmin": true,
}

type AdminService interface {
	GetAllUsers() ([]*User, error)
	UpdateUserRole(id string, role string) error
	GetProfile(id string) (*User, error)
	UpdateProfile(id string, req UpdateProfileRequest) (*User, error)
	ChangePassword(id string, req ChangePasswordRequest) error
	GetPDPA(ctx context.Context, id string) (*PDPAStatusResponse, error)
	RecordPDPA(ctx context.Context, id string, req UpdatePDPARequest) (*PDPAStatusResponse, error)
}

type adminService struct {
	userRepo UserRepository
}

func NewAdminService(userRepo UserRepository) AdminService {
	return &adminService{
		userRepo: userRepo,
	}
}

func (u *adminService) GetAllUsers() ([]*User, error) {
	return u.userRepo.GetAllUsers()
}

func (u *adminService) UpdateUserRole(id string, role string) error {
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "" {
		return errors.New("role is required")
	}
	if !allowedRoles[role] {
		return errors.New("invalid role; allowed: member, student, writer, staff, editor, admin, superadmin")
	}
	return u.userRepo.UpdateRole(id, role)
}

func (u *adminService) GetProfile(id string) (*User, error) {
	if id == "" {
		return nil, errors.New("user ID is required")
	}
	profile, err := u.userRepo.FindByID(context.Background(), id)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, errors.New("user not found")
	}
	return profile, nil
}

func (u *adminService) UpdateProfile(id string, req UpdateProfileRequest) (*User, error) {
	if id == "" {
		return nil, errors.New("user ID is required")
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)
	req.AvatarURL = strings.TrimSpace(req.AvatarURL)
	req.FullName = strings.TrimSpace(req.FullName)
	req.Nickname = strings.TrimSpace(req.Nickname)
	req.Phone = strings.TrimSpace(req.Phone)

	hasExtra := req.FullName != "" || req.Nickname != "" || req.Phone != "" ||
		req.StudentID != nil || req.CurriculumID != nil || req.MinorDepartmentID != nil

	if req.Username == "" && req.Email == "" && req.AvatarURL == "" && !hasExtra {
		return nil, errors.New("at least one profile field must be provided")
	}

	if req.Email != "" {
		if _, err := mail.ParseAddress(req.Email); err != nil {
			return nil, errors.New("invalid email format")
		}
		profile, err := u.GetProfile(id)
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(req.Email, profile.Email) {
			return nil, ErrFirebaseCredentialsManaged
		}
		// Existing forms may include the unchanged email with a profile update.
		req.Email = ""
	}

	if !hasExtra {
		return u.userRepo.UpdateProfile(id, req.Username, req.Email, req.AvatarURL)
	}

	updates := map[string]any{}
	if req.Username != "" {
		updates["username"] = req.Username
	}
	if req.AvatarURL != "" {
		updates["avatar_url"] = req.AvatarURL
	}
	if req.FullName != "" {
		updates["full_name"] = req.FullName
	}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.StudentID != nil {
		sid := strings.TrimSpace(*req.StudentID)
		if sid == "" {
			updates["student_id"] = nil
		} else {
			if len(sid) > 20 {
				return nil, errors.New("student_id must be at most 20 characters")
			}
			updates["student_id"] = sid
		}
	}
	if req.CurriculumID != nil {
		cid := strings.TrimSpace(*req.CurriculumID)
		if cid == "" {
			updates["curriculum_id"] = nil
		} else {
			if _, err := uuid.Parse(cid); err != nil {
				return nil, errors.New("invalid curriculum_id")
			}
			updates["curriculum_id"] = cid
		}
	}
	if req.MinorDepartmentID != nil {
		mid := strings.TrimSpace(*req.MinorDepartmentID)
		if mid == "" {
			updates["minor_department_id"] = nil
		} else {
			if _, err := uuid.Parse(mid); err != nil {
				return nil, errors.New("invalid minor_department_id")
			}
			updates["minor_department_id"] = mid
		}
	}

	return u.userRepo.UpdateFields(context.Background(), id, updates)
}

func (u *adminService) ChangePassword(id string, req ChangePasswordRequest) error {
	return ErrFirebaseCredentialsManaged
}

func (u *adminService) GetPDPA(ctx context.Context, id string) (*PDPAStatusResponse, error) {
	if id == "" {
		return nil, errors.New("user ID is required")
	}
	profile, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, errors.New("user not found")
	}
	return &PDPAStatusResponse{
		Agreed:   profile.PDPAAgreed,
		AgreedAt: profile.PDPAAgreedAt,
		Version:  profile.PDPAVersion,
	}, nil
}

func (u *adminService) RecordPDPA(ctx context.Context, id string, req UpdatePDPARequest) (*PDPAStatusResponse, error) {
	if id == "" {
		return nil, errors.New("user ID is required")
	}
	version := strings.TrimSpace(req.Version)
	if version == "" {
		version = DefaultPDPAVersion
	}

	updates := map[string]any{
		"pdpa_agreed":  req.Agreed,
		"pdpa_version": version,
	}
	if req.Agreed {
		now := time.Now().UTC()
		updates["pdpa_agreed_at"] = &now
	} else {
		updates["pdpa_agreed_at"] = nil
	}

	updated, err := u.userRepo.UpdateFields(ctx, id, updates)
	if err != nil {
		return nil, err
	}
	return &PDPAStatusResponse{
		Agreed:   updated.PDPAAgreed,
		AgreedAt: updated.PDPAAgreedAt,
		Version:  updated.PDPAVersion,
	}, nil
}
