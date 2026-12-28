package article

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/gin-gonic/gin"
)

func setupTestRouter() (*gin.Engine, *Service) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	repo := newArticleRepoStub()
	svc := NewService(repo)
	handler := NewHandler(svc)

	api := engine.Group("/api")
	RegisterRoutes(api, handler)

	return engine, svc
}

func TestHandler_CreateArticle(t *testing.T) {
	t.Parallel()

	router, _ := setupTestRouter()

	body := map[string]interface{}{
		"title":       "ทดสอบสร้างบทความ",
		"content":     "เนื้อหาบทความทดสอบ",
		"excerpt":     "คำอธิบายสั้น",
		"author_name": "วิภาวรรณ แสงสุข",
		"category":    "ศิลปะ",
		"status":      "draft",
		"tags":        []string{"test", "demo"},
	}
	raw, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/api/articles", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	var res Article
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if res.ID == "" || res.Title != "ทดสอบสร้างบทความ" || res.Status != StatusDraft {
		t.Fatalf("unexpected article created: %#v", res)
	}
}

func TestHandler_CreateArticle_NineFields(t *testing.T) {
	t.Parallel()

	router, _ := setupTestRouter()

	// Testing all 9 fields from user request:
	// 1. ชื่อบทความ (title)
	// 2. เนื้อหา (content)
	// 3. รูปภาพ (cover_image_url)
	// 4. สถานะการมองเห็น (status: เผยแพร่)
	// 5. วันที่เผยแพร่ (publish_date: 01/01/2569 , 10:30 AM)
	// 6. หมวดหมู่ (categories: ['ภาษา', 'ปรัชญา'])
	// 7. แท็ก (tags: ['อาหรับ', 'AI'])
	// 8. URL Slug (slug: 10-ways-minimalist-desk-productivity)
	// 9. Meta Description (meta_description: คำอธิบายสั้นๆ สำหรับ Google)
	body := map[string]interface{}{
		"title":            "10 วิธีจัดโต๊ะทำงานแบบ Minimalist เพิ่ม Productivity",
		"content":          "สภาพแวดล้อมในการทำงานมีผลอย่างมากต่อประสิทธิภาพการทำงานของเรา...",
		"cover_image_url":  "/uploads/articles/2026/10/desk-cover.webp",
		"status":           "เผยแพร่",
		"publish_date":     "01/01/2569 , 10:30 AM",
		"categories":       []string{"ภาษา", "ปรัชญา"},
		"tags":             []string{"อาหรับ", "AI"},
		"slug":             "10-ways-minimalist-desk-productivity",
		"meta_description": "คำอธิบายสั้นๆ สำหรับ Google",
	}
	raw, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/api/articles", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	var res Article
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if res.Title != "10 วิธีจัดโต๊ะทำงานแบบ Minimalist เพิ่ม Productivity" {
		t.Errorf("expected Title %q, got %q", body["title"], res.Title)
	}
	if res.CoverImageURL != "/uploads/articles/2026/10/desk-cover.webp" {
		t.Errorf("expected CoverImageURL %q, got %q", body["cover_image_url"], res.CoverImageURL)
	}
	if res.Status != StatusPublished {
		t.Errorf("expected Status %q, got %q", StatusPublished, res.Status)
	}
	if res.StatusLabel != StatusPublishedThai {
		t.Errorf("expected StatusLabel %q, got %q", StatusPublishedThai, res.StatusLabel)
	}
	if res.PublishedAt == nil || res.PublishedAt.Year() != 2026 {
		t.Errorf("expected PublishedAt year 2026, got %v", res.PublishedAt)
	}
	if len(res.Categories) != 2 || res.Categories[0] != "ภาษา" {
		t.Errorf("expected categories, got %v", res.Categories)
	}
	if len(res.Tags) != 2 || res.Tags[0] != "อาหรับ" {
		t.Errorf("expected tags, got %v", res.Tags)
	}
	if res.Slug != "10-ways-minimalist-desk-productivity" {
		t.Errorf("expected Slug %q, got %q", body["slug"], res.Slug)
	}
	if res.MetaDescription != "คำอธิบายสั้นๆ สำหรับ Google" {
		t.Errorf("expected MetaDescription %q, got %q", body["meta_description"], res.MetaDescription)
	}
}

func TestHandler_CreateArticle_BadRequest(t *testing.T) {
	t.Parallel()

	router, _ := setupTestRouter()

	// Missing title
	body := map[string]interface{}{
		"content": "เนื้อหาไม่มีชื่อ",
	}
	raw, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPost, "/api/articles", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 Bad Request, got %d", rec.Code)
	}
}

