package handlers

import (
	"database/sql"

	"go-rest-api/internal/models"
	"go-rest-api/internal/repository"
	"go-rest-api/internal/response"
	"go-rest-api/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService service.AuthService
	jwtSecret   string
}

func NewAuthHandler(db interface{}, jwtSecret string) *AuthHandler {
	var userRepo repository.UserRepository

	switch v := db.(type) {
	case *sql.DB:
		userRepo = repository.NewUserRepository(v)
	default:
		panic("Unsupported database type")
	}

	authService := service.NewAuthService(userRepo, jwtSecret)
	return &AuthHandler{
		authService: authService,
		jwtSecret:   jwtSecret,
	}
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	}

	if err := h.authService.Register(user); err != nil {
		// Check for duplicate email/username
		if err.Error() == "user already exists" || err.Error() == "duplicate entry" {
			response.Error(c, response.ErrUserAlreadyExists, err)
			return
		}
		response.Error(c, response.ErrUserCreateFailed, err)
		return
	}

	response.Created(c, "User registered successfully", gin.H{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	token, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		response.Error(c, response.ErrInvalidCredentials, err)
		return
	}

	response.Success(c, "Login successful", gin.H{
		"token": token,
		"type":  "Bearer",
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// In a real application, you might want to blacklist the token
	response.Success(c, "Logout successful", nil)
}
