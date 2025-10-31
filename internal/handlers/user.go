package handlers

import (
	"database/sql"
	"strconv"

	"go-rest-api/internal/repository"
	"go-rest-api/internal/response"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userRepo repository.UserRepository
}

func NewUserHandler(db interface{}) *UserHandler {
	var userRepo repository.UserRepository

	switch v := db.(type) {
	case *sql.DB:
		userRepo = repository.NewUserRepository(v)
	default:
		panic("Unsupported database type")
	}

	return &UserHandler{
		userRepo: userRepo,
	}
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.Unauthorized(c, nil)
		return
	}

	user, err := h.userRepo.FindByID(userID.(uint))
	if err != nil {
		response.Error(c, response.ErrUserNotFound, err)
		return
	}

	response.Success(c, "Profile retrieved successfully", gin.H{
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"role":     user.Role.Name,
		},
	})
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users, err := h.userRepo.FindAll()
	if err != nil {
		response.Error(c, response.ErrDBQuery, err)
		return
	}

	var userResponses []gin.H
	for _, user := range users {
		userResponses = append(userResponses, gin.H{
			"id":         user.ID,
			"username":   user.Username,
			"email":      user.Email,
			"role":       user.Role.Name,
			"created_at": user.CreatedAt,
		})
	}

	response.Success(c, "Users retrieved successfully", gin.H{
		"users": userResponses,
	})
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, response.ErrInvalidUserID, err)
		return
	}

	var updateData struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		RoleID   uint   `json:"role_id"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		response.ValidationError(c, err)
		return
	}

	user, err := h.userRepo.FindByID(uint(id))
	if err != nil {
		response.Error(c, response.ErrUserNotFound, err)
		return
	}

	if updateData.Username != "" {
		user.Username = updateData.Username
	}
	if updateData.Email != "" {
		user.Email = updateData.Email
	}
	if updateData.RoleID != 0 {
		user.RoleID = updateData.RoleID
	}

	if err := h.userRepo.Update(user); err != nil {
		response.Error(c, response.ErrUserUpdateFailed, err)
		return
	}

	response.Success(c, "User updated successfully", nil)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, response.ErrInvalidUserID, err)
		return
	}

	if err := h.userRepo.Delete(uint(id)); err != nil {
		response.Error(c, response.ErrUserDeleteFailed, err)
		return
	}

	response.Success(c, "User deleted successfully", nil)
}
