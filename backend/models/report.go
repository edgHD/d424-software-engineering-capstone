package models

import (
	"errors"
	"fmt"
	"time"
)

// ReportFormat demonstrates inheritance from string with constraints
type ReportFormat string

const (
	ReportFormatCSV  ReportFormat = "CSV"
	ReportFormatJSON ReportFormat = "JSON"
)

// Validate method demonstrates encapsulation
func (rf ReportFormat) Validate() error {
	switch rf {
	case ReportFormatCSV, ReportFormatJSON:
		return nil
	default:
		return errors.New("invalid report format")
	}
}

// Report demonstrates inheritance from BaseEntity
type Report struct {
	BaseEntity
	Title       string       `json:"title" db:"title"`
	GeneratedBy string       `json:"generatedBy" db:"generated_by"`
	DateFrom    time.Time    `json:"dateFrom" db:"date_from"`
	DateTo      time.Time    `json:"dateTo" db:"date_to"`
	Format      ReportFormat `json:"format" db:"format"`
	ResourceIDs StringSlice  `json:"resourceIds" db:"resource_ids"`
	FilePath    string       `json:"-" db:"file_path"` // Encapsulation - internal use only
}

// Implement Entity interface (polymorphism)
func (r *Report) Validate() error {
	// Title validation
	if len(r.Title) == 0 || len(r.Title) > 200 {
		return errors.New("title must be between 1 and 200 characters")
	}

	// Date range validation
	if r.DateFrom.After(r.DateTo) {
		return errors.New("date from cannot be after date to")
	}

	// Format validation
	if err := r.Format.Validate(); err != nil {
		return err
	}

	return nil
}

// IsOwnedBy method demonstrates business logic encapsulation
func (r *Report) IsOwnedBy(username string) bool {
	return r.GeneratedBy == username
}

// GetFileName demonstrates encapsulation of file naming logic
func (r *Report) GetFileName() string {
	timestamp := r.CreatedAt.Format("20060102_150405")
	extension := "csv"
	if r.Format == ReportFormatJSON {
		extension = "json"
	}
	return fmt.Sprintf("report_%s_%s.%s", r.ID, timestamp, extension)
}

// ReportCreateRequest represents the data needed to create a report
type ReportCreateRequest struct {
	Title    string       `json:"title" binding:"required,max=200"`
	DateFrom string       `json:"dateFrom,omitempty"` // Optional - if empty, use earliest date
	DateTo   string       `json:"dateTo,omitempty"`   // Optional - if empty, use latest date
	Format   ReportFormat `json:"format" binding:"required"`
	Scope    string       `json:"scope,omitempty"` // "user" or "all" (admin only)
}

// ReportResponse represents report data sent to client
type ReportResponse struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	GeneratedBy string       `json:"generatedBy"`
	GeneratedAt time.Time    `json:"generatedAt"`
	DateFrom    time.Time    `json:"dateFrom"`
	DateTo      time.Time    `json:"dateTo"`
	Format      ReportFormat `json:"format"`
	ResourceIDs StringSlice  `json:"resourceIds"`
	DownloadURL string       `json:"downloadUrl,omitempty"`
}

// ToResponse converts Report to ReportResponse (encapsulation)
func (r *Report) ToResponse(baseURL string) *ReportResponse {
	return &ReportResponse{
		ID:          r.ID,
		Title:       r.Title,
		GeneratedBy: r.GeneratedBy,
		GeneratedAt: r.CreatedAt,
		DateFrom:    r.DateFrom,
		DateTo:      r.DateTo,
		Format:      r.Format,
		ResourceIDs: r.ResourceIDs,
		DownloadURL: fmt.Sprintf("%s/api/reports/%s/download", baseURL, r.ID),
	}
}
