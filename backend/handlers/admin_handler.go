package handlers

import (
	"fmt"
	"neolibreread/models"
	"neolibreread/services"
	"neolibreread/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AdminHandler manages administrative operations
type AdminHandler struct {
	userService     *services.UserService
	resourceService *services.ResourceService
	responseHelper  *utils.ResponseHelper
}

// NewAdminHandler creates admin handler with dependencies
func NewAdminHandler(userService *services.UserService, resourceService *services.ResourceService) *AdminHandler {
	return &AdminHandler{
		userService:     userService,
		resourceService: resourceService,
		responseHelper:  utils.NewResponseHelper(),
	}
}

// GetAllUsers retrieves all system users (admin access)
func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	users, err := h.userService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to fetch users"))
		return
	}

	// Convert to response format
	var userResponses []*models.UserResponse
	for _, user := range users {
		userResponses = append(userResponses, user.ToResponse())
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(userResponses, "Users retrieved successfully"))
}

// UpdateUserRole modifies user role permissions (admin only)
func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	userID := c.Param("id")

	var req struct {
		Role models.UserRole `json:"role" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid request data"))
		return
	}

	// Update user role
	if err := h.userService.UpdateRole(userID, req.Role); err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to update user role"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(nil, "User role updated successfully"))
}

// DeleteUser deletes a user and all their resources (admin only)
func (h *AdminHandler) DeleteUser(c *gin.Context) {
	userID := c.Param("id")

	// Delete user (will cascade to resources due to foreign key constraint)
	if err := h.userService.Delete(userID); err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to delete user"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(nil, "User deleted successfully"))
}

// GetUserResources gets resources for a specific user (admin only)
func (h *AdminHandler) GetUserResources(c *gin.Context) {
	username := c.Param("username")

	resources, err := h.resourceService.GetByUploader(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to fetch user resources"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(resources, "User resources retrieved successfully"))
}

// UpdateUser updates user details (admin only)
func (h *AdminHandler) UpdateUser(c *gin.Context) {
	userID := c.Param("id")

	var req models.AdminUserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid request data"))
		return
	}

	// Check for duplicate username/email if provided
	if req.Username != "" {
		exists, err := h.userService.UsernameExists(req.Username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to check username"))
			return
		}
		if exists {
			// Check if it's the same user (allowed)
			user, err := h.userService.GetByID(userID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to get user"))
				return
			}
			if userEntity, ok := user.(*models.User); ok && userEntity.Username != req.Username {
				c.JSON(http.StatusConflict, h.responseHelper.ErrorResponse("Username already exists"))
				return
			}
		}
	}

	if req.Email != "" {
		exists, err := h.userService.EmailExists(req.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to check email"))
			return
		}
		if exists {
			// Check if it's the same user (allowed)
			user, err := h.userService.GetByID(userID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to get user"))
				return
			}
			if userEntity, ok := user.(*models.User); ok && userEntity.Email != req.Email {
				c.JSON(http.StatusConflict, h.responseHelper.ErrorResponse("Email already exists"))
				return
			}
		}
	}

	// Update user
	if err := h.userService.AdminUpdateUser(userID, &req); err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, h.responseHelper.ErrorResponse("User not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to update user"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(nil, "User updated successfully"))
}

// ResetUserPassword resets a user's password (admin only)
func (h *AdminHandler) ResetUserPassword(c *gin.Context) {
	userID := c.Param("id")

	// Reset password
	tempPassword, err := h.userService.ResetUserPassword(userID)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, h.responseHelper.ErrorResponse("User not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to reset password"))
		return
	}

	// Debug logging
	fmt.Printf("DEBUG: Generated password for user %s: '%s'\n", userID, tempPassword)

	response := map[string]string{
		"temporaryPassword": tempPassword,
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(response, "Password reset successfully"))
}
