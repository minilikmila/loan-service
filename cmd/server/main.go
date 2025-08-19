package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	appServices "loan-service/internal/application/services"
	domainServices "loan-service/internal/domain/services"
	"loan-service/internal/glue/middleware"
	"loan-service/internal/glue/routing"

	"loan-service/internal/infrastructure/adapters"
	"loan-service/internal/infrastructure/config"
	"loan-service/internal/infrastructure/database/postgres"
	"loan-service/internal/infrastructure/handlers"
	"loan-service/internal/infrastructure/jwt"
	"loan-service/internal/infrastructure/logger"
)

const (
	shutdownTimeout = 30 * time.Second
	defaultPort     = "8080"
	defaultHost     = "localhost"
)

func main() {
	// Load configuration using centralized config loader
	appConfig, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	zapLogger, err := logger.NewLogger(&appConfig.Logging)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer zapLogger.Sync()

	// Create a logger adapter that implements state.Logger
	appLogger := logger.NewLoggerAdapter(zapLogger.Logger)

	appLogger.Info("Starting Salary Advance Loan Service")

	// Initialize database
	db, err := postgres.NewConnection(&appConfig.Database)
	if err != nil {
		appLogger.Error("Failed to connect to database", "error", err.Error())
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize JWT manager
	jwtManager := jwt.NewJWTManager(appConfig.JWT.Secret, appConfig.JWT.Expiry)

	// Initialize repositories (adapters)
	customerRepo := adapters.NewCustomerRepositoryAdapter(db.DB)
	authRepo := adapters.NewAuthRepositoryAdapter(db.DB)
	fileService := adapters.NewFileServiceAdapter()

	// Initialize domain services
	validationService := domainServices.NewValidationService()
	ratingService := domainServices.NewRatingService()

	// Initialize application services
	customerService := appServices.NewCustomerService(customerRepo, fileService, validationService, ratingService)
	authService := appServices.NewAuthService(authRepo, jwtManager, appLogger)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, appLogger)
	customerHandler := handlers.NewCustomerHandler(customerService, appLogger)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtManager)
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(appConfig.RateLimit.Requests, appConfig.RateLimit.Window)

	router := gin.Default()

	// Setup router
	routing.SetupRouter(router, authHandler, customerHandler, authMiddleware, rateLimitMiddleware)

	// Create HTTP server
	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", appConfig.Server.Host, appConfig.Server.Port),
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		appLogger.Info("Starting HTTP server", "address", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Error("Failed to start server", "error", err.Error())
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		appLogger.Error("Server forced to shutdown", "error", err.Error())
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	appLogger.Info("Server exited")
}
