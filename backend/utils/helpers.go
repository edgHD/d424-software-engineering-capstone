package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// IDGenerator demonstrates encapsulation of ID generation logic
type IDGenerator struct{}

// NewIDGenerator creates a new ID generator
func NewIDGenerator() *IDGenerator {
	return &IDGenerator{}
}

// GenerateURLSafeID generates a URL-safe unique identifier
func (g *IDGenerator) GenerateURLSafeID() string {
	// Generate UUID and make it URL-safe
	id := uuid.New().String()
	return strings.ReplaceAll(id, "-", "")
}

// GenerateShortID generates a shorter random ID
func (g *IDGenerator) GenerateShortID(length int) (string, error) {
	bytes := make([]byte, length/2)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Validator demonstrates encapsulation of validation logic
type Validator struct{}

// NewValidator creates a new validator
func NewValidator() *Validator {
	return &Validator{}
}

// IsValidURL validates if a string is a valid URL
func (v *Validator) IsValidURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	return err == nil && u.Scheme != "" && u.Host != ""
}

// IsValidEmail validates email format
func (v *Validator) IsValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// IsValidUsername validates username format
func (v *Validator) IsValidUsername(username string) bool {
	if len(username) < 3 || len(username) > 50 {
		return false
	}
	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	return usernameRegex.MatchString(username)
}

// StringUtils demonstrates utility functions for string manipulation
type StringUtils struct{}

// NewStringUtils creates a new string utils instance
func NewStringUtils() *StringUtils {
	return &StringUtils{}
}

// Sanitize removes potentially dangerous characters from strings
func (s *StringUtils) Sanitize(input string) string {
	// Remove SQL injection patterns and XSS patterns
	input = strings.ReplaceAll(input, "'", "")
	input = strings.ReplaceAll(input, "\"", "")
	input = strings.ReplaceAll(input, "<", "")
	input = strings.ReplaceAll(input, ">", "")
	input = strings.ReplaceAll(input, "&", "")
	return strings.TrimSpace(input)
}

// TruncateString truncates a string to a maximum length
func (s *StringUtils) TruncateString(input string, maxLength int) string {
	if len(input) <= maxLength {
		return input
	}
	return input[:maxLength] + "..."
}

// SliceContains checks if a slice contains a specific string
func (s *StringUtils) SliceContains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// TimeUtils demonstrates utility functions for time operations
type TimeUtils struct{}

// NewTimeUtils creates a new time utils instance
func NewTimeUtils() *TimeUtils {
	return &TimeUtils{}
}

// FormatDateForDB formats a date string for database storage
func (t *TimeUtils) FormatDateForDB(dateStr string) (time.Time, error) {
	layouts := []string{
		"2006-01-02",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000Z",
		"2006-01-02 15:04:05",
	}

	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, dateStr); err == nil {
			return parsed, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}

// IsDateInRange checks if a date is within a range
func (t *TimeUtils) IsDateInRange(date, start, end time.Time) bool {
	return (date.After(start) || date.Equal(start)) && (date.Before(end) || date.Equal(end))
}

// ResponseHelper demonstrates utility functions for HTTP responses
type ResponseHelper struct{}

// NewResponseHelper creates a new response helper
func NewResponseHelper() *ResponseHelper {
	return &ResponseHelper{}
}

// StandardResponse represents a standard API response
type StandardResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// SuccessResponse creates a success response
func (r *ResponseHelper) SuccessResponse(data interface{}, message string) StandardResponse {
	return StandardResponse{
		Success: true,
		Message: message,
		Data:    data,
	}
}

// ErrorResponse creates an error response
func (r *ResponseHelper) ErrorResponse(error string) StandardResponse {
	return StandardResponse{
		Success: false,
		Error:   error,
	}
}
