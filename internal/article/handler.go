package article

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service  *Service
	auditSvc *audit.Service
}

func NewHandler(service *Service, auditSvc ...*audit.Service) *Handler {
	var a *audit.Service
	if len(auditSvc) > 0 {
		a = auditSvc[0]
	}
	return &Handler{service: service, auditSvc: a}
}

func getUserContext(c *gin.Context) UserContext {
	id := c.GetString("user_id")
	role := c.GetString("user_role")
	name := c.GetString("username")

	return UserContext{
		ID:   strings.TrimSpace(id),
		Name: strings.TrimSpace(name),
		Role: strings.TrimSpace(role),
	}
}

type createArticleRequest struct {
	Title              string      `json:"title" binding:"required"`
	Slug               string      `json:"slug"`
	Subtitle           string      `json:"subtitle"`
	Excerpt            string      `json:"excerpt"`
	Content            string      `json:"content" binding:"required"`
	CoverImageURL      string      `json:"cover_image_url"`
	ImageURL           string      `json:"image_url"`
	CoverImage         string      `json:"cover_image"`
	Image              string      `json:"image"`
	AuthorID           string      `json:"author_id"`
	AuthorName         string      `json:"author_name"`
	WriterCredit       string      `json:"writer_credit"`
	ProofreaderCredit  string      `json:"proofreader_credit"`
	IllustratorCredit  string      `json:"illustrator_credit"`
	MetaTitle          string      `json:"meta_title"`
	Category           string      `json:"category"`
	Categories         interface{} `json:"categories"`
	CategoryIDs        []string    `json:"category_ids"`
	Tags               []string    `json:"tags"`
	Status             string      `json:"status"`
	Visibility         string      `json:"visibility"`
	PublishedAt        *time.Time  `json:"published_at"`
	PublishDate        interface{} `json:"publish_date"`
	MetaDescription    string      `json:"meta_description"`
	SEOMetaDescription string      `json:"seo_meta_description"`
	References         []string    `json:"references"`
	Footnotes          []string    `json:"footnotes"`
}

type updateArticleRequest struct {
	Title              *string     `json:"title"`
	Slug               *string     `json:"slug"`
	Subtitle           *string     `json:"subtitle"`
	Excerpt            *string     `json:"excerpt"`
	Content            *string     `json:"content"`
	CoverImageURL      *string     `json:"cover_image_url"`
	ImageURL           *string     `json:"image_url"`
	CoverImage         *string     `json:"cover_image"`
	Image              *string     `json:"image"`
	AuthorID           *string     `json:"author_id"`
	AuthorName         *string     `json:"author_name"`
	WriterCredit       *string     `json:"writer_credit"`
	ProofreaderCredit  *string     `json:"proofreader_credit"`
	IllustratorCredit  *string     `json:"illustrator_credit"`
	MetaTitle          *string     `json:"meta_title"`
	Category           *string     `json:"category"`
	Categories         interface{} `json:"categories"`
	CategoryIDs        []string    `json:"category_ids"`
	Tags               []string    `json:"tags"`
	Status             *string     `json:"status"`
	Visibility         *string     `json:"visibility"`
	PublishedAt        *time.Time  `json:"published_at"`
	PublishDate        interface{} `json:"publish_date"`
	MetaDescription    *string     `json:"meta_description"`
	SEOMetaDescription *string     `json:"seo_meta_description"`
	References         []string    `json:"references"`
	Footnotes          []string    `json:"footnotes"`
}

func parseCategories(raw interface{}) ([]string, []CategoryItem, error) {
	if raw == nil {
		return []string{}, nil, nil
	}
	var catStrings []string
	var catItems []CategoryItem

	switch val := raw.(type) {
	case []interface{}:
		for _, v := range val {
			switch item := v.(type) {
			case string:
				catStrings = append(catStrings, item)
			case map[string]interface{}:
				var ci CategoryItem
				if id, ok := item["category_id"]; ok {
					switch num := id.(type) {
					case float64:
						ci.CategoryID = int64(num)
					case int64:
						ci.CategoryID = num
					case int:
						ci.CategoryID = int64(num)
					}
				}
				if name, ok := item["name"].(string); ok {
					ci.Name = name
					catStrings = append(catStrings, name)
				}
				if isPrimary, ok := item["is_primary"].(bool); ok {
					ci.IsPrimary = isPrimary
				}
				catItems = append(catItems, ci)
			}
		}
	case []string:
		catStrings = val
	}
	return catStrings, catItems, nil
}

type updateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type createCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Color       string `json:"color"`
	Order       int    `json:"order"`
}

type updateCategoryRequest struct {
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
	Color       *string `json:"color"`
	Order       *int    `json:"order"`
}

// Create handles POST /api/articles and POST /api/v1/admin/articles
func (h *Handler) Create(c *gin.Context) {
	var req createArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	userCtx := getUserContext(c)
	isAdminRoute := strings.Contains(c.Request.URL.Path, "/admin")
	if userCtx.Role != "" && !isCMSRole(userCtx.Role) {
		writeError(c, http.StatusForbidden, "forbidden", "forbidden: cms access required")
		return
	}
	if isAdminRoute && (userCtx.Role == "" || !isCMSRole(userCtx.Role)) {
		writeError(c, http.StatusForbidden, "forbidden", "forbidden: cms access required")
		return
	}

	catStrings, catItems, catErr := parseCategories(req.Categories)
	if catErr != nil {
		writeError(c, http.StatusBadRequest, "validation", catErr.Error())
		return
	}
	primaryCount := 0
	for _, ci := range catItems {
		if ci.IsPrimary {
			primaryCount++
		}
	}
	if primaryCount > 1 {
		writeError(c, http.StatusBadRequest, "validation", "an article can only have one primary category")
		return
	}

	item, err := h.service.Create(c.Request.Context(), CreateArticleInput{
		Title:              req.Title,
		Slug:               req.Slug,
		Subtitle:           req.Subtitle,
		Excerpt:            req.Excerpt,
		Content:            req.Content,
		CoverImageURL:      req.CoverImageURL,
		ImageURL:           req.ImageURL,
		CoverImage:         req.CoverImage,
		Image:              req.Image,
		AuthorID:           req.AuthorID,
		AuthorName:         req.AuthorName,
		WriterCredit:       req.WriterCredit,
		ProofreaderCredit:  req.ProofreaderCredit,
		IllustratorCredit:  req.IllustratorCredit,
		MetaTitle:          req.MetaTitle,
		Category:           req.Category,
		Categories:         catStrings,
		CategoryIDs:        req.CategoryIDs,
		CategoryItems:      catItems,
		Tags:               req.Tags,
		Status:             req.Status,
		Visibility:         req.Visibility,
		PublishedAt:        req.PublishedAt,
		PublishDate:        req.PublishDate,
		MetaDescription:    req.MetaDescription,
		SEOMetaDescription: req.SEOMetaDescription,
		References:         req.References,
		Footnotes:          req.Footnotes,
		User:               userCtx,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidTitle), errors.Is(err, ErrInvalidContent), errors.Is(err, ErrMultiplePrimaryCategories):
			writeError(c, http.StatusBadRequest, "validation", err.Error())
		case errors.Is(err, ErrSlugConflict):
			writeError(c, http.StatusConflict, "conflict", err.Error())
		case errors.Is(err, ErrForbidden):
			writeError(c, http.StatusForbidden, "forbidden", err.Error())
		default:
			_ = c.Error(err)
		}
		return
	}

	audit.RecordFromContext(c, h.auditSvc, "สร้างบทความ", "article", item.ID, item.Title, "approved")

	c.Header("Location", fmt.Sprintf("/api/v1/admin/articles/%s", item.ID))
	item.Success = true
	if isAdminRoute {
		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"data":    item,
			"id":      item.ID,
			"title":   item.Title,
			"slug":    item.Slug,
			"status":  item.Status,
		})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// Get handles GET /api/articles/:id and GET /api/v1/admin/articles/:id
func (h *Handler) Get(c *gin.Context) {
	idOrSlug := c.Param("id")
	item, err := h.service.Get(c.Request.Context(), idOrSlug)
	if err != nil {
		if errors.Is(err, ErrArticleNotFound) {
			writeError(c, http.StatusNotFound, "not_found", "article not found")
			return
		}
		_ = c.Error(err)
		return
	}

	isAdminRoute := strings.Contains(c.Request.URL.Path, "/admin")
	userCtx := getUserContext(c)
	// Public routes must always enforce published + public visibility even when
	// OptionalAuth authenticates a CMS/admin user for bookmark state.
	if !isAdminRoute {
		if item.Status != StatusPublished || item.Visibility == VisibilityPrivate {
			writeError(c, http.StatusNotFound, "not_found", "article not found")
			return
		}
	}

	if userCtx.ID != "" {
		item.IsBookmarked = h.service.IsBookmarked(c.Request.Context(), userCtx.ID, item.ID)
	}

	item.Success = true
	if isAdminRoute {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    item,
			"id":      item.ID,
			"title":   item.Title,
			"slug":    item.Slug,
			"status":  item.Status,
		})
		return
	}
	c.JSON(http.StatusOK, item)
}

