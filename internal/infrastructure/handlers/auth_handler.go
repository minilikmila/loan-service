package handlers

import (
	"loan-service/internal/application/services"
	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/state"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication HTTP requests
type AuthHandler struct {
	authService *services.AuthService
	logger      state.Logger
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *services.AuthService, logger state.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// Login handles user login requests
func (ah *AuthHandler) Login(c *gin.Context) {
	var request entities.LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	ah.logger.Info("Attempting login", "username", request.Username)

	response, err := ah.authService.Login(request)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Seed Admin handles seeding the admin user
func (ah *AuthHandler) SeedAdmin(c *gin.Context) {
	// For simplicity, prefer hardcode the admin credentials here
	ah.logger.Info("Seeding admin user")
	adminUsername := "admin"
	adminPassword := "admin123"
	email := "admin@gmail.com"

	user, err := ah.authService.SeedAdmin(adminUsername, adminPassword, email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to seed admin user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Admin user seeded successfully",
		"user":    user,
	})
}

// create a new user
func (ah *AuthHandler) CreateUser(c *gin.Context) {
	var user entities.CreateUserRequest
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	ah.logger.Info("Attempting to create user", "username", user.Username)

	if err := ah.authService.CreateUser(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}
	freshUser, err := ah.authService.GetUserByUsername(user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch created user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully", "user": freshUser})
}

func (ah *AuthHandler) Logout(c *gin.Context) {
	// Logout logic can be implemented here
	c.JSON(http.StatusOK, gin.H{"message": "Logout successful"})
}

// // RefreshToken handles token refresh requests
// func (h *AuthHandler) RefreshToken(c *gin.Context) {
// 	var request entities.RefreshTokenRequest

// 	if err := c.ShouldBindJSON(&request); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error":   "Invalid request body",
// 			"message": err.Error(),
// 		})
// 		return
// 	}

// 	response, err := h.authService.RefreshToken(c.Request.Context(), request)
// 	if err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{
// 			"error":   "Token refresh failed",
// 			"message": err.Error(),
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"success": true,
// 		"data":    response,
// 	})
// }
