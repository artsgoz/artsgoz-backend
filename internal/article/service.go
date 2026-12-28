package article

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidTitle               = errors.New("title is required and cannot exceed 500 characters")
	ErrInvalidContent             = errors.New("content is required")
	ErrInvalidSlug                = errors.New("slug contains invalid characters")
	ErrInvalidCategoryName        = errors.New("category name is required and cannot exceed 100 characters")
	ErrForbidden                  = errors.New("forbidden: insufficient permissions")
	ErrMultiplePrimaryCategories  = errors.New("an article can only have one primary category")
)

func isCMSRole(role string) bool {
	r := strings.ToLower(strings.TrimSpace(role))
	return r == "writer" || r == "staff" || r == "editor" || r == "superadmin" || r == "admin"
}

type CreateArticleInput struct {
	Title              string         `json:"title"`
	Slug               string         `json:"slug"`
	Subtitle           string         `json:"subtitle"`
	Excerpt            string         `json:"excerpt"`
	Content            string         `json:"content"`
	CoverImageURL      string         `json:"cover_image_url"`
	ImageURL           string         `json:"image_url"`
	CoverImage         string         `json:"cover_image"`
	Image              string         `json:"image"`
	AuthorID           string         `json:"author_id"`
	AuthorName         string         `json:"author_name"`
	WriterCredit       string         `json:"writer_credit"`
	ProofreaderCredit  string         `json:"proofreader_credit"`
	IllustratorCredit  string         `json:"illustrator_credit"`
	MetaTitle          string         `json:"meta_title"`
	Category           string         `json:"category"`
	Categories         []string       `json:"categories"`
	CategoryIDs        []string       `json:"category_ids"`
	CategoryItems      []CategoryItem `json:"category_items"`
	Tags               []string       `json:"tags"`
	Status             string         `json:"status"`
	Visibility         string         `json:"visibility"`
	PublishedAt        *time.Time     `json:"published_at"`
	PublishedBy        *string        `json:"published_by"`
	PublishDate        interface{}    `json:"publish_date"`
	MetaDescription    string         `json:"meta_description"`
	SEOMetaDescription string         `json:"seo_meta_description"`
	References         []string       `json:"references"`
	Footnotes          []string       `json:"footnotes"`
	User               UserContext    `json:"-"`
}

type UpdateArticleInput struct {
	Title              *string        `json:"title"`
	Slug               *string        `json:"slug"`
	Subtitle           *string        `json:"subtitle"`
	Excerpt            *string        `json:"excerpt"`
	Content            *string        `json:"content"`
	CoverImageURL      *string        `json:"cover_image_url"`
	ImageURL           *string        `json:"image_url"`
	CoverImage         *string        `json:"cover_image"`
	Image              *string        `json:"image"`
	AuthorID           *string        `json:"author_id"`
	AuthorName         *string        `json:"author_name"`
	WriterCredit       *string        `json:"writer_credit"`
	ProofreaderCredit  *string        `json:"proofreader_credit"`
	IllustratorCredit  *string        `json:"illustrator_credit"`
	MetaTitle          *string        `json:"meta_title"`
	Category           *string        `json:"category"`
	Categories         []string       `json:"categories"`
	CategoryIDs        []string       `json:"category_ids"`
	CategoryItems      []CategoryItem `json:"category_items"`
	Tags               []string       `json:"tags"`
	Status             *string        `json:"status"`
	Visibility         *string        `json:"visibility"`
	PublishedAt        *time.Time     `json:"published_at"`
	PublishedBy        *string        `json:"published_by"`
	PublishDate        interface{}    `json:"publish_date"`
	MetaDescription    *string        `json:"meta_description"`
	SEOMetaDescription *string        `json:"seo_meta_description"`
	References         []string       `json:"references"`
	Footnotes          []string       `json:"footnotes"`
	User               UserContext    `json:"-"`
}

type CreateCategoryInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Color       string `json:"color"`
	Order       int    `json:"order"`
}

type UpdateCategoryInput struct {
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
	Color       *string `json:"color"`
	Order       *int    `json:"order"`
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Create(ctx context.Context, input CreateArticleInput) (*Article, error) {
	if input.User.Role != "" && !isCMSRole(input.User.Role) {
		return nil, ErrForbidden
	}

	primaryCount := 0
	for _, ci := range input.CategoryItems {
		if ci.IsPrimary {
			primaryCount++
		}
	}
	if primaryCount > 1 {
		return nil, ErrMultiplePrimaryCategories
	}

	title := strings.TrimSpace(input.Title)
	if title == "" || len([]rune(title)) > 500 {
		return nil, ErrInvalidTitle
	}

	content := SanitizeHTML(input.Content)
	if content == "" {
		return nil, ErrInvalidContent
	}

	var uniqueSlug string
	explicitSlug := strings.TrimSpace(input.Slug)
	if explicitSlug != "" {
		slug := Slugify(explicitSlug)
		exists, err := s.repository.SlugExists(ctx, slug, "")
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrSlugConflict
		}
		uniqueSlug = slug
	} else {
		slug := Slugify(title)
		uSlug, err := s.ensureUniqueSlug(ctx, slug, "")
		if err != nil {
			return nil, err
		}
		uniqueSlug = uSlug
	}

	// Resolve image from aliases
	coverImage := strings.TrimSpace(input.CoverImageURL)
	if coverImage == "" {
		coverImage = strings.TrimSpace(input.ImageURL)
	}
	if coverImage == "" {
		coverImage = strings.TrimSpace(input.CoverImage)
	}
	if coverImage == "" {
		coverImage = strings.TrimSpace(input.Image)
	}

	// Resolve status & visibility
	statusStr := input.Status
	if statusStr == "" && (input.Visibility == "draft" || input.Visibility == "published" || input.Visibility == "เผยแพร่" || input.Visibility == "เผยแพร่แล้ว" || input.Visibility == "ร่างบทความ" || input.Visibility == "archived" || input.Visibility == "เก็บถาวร") {
		statusStr = input.Visibility
	}
	status := ParseStatus(statusStr)

	// OWASP BOPLA Protection: Writer role can only create draft articles
	if strings.EqualFold(input.User.Role, "Writer") {
		status = StatusDraft
	}

	visibility := ParseVisibility(input.Visibility)

	// Resolve published date
	now := time.Now().UTC()
	var publishedAt = input.PublishedAt
	if publishedAt == nil && input.PublishDate != nil {
		publishedAt = ParsePublishDate(input.PublishDate)
	}
	if status == StatusPublished && publishedAt == nil {
		publishedAt = &now
	}

	// Resolve categories
	category := strings.TrimSpace(input.Category)
	categories := input.Categories
	if categories == nil {
		categories = input.CategoryIDs
	}
	if categories == nil {
		categories = []string{}
	}
	if len(categories) == 0 && category != "" {
		categories = []string{category}
	} else if category == "" && len(categories) > 0 {
		category = categories[0]
	}

	tags := input.Tags
	if tags == nil {
		tags = []string{}
	}
	references := input.References
	if references == nil {
		references = []string{}
	}
	footnotes := input.Footnotes
	if footnotes == nil {
		footnotes = []string{}
	}

	// Resolve meta description
	metaDesc := strings.TrimSpace(input.MetaDescription)
	if metaDesc == "" {
		metaDesc = strings.TrimSpace(input.SEOMetaDescription)
	}

	// Resolve author info
	authorID := strings.TrimSpace(input.AuthorID)
	if authorID == "" && input.User.ID != "" {
		authorID = input.User.ID
	}
	authorName := strings.TrimSpace(input.AuthorName)
	if authorName == "" && input.User.Name != "" {
		authorName = input.User.Name
	}

	item := &Article{
		ID:                 uuid.NewString(),
		Slug:               uniqueSlug,
		Title:              title,
		Subtitle:           strings.TrimSpace(input.Subtitle),
		Excerpt:            strings.TrimSpace(input.Excerpt),
		Content:            content,
		CoverImageURL:      coverImage,
		ImageURL:           coverImage,
		AuthorID:           authorID,
		AuthorName:         authorName,
		Category:           category,
		Categories:         categories,
		CategoryIDs:        categories,
		CategoryItems:      input.CategoryItems,
		WriterCredit:       strings.TrimSpace(input.WriterCredit),
		ProofreaderCredit:  strings.TrimSpace(input.ProofreaderCredit),
		IllustratorCredit:  strings.TrimSpace(input.IllustratorCredit),
		MetaTitle:          strings.TrimSpace(input.MetaTitle),
		PublishedBy:        input.PublishedBy,
		Tags:               tags,
		Status:             status,
		Visibility:         visibility,
		PublishedAt:        publishedAt,
		MetaDescription:    metaDesc,
		SEOMetaDescription: metaDesc,
		ViewsCount:         0,
		References:         references,
		Footnotes:          footnotes,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	item.PopulateLabels()

	if err := s.repository.Create(ctx, item); err != nil {
		return nil, err
	}

	// Record activity log
	_ = s.repository.CreateActivityLog(ctx, &ActivityLog{
		ID:        uuid.NewString(),
		ArticleID: item.ID,
		UserID:    input.User.ID,
		UserName:  input.User.Name,
		UserRole:  input.User.Role,
		Action:    "CREATE",
		Details:   fmt.Sprintf("Article created: %s", item.Title),
		CreatedAt: now,
	})

	return item, nil
}

func (s *Service) Get(ctx context.Context, idOrSlug string) (*Article, error) {
	clean := strings.TrimSpace(idOrSlug)
	if clean == "" {
		return nil, ErrArticleNotFound
	}

	item, err := s.repository.GetByID(ctx, clean)
	if err == nil {
		return item, nil
	}

	return s.repository.GetBySlug(ctx, clean)
}

func (s *Service) Update(ctx context.Context, id string, input UpdateArticleInput) (*Article, error) {
	if input.User.Role != "" && !isCMSRole(input.User.Role) {
		return nil, ErrForbidden
	}

	item, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// OWASP BOLA / IDOR Protection: Writer can only update their own article
	if strings.EqualFold(input.User.Role, "Writer") {
		if item.AuthorID != "" && input.User.ID != "" && item.AuthorID != input.User.ID {
			return nil, ErrForbidden
		}
		// Writer cannot change status directly via PUT
		input.Status = nil
	}

	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if title == "" || len([]rune(title)) > 500 {
			return nil, ErrInvalidTitle
		}
		item.Title = title
	}

	if input.Content != nil {
		content := SanitizeHTML(*input.Content)
		if content == "" {
			return nil, ErrInvalidContent
		}
		item.Content = content
	}

	if input.Slug != nil {
		newSlug := Slugify(*input.Slug)
		if newSlug != item.Slug {
			uniqueSlug, err := s.ensureUniqueSlug(ctx, newSlug, item.ID)
			if err != nil {
				return nil, err
			}
			item.Slug = uniqueSlug
		}
	}

	if input.Subtitle != nil {
		item.Subtitle = strings.TrimSpace(*input.Subtitle)
	}
	if input.Excerpt != nil {
		item.Excerpt = strings.TrimSpace(*input.Excerpt)
	}

	// Image aliases
	var newImage string
	if input.CoverImageURL != nil && strings.TrimSpace(*input.CoverImageURL) != "" {
		newImage = strings.TrimSpace(*input.CoverImageURL)
	} else if input.ImageURL != nil && strings.TrimSpace(*input.ImageURL) != "" {
		newImage = strings.TrimSpace(*input.ImageURL)
	} else if input.CoverImage != nil && strings.TrimSpace(*input.CoverImage) != "" {
		newImage = strings.TrimSpace(*input.CoverImage)
	} else if input.Image != nil && strings.TrimSpace(*input.Image) != "" {
		newImage = strings.TrimSpace(*input.Image)
	}
	if newImage != "" {
		item.CoverImageURL = newImage
		item.ImageURL = newImage
	}

	if input.AuthorID != nil {
		item.AuthorID = strings.TrimSpace(*input.AuthorID)
	}
	if input.AuthorName != nil {
		item.AuthorName = strings.TrimSpace(*input.AuthorName)
	}

	// Categories
	if input.Categories != nil {
		item.Categories = input.Categories
		item.CategoryIDs = input.Categories
		if len(item.Categories) > 0 && item.Category == "" {
			item.Category = item.Categories[0]
		}
	} else if input.CategoryIDs != nil {
		item.Categories = input.CategoryIDs
		item.CategoryIDs = input.CategoryIDs
		if len(item.Categories) > 0 && item.Category == "" {
			item.Category = item.Categories[0]
		}
	}
	if input.Category != nil {
		item.Category = strings.TrimSpace(*input.Category)
		if len(item.Categories) == 0 && item.Category != "" {
			item.Categories = []string{item.Category}
			item.CategoryIDs = item.Categories
		}
	}

	if input.Tags != nil {
		item.Tags = input.Tags
	}
	if input.Visibility != nil {
		item.Visibility = ParseVisibility(*input.Visibility)
	}
	if input.CategoryItems != nil {
		primaryCount := 0
		for _, ci := range input.CategoryItems {
			if ci.IsPrimary {
				primaryCount++
			}
		}
		if primaryCount > 1 {
			return nil, ErrMultiplePrimaryCategories
		}
		item.CategoryItems = input.CategoryItems
	}
	if input.WriterCredit != nil {
		item.WriterCredit = strings.TrimSpace(*input.WriterCredit)
	}
	if input.ProofreaderCredit != nil {
		item.ProofreaderCredit = strings.TrimSpace(*input.ProofreaderCredit)
	}
	if input.IllustratorCredit != nil {
		item.IllustratorCredit = strings.TrimSpace(*input.IllustratorCredit)
	}
	if input.MetaTitle != nil {
		item.MetaTitle = strings.TrimSpace(*input.MetaTitle)
	}
	if input.PublishedBy != nil {
		item.PublishedBy = input.PublishedBy
	}

	// Meta description aliases
	if input.MetaDescription != nil {
		desc := strings.TrimSpace(*input.MetaDescription)
		item.MetaDescription = desc
		item.SEOMetaDescription = desc
	} else if input.SEOMetaDescription != nil {
		desc := strings.TrimSpace(*input.SEOMetaDescription)
		item.MetaDescription = desc
		item.SEOMetaDescription = desc
	}

	if input.References != nil {
		item.References = input.References
	}
	if input.Footnotes != nil {
		item.Footnotes = input.Footnotes
	}

	if input.Status != nil {
		newStatus := ParseStatus(*input.Status)
		if newStatus == StatusPublished && item.Status != StatusPublished && item.PublishedAt == nil {
			now := time.Now().UTC()
			item.PublishedAt = &now
		}
		item.Status = newStatus
	}

	if input.PublishedAt != nil {
		item.PublishedAt = input.PublishedAt
	} else if input.PublishDate != nil {
		item.PublishedAt = ParsePublishDate(input.PublishDate)
	}

	item.UpdatedAt = time.Now().UTC()
	item.PopulateLabels()

	if err := s.repository.Update(ctx, item); err != nil {
		return nil, err
	}

	// Record activity log
	_ = s.repository.CreateActivityLog(ctx, &ActivityLog{
		ID:        uuid.NewString(),
		ArticleID: item.ID,
		UserID:    input.User.ID,
		UserName:  input.User.Name,
		UserRole:  input.User.Role,
		Action:    "UPDATE",
		Details:   fmt.Sprintf("Article updated: %s", item.Title),
		CreatedAt: time.Now().UTC(),
	})

	return item, nil
}