// Update handles PUT /api/articles/:id and PUT /api/v1/admin/articles/:id
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	var req updateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	userCtx := getUserContext(c)
	isAdminRoute := strings.Contains(c.Request.URL.Path, "/admin")
	if userCtx.Role != "" && !isCMSRole(userCtx.Role) {
		writeError(c, http.StatusForbidden, "forbidden", "forbidden: cms access required")
		return
	}
	if isAdminRoute && (userCtx.Role == "" || !isCMSRole(userCtx.Role)) {
		writeError(c, http.StatusForbidden, "forbidden", "forbidden: cms access required")
		return
	}

	var catStrings []string
	var catItems []CategoryItem
	if req.Categories != nil {
		var catErr error
		catStrings, catItems, catErr = parseCategories(req.Categories)
		if catErr != nil {
			writeError(c, http.StatusBadRequest, "validation", catErr.Error())
			return
		}
		primaryCount := 0
		for _, ci := range catItems {
			if ci.IsPrimary {
				primaryCount++
			}
		}
		if primaryCount > 1 {
			writeError(c, http.StatusBadRequest, "validation", "an article can only have one primary category")
			return
		}
	}

	item, err := h.service.Update(c.Request.Context(), id, UpdateArticleInput{
		Title:              req.Title,
		Slug:               req.Slug,
		Subtitle:           req.Subtitle,
		Excerpt:            req.Excerpt,
		Content:            req.Content,
		CoverImageURL:      req.CoverImageURL,
		ImageURL:           req.ImageURL,
		CoverImage:         req.CoverImage,
		Image:              req.Image,
		AuthorID:           req.AuthorID,
		AuthorName:         req.AuthorName,
		WriterCredit:       req.WriterCredit,
		ProofreaderCredit:  req.ProofreaderCredit,
		IllustratorCredit:  req.IllustratorCredit,
		MetaTitle:          req.MetaTitle,
		Category:           req.Category,
		Categories:         catStrings,
		CategoryIDs:        req.CategoryIDs,
		CategoryItems:      catItems,
		Tags:               req.Tags,
		Status:             req.Status,
		Visibility:         req.Visibility,
		PublishedAt:        req.PublishedAt,
		PublishDate:        req.PublishDate,
		MetaDescription:    req.MetaDescription,
		SEOMetaDescription: req.SEOMetaDescription,
		References:         req.References,
		Footnotes:          req.Footnotes,
		User:               userCtx,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrArticleNotFound):
			writeError(c, http.StatusNotFound, "not_found", "article not found")
		case errors.Is(err, ErrInvalidTitle), errors.Is(err, ErrInvalidContent), errors.Is(err, ErrMultiplePrimaryCategories):
			writeError(c, http.StatusBadRequest, "validation", err.Error())
		case errors.Is(err, ErrSlugConflict):
			writeError(c, http.StatusConflict, "conflict", err.Error())
		case errors.Is(err, ErrForbidden):
			writeError(c, http.StatusForbidden, "forbidden", err.Error())
		default:
			_ = c.Error(err)
		}
		return
	}

	audit.RecordFromContext(c, h.auditSvc, "แก้ไขบทความ", "article", item.ID, item.Title, "approved")

	item.Success = true
	if isAdminRoute {
		c.JSON(http.StatusOK, gin.H{
			"success":    true,
			"data":       item,
			"id":         item.ID,
			"title":      item.Title,
			"slug":       item.Slug,
			"status":     item.Status,
			"updated_at": item.UpdatedAt.Format(time.RFC3339),
		})
		return
	}
	c.JSON(http.StatusOK, item)
}

