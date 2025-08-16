package models

import (
	"errors"
	"net/url"
	"time"
)

// ResourceType demonstrates inheritance from string with constraints
type ResourceType string

const (
	ResourceTypeEPUB ResourceType = "EPUB"
	ResourceTypePDF  ResourceType = "PDF"
)

// Validate method demonstrates encapsulation
func (rt ResourceType) Validate() error {
	switch rt {
	case ResourceTypeEPUB, ResourceTypePDF:
		return nil
	default:
		return errors.New("invalid resource type")
	}
}

// Resource demonstrates inheritance from BaseEntity
type Resource struct {
	BaseEntity
	Title           string       `json:"title" db:"title"`
	Author          string       `json:"author" db:"author"`
	PublicationDate time.Time    `json:"publicationDate" db:"publication_date"`
	Type            ResourceType `json:"type" db:"type"`
	Tags            StringSlice  `json:"tags" db:"tags"`
	Description     string       `json:"description" db:"description"`
	URL             string       `json:"url" db:"url"`
	Uploader        string       `json:"uploader" db:"uploader"`
}

// Implement Entity interface (polymorphism)
func (r *Resource) Validate() error {
	// Title validation
	if len(r.Title) == 0 || len(r.Title) > 200 {
		return errors.New("title must be between 1 and 200 characters")
	}

	// Author validation
	if len(r.Author) == 0 || len(r.Author) > 100 {
		return errors.New("author must be between 1 and 100 characters")
	}

	// Description validation
	if len(r.Description) == 0 || len(r.Description) > 1000 {
		return errors.New("description must be between 1 and 1000 characters")
	}

	// URL validation
	if _, err := url.Parse(r.URL); err != nil {
		return errors.New("invalid URL format")
	}

	// Type validation
	if err := r.Type.Validate(); err != nil {
		return err
	}

	// Tags validation (max 5)
	if len(r.Tags) > 5 {
		return errors.New("maximum 5 tags allowed")
	}

	// Publication date validation (not in future)
	if r.PublicationDate.After(time.Now()) {
		return errors.New("publication date cannot be in the future")
	}

	return nil
}

// IsOwnedBy method demonstrates business logic encapsulation
func (r *Resource) IsOwnedBy(username string) bool {
	return r.Uploader == username
}

// HasTag method demonstrates encapsulation
func (r *Resource) HasTag(tag string) bool {
	for _, t := range r.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// ResourceCreateRequest represents the data needed to create a resource
type ResourceCreateRequest struct {
	Title           string       `json:"title" binding:"required,max=200"`
	Author          string       `json:"author" binding:"required,max=100"`
	PublicationDate string       `json:"publicationDate" binding:"required"`
	Type            ResourceType `json:"type" binding:"required"`
	Tags            []string     `json:"tags,omitempty"`
	Description     string       `json:"description" binding:"required,max=1000"`
	URL             string       `json:"url" binding:"required,url"`
}

// ResourceUpdateRequest represents the data that can be updated
type ResourceUpdateRequest struct {
	Title           string       `json:"title,omitempty" binding:"omitempty,max=200"`
	Author          string       `json:"author,omitempty" binding:"omitempty,max=100"`
	PublicationDate string       `json:"publicationDate,omitempty"`
	Type            ResourceType `json:"type,omitempty"`
	Tags            []string     `json:"tags,omitempty"`
	Description     string       `json:"description,omitempty" binding:"omitempty,max=1000"`
	URL             string       `json:"url,omitempty" binding:"omitempty,url"`
}

// ResourceSearchFilters represents search and filter parameters
type ResourceSearchFilters struct {
	Title    string `form:"title"`
	Author   string `form:"author"`
	Type     string `form:"type"`
	Tags     string `form:"tags"`
	Uploader string `form:"uploader"`
	DateFrom string `form:"dateFrom"`
	DateTo   string `form:"dateTo"`
	Page     int    `form:"page"`
	Limit    int    `form:"limit"`
}

// PaginatedResourceResponse represents paginated resource response
type PaginatedResourceResponse struct {
	Resources  []Resource `json:"resources"`
	Pagination Pagination `json:"pagination"`
}

// Pagination represents pagination metadata
type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}