func (s *Service) UpdateStatus(ctx context.Context, id string, rawStatus string, user ...UserContext) (*Article, error) {
	var u UserContext
	if len(user) > 0 {
		u = user[0]
	}

	if u.Role != "" && !isCMSRole(u.Role) {
		return nil, ErrForbidden
	}

	// OWASP BFLA Protection: Writer cannot change status directly
	if strings.EqualFold(u.Role, "Writer") {
		return nil, ErrForbidden
	}

	item, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	newStatus := ParseStatus(rawStatus)
	var publishedAt *time.Time
	var publishedBy *string
	if newStatus == StatusPublished {
		if item.PublishedAt == nil {
			now := time.Now().UTC()
			publishedAt = &now
		} else {
			publishedAt = item.PublishedAt
		}
		if u.ID != "" {
			pubID := u.ID
			publishedBy = &pubID
		}
	}

	updated, err := s.repository.UpdateStatus(ctx, id, newStatus, publishedAt, publishedBy)
	if err != nil {
		return nil, err
	}

	// Record activity log
	action := "STATUS_CHANGE"
	if newStatus == StatusPublished {
		action = "PUBLISH"
	} else if newStatus == StatusArchived {
		action = "ARCHIVE"
	}
	_ = s.repository.CreateActivityLog(ctx, &ActivityLog{
		ID:        uuid.NewString(),
		ArticleID: id,
		UserID:    u.ID,
		UserName:  u.Name,
		UserRole:  u.Role,
		Action:    action,
		Details:   fmt.Sprintf("Status changed to: %s", newStatus),
		CreatedAt: time.Now().UTC(),
	})

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id string, hard bool, user ...UserContext) error {
	var u UserContext
	if len(user) > 0 {
		u = user[0]
	}

	// OWASP BFLA: SuperAdmin Only can delete
	if u.Role != "" && !strings.EqualFold(u.Role, "SuperAdmin") && !strings.EqualFold(u.Role, "Admin") {
		return ErrForbidden
	}

	_ = s.repository.CreateActivityLog(ctx, &ActivityLog{
		ID:        uuid.NewString(),
		ArticleID: id,
		UserID:    u.ID,
		UserName:  u.Name,
		UserRole:  u.Role,
		Action:    "DELETE",
		Details:   fmt.Sprintf("Article deleted (permanent=%v)", hard),
		CreatedAt: time.Now().UTC(),
	})

	return s.repository.Delete(ctx, id, hard)
}

