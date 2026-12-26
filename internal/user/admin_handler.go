package user

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/artsgoz/artsgoz-backend/internal/media"
	"github.com/gin-gonic/gin"
)

const (
	maxAvatarSize     = 5 * 1024 * 1024
	maxAvatarBodySize = maxAvatarSize + 1024*1024 // allow 1MB multipart overhead
)

var allowedAvatarMIMEs = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
	"image/gif":  true,
}

type AdminHandler struct {
	adminService AdminService
	storage      media.StorageProvider
	auditSvc     *audit.Service
}

func NewAdminHandler(u AdminService, storage ...media.StorageProvider) *AdminHandler {
	var provider media.StorageProvider = media.NewLocalStorageProvider("uploads", "/uploads")
	if len(storage) > 0 && storage[0] != nil {
		provider = storage[0]
	}
	return &AdminHandler{
		adminService: u,
		storage:      provider,
	}
}

func (h *AdminHandler) SetAuditService(auditSvc *audit.Service) *AdminHandler {
	h.auditSvc = auditSvc
	return h
}

func writeUserError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"success": false,
		"error":   gin.H{"code": code, "message": message},
		"message": message,
	})
}

func writeServiceError(c *gin.Context, err error, fallbackMessage string) {
	switch {
	case errors.Is(err, ErrValidation), errors.Is(err, ErrFirebaseCredentialsManaged):
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	case errors.Is(err, ErrUserNotFound):
		writeUserError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, ErrConflict):
		writeUserError(c, http.StatusConflict, "CONFLICT", "resource already exists")
	default:
		writeUserError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", fallbackMessage)
	}
}

func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	users, err := h.adminService.GetAllUsers()
	if err != nil {
		writeUserError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to retrieve user data")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    users,
		"users":   users,
	})
}

func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		id = c.Param("uid")
	}
	if id == "" {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "user ID is required")
		return
	}

	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}

	callerID := getUserIDFromContext(c)
	if callerID != "" && callerID == id {
		writeUserError(c, http.StatusForbidden, "FORBIDDEN", "cannot modify your own role")
		return
	}

	callerRole := strings.ToLower(strings.TrimSpace(c.GetString("user_role")))
	if callerRole == "" {
		callerRole = strings.ToLower(strings.TrimSpace(c.GetString("role")))
	}

	// Prevent privilege escalation: only superadmin may assign the superadmin role.
	targetNewRole := strings.ToLower(strings.TrimSpace(req.Role))
	if targetNewRole == "superadmin" && callerRole != "superadmin" {
		writeUserError(c, http.StatusForbidden, "FORBIDDEN", "only superadmin can assign the superadmin role")
		return
	}

	// Prevent non-superadmin from modifying an existing superadmin user.
	oldRole := ""
	if existing, err := h.adminService.GetProfile(c.Request.Context(), id); err == nil && existing != nil {
		oldRole = existing.Role
		if strings.EqualFold(existing.Role, "superadmin") && callerRole != "superadmin" {
			writeUserError(c, http.StatusForbidden, "FORBIDDEN", "only superadmin can modify a superadmin user")
			return
		}
	}

	if err := h.adminService.UpdateUserRole(id, req.Role); err != nil {
		writeServiceError(c, err, "failed to update user role")
		return
	}

	detail := targetNewRole
	if oldRole != "" {
		detail = fmt.Sprintf("%s -> %s", oldRole, targetNewRole)
	}
	audit.RecordFromContext(c, h.auditSvc, "เปลี่ยนสิทธิ์ผู้ใช้", "user", id, detail, "approved")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "user role updated successfully",
	})
}

func (h *AdminHandler) GetProfile(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		writeUserError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	user, err := h.adminService.GetProfile(c.Request.Context(), userID)
	if err != nil {
		writeServiceError(c, err, "failed to retrieve user data")
		return
	}

	userData := buildUserPayload(user)

	c.JSON(http.StatusOK, gin.H{
		"success":             true,
		"id":                  user.ID,
		"username":            user.Username,
		"email":               user.Email,
		"role":                user.Role,
		"avatar_url":          user.AvatarURL,
		"full_name":           user.FullName,
		"nickname":            user.Nickname,
		"phone":               user.Phone,
		"student_id":          user.StudentID,
		"curriculum_id":       user.CurriculumID,
		"minor_department_id": user.MinorDepartmentID,
		"pdpa_agreed":         user.PDPAAgreed,
		"pdpa_agreed_at":      user.PDPAAgreedAt,
		"pdpa_version":        user.PDPAVersion,
		"created_at":          user.CreatedAt,
		"updated_at":          user.UpdatedAt,
		"user":                userData,
		"data":                userData,
	})
}