// UpdateStatus handles PATCH /api/articles/:id/status and PATCH /api/v1/admin/articles/:id/status
func (h *Handler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "status field is required")
		return
	}

	userCtx := getUserContext(c)
	isAdminRoute := strings.Contains(c.Request.URL.Path, "/admin")
	if userCtx.Role != "" && !isCMSRole(userCtx.Role) {
		writeError(c, http.StatusForbidden, "forbidden", "forbidden: cms access required")
		return
	}
	if isAdminRoute && (userCtx.Role == "" || !isCMSRole(userCtx.Role)) {
		writeError(c, http.StatusForbidden, "forbidden", "forbidden: cms access required")
		return
	}

	item, err := h.service.UpdateStatus(c.Request.Context(), id, req.Status, userCtx)
	if err != nil {
		switch {
		case errors.Is(err, ErrArticleNotFound):
			writeError(c, http.StatusNotFound, "not_found", "article not found")
		case errors.Is(err, ErrForbidden):
			writeError(c, http.StatusForbidden, "forbidden", err.Error())
		default:
			_ = c.Error(err)
		}
		return
	}

	audit.RecordFromContext(c, h.auditSvc, "เปลี่ยนสถานะบทความ", "article", item.ID, fmt.Sprintf("%s (%s)", item.Title, item.Status), "approved")

	item.Success = true
	if isAdminRoute {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    item,
			"id":      item.ID,
			"title":   item.Title,
			"slug":    item.Slug,
			"status":  item.Status,
		})
		return
	}
	c.JSON(http.StatusOK, item)
}

// Delete handles DELETE /api/articles/:id and DELETE /api/v1/admin/articles/:id
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	hard := c.Query("permanent") == "true" || c.Query("hard") == "true"
	userCtx := getUserContext(c)
	isAdminRoute := strings.Contains(c.Request.URL.Path, "/admin")
	if userCtx.Role != "" && !isCMSRole(userCtx.Role) {
		writeError(c, http.StatusForbidden, "forbidden", "forbidden: cms access required")
		return
	}
	if isAdminRoute && (userCtx.Role == "" || !isCMSRole(userCtx.Role)) {
		writeError(c, http.StatusForbidden, "forbidden", "forbidden: cms access required")
		return
	}

	if err := h.service.Delete(c.Request.Context(), id, hard, userCtx); err != nil {
		switch {
		case errors.Is(err, ErrArticleNotFound):
			writeError(c, http.StatusNotFound, "not_found", "article not found")
		case errors.Is(err, ErrForbidden):
			writeError(c, http.StatusForbidden, "forbidden", err.Error())
		default:
			_ = c.Error(err)
		}
		return
	}

	audit.RecordFromContext(c, h.auditSvc, "ลบบทความ", "article", id, "", "approved")

	if isAdminRoute {
		c.JSON(http.StatusOK, gin.H{
			"success":   true,
			"data":      nil,
			"message":   "article deleted successfully",
			"permanent": hard,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":   "article deleted successfully",
		"permanent": hard,
	})
}

// List handles GET /api/articles and GET /api/v1/admin/articles
func (h *Handler) List(c *gin.Context) {
	search := c.Query("search")
	if search == "" {
		search = c.Query("q")
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", c.DefaultQuery("limit", "10")))

	sortBy := c.DefaultQuery("sort", c.DefaultQuery("sort_by", "created_at"))
	order := c.DefaultQuery("order", "desc")

	includeDeleted := c.Query("include_deleted") == "true"

	isAdminRoute := strings.Contains(c.Request.URL.Path, "/admin")
	userCtx := getUserContext(c)

	requestedStatus := c.Query("status")
	requestedVisibility := ""
	omitContent := false
	// Public routes must always enforce published + public visibility even when
	// OptionalAuth authenticates a CMS/admin user for bookmark state.
	if !isAdminRoute {
		requestedStatus = string(StatusPublished)
		requestedVisibility = string(VisibilityPublic)
		includeDeleted = false
		omitContent = c.Query("include_content") != "true"
	}

	params := ListParams{
		Search:         search,
		Status:         requestedStatus,
		Visibility:     requestedVisibility,
		Category:       c.Query("category"),
		CategoryID:     c.Query("category_id"),
		Author:         c.Query("author"),
		SortBy:         sortBy,
		Order:          order,
		Page:           page,
		PageSize:       pageSize,
		IncludeDeleted: includeDeleted,
		OmitContent:    omitContent,
	}

	result, err := h.service.List(c.Request.Context(), params)
	if err != nil {
		_ = c.Error(err)
		return
	}
	if userCtx.ID != "" {
		h.service.AttachBookmarkState(c.Request.Context(), userCtx.ID, result.Articles)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result.Articles,
		"pagination": gin.H{
			"page":          result.Page,
			"limit":         result.PageSize,
			"total_records": result.TotalItems,
			"total_pages":   result.TotalPages,
			"has_next":      result.Page < result.TotalPages,
			"has_prev":      result.Page > 1,
		},
		"meta": gin.H{
			"page":        result.Page,
			"page_size":   result.PageSize,
			"limit":       result.PageSize,
			"total_items": result.TotalItems,
			"total_pages": result.TotalPages,
		},
	})
}