func (s *Service) List(ctx context.Context, params ListParams) (*ListResult, error) {
	sortBy := strings.ToLower(strings.TrimSpace(params.SortBy))
	order := strings.ToLower(strings.TrimSpace(params.Order))

	switch sortBy {
	case "title_asc":
		sortBy = "title"
		order = "asc"
	case "title_desc":
		sortBy = "title"
		order = "desc"
	case "date_asc", "published_at_asc", "oldest":
		sortBy = "published_at"
		order = "asc"
	case "date_desc", "published_at_desc", "newest":
		sortBy = "published_at"
		order = "desc"
	case "views_asc", "least":
		sortBy = "views"
		order = "asc"
	case "views_desc", "most":
		sortBy = "views"
		order = "desc"
	}

	params.SortBy = sortBy
	params.Order = order

	return s.repository.List(ctx, params)
}

func (s *Service) IncrementViews(ctx context.Context, id string) error {
	return s.repository.IncrementViews(ctx, id)
}

func (s *Service) ListActivityLogs(ctx context.Context, articleID string) ([]ActivityLog, error) {
	clean := strings.TrimSpace(articleID)
	if clean == "" {
		return []ActivityLog{}, nil
	}
	return s.repository.ListActivityLogs(ctx, clean)
}

// Category Services

