package routing

import (
	"loan-service/internal/domain/entities"
	"loan-service/internal/glue/middleware"
	"loan-service/internal/infrastructure/handlers"

	"github.com/gin-gonic/gin"
)

// setupRouter sets up the HTTP router with all routes
func SetupRouter(router *gin.Engine, authHandler *handlers.AuthHandler, customerHandler *handlers.CustomerHandler, authMiddleware *middleware.AuthMiddleware, rateLimitMiddleware *middleware.RateLimitMiddleware) *gin.Engine {

	router.Use(middleware.CorsMiddleware())
	// API v1 group
	v1 := router.Group("/api/v1")

	// Public routes (no authentication required)
	public := v1.Group("")
	{
		// Health check
		public.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "ok",
				"message": "Service is running",
			})
		})

		// Authentication routes
		auth := public.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			// auth.POST("/refresh", authHandler.RefreshToken)

			auth.POST("/seed-admin", authHandler.SeedAdmin)
		}
	}

	// Protected routes (authentication required)
	protected := v1.Group("")
	protected.Use(rateLimitMiddleware.RateLimit())
	protected.Use(authMiddleware.AuthRequired())
	userRoutes := protected.Group("/users")
	{
		userRoutes.POST("/create", authHandler.CreateUser, authMiddleware.RoleRequired([]string{entities.RoleAdmin}))
	}
	// Logout (requires authentication)
	// protected.POST("/auth/logout", authHandler.Logout)

	// Customer routes (require uploader or admin role)
	customerRoutes := protected.Group("/customers")
	customerRoutes.Use(authMiddleware.RoleRequired([]string{entities.RoleAdmin, entities.RoleUploader}))
	{
		customerRoutes.POST("/validate", customerHandler.ProcessValidation)
		customerRoutes.POST("/ratings", customerHandler.CalculateRatings)
		customerRoutes.GET("/ratings/:customerId", customerHandler.GetCustomerRating)
		customerRoutes.GET("/validation/:batchId", customerHandler.GetValidationResults)
	}

	return router
}