// IncrementViews handles POST /api/articles/:id/views
func (h *Handler) IncrementViews(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.IncrementViews(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ListActivityLogs handles GET /api/v1/admin/articles/:id/logs
func (h *Handler) ListActivityLogs(c *gin.Context) {
	userCtx := getUserContext(c)
	if userCtx.Role == "" || !isCMSRole(userCtx.Role) {
		writeError(c, http.StatusForbidden, "forbidden", "forbidden: cms access required")
		return
	}

	id := c.Param("id")
	logs, err := h.service.ListActivityLogs(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": logs,
	})
}

// Category handlers

// CreateCategory handles POST /api/v1/admin/categories
func (h *Handler) CreateCategory(c *gin.Context) {
	var req createCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	item, err := h.service.CreateCategory(c.Request.Context(), CreateCategoryInput{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Color:       req.Color,
		Order:       req.Order,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCategoryName):
			writeError(c, http.StatusBadRequest, "validation", err.Error())
		case errors.Is(err, ErrCategoryConflict):
			writeError(c, http.StatusConflict, "conflict", err.Error())
		default:
			_ = c.Error(err)
		}
		return
	}

	audit.RecordFromContext(c, h.auditSvc, "สร้างหมวดหมู่บทความ", "category", item.ID, item.Name, "approved")

	c.Header("Location", fmt.Sprintf("/api/v1/admin/categories/%s", item.ID))
	c.JSON(http.StatusCreated, item)
}

// GetCategory handles GET /api/v1/admin/categories/:id and GET /api/categories/:id
func (h *Handler) GetCategory(c *gin.Context) {
	idOrSlug := c.Param("id")
	item, err := h.service.GetCategory(c.Request.Context(), idOrSlug)
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			writeError(c, http.StatusNotFound, "not_found", "category not found")
			return
		}
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, item)
}

// UpdateCategory handles PUT /api/v1/admin/categories/:id
func (h *Handler) UpdateCategory(c *gin.Context) {
	id := c.Param("id")
	var req updateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	item, err := h.service.UpdateCategory(c.Request.Context(), id, UpdateCategoryInput{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Color:       req.Color,
		Order:       req.Order,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrCategoryNotFound):
			writeError(c, http.StatusNotFound, "not_found", "category not found")
		case errors.Is(err, ErrInvalidCategoryName):
			writeError(c, http.StatusBadRequest, "validation", err.Error())
		case errors.Is(err, ErrCategoryConflict):
			writeError(c, http.StatusConflict, "conflict", err.Error())
		default:
			_ = c.Error(err)
		}
		return
	}

	audit.RecordFromContext(c, h.auditSvc, "แก้ไขหมวดหมู่บทความ", "category", item.ID, item.Name, "approved")

	c.JSON(http.StatusOK, item)
}

// DeleteCategory handles DELETE /api/v1/admin/categories/:id
func (h *Handler) DeleteCategory(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteCategory(c.Request.Context(), id); err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			writeError(c, http.StatusNotFound, "not_found", "category not found")
			return
		}
		_ = c.Error(err)
		return
	}

	audit.RecordFromContext(c, h.auditSvc, "ลบหมวดหมู่บทความ", "category", id, "", "approved")

	c.JSON(http.StatusOK, gin.H{
		"message": "category deleted successfully",
	})
}

// ListCategories handles GET /api/v1/admin/categories and GET /api/categories
func (h *Handler) ListCategories(c *gin.Context) {
	items, err := h.service.ListCategories(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    items,
	})
}

// ListBookmarks handles GET /api/articles/bookmarks
func (h *Handler) ListBookmarks(c *gin.Context) {
	userID := getUserContext(c).ID
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	items, err := h.service.ListBookmarks(c.Request.Context(), userID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

// AddBookmark handles POST /api/articles/:id/bookmark
func (h *Handler) AddBookmark(c *gin.Context) {
	userID := getUserContext(c).ID
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if err := h.service.AddBookmark(c.Request.Context(), userID, c.Param("id")); err != nil {
		if errors.Is(err, ErrArticleNotFound) {
			writeError(c, http.StatusNotFound, "not_found", "article not found")
			return
		}
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "bookmarked"})
}

// RemoveBookmark handles DELETE /api/articles/:id/bookmark
func (h *Handler) RemoveBookmark(c *gin.Context) {
	userID := getUserContext(c).ID
	if userID == "" {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if err := h.service.RemoveBookmark(c.Request.Context(), userID, c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "bookmark removed"})
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}
