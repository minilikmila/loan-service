package routing

import (
	"loan-service/internal/domain/entities"
	"loan-service/internal/glue/middleware"
	"loan-service/internal/infrastructure/handlers"

	"github.com/gin-gonic/gin"
)

const (
	// APIBasePath is the base path for all API endpoints
	APIBasePath = "/api/v1"
	// HealthPath is the health check endpoint
	HealthPath = "/health"
	// AuthPath is the authentication endpoints base path
	AuthPath = "/auth"
	// UsersPath is the users endpoints base path
	UsersPath = "/users"
	// CustomersPath is the customers endpoints base path
	CustomersPath = "/customers"
)

// SetupRouter sets up the HTTP router with all routes
func SetupRouter(
	router *gin.Engine,
	authHandler *handlers.AuthHandler,
	customerHandler *handlers.CustomerHandler,
	authMiddleware *middleware.AuthMiddleware,
	rateLimitMiddleware *middleware.RateLimitMiddleware,
) *gin.Engine {

	router.Use(middleware.CorsMiddleware())

	// API v1 group
	v1 := router.Group(APIBasePath)

	// Public routes (no authentication required)
	public := v1.Group("")
	{
		// Health check
		public.GET(HealthPath, func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "ok",
				"message": "Service is running",
			})
		})

		// Authentication routes
		auth := public.Group(AuthPath)
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/seed-admin", authHandler.SeedAdmin)
		}
	}

	// Protected routes (authentication required)
	protected := v1.Group("")
	protected.Use(rateLimitMiddleware.RateLimit())
	protected.Use(authMiddleware.AuthRequired())

	// User management routes (admin only)
	userRoutes := protected.Group(UsersPath)
	{
		userRoutes.POST("/create", authHandler.CreateUser, authMiddleware.RoleRequired([]string{entities.RoleAdmin}))
	}

	// Customer routes (require uploader or admin role)
	customerRoutes := protected.Group(CustomersPath)
	customerRoutes.Use(authMiddleware.RoleRequired([]string{entities.RoleAdmin, entities.RoleUploader}))
	{
		customerRoutes.POST("/validate", customerHandler.ProcessValidation)
		customerRoutes.POST("/ratings", customerHandler.CalculateRatings)
		customerRoutes.GET("/ratings/:customerId", customerHandler.GetCustomerRating)
		customerRoutes.GET("/validation/:batchId", customerHandler.GetValidationResults)
	}

	return router
}
