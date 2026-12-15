package user

import (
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
}

func NewAdminHandler(u AdminService) *AdminHandler {
	return &AdminHandler{
		adminService: u,
	}
}

func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	users, err := h.adminService.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   gin.H{"code": "INTERNAL_SERVER_ERROR", "message": "failed to retrieve user data: " + err.Error()},
			"message": "failed to retrieve user data: " + err.Error(),
		})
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
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   gin.H{"code": "BAD_REQUEST", "message": "user ID is required"},
			"message": "user ID is required",
		})
		return
	}

	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   gin.H{"code": "BAD_REQUEST", "message": "invalid request body: " + err.Error()},
			"message": "invalid request body: " + err.Error(),
		})
		return
	}

	if err := h.adminService.UpdateUserRole(id, req.Role); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   gin.H{"code": "BAD_REQUEST", "message": err.Error()},
			"message": err.Error(),
		})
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
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   gin.H{"code": "UNAUTHORIZED", "message": "authentication required"},
			"message": "authentication required",
		})
		return
	}

	user, err := h.adminService.GetProfile(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   gin.H{"code": "INTERNAL_SERVER_ERROR", "message": "failed to retrieve user data: " + err.Error()},
			"message": "failed to retrieve user data: " + err.Error(),
		})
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
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   gin.H{"code": "UNAUTHORIZED", "message": "authentication required"},
			"message": "authentication required",
		})
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   gin.H{"code": "BAD_REQUEST", "message": "invalid request body: " + err.Error()},
			"message": "invalid request body: " + err.Error(),
		})
		return
	}

	user, err := h.adminService.UpdateProfile(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   gin.H{"code": "BAD_REQUEST", "message": err.Error()},
			"message": err.Error(),
		})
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
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   gin.H{"code": "UNAUTHORIZED", "message": "authentication required"},
			"message": "authentication required",
		})
		return
	}

	status, err := h.adminService.GetPDPA(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   gin.H{"code": "INTERNAL_SERVER_ERROR", "message": err.Error()},
			"message": err.Error(),
		})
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
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   gin.H{"code": "UNAUTHORIZED", "message": "authentication required"},
			"message": "authentication required",
		})
		return
	}

	var req UpdatePDPARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   gin.H{"code": "BAD_REQUEST", "message": "invalid request body: " + err.Error()},
			"message": "invalid request body: " + err.Error(),
		})
		return
	}

	status, err := h.adminService.RecordPDPA(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   gin.H{"code": "BAD_REQUEST", "message": err.Error()},
			"message": err.Error(),
		})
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
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   gin.H{"code": "UNAUTHORIZED", "message": "authentication required"},
			"message": "authentication required",
		})
		return
	}

	c.JSON(http.StatusGone, gin.H{"success": false, "error": gin.H{
		"code": "FIREBASE_AUTH_REQUIRED", "message": ErrFirebaseCredentialsManaged.Error(),
	}, "message": ErrFirebaseCredentialsManaged.Error()})
}

func (h *AdminHandler) UploadAvatar(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   gin.H{"code": "UNAUTHORIZED", "message": "authentication required"},
			"message": "authentication required",
		})
		return
	}

	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   gin.H{"code": "BAD_REQUEST", "message": "avatar file is required"},
			"message": "avatar file is required",
		})
		return
	}

	// Validate size (max 5MB)
	if file.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   gin.H{"code": "BAD_REQUEST", "message": "file size exceeds 5MB limit"},
			"message": "file size exceeds 5MB limit",
		})
		return
	}

	// Validate extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" && ext != ".gif" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   gin.H{"code": "BAD_REQUEST", "message": "invalid image format. Allowed: jpg, jpeg, png, webp, gif"},
			"message": "invalid image format. Allowed: jpg, jpeg, png, webp, gif",
		})
		return
	}

	uploadRoot := os.Getenv("UPLOAD_DIR")
	if uploadRoot == "" {
		uploadRoot = "uploads"
	}
	uploadDir := filepath.Join(uploadRoot, "avatars")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   gin.H{"code": "INTERNAL_SERVER_ERROR", "message": "failed to create upload directory"},
			"message": "failed to create upload directory",
		})
		return
	}

	filename := fmt.Sprintf("%s_%d%s", userID, time.Now().UnixNano(), ext)
	dst := filepath.Join(uploadDir, filename)

	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   gin.H{"code": "INTERNAL_SERVER_ERROR", "message": "failed to save avatar: " + err.Error()},
			"message": "failed to save avatar: " + err.Error(),
		})
		return
	}

	avatarURL := fmt.Sprintf("/uploads/avatars/%s", filename)

	// Update user's avatar_url in database
	_, _ = h.adminService.UpdateProfile(userID, UpdateProfileRequest{AvatarURL: avatarURL})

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
