package models

import (
	"errors"
	"regexp"
	"time"
)

// UserRole demonstrates inheritance from string type with constraints
type UserRole string

const (
	UserRoleUser  UserRole = "user"
	UserRoleAdmin UserRole = "admin"
)

// Validate method for UserRole demonstrates encapsulation
func (r UserRole) Validate() error {
	switch r {
	case UserRoleUser, UserRoleAdmin:
		return nil
	default:
		return errors.New("invalid user role")
	}
}

// User demonstrates inheritance from BaseEntity
type User struct {
	BaseEntity
	Username       string   `json:"username" db:"username"`
	Email          string   `json:"email" db:"email"`
	PasswordHash   string   `json:"-" db:"password_hash"` // Encapsulation - never expose in JSON
	Role           UserRole `json:"role" db:"role"`
	ResourcesCount int      `json:"resourcesCount,omitempty" db:"-"` // For admin views, not persisted
}

// Implement Entity interface (polymorphism)
func (u *User) Validate() error {
	// Username validation
	if len(u.Username) < 3 || len(u.Username) > 50 {
		return errors.New("username must be between 3 and 50 characters")
	}

	// Check username format (letters, numbers, underscores only)
	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	if !usernameRegex.MatchString(u.Username) {
		return errors.New("username can only contain letters, numbers, and underscores")
	}

	// Email validation
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(u.Email) {
		return errors.New("invalid email format")
	}

	// Role validation
	if err := u.Role.Validate(); err != nil {
		return err
	}

	return nil
}

// IsAdmin method demonstrates encapsulation of business logic
func (u *User) IsAdmin() bool {
	return u.Role == UserRoleAdmin
}

// CanEditResource demonstrates business logic encapsulation
func (u *User) CanEditResource(resource *Resource) bool {
	return u.IsAdmin() || u.Username == resource.Uploader
}

// CanDeleteResource demonstrates business logic encapsulation
func (u *User) CanDeleteResource(resource *Resource) bool {
	return u.IsAdmin() || u.Username == resource.Uploader
}

// UserCreateRequest represents the data needed to create a user
type UserCreateRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// UserUpdateRequest represents the data that can be updated
type UserUpdateRequest struct {
	Email string   `json:"email,omitempty" binding:"omitempty,email"`
	Role  UserRole `json:"role,omitempty"`
}

// AdminUserUpdateRequest represents the data that admins can update
type AdminUserUpdateRequest struct {
	Username string   `json:"username,omitempty" binding:"omitempty,min=3,max=50"`
	Email    string   `json:"email,omitempty" binding:"omitempty,email"`
	Role     UserRole `json:"role,omitempty"`
}

// UserResponse represents user data sent to client (encapsulation - no password)
type UserResponse struct {
	ID             string    `json:"id"`
	Username       string    `json:"username"`
	Email          string    `json:"email"`
	Role           UserRole  `json:"role"`
	ResourcesCount int       `json:"resourcesCount"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// ToResponse converts User to UserResponse (encapsulation)
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:             u.ID,
		Username:       u.Username,
		Email:          u.Email,
		Role:           u.Role,
		ResourcesCount: u.ResourcesCount,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
	}
}