func (h *AdminHandler) UpdateProfile(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		writeUserError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}

	user, err := h.adminService.UpdateProfile(c.Request.Context(), userID, req)
	if err != nil {
		writeServiceError(c, err, "failed to update profile")
		return
	}

	userData := buildUserPayload(user)

	c.JSON(http.StatusOK, gin.H{
		"success":             true,
		"message":             "profile updated successfully",
		"id":                  user.ID,
		"username":            user.Username,
		"email":               user.Email,
		"role":                user.Role,
		"avatar_url":          user.AvatarURL,
		"full_name":           user.FullName,
		"nickname":            user.Nickname,
		"phone":               user.Phone,
		"student_id":          user.StudentID,
		"curriculum_id":       user.CurriculumID,
		"minor_department_id": user.MinorDepartmentID,
		"pdpa_agreed":         user.PDPAAgreed,
		"pdpa_agreed_at":      user.PDPAAgreedAt,
		"pdpa_version":        user.PDPAVersion,
		"updated_at":          user.UpdatedAt,
		"user":                userData,
		"data":                userData,
	})
}

func (h *AdminHandler) GetPDPA(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		writeUserError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	status, err := h.adminService.GetPDPA(c.Request.Context(), userID)
	if err != nil {
		writeServiceError(c, err, "failed to load PDPA status")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    status,
	})
}

func (h *AdminHandler) RecordPDPA(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		writeUserError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	var req UpdatePDPARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}

	status, err := h.adminService.RecordPDPA(c.Request.Context(), userID, req)
	if err != nil {
		writeServiceError(c, err, "failed to update PDPA consent")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "PDPA consent updated",
		"data":    status,
	})
}

func buildUserPayload(user *User) gin.H {
	return gin.H{
		"id":                  user.ID,
		"username":            user.Username,
		"email":               user.Email,
		"role":                user.Role,
		"avatar_url":          user.AvatarURL,
		"full_name":           user.FullName,
		"nickname":            user.Nickname,
		"phone":               user.Phone,
		"student_id":          user.StudentID,
		"curriculum_id":       user.CurriculumID,
		"minor_department_id": user.MinorDepartmentID,
		"pdpa_agreed":         user.PDPAAgreed,
		"pdpa_agreed_at":      user.PDPAAgreedAt,
		"pdpa_version":        user.PDPAVersion,
		"created_at":          user.CreatedAt,
		"updated_at":          user.UpdatedAt,
	}
}

func (h *AdminHandler) ChangePassword(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		writeUserError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	writeUserError(c, http.StatusGone, "FIREBASE_AUTH_REQUIRED", ErrFirebaseCredentialsManaged.Error())
}

func (h *AdminHandler) UploadAvatar(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		writeUserError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAvatarBodySize)

	file, err := c.FormFile("avatar")
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeUserError(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "file size exceeds 5MB limit")
			return
		}
		file, err = c.FormFile("file")
		if err != nil {
			if errors.As(err, &maxBytesErr) {
				writeUserError(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "file size exceeds 5MB limit")
				return
			}
			writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "avatar file is required")
			return
		}
	}

	// Validate size (max 5MB)
	if file.Size > maxAvatarSize {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "file size exceeds 5MB limit")
		return
	}

	// Validate extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" && ext != ".gif" {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid image format. Allowed: jpg, jpeg, png, webp, gif")
		return
	}

	src, err := file.Open()
	if err != nil {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "cannot read avatar file")
		return
	}
	defer src.Close()
	data, err := io.ReadAll(io.LimitReader(src, maxAvatarSize+1))
	if err != nil {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "cannot read avatar file")
		return
	}
	if len(data) == 0 || len(data) > maxAvatarSize {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "avatar file must be between 1 byte and 5MB")
		return
	}
	contentType := http.DetectContentType(data)
	if !allowedAvatarMIMEs[contentType] {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "avatar file must be a valid JPEG, PNG, WebP, or GIF image")
		return
	}

	filename := fmt.Sprintf("%s_%d%s", userID, time.Now().UnixNano(), ext)
	avatarURL, err := h.storage.Upload(c.Request.Context(), "avatars/"+filename, data, contentType)
	if err != nil {
		writeUserError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to save avatar")
		return
	}

	// Update user's avatar_url in database
	if _, err := h.adminService.UpdateProfile(c.Request.Context(), userID, UpdateProfileRequest{AvatarURL: avatarURL}); err != nil {
		writeServiceError(c, err, "failed to update avatar")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"message":    "avatar uploaded successfully",
		"avatar_url": avatarURL,
		"data": gin.H{
			"url":        avatarURL,
			"avatar_url": avatarURL,
		},
	})
}

func getUserIDFromContext(c *gin.Context) string {
	if val := c.GetString("user_id"); val != "" {
		return val
	}
	return c.GetString("uid")
}
