package user

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	adminService AdminService
	uploadDir    string
}

func NewAdminHandler(u AdminService, uploadDir ...string) *AdminHandler {
	dir := "uploads"
	if len(uploadDir) > 0 && strings.TrimSpace(uploadDir[0]) != "" {
		dir = strings.TrimSpace(uploadDir[0])
	}
	return &AdminHandler{
		adminService: u,
		uploadDir:    dir,
	}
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

	if err := h.adminService.UpdateUserRole(id, req.Role); err != nil {
		writeServiceError(c, err, "failed to update user role")
		return
	}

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

	file, err := c.FormFile("avatar")
	if err != nil {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "avatar file is required")
		return
	}

	// Validate size (max 5MB)
	if file.Size > 5*1024*1024 {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "file size exceeds 5MB limit")
		return
	}

	// Validate extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" && ext != ".gif" {
		writeUserError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid image format. Allowed: jpg, jpeg, png, webp, gif")
		return
	}

	uploadDir := filepath.Join(h.uploadDir, "avatars")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		writeUserError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to create upload directory")
		return
	}

	filename := fmt.Sprintf("%s_%d%s", userID, time.Now().UnixNano(), ext)
	dst := filepath.Join(uploadDir, filename)

	if err := c.SaveUploadedFile(file, dst); err != nil {
		writeUserError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "failed to save avatar")
		return
	}

	avatarURL := fmt.Sprintf("/uploads/avatars/%s", filename)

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
