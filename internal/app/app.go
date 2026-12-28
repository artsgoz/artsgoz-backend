package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	gcs "cloud.google.com/go/storage"
	"github.com/artsgoz/artsgoz-backend/internal/academic"
	"github.com/artsgoz/artsgoz-backend/internal/activity"
	"github.com/artsgoz/artsgoz-backend/internal/article"
	"github.com/artsgoz/artsgoz-backend/internal/audit"
	"github.com/artsgoz/artsgoz-backend/internal/auth"
	"github.com/artsgoz/artsgoz-backend/internal/club"
	"github.com/artsgoz/artsgoz-backend/internal/cms"
	"github.com/artsgoz/artsgoz-backend/internal/comment"
	"github.com/artsgoz/artsgoz-backend/internal/community"
	"github.com/artsgoz/artsgoz-backend/internal/dashboard"
	"github.com/artsgoz/artsgoz-backend/internal/document"
	"github.com/artsgoz/artsgoz-backend/internal/internship"
	"github.com/artsgoz/artsgoz-backend/internal/media"
	"github.com/artsgoz/artsgoz-backend/internal/platform/config"
	"github.com/artsgoz/artsgoz-backend/internal/platform/postgres"
	"github.com/artsgoz/artsgoz-backend/internal/professor"
	"github.com/artsgoz/artsgoz-backend/internal/server"
	"github.com/artsgoz/artsgoz-backend/internal/user"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	firebaseClient, err := auth.InitFirebase(cfg.FirebaseCredentials, cfg.FirebaseProjectID)
	if err != nil {
		return err
	}

	startupCtx, cancel := context.WithTimeout(ctx, cfg.StartupTimeout)
	defer cancel()

	databaseConfig := postgres.Config{
		Host: cfg.DBHost, Port: cfg.DBPort, User: cfg.DBUser,
		Password: cfg.DBPassword, Database: cfg.DBName, SSLMode: cfg.DBSSLMode,
		MaxOpenConns: cfg.DBMaxOpenConns,
	}
	database, err := postgres.New(startupCtx, databaseConfig)
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}()

	storage, closeStorage, err := newStorageProvider(ctx, cfg)
	if err != nil {
		return err
	}
	defer closeStorage()

	engine := server.New(cfg.GinMode, cfg.CORSAllowedOrigins...)
	if cfg.StorageBucket == "" {
		if err := os.MkdirAll(filepath.Join(cfg.UploadDir, "avatars"), 0755); err != nil {
			return err
		}
		engine.Static("/uploads", cfg.UploadDir)
	}

	RegisterRoutesWithStorage(engine, database.DB, firebaseClient, cfg, storage)

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}
	listenErr := make(chan error, 1)
	go func() {
		log.Printf("http server listening on %s", httpServer.Addr)
		listenErr <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-listenErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		log.Print("shutting down http server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return err
		}
		err := <-listenErr
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

func newStorageProvider(ctx context.Context, cfg config.Config) (media.StorageProvider, func(), error) {
	if cfg.StorageBucket == "" {
		return media.NewLocalStorageProvider(cfg.UploadDir, cfg.UploadBaseURL), func() {}, nil
	}
	client, err := gcs.NewClient(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("create cloud storage client: %w", err)
	}
	closeClient := func() {
		if err := client.Close(); err != nil {
			log.Printf("close cloud storage client: %v", err)
		}
	}
	return media.NewGCSStorageProvider(client, cfg.StorageBucket), closeClient, nil
}

// RegisterRoutes is shared by both entrypoints and can be checked without starting a database.
// It stores uploads on local disk; use RegisterRoutesWithStorage to choose a provider.
func RegisterRoutes(engine *gin.Engine, db *gorm.DB, firebaseClient auth.FirebaseClient, cfg config.Config) {
	RegisterRoutesWithStorage(engine, db, firebaseClient, cfg, media.NewLocalStorageProvider(cfg.UploadDir, cfg.UploadBaseURL))
}

func RegisterRoutesWithStorage(engine *gin.Engine, db *gorm.DB, firebaseClient auth.FirebaseClient, cfg config.Config, storage media.StorageProvider) {
	server.RegisterReadiness(engine, func(ctx context.Context) error {
		if db == nil {
			return errors.New("database is not configured")
		}
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		return sqlDB.PingContext(ctx)
	})
	userRepo := user.NewGormRepository(db)
	authService := auth.NewService(userRepo, firebaseClient)
	requireAuth := auth.Middleware(authService)
	optionalAuth := auth.OptionalMiddleware(authService)
	auditService := audit.NewService(audit.NewGormRepository(db))
	auditHandler := audit.NewHandler(auditService)
	userHandler := user.NewAdminHandler(user.NewAdminService(userRepo), storage).SetAuditService(auditService)
	activityService := activity.NewService(activity.NewGormRepository(db))
	activityHandler := activity.NewHandler(activityService)
	commentRepository := comment.NewGormRepository(db)
	commentHandler := comment.NewHandler(comment.NewService(commentRepository, activityService), auditService)
	dashboardHandler := dashboard.NewHandler(dashboard.NewService(dashboard.NewGormRepository(db), commentRepository, activityService))
	articleHandler := article.NewHandler(article.NewService(article.NewGormRepository(db)), auditService)
	professorHandler := professor.NewHandler(professor.NewService(professor.NewGormRepository(db)), auditService)
	academicHandler := academic.NewHandler(academic.NewService(academic.NewGormRepository(db)), auditService)
	documentHandler := document.NewHandler(document.NewService(document.NewGormRepository(db)), auditService)
	clubHandler := club.NewHandler(club.NewService(club.NewGormRepository(db)), auditService)
	cmsHandler := cms.NewHandler(cms.NewService(cms.NewGormRepository(db)), auditService)
	internshipHandler := internship.NewHandler(internship.NewService(internship.NewGormRepository(db)), auditService)
	communityHandler := community.NewHandler(community.NewService(community.NewGormRepository(db)), db, auditService)
	contactRateLimit := server.RateLimit(5, 10*time.Minute)
	reviewRateLimit := server.RateLimit(5, 10*time.Minute)
	commentRateLimit := server.RateLimit(10, 10*time.Minute)
	adminRoles := server.RequireRoles(server.RoleEditor, server.RoleStaff, server.RoleSuperAdmin, server.RoleAdmin)
	cmsRoles := server.RequireRoles(server.RoleWriter, server.RoleStaff, server.RoleEditor, server.RoleSuperAdmin, server.RoleAdmin)
	mediaHandler := media.NewHandler(media.NewService(storage))
	for _, prefix := range []string{"/api", "/api/v1"} {
		api := engine.Group(prefix)
		auth.Register(api, authService)
		user.RegisterRoutes(api, userHandler, requireAuth)
		article.RegisterRoutesWithOptions(api, articleHandler, article.RouteOptions{
			RequireAuth:    requireAuth,
			OptionalAuth:   optionalAuth,
			CMSMiddlewares: []gin.HandlerFunc{requireAuth, cmsRoles},
		})
		media.RegisterRoutes(api.Group("", requireAuth, cmsRoles), mediaHandler)
		activity.RegisterRoutes(api.Group("", requireAuth, adminRoles), activityHandler)
		comment.RegisterRoutes(api, commentHandler, comment.RouteOptions{
			AdminMiddlewares: []gin.HandlerFunc{requireAuth, adminRoles},
			CreateRateLimit:  commentRateLimit,
		})
		dashboard.RegisterRoutes(api.Group("", requireAuth, adminRoles), dashboardHandler, false)
		admin := api.Group("/admin", requireAuth, adminRoles)
		dashboard.RegisterAdminRoutes(admin, dashboardHandler)
		audit.RegisterAdminRoutes(admin, auditHandler)
		community.RegisterRoutes(api, communityHandler, requireAuth, community.RouteOptions{
			OptionalAuth:     optionalAuth,
			AdminMiddlewares: []gin.HandlerFunc{requireAuth, adminRoles},
			ContactRateLimit: contactRateLimit,
		})
		professor.RegisterRoutes(api, professorHandler, requireAuth, adminRoles)
		academic.RegisterRoutes(api, academicHandler, requireAuth, adminRoles)
		internship.RegisterRoutes(api, internshipHandler, requireAuth, internship.RouteOptions{
			OptionalAuth:     optionalAuth,
			AdminMiddlewares: []gin.HandlerFunc{requireAuth, adminRoles},
			ReviewRateLimit:  reviewRateLimit,
		})
		document.RegisterRoutes(api, documentHandler, requireAuth, document.RouteOptions{
			OptionalAuth:     optionalAuth,
			AdminMiddlewares: []gin.HandlerFunc{requireAuth, adminRoles},
		})
		club.RegisterRoutes(api, clubHandler, requireAuth, club.RouteOptions{
			AdminMiddlewares: []gin.HandlerFunc{requireAuth, adminRoles},
		})
		cms.RegisterRoutes(api, cmsHandler, requireAuth, cms.RouteOptions{
			AdminMiddlewares: []gin.HandlerFunc{requireAuth, adminRoles},
		})
	}
}
