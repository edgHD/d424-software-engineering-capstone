package handlers

import (
	"neolibreread/models"
	"neolibreread/services"
	"neolibreread/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UserHandler manages user profile operations
type UserHandler struct {
	userService    *services.UserService
	responseHelper *utils.ResponseHelper
	passwordHasher *utils.PasswordHasher
}

// NewUserHandler creates user handler with dependencies
func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{
		userService:    userService,
		responseHelper: utils.NewResponseHelper(),
		passwordHasher: utils.NewPasswordHasher(),
	}
}

// GetProfile retrieves current user profile information
func (h *UserHandler) GetProfile(c *gin.Context) {
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("Authentication required"))
		return
	}

	user, err := h.userService.GetByUsername(username.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, h.responseHelper.ErrorResponse("User not found"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(
		user.ToResponse(),
		"Profile retrieved successfully",
	))
}

// DeleteAccount deletes the current user's account and all their resources
func (h *UserHandler) DeleteAccount(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("Authentication required"))
		return
	}

	// Delete user (will cascade to resources due to foreign key constraint)
	if err := h.userService.Delete(userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to delete account"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(
		nil,
		"Account deleted successfully",
	))
}

// ChangePassword changes the current user's password
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("Authentication required"))
		return
	}

	var req struct {
		CurrentPassword string `json:"currentPassword" binding:"required"`
		NewPassword     string `json:"newPassword" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid request data"))
		return
	}

	// Get current user to verify current password
	user, err := h.userService.GetByID(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, h.responseHelper.ErrorResponse("User not found"))
		return
	}

	userEntity, ok := user.(*models.User)
	if !ok {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Invalid user data"))
		return
	}

	// Verify current password
	isValid, err := h.passwordHasher.Verify(req.CurrentPassword, userEntity.PasswordHash)
	if err != nil || !isValid {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("Current password is incorrect"))
		return
	}

	// Hash new password
	hashedPassword, err := h.passwordHasher.Hash(req.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to process new password"))
		return
	}

	// Update password
	if err := h.userService.ChangePassword(userID.(string), hashedPassword); err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to change password"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(
		nil,
		"Password changed successfully",
	))
}