func (s *Service) CreateCategory(ctx context.Context, input CreateCategoryInput) (*Category, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, ErrInvalidCategoryName
	}

	slug := strings.TrimSpace(input.Slug)
	if slug == "" {
		slug = Slugify(name)
	} else {
		slug = Slugify(slug)
	}

	uniqueSlug, err := s.ensureUniqueCategorySlug(ctx, slug, "")
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	cat := &Category{
		ID:          uuid.NewString(),
		Name:        name,
		Slug:        uniqueSlug,
		Description: strings.TrimSpace(input.Description),
		Color:       strings.TrimSpace(input.Color),
		Order:       input.Order,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repository.CreateCategory(ctx, cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *Service) GetCategory(ctx context.Context, idOrSlug string) (*Category, error) {
	clean := strings.TrimSpace(idOrSlug)
	if clean == "" {
		return nil, ErrCategoryNotFound
	}
	cat, err := s.repository.GetCategoryByID(ctx, clean)
	if err == nil {
		return cat, nil
	}
	return s.repository.GetCategoryBySlug(ctx, clean)
}

func (s *Service) UpdateCategory(ctx context.Context, id string, input UpdateCategoryInput) (*Category, error) {
	cat, err := s.repository.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" || len([]rune(name)) > 100 {
			return nil, ErrInvalidCategoryName
		}
		cat.Name = name
	}

	if input.Slug != nil {
		newSlug := Slugify(*input.Slug)
		if newSlug != cat.Slug {
			uniqueSlug, err := s.ensureUniqueCategorySlug(ctx, newSlug, cat.ID)
			if err != nil {
				return nil, err
			}
			cat.Slug = uniqueSlug
		}
	}

	if input.Description != nil {
		cat.Description = strings.TrimSpace(*input.Description)
	}
	if input.Color != nil {
		cat.Color = strings.TrimSpace(*input.Color)
	}
	if input.Order != nil {
		cat.Order = *input.Order
	}
	cat.UpdatedAt = time.Now().UTC()

	if err := s.repository.UpdateCategory(ctx, cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *Service) DeleteCategory(ctx context.Context, id string) error {
	return s.repository.DeleteCategory(ctx, id)
}

