package user_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/user"
)

type mockUserRepository struct {
	users map[string]*user.User
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users: make(map[string]*user.User),
	}
}

func (m *mockUserRepository) FindByID(ctx context.Context, id string) (*user.User, error) {
	return m.users[id], nil
}

func (m *mockUserRepository) FindByUsername(ctx context.Context, username string) (*user.User, error) {
	for _, u := range m.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepository) CreateUser(ctx context.Context, u *user.User) error {
	m.users[u.ID] = u
	return nil
}

func (m *mockUserRepository) GetAllUsers() ([]*user.User, error) {
	var list []*user.User
	for _, u := range m.users {
		list = append(list, u)
	}
	return list, nil
}

func (m *mockUserRepository) UpdateRole(id string, role string) error {
	if u, ok := m.users[id]; ok {
		u.Role = role
		u.UpdatedAt = time.Now()
		return nil
	}
	return nil
}

func (m *mockUserRepository) UpdateProfile(id string, username string, email string, avatarURL string) (*user.User, error) {
	if u, ok := m.users[id]; ok {
		if username != "" {
			u.Username = username
		}
		if email != "" {
			u.Email = email
		}
		if avatarURL != "" {
			u.AvatarURL = avatarURL
		}
		u.UpdatedAt = time.Now()
		return u, nil
	}
	return nil, nil
}

func (m *mockUserRepository) UpdateFields(ctx context.Context, id string, updates map[string]any) (*user.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	if v, ok := updates["username"].(string); ok {
		u.Username = v
	}
	if v, ok := updates["avatar_url"].(string); ok {
		u.AvatarURL = v
	}
	if v, ok := updates["full_name"].(string); ok {
		u.FullName = v
	}
	if v, ok := updates["nickname"].(string); ok {
		u.Nickname = v
	}
	if v, ok := updates["phone"].(string); ok {
		u.Phone = v
	}
	if v, ok := updates["student_id"]; ok {
		if v == nil {
			u.StudentID = nil
		} else if s, ok := v.(string); ok {
			u.StudentID = &s
		}
	}
	if v, ok := updates["pdpa_agreed"].(bool); ok {
		u.PDPAAgreed = v
	}
	if v, ok := updates["pdpa_version"].(string); ok {
		u.PDPAVersion = v
	}
	if v, ok := updates["pdpa_agreed_at"]; ok {
		if v == nil {
			u.PDPAAgreedAt = nil
		} else if t, ok := v.(*time.Time); ok {
			u.PDPAAgreedAt = t
		}
	}
	u.UpdatedAt = time.Now()
	return u, nil
}

func (m *mockUserRepository) UpdatePassword(id string, passwordHash string) error {
	if u, ok := m.users[id]; ok {
		u.PasswordHash = passwordHash
		u.UpdatedAt = time.Now()
		return nil
	}
	return nil
}

