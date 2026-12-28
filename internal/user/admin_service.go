package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrFirebaseCredentialsManaged = errors.New("manage email and password through Firebase Authentication")
	ErrValidation                 = errors.New("validation failed")
)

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
	GetProfile(ctx context.Context, id string) (*User, error)
	UpdateProfile(ctx context.Context, id string, req UpdateProfileRequest) (*User, error)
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
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("%w: user ID is required", ErrValidation)
	}
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "" {
		return fmt.Errorf("%w: role is required", ErrValidation)
	}
	if !allowedRoles[role] {
		return fmt.Errorf("%w: invalid role; allowed: member, student, writer, staff, editor, admin, superadmin", ErrValidation)
	}
	return u.userRepo.UpdateRole(id, role)
}

func (u *adminService) GetProfile(ctx context.Context, id string) (*User, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: user ID is required", ErrValidation)
	}
	profile, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, ErrUserNotFound
	}
	return profile, nil
}

func (u *adminService) UpdateProfile(ctx context.Context, id string, req UpdateProfileRequest) (*User, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: user ID is required", ErrValidation)
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)
	req.AvatarURL = strings.TrimSpace(req.AvatarURL)

	hasExtra := req.FullName != nil || req.Nickname != nil || req.Phone != nil ||
		req.StudentID != nil || req.CurriculumID != nil || req.MinorDepartmentID != nil

	if req.Username == "" && req.Email == "" && req.AvatarURL == "" && !hasExtra {
		return nil, fmt.Errorf("%w: at least one profile field must be provided", ErrValidation)
	}

	if req.Email != "" {
		if _, err := mail.ParseAddress(req.Email); err != nil {
			return nil, fmt.Errorf("%w: invalid email format", ErrValidation)
		}
		profile, err := u.GetProfile(ctx, id)
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(req.Email, profile.Email) {
			return nil, ErrFirebaseCredentialsManaged
		}
		// Existing forms may include the unchanged email with a profile update.
		req.Email = ""
	}

	if req.Username != "" && utf8.RuneCountInString(req.Username) > 100 {
		return nil, fmt.Errorf("%w: username must be at most 100 characters", ErrValidation)
	}
	if req.AvatarURL != "" {
		if utf8.RuneCountInString(req.AvatarURL) > 512 {
			return nil, fmt.Errorf("%w: avatar_url must be at most 512 characters", ErrValidation)
		}
		lowerAvatar := strings.ToLower(req.AvatarURL)
		if !strings.HasPrefix(lowerAvatar, "https://") && !strings.HasPrefix(lowerAvatar, "http://") && !strings.HasPrefix(req.AvatarURL, "/") {
			return nil, fmt.Errorf("%w: avatar_url must be an http(s) URL or relative path", ErrValidation)
		}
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
	if req.FullName != nil {
		v := strings.TrimSpace(*req.FullName)
		if utf8.RuneCountInString(v) > 255 {
			return nil, fmt.Errorf("%w: full_name must be at most 255 characters", ErrValidation)
		}
		updates["full_name"] = v
	}
	if req.Nickname != nil {
		v := strings.TrimSpace(*req.Nickname)
		if utf8.RuneCountInString(v) > 100 {
			return nil, fmt.Errorf("%w: nickname must be at most 100 characters", ErrValidation)
		}
		updates["nickname"] = v
	}
	if req.Phone != nil {
		v := strings.TrimSpace(*req.Phone)
		if utf8.RuneCountInString(v) > 30 {
			return nil, fmt.Errorf("%w: phone must be at most 30 characters", ErrValidation)
		}
		updates["phone"] = v
	}
	if req.StudentID != nil {
		sid := strings.TrimSpace(*req.StudentID)
		if sid == "" {
			updates["student_id"] = nil
		} else {
			if utf8.RuneCountInString(sid) > 20 {
				return nil, fmt.Errorf("%w: student_id must be at most 20 characters", ErrValidation)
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
				return nil, fmt.Errorf("%w: invalid curriculum_id", ErrValidation)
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
				return nil, fmt.Errorf("%w: invalid minor_department_id", ErrValidation)
			}
			updates["minor_department_id"] = mid
		}
	}

	return u.userRepo.UpdateFields(ctx, id, updates)
}

func (u *adminService) ChangePassword(id string, req ChangePasswordRequest) error {
	return ErrFirebaseCredentialsManaged
}

func (u *adminService) GetPDPA(ctx context.Context, id string) (*PDPAStatusResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: user ID is required", ErrValidation)
	}
	profile, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, ErrUserNotFound
	}
	return &PDPAStatusResponse{
		Agreed:   profile.PDPAAgreed,
		AgreedAt: profile.PDPAAgreedAt,
		Version:  profile.PDPAVersion,
	}, nil
}

func (u *adminService) RecordPDPA(ctx context.Context, id string, req UpdatePDPARequest) (*PDPAStatusResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: user ID is required", ErrValidation)
	}
	version := strings.TrimSpace(req.Version)
	if version == "" {
		version = DefaultPDPAVersion
	}
	if utf8.RuneCountInString(version) > 32 {
		return nil, fmt.Errorf("%w: version must be at most 32 characters", ErrValidation)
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
