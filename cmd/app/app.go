package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/itsramaa/sihuni-go-auth/config"
	"github.com/itsramaa/sihuni-go-auth/internal/middlewares"
	"github.com/itsramaa/sihuni-go-auth/pkg/db"
	"github.com/itsramaa/sihuni-go-auth/pkg/logger"
	"github.com/itsramaa/sihuni-go-auth/pkg/supabase"
	"gorm.io/gorm"
)

type AppDeps struct {
	SupabaseStorage *supabase.SupabaseStorage
	DB              *gorm.DB
	Router          *gin.Engine
	Logger          *logger.Logger
	Middleware      *middlewares.Registry
}

func SetupAppDeps(logger *logger.Logger) (AppDeps, error) {
	dbConn, err := db.NewDBConnection(db.DBConfig{
		DSN:             config.PgURL,
		QueryFields:     config.QueryFields,
		CreateBatchSize: config.CreateBatchSize,
		MaxIdleConns:    config.MaxIdleConns,
		MaxOpenConns:    config.MaxOpenConns,
		ConnMaxLifetime: config.ConnMaxLifetime,
	})
	if err != nil {
		return AppDeps{}, fmt.Errorf("failed to setup database: %v", err)
	}

	router := SetupRouter()

	middlewareRegistry := middlewares.NewRegistry(middlewares.Deps{
		JWTSecret:    config.JWTSecret,
		MaxRateLimit: config.MaxRateLimit,
		Logger:       logger,
	})

	supabaseStorage, err := supabase.NewSupabaseStorage(supabase.StorageConfig{
		ProjectID:           config.SupabaseProjectID,
		JwtApiSecret:        config.SupabaseApiSecret,
		BucketID:            config.SupabaseBucketID,
		DefaultFolder:       config.SupabaseDefaultFolder,
		MaxFileSize:         config.SupabaseMaxFileSize,
		AllowedFileTypes:    config.SupabaseAllowedFileTypes,
		DefaultCacheControl: config.SupabaseDefaultCacheControl,
	})
	if err != nil {
		return AppDeps{}, fmt.Errorf("failed to setup supabase storage: %v", err)
	}

	return AppDeps{
		DB:              dbConn,
		Router:          router,
		Middleware:      middlewareRegistry,
		Logger:          logger,
		SupabaseStorage: supabaseStorage,
	}, nil
}

// CreateHTTPServer creates and configures the HTTP server
func CreateHTTPServer(routes *gin.Engine) *http.Server {
	return &http.Server{
		Addr:         fmt.Sprintf(":%d", config.AppPort),
		Handler:      routes,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
}

// startServer handles the server startup process
func StartServer(server *http.Server, log *logger.Logger) {
	log.Info("Starting server",
		"port", config.AppPort,
	)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error("Server startup failed", "error", err)
		os.Exit(1)
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		time.Duration(15)*time.Second,
	)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("Server shutdown failed", "error", err)
	}

	log.Info("Server exited")
}