func (s *Service) ListCategories(ctx context.Context) ([]Category, error) {
	return s.repository.ListCategories(ctx)
}

func (s *Service) ListBookmarks(ctx context.Context, userID string) ([]Article, error) {
	items, err := s.repository.ListBookmarkedArticles(ctx, userID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []Article{}, nil
	}
	return items, nil
}

func (s *Service) AddBookmark(ctx context.Context, userID string, idOrSlug string) error {
	item, err := s.Get(ctx, idOrSlug)
	if err != nil {
		return err
	}
	if item.Status != StatusPublished || item.Visibility == VisibilityPrivate {
		return ErrArticleNotFound
	}
	return s.repository.AddBookmark(ctx, userID, item.ID)
}

func (s *Service) RemoveBookmark(ctx context.Context, userID string, idOrSlug string) error {
	clean := strings.TrimSpace(idOrSlug)
	if clean == "" {
		return ErrArticleNotFound
	}
	articleID := clean
	if _, err := uuid.Parse(clean); err != nil {
		item, getErr := s.repository.GetBySlug(ctx, clean)
		if getErr != nil {
			if errors.Is(getErr, ErrArticleNotFound) {
				return nil
			}
			return getErr
		}
		articleID = item.ID
	}
	return s.repository.RemoveBookmark(ctx, userID, articleID)
}