func (m *mockUserRepository) FindByFirebaseUID(ctx context.Context, firebaseUID string) (*user.User, error) {
	for _, u := range m.users {
		if u.FirebaseUID == firebaseUID {
			return u, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepository) LinkFirebaseUID(ctx context.Context, id string, firebaseUID string) error {
	if u, ok := m.users[id]; ok {
		u.FirebaseUID = firebaseUID
		u.UpdatedAt = time.Now()
		return nil
	}
	return nil
}

func TestAdminService_UpdateUserRole(t *testing.T) {
	repo := newMockUserRepository()
	repo.users["u1"] = &user.User{
		ID:       "u1",
		Username: "member1",
		Role:     "member",
	}

	adminSvc := user.NewAdminService(repo)

	// Valid role update
	err := adminSvc.UpdateUserRole("u1", "editor")
	if err != nil {
		t.Errorf("expected role update to succeed, got error: %v", err)
	}
	if repo.users["u1"].Role != "editor" {
		t.Errorf("expected user role to be editor, got %s", repo.users["u1"].Role)
	}

	// Invalid empty role
	err = adminSvc.UpdateUserRole("u1", "")
	if err == nil {
		t.Fatal("expected error for empty role, got nil")
	}

	// Invalid unknown role
	err = adminSvc.UpdateUserRole("u1", "hacker")
	if err == nil {
		t.Fatal("expected error for invalid role, got nil")
	}

	// Valid staff role
	if err := adminSvc.UpdateUserRole("u1", "staff"); err != nil {
		t.Fatalf("expected staff role update to succeed, got %v", err)
	}
}

func TestAdminService_UpdateProfile(t *testing.T) {
	repo := newMockUserRepository()
	repo.users["u1"] = &user.User{
		ID:        "u1",
		Username:  "oldname",
		Email:     "old@example.com",
		AvatarURL: "http://example.com/old.png",
	}

	adminSvc := user.NewAdminService(repo)

	// 1. Valid update username and avatar
	updated, err := adminSvc.UpdateProfile(context.Background(), "u1", user.UpdateProfileRequest{
		Username:  "newname",
		AvatarURL: "http://example.com/new.png",
	})
	if err != nil {
		t.Fatalf("unexpected update error: %v", err)
	}
	if updated.Username != "newname" {
		t.Errorf("expected username 'newname', got %s", updated.Username)
	}
	if updated.AvatarURL != "http://example.com/new.png" {
		t.Errorf("expected avatar 'http://example.com/new.png', got %s", updated.AvatarURL)
	}

	// 2. Empty request error
	_, err = adminSvc.UpdateProfile(context.Background(), "u1", user.UpdateProfileRequest{})
	if err == nil {
		t.Fatal("expected error when all fields are empty, got nil")
	}

	// 3. Invalid email error
	_, err = adminSvc.UpdateProfile(context.Background(), "u1", user.UpdateProfileRequest{
		Email: "not-an-email",
	})
	if err == nil {
		t.Fatal("expected error for invalid email format, got nil")
	}
}

func TestAdminService_ChangePassword(t *testing.T) {
	repo := newMockUserRepository()
	repo.users["u1"] = &user.User{ID: "u1", PasswordHash: "legacy-hash"}
	svc := user.NewAdminService(repo)
	err := svc.ChangePassword("u1", user.ChangePasswordRequest{NewPassword: "newpassword"})
	if !errors.Is(err, user.ErrFirebaseCredentialsManaged) {
		t.Fatalf("error = %v", err)
	}
	if repo.users["u1"].PasswordHash != "legacy-hash" {
		t.Fatal("legacy hash was changed")
	}
}

func TestAdminService_EmailManagedByFirebase(t *testing.T) {
	repo := newMockUserRepository()
	repo.users["u1"] = &user.User{ID: "u1", Email: "old@example.com"}
	svc := user.NewAdminService(repo)
	_, err := svc.UpdateProfile(context.Background(), "u1", user.UpdateProfileRequest{Email: "new@example.com"})
	if !errors.Is(err, user.ErrFirebaseCredentialsManaged) {
		t.Fatalf("error = %v", err)
	}
}

func TestAdminService_UnchangedEmailAllowsProfileUpdate(t *testing.T) {
	repo := newMockUserRepository()
	repo.users["u1"] = &user.User{ID: "u1", Email: "person@example.com", Username: "old"}
	svc := user.NewAdminService(repo)
	profile, err := svc.UpdateProfile(context.Background(), "u1", user.UpdateProfileRequest{Email: "person@example.com", Username: "new"})
	if err != nil || profile.Username != "new" || profile.Email != "person@example.com" {
		t.Fatalf("profile=%#v, error=%v", profile, err)
	}
}

func TestAdminService_PDPAAndStudentProfile(t *testing.T) {
	repo := newMockUserRepository()
	repo.users["u1"] = &user.User{ID: "u1", Email: "6640000022@student.chula.ac.th", Username: "student1"}
	svc := user.NewAdminService(repo)

	status, err := svc.RecordPDPA(context.Background(), "u1", user.UpdatePDPARequest{Agreed: true})
	if err != nil {
		t.Fatalf("RecordPDPA error = %v", err)
	}
	if !status.Agreed || status.Version != user.DefaultPDPAVersion || status.AgreedAt == nil {
		t.Fatalf("unexpected PDPA status: %#v", status)
	}

	got, err := svc.GetPDPA(context.Background(), "u1")
	if err != nil || !got.Agreed {
		t.Fatalf("GetPDPA got=%#v err=%v", got, err)
	}

	fullName := "สมใจ อักษรฯ"
	sid := "6640000022"
	updated, err := svc.UpdateProfile(context.Background(), "u1", user.UpdateProfileRequest{
		FullName:  &fullName,
		StudentID: &sid,
	})
	if err != nil {
		t.Fatalf("UpdateProfile student fields error = %v", err)
	}
	if updated.FullName != "สมใจ อักษรฯ" || updated.StudentID == nil || *updated.StudentID != sid {
		t.Fatalf("unexpected updated user: %#v", updated)
	}

	// Clearing full_name with empty string works
	empty := ""
	cleared, err := svc.UpdateProfile(context.Background(), "u1", user.UpdateProfileRequest{
		FullName: &empty,
	})
	if err != nil || cleared.FullName != "" {
		t.Fatalf("expected cleared FullName, got %#v err=%v", cleared, err)
	}
}
