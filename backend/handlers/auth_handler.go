package handlers

import (
	"neolibreread/models"
	"neolibreread/services"
	"neolibreread/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// AuthHandler manages user authentication operations
type AuthHandler struct {
	userService    *services.UserService
	passwordHasher *utils.PasswordHasher
	jwtManager     *utils.JWTManager
	idGenerator    *utils.IDGenerator
	validator      *utils.Validator
	responseHelper *utils.ResponseHelper
}

// NewAuthHandler creates authentication handler with dependencies
func NewAuthHandler(userService *services.UserService) *AuthHandler {
	return &AuthHandler{
		userService:    userService,
		passwordHasher: utils.NewPasswordHasher(),
		jwtManager:     utils.NewJWTManager(),
		idGenerator:    utils.NewIDGenerator(),
		validator:      utils.NewValidator(),
		responseHelper: utils.NewResponseHelper(),
	}
}

// Register creates new user account with validation
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid request data"))
		return
	}

	// Input validation
	if !h.validator.IsValidUsername(req.Username) {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Username must be 3-50 characters with letters, numbers, and underscores only"))
		return
	}

	if !h.validator.IsValidEmail(req.Email) {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid email format"))
		return
	}

	// Duplicate checking
	if exists, err := h.userService.UsernameExists(req.Username); err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Database error"))
		return
	} else if exists {
		c.JSON(http.StatusConflict, h.responseHelper.ErrorResponse("Username already exists"))
		return
	}

	if exists, err := h.userService.EmailExists(req.Email); err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Database error"))
		return
	} else if exists {
		c.JSON(http.StatusConflict, h.responseHelper.ErrorResponse("Email already exists"))
		return
	}

	// Password security
	hashedPassword, err := h.passwordHasher.Hash(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to process password"))
		return
	}

	// User creation
	user := &models.User{
		BaseEntity: models.BaseEntity{
			ID:        h.idGenerator.GenerateURLSafeID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Role:         models.UserRoleUser,
	}

	if err := h.userService.Create(user); err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to create user"))
		return
	}

	c.JSON(http.StatusCreated, h.responseHelper.SuccessResponse(
		user.ToResponse(),
		"User registered successfully",
	))
}

// Login authenticates user credentials and returns JWT token
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Username and password are required"))
		return
	}

	// User lookup
	user, err := h.userService.GetByUsername(req.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("Invalid credentials"))
		return
	}

	// Password verification
	isValid, err := h.passwordHasher.Verify(req.Password, user.PasswordHash)
	if err != nil || !isValid {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("Invalid credentials"))
		return
	}

	// JWT token generation
	token, err := h.jwtManager.Generate(user.ID, user.Username, string(user.Role))
	if err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to generate token"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(gin.H{
		"token": token,
		"user":  user.ToResponse(),
	}, "Login successful"))
}
