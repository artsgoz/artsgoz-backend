package app_test

import (
	"github.com/artsgoz/artsgoz-backend/internal/app"
	"github.com/artsgoz/artsgoz-backend/internal/platform/config"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnifiedRoutesAndAuthentication(t *testing.T) {
	engine := server.New(gin.TestMode, "http://localhost:4300")
	app.RegisterRoutes(engine, nil, nil, config.Config{})
	routes := map[string]bool{}
	for _, route := range engine.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	for _, prefix := range []string{"/api", "/api/v1"} {
		for _, route := range []struct{ method, path string }{
			{"POST", "/auth/firebase"}, {"GET", "/articles"}, {"GET", "/articles/bookmarks"}, {"GET", "/articles/:id"}, {"POST", "/articles/:id/bookmark"}, {"DELETE", "/articles/:id/bookmark"}, {"POST", "/articles/:id/views"},
			{"POST", "/contacts"}, {"GET", "/faqs"}, {"GET", "/admin/faqs"}, {"PUT", "/admin/faqs/:id"}, {"DELETE", "/admin/faqs/:id"},
			{"GET", "/admin/contacts"}, {"GET", "/admin/contacts/:id"}, {"PUT", "/admin/contacts/:id"}, {"PATCH", "/admin/contacts/:id/status"}, {"DELETE", "/admin/contacts/:id"},
			{"GET", "/departments"}, {"GET", "/professors"}, {"GET", "/professors/filters"}, {"GET", "/professors/:id"},
			{"POST", "/admin/professors"}, {"GET", "/admin/professors/:id"}, {"PUT", "/admin/professors/:id"}, {"DELETE", "/admin/professors/:id"},
			{"GET", "/curricula"}, {"GET", "/curricula/:id"},
			{"POST", "/admin/curricula"}, {"PUT", "/admin/curricula/:id"}, {"POST", "/admin/curricula/:id/sections"}, {"POST", "/admin/courses"},
			{"GET", "/credit-tracking/profile"}, {"PUT", "/credit-tracking/profile"}, {"GET", "/credit-tracking/subjects"},
			{"PUT", "/credit-tracking/subjects/:courseId"}, {"POST", "/credit-tracking/subjects/custom"}, {"DELETE", "/credit-tracking/subjects/custom/:courseId"},
			{"GET", "/me"}, {"GET", "/user/pdpa"}, {"POST", "/user/pdpa"},
			{"GET", "/internships"}, {"GET", "/internships/:id"}, {"GET", "/internships/bookmarks"},
			{"POST", "/internships/:id/bookmark"}, {"DELETE", "/internships/:id/bookmark"},
			{"GET", "/admin/internships"}, {"GET", "/admin/internships/:id"}, {"POST", "/admin/internships"}, {"PUT", "/admin/internships/:id"}, {"DELETE", "/admin/internships/:id"},
			{"GET", "/reviews"}, {"GET", "/reviews/me"}, {"GET", "/reviews/bookmarks"}, {"POST", "/reviews"}, {"POST", "/reviews/:id/bookmark"}, {"DELETE", "/reviews/:id/bookmark"}, {"GET", "/admin/reviews"}, {"PUT", "/admin/reviews/:id/approve"}, {"PUT", "/admin/reviews/:id/reject"}, {"PUT", "/admin/reviews/:id/hide"}, {"DELETE", "/admin/reviews/:id"},
			{"GET", "/documents"}, {"GET", "/documents/:id"}, {"GET", "/documents/bookmarks"}, {"POST", "/documents/:id/bookmark"}, {"DELETE", "/documents/:id/bookmark"},
			{"GET", "/admin/documents"}, {"GET", "/admin/documents/:id"}, {"POST", "/admin/documents"}, {"PUT", "/admin/documents/:id"}, {"DELETE", "/admin/documents/:id"},
			{"GET", "/clubs"}, {"GET", "/clubs/:id"},
			{"GET", "/admin/clubs"}, {"GET", "/admin/clubs/:id"}, {"POST", "/admin/clubs"}, {"PUT", "/admin/clubs/:id"}, {"DELETE", "/admin/clubs/:id"},
			{"GET", "/admin/audit-logs"}, {"GET", "/admin/audit-logs/export"}, {"GET", "/admin/goz-overview"}, {"GET", "/admin/goz-overview/export"},
			{"GET", "/banners"}, {"GET", "/admin/banners"}, {"POST", "/admin/banners"}, {"PUT", "/admin/banners/:id"}, {"DELETE", "/admin/banners/:id"},
			{"GET", "/events"}, {"GET", "/admin/events"}, {"POST", "/admin/events"}, {"PUT", "/admin/events/:id"}, {"DELETE", "/admin/events/:id"}, {"POST", "/admin/events/sync-google"},
			{"GET", "/about"}, {"GET", "/admin/about"}, {"PUT", "/admin/about"},
			{"GET", "/admin/comments"}, {"PATCH", "/admin/comments/:id"}, {"GET", "/admin/tags"},
			{"POST", "/admin/media/upload"}, {"GET", "/admin/dashboard/stats"}, {"GET", "/admin/users"},
		} {
			if !routes[route.method+" "+prefix+route.path] {
				t.Errorf("missing %s %s%s", route.method, prefix, route.path)
			}
		}
		for _, path := range []string{
			"/admin/users", "/admin/articles", "/admin/contacts", "/admin/faqs",
			"/admin/professors", "/admin/internships", "/admin/reviews", "/admin/dashboard/stats",
			"/admin/documents", "/admin/clubs", "/admin/audit-logs", "/admin/goz-overview",
			"/admin/banners", "/admin/events", "/admin/about",
			"/dashboard/overview", "/dashboard/traffic", "/dashboard/categories", "/dashboard/export",
			"/activities",
			"/user/pdpa", "/credit-tracking/profile", "/credit-tracking/subjects", "/internships/bookmarks", "/documents/bookmarks", "/articles/bookmarks", "/reviews/me", "/reviews/bookmarks",
		} {
			request := httptest.NewRequest(http.MethodGet, prefix+path, nil)
			request.Header.Set("X-User-Role", "editor")
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			if response.Code != http.StatusUnauthorized {
				t.Errorf("unauthenticated %s: %d", path, response.Code)
			}
		}
		for _, tc := range []struct{ method, path string }{
			{http.MethodDelete, "/comments/123"},
			{http.MethodPost, "/dashboard/traffic/record"},
			{http.MethodPost, "/activities"},
			{http.MethodPost, "/admin/media/upload"},
			{http.MethodPost, "/upload/image"},
		} {
			request := httptest.NewRequest(tc.method, prefix+tc.path, nil)
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			if response.Code != http.StatusUnauthorized {
				t.Errorf("unauthenticated %s %s: %d", tc.method, prefix+tc.path, response.Code)
			}
		}
	}
	request := httptest.NewRequest(http.MethodOptions, "/api/auth/firebase", nil)
	request.Header.Set("Origin", "http://localhost:4300")
	request.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)
	if response.Code != 204 || response.Header().Get("Access-Control-Allow-Origin") != "http://localhost:4300" {
		t.Fatalf("CORS failed: %d", response.Code)
	}
}