func TestHandler_GetArticle(t *testing.T) {
	t.Parallel()

	router, svc := setupTestRouter()

	created, err := svc.Create(t.Context(), CreateArticleInput{
		Title:   "Article To Fetch",
		Slug:    "fetch-me",
		Content: "Content for fetching",
		Status:  "published",
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	// 1. Fetch by ID
	req, _ := http.NewRequest(http.MethodGet, "/api/articles/"+created.ID, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	// 2. Fetch by Slug
	reqSlug, _ := http.NewRequest(http.MethodGet, "/api/articles/fetch-me", nil)
	recSlug := httptest.NewRecorder()
	router.ServeHTTP(recSlug, reqSlug)

	if recSlug.Code != http.StatusOK {
		t.Fatalf("expected status 200 for slug, got %d", recSlug.Code)
	}

	// 3. Not Found
	req404, _ := http.NewRequest(http.MethodGet, "/api/articles/does-not-exist", nil)
	rec404 := httptest.NewRecorder()
	router.ServeHTTP(rec404, req404)

	if rec404.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec404.Code)
	}
}

func TestHandler_UpdateArticle(t *testing.T) {
	t.Parallel()

	router, svc := setupTestRouter()

	created, _ := svc.Create(t.Context(), CreateArticleInput{
		Title:   "Before Update",
		Content: "Before Content",
	})

	updateBody := map[string]interface{}{
		"title":   "After Update",
		"content": "After Content",
	}
	raw, _ := json.Marshal(updateBody)

	req, _ := http.NewRequest(http.MethodPut, "/api/articles/"+created.ID, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var res Article
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Title != "After Update" {
		t.Errorf("expected title 'After Update', got %q", res.Title)
	}
}

func TestHandler_UpdateStatus(t *testing.T) {
	t.Parallel()

	router, svc := setupTestRouter()

	created, _ := svc.Create(t.Context(), CreateArticleInput{
		Title:   "Status Update Article",
		Content: "Article Content",
		Status:  "draft",
	})

	statusBody := map[string]interface{}{
		"status": "published",
	}
	raw, _ := json.Marshal(statusBody)

	req, _ := http.NewRequest(http.MethodPatch, "/api/articles/"+created.ID+"/status", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var res Article
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Status != StatusPublished {
		t.Errorf("expected status %q, got %q", StatusPublished, res.Status)
	}
}

func TestHandler_DeleteArticle(t *testing.T) {
	t.Parallel()

	router, svc := setupTestRouter()

	created, _ := svc.Create(t.Context(), CreateArticleInput{
		Title:   "To Delete Via API",
		Content: "Content...",
	})

	req, _ := http.NewRequest(http.MethodDelete, "/api/articles/"+created.ID, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	// Verify it's gone
	reqGet, _ := http.NewRequest(http.MethodGet, "/api/articles/"+created.ID, nil)
	recGet := httptest.NewRecorder()
	router.ServeHTTP(recGet, reqGet)

	if recGet.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 after deletion, got %d", recGet.Code)
	}
}

func TestHandler_ListArticles(t *testing.T) {
	t.Parallel()

	router, svc := setupTestRouter()

	_, _ = svc.Create(t.Context(), CreateArticleInput{
		Title: "Article 1", Content: "Content 1", Category: "ศิลปะ", Status: "published",
	})
	_, _ = svc.Create(t.Context(), CreateArticleInput{
		Title: "Article 2", Content: "Content 2", Category: "ปรัชญา", Status: "draft",
	})

	req, _ := http.NewRequest(http.MethodGet, "/api/admin/articles?search=Article&status=all&page=1&page_size=10", nil)
	req.Header.Set("X-User-Role", "Editor")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var res struct {
		Data []Article `json:"data"`
		Meta struct {
			Page       int   `json:"page"`
			PageSize   int   `json:"page_size"`
			TotalItems int64 `json:"total_items"`
			TotalPages int   `json:"total_pages"`
		} `json:"meta"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if len(res.Data) != 2 || res.Meta.TotalItems != 2 {
		t.Fatalf("expected 2 items, got %d (total: %d)", len(res.Data), res.Meta.TotalItems)
	}
}

func TestHandler_IncrementViews(t *testing.T) {
	t.Parallel()

	router, svc := setupTestRouter()

	created, _ := svc.Create(t.Context(), CreateArticleInput{
		Title:   "Views Test API",
		Content: "Content...",
	})

	req, _ := http.NewRequest(http.MethodPost, "/api/articles/"+created.ID+"/views", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

type stubArticleAuditRepo struct {
	logs []audit.AuditLog
}

func (s *stubArticleAuditRepo) Create(_ context.Context, entry *audit.AuditLog) error {
	s.logs = append(s.logs, *entry)
	return nil
}
func (s *stubArticleAuditRepo) List(_ context.Context, _ audit.ListFilter) ([]audit.AuditLog, int64, error) {
	return s.logs, int64(len(s.logs)), nil
}
func (s *stubArticleAuditRepo) GetOverviewCounts(_ context.Context) (*audit.GozDashboardOverview, error) {
	return &audit.GozDashboardOverview{}, nil
}

func TestHandler_RecordsAdminAuditLogs(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	repo := newArticleRepoStub()
	svc := NewService(repo)
	auditRepo := &stubArticleAuditRepo{}
	auditSvc := audit.NewService(auditRepo)
	handler := NewHandler(svc, auditSvc)

	authMW := func(c *gin.Context) {
		c.Set("user_id", "admin-1")
		c.Set("username", "editor1")
		c.Set("user_role", "editor")
		c.Next()
	}
	api := engine.Group("/api")
	RegisterRoutes(api, handler, authMW)

	body, _ := json.Marshal(map[string]any{
		"title":   "Audit Test Article",
		"content": "Content body",
		"status":  "draft",
	})
	req, _ := http.NewRequest(http.MethodPost, "/api/admin/articles", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(auditRepo.logs) != 1 || auditRepo.logs[0].EntityType != "article" || auditRepo.logs[0].Status != "approved" {
		t.Fatalf("unexpected audit logs: %#v", auditRepo.logs)
	}
}

func TestHandler_FootnotesLifecycle(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	repo := newArticleRepoStub()
	svc := NewService(repo)
	handler := NewHandler(svc)

	adminAuth := func(c *gin.Context) {
		c.Set("user_id", "admin-1")
		c.Set("username", "Admin")
		c.Set("user_role", "admin")
		c.Next()
	}

	api := engine.Group("/api")
	RegisterRoutes(api, handler, adminAuth)

	// 1. POST /api/admin/articles without footnotes -> defaults to []
	bodyDefault, _ := json.Marshal(map[string]interface{}{
		"title":   "Article Default Footnotes",
		"slug":    "default-footnotes",
		"content": "Body",
		"status":  "published",
	})
	req, _ := http.NewRequest(http.MethodPost, "/api/admin/articles", bytes.NewReader(bodyDefault))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var createDefaultRes struct {
		Data Article `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &createDefaultRes); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if createDefaultRes.Data.Footnotes == nil || len(createDefaultRes.Data.Footnotes) != 0 {
		t.Fatalf("expected default empty footnotes slice, got %#v", createDefaultRes.Data.Footnotes)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"footnotes":[]`)) {
		t.Fatalf("expected JSON to include \"footnotes\":[], got %s", rec.Body.String())
	}

	// 2. POST /api/admin/articles with footnotes
	bodyWithFootnotes, _ := json.Marshal(map[string]interface{}{
		"title":     "Article With Footnotes",
		"slug":      "with-footnotes",
		"content":   "Body with footnote",
		"status":    "published",
		"footnotes": []string{"เชิงอรรถ 1", "เชิงอรรถ 2"},
	})
	req2, _ := http.NewRequest(http.MethodPost, "/api/admin/articles", bytes.NewReader(bodyWithFootnotes))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	engine.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec2.Code, rec2.Body.String())
	}
	var createRes struct {
		Data Article `json:"data"`
	}
	_ = json.Unmarshal(rec2.Body.Bytes(), &createRes)
	if len(createRes.Data.Footnotes) != 2 || createRes.Data.Footnotes[0] != "เชิงอรรถ 1" {
		t.Fatalf("expected 2 footnotes, got %#v", createRes.Data.Footnotes)
	}

	// 3. GET /api/admin/articles/:id
	reqAdminGet, _ := http.NewRequest(http.MethodGet, "/api/admin/articles/"+createRes.Data.ID, nil)
	recAdminGet := httptest.NewRecorder()
	engine.ServeHTTP(recAdminGet, reqAdminGet)
	if recAdminGet.Code != http.StatusOK {
		t.Fatalf("expected 200 on admin get, got %d", recAdminGet.Code)
	}
	var adminGetRes struct {
		Data Article `json:"data"`
	}
	_ = json.Unmarshal(recAdminGet.Body.Bytes(), &adminGetRes)
	if len(adminGetRes.Data.Footnotes) != 2 {
		t.Fatalf("expected 2 footnotes on admin get, got %#v", adminGetRes.Data.Footnotes)
	}

	// 4. GET /api/articles/:slug
	reqSlugGet, _ := http.NewRequest(http.MethodGet, "/api/articles/with-footnotes", nil)
	recSlugGet := httptest.NewRecorder()
	engine.ServeHTTP(recSlugGet, reqSlugGet)
	if recSlugGet.Code != http.StatusOK {
		t.Fatalf("expected 200 on public slug get, got %d", recSlugGet.Code)
	}
	var slugGetRes Article
	_ = json.Unmarshal(recSlugGet.Body.Bytes(), &slugGetRes)
	if len(slugGetRes.Footnotes) != 2 || slugGetRes.Footnotes[1] != "เชิงอรรถ 2" {
		t.Fatalf("expected 2 footnotes on public slug get, got %#v", slugGetRes.Footnotes)
	}

	// 5. PUT /api/admin/articles/:id without footnotes -> preserves existing footnotes
	updateTitleOnly, _ := json.Marshal(map[string]interface{}{
		"title": "Updated Title Only",
	})
	reqPutPreserve, _ := http.NewRequest(http.MethodPut, "/api/admin/articles/"+createRes.Data.ID, bytes.NewReader(updateTitleOnly))
	reqPutPreserve.Header.Set("Content-Type", "application/json")
	recPutPreserve := httptest.NewRecorder()
	engine.ServeHTTP(recPutPreserve, reqPutPreserve)
	if recPutPreserve.Code != http.StatusOK {
		t.Fatalf("expected 200 on preserve update, got %d: %s", recPutPreserve.Code, recPutPreserve.Body.String())
	}
	var putPreserveRes struct {
		Data Article `json:"data"`
	}
	_ = json.Unmarshal(recPutPreserve.Body.Bytes(), &putPreserveRes)
	if len(putPreserveRes.Data.Footnotes) != 2 {
		t.Fatalf("expected footnotes to be preserved, got %#v", putPreserveRes.Data.Footnotes)
	}

	// 6. PUT /api/admin/articles/:id with updated footnotes
	updateFootnotes, _ := json.Marshal(map[string]interface{}{
		"footnotes": []string{"เชิงอรรถใหม่"},
	})
	reqPutUpdate, _ := http.NewRequest(http.MethodPut, "/api/admin/articles/"+createRes.Data.ID, bytes.NewReader(updateFootnotes))
	reqPutUpdate.Header.Set("Content-Type", "application/json")
	recPutUpdate := httptest.NewRecorder()
	engine.ServeHTTP(recPutUpdate, reqPutUpdate)
	if recPutUpdate.Code != http.StatusOK {
		t.Fatalf("expected 200 on footnotes update, got %d", recPutUpdate.Code)
	}
	var putUpdateRes struct {
		Data Article `json:"data"`
	}
	_ = json.Unmarshal(recPutUpdate.Body.Bytes(), &putUpdateRes)
	if len(putUpdateRes.Data.Footnotes) != 1 || putUpdateRes.Data.Footnotes[0] != "เชิงอรรถใหม่" {
		t.Fatalf("expected updated footnotes, got %#v", putUpdateRes.Data.Footnotes)
	}

	// 7. PUT /api/admin/articles/:id with empty footnotes -> clears to []
	clearFootnotes, _ := json.Marshal(map[string]interface{}{
		"footnotes": []string{},
	})
	reqPutClear, _ := http.NewRequest(http.MethodPut, "/api/admin/articles/"+createRes.Data.ID, bytes.NewReader(clearFootnotes))
	reqPutClear.Header.Set("Content-Type", "application/json")
	recPutClear := httptest.NewRecorder()
	engine.ServeHTTP(recPutClear, reqPutClear)
	if recPutClear.Code != http.StatusOK {
		t.Fatalf("expected 200 on clear footnotes, got %d", recPutClear.Code)
	}
	var putClearRes struct {
		Data Article `json:"data"`
	}
	_ = json.Unmarshal(recPutClear.Body.Bytes(), &putClearRes)
	if putClearRes.Data.Footnotes == nil || len(putClearRes.Data.Footnotes) != 0 {
		t.Fatalf("expected cleared empty footnotes, got %#v", putClearRes.Data.Footnotes)
	}
}

func TestHandler_ArticleBookmarks(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	repo := newArticleRepoStub()
	svc := NewService(repo)
	handler := NewHandler(svc)

	authMW := func(c *gin.Context) {
		uid := c.GetHeader("X-User-ID")
		if uid == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Set("user_id", uid)
		c.Set("username", "tester")
		c.Set("user_role", c.GetHeader("X-User-Role"))
		c.Next()
	}
	optMW := func(c *gin.Context) {
		if uid := c.GetHeader("X-User-ID"); uid != "" {
			c.Set("user_id", uid)
			c.Set("username", "tester")
			c.Set("user_role", c.GetHeader("X-User-Role"))
		}
		c.Next()
	}

	api := engine.Group("/api")
	RegisterRoutesWithOptions(api, handler, RouteOptions{
		RequireAuth:    authMW,
		OptionalAuth:   optMW,
		CMSMiddlewares: []gin.HandlerFunc{authMW},
	})

	// Create published article -> triggers audit log
	createBody, _ := json.Marshal(map[string]any{
		"title":   "Bookmarked Article",
		"content": "Content body",
		"status":  "published",
	})
	reqCreate, _ := http.NewRequest(http.MethodPost, "/api/admin/articles", bytes.NewReader(createBody))
	reqCreate.Header.Set("Content-Type", "application/json")
	reqCreate.Header.Set("X-User-ID", "admin-1")
	reqCreate.Header.Set("X-User-Role", "editor")
	recCreate := httptest.NewRecorder()
	engine.ServeHTTP(recCreate, reqCreate)
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("create expected 201, got %d: %s", recCreate.Code, recCreate.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(recCreate.Body.Bytes(), &created)

	// Draft article cannot be bookmarked
	draft, _ := svc.Create(context.Background(), CreateArticleInput{
		Title:   "Draft Article",
		Content: "Draft content",
		Status:  "draft",
	})

	// Bookmark published article
	reqBM, _ := http.NewRequest(http.MethodPost, "/api/articles/"+created.ID+"/bookmark", nil)
	reqBM.Header.Set("X-User-ID", "student-1")
	reqBM.Header.Set("X-User-Role", "member")
	recBM := httptest.NewRecorder()
	engine.ServeHTTP(recBM, reqBM)
	if recBM.Code != http.StatusOK {
		t.Fatalf("bookmark expected 200, got %d: %s", recBM.Code, recBM.Body.String())
	}

	// Bookmark draft article -> 404
	reqBMDraft, _ := http.NewRequest(http.MethodPost, "/api/articles/"+draft.ID+"/bookmark", nil)
	reqBMDraft.Header.Set("X-User-ID", "student-1")
	reqBMDraft.Header.Set("X-User-Role", "member")
	recBMDraft := httptest.NewRecorder()
	engine.ServeHTTP(recBMDraft, reqBMDraft)
	if recBMDraft.Code != http.StatusNotFound {
		t.Fatalf("bookmark draft expected 404, got %d", recBMDraft.Code)
	}

	// List bookmarks returns saved article with is_bookmarked=true
	reqList, _ := http.NewRequest(http.MethodGet, "/api/articles/bookmarks", nil)
	reqList.Header.Set("X-User-ID", "student-1")
	reqList.Header.Set("X-User-Role", "member")
	recList := httptest.NewRecorder()
	engine.ServeHTTP(recList, reqList)
	if recList.Code != http.StatusOK {
		t.Fatalf("list bookmarks expected 200, got %d", recList.Code)
	}
	var listRes struct {
		Data []Article `json:"data"`
	}
	_ = json.Unmarshal(recList.Body.Bytes(), &listRes)
	if len(listRes.Data) != 1 || listRes.Data[0].ID != created.ID || !listRes.Data[0].IsBookmarked {
		t.Fatalf("unexpected bookmarks: %#v", listRes.Data)
	}

	// GET /api/articles/:id includes is_bookmarked=true for student-1
	reqGet, _ := http.NewRequest(http.MethodGet, "/api/articles/"+created.ID, nil)
	reqGet.Header.Set("X-User-ID", "student-1")
	reqGet.Header.Set("X-User-Role", "member")
	recGet := httptest.NewRecorder()
	engine.ServeHTTP(recGet, reqGet)
	var got Article
	_ = json.Unmarshal(recGet.Body.Bytes(), &got)
	if !got.IsBookmarked {
		t.Fatalf("expected is_bookmarked=true on GET /articles/:id")
	}

	// Remove bookmark
	reqDel, _ := http.NewRequest(http.MethodDelete, "/api/articles/"+created.ID+"/bookmark", nil)
	reqDel.Header.Set("X-User-ID", "student-1")
	reqDel.Header.Set("X-User-Role", "member")
	recDel := httptest.NewRecorder()
	engine.ServeHTTP(recDel, reqDel)
	if recDel.Code != http.StatusOK {
		t.Fatalf("remove bookmark expected 200, got %d", recDel.Code)
	}
}