func (s *Service) AttachBookmarkState(ctx context.Context, userID string, articles []Article) {
	if strings.TrimSpace(userID) == "" || len(articles) == 0 {
		return
	}
	ids, err := s.repository.ListUserBookmarkIDs(ctx, userID)
	if err != nil {
		return
	}
	bookmarked := make(map[string]bool, len(ids))
	for _, id := range ids {
		bookmarked[id] = true
	}
	for i := range articles {
		articles[i].IsBookmarked = bookmarked[articles[i].ID]
	}
}

func (s *Service) IsBookmarked(ctx context.Context, userID string, articleID string) bool {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(articleID) == "" {
		return false
	}
	ok, err := s.repository.IsBookmarked(ctx, userID, articleID)
	return err == nil && ok
}

func (s *Service) ensureUniqueCategorySlug(ctx context.Context, baseSlug string, excludeID string) (string, error) {
	slug := baseSlug
	if slug == "" {
		slug = "category"
	}

	exists, err := s.repository.CategorySlugExists(ctx, slug, excludeID)
	if err != nil {
		return "", err
	}
	if !exists {
		return slug, nil
	}

	for i := 1; i <= 100; i++ {
		candidate := fmt.Sprintf("%s-%d", slug, i)
		exists, err := s.repository.CategorySlugExists(ctx, candidate, excludeID)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}

	return fmt.Sprintf("%s-%d", slug, time.Now().UnixNano()), nil
}

func (s *Service) ensureUniqueSlug(ctx context.Context, baseSlug string, excludeID string) (string, error) {
	slug := baseSlug
	if slug == "" {
		slug = "article"
	}

	exists, err := s.repository.SlugExists(ctx, slug, excludeID)
	if err != nil {
		return "", err
	}
	if !exists {
		return slug, nil
	}

	for i := 1; i <= 100; i++ {
		candidate := fmt.Sprintf("%s-%d", slug, i)
		exists, err := s.repository.SlugExists(ctx, candidate, excludeID)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}

	return fmt.Sprintf("%s-%d", slug, time.Now().UnixNano()), nil
}

var nonWordRegex = regexp.MustCompile(`[^\p{L}\p{M}\p{N}]+`)

func Slugify(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)
	s = nonWordRegex.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "article"
	}
	return s
}

func ParsePublishDate(val interface{}) *time.Time {
	if val == nil {
		return nil
	}
	switch v := val.(type) {
	case time.Time:
		t := v.UTC()
		return &t
	case *time.Time:
		if v != nil {
			t := v.UTC()
			return &t
		}
		return nil
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return nil
		}

		formats := []string{
			time.RFC3339,
			time.RFC3339Nano,
			"2006-01-02T15:04:05",
			"2006-01-02 15:04:05",
			"2006-01-02",
			"02/01/2006 , 03:04 PM",
			"02/01/2006, 03:04 PM",
			"02/01/2006 15:04",
			"02/01/2006",
		}

		for _, layout := range formats {
			if parsed, err := time.Parse(layout, s); err == nil {
				year := parsed.Year()
				if year >= 2400 {
					parsed = time.Date(year-543, parsed.Month(), parsed.Day(), parsed.Hour(), parsed.Minute(), parsed.Second(), parsed.Nanosecond(), parsed.Location())
				}
				utc := parsed.UTC()
				return &utc
			}
		}

		// Handle Thai Buddhist Era year (BE >= 2500, e.g. "01/01/2569 , 10:30 AM")
		re := regexp.MustCompile(` (25\d{2}) `)
		if match := re.FindStringSubmatch(s); len(match) > 1 {
			var beYear int
			fmt.Sscanf(match[1], "%d", &beYear)
			ceYear := beYear - 543
			replaced := re.ReplaceAllString(s, fmt.Sprintf("%04d", ceYear))
			for _, layout := range formats {
				if parsed, err := time.Parse(layout, replaced); err == nil {
					utc := parsed.UTC()
					return &utc
				}
			}
		}
	}
	return nil
}
