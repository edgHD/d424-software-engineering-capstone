package models

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
)

// BaseEntity provides common fields for all database entities
type BaseEntity struct {
	ID        string    `json:"id" db:"id"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

// Entity interface defines required methods for all models
type Entity interface {
	GetID() string
	GetCreatedAt() time.Time
	GetUpdatedAt() time.Time
	SetUpdatedAt(time.Time)
	Validate() error
}

// GetID returns entity identifier
func (b *BaseEntity) GetID() string {
	return b.ID
}

func (b *BaseEntity) GetCreatedAt() time.Time {
	return b.CreatedAt
}

func (b *BaseEntity) GetUpdatedAt() time.Time {
	return b.UpdatedAt
}

func (b *BaseEntity) SetUpdatedAt(t time.Time) {
	b.UpdatedAt = t
}

// StringSlice is a custom type for handling arrays in PostgreSQL
type StringSlice []string

// Implement Scanner interface for database scanning
func (s *StringSlice) Scan(value interface{}) error {
	if value == nil {
		*s = StringSlice{}
		return nil
	}

	switch v := value.(type) {
	case string:
		if v == "" {
			*s = StringSlice{}
			return nil
		}
		// Remove curly braces and split by comma
		v = strings.Trim(v, "{}")
		if v == "" {
			*s = StringSlice{}
			return nil
		}
		*s = strings.Split(v, ",")
		return nil
	case []uint8:
		// Handle byte slice from PostgreSQL
		str := string(v)
		if str == "" {
			*s = StringSlice{}
			return nil
		}
		// Remove curly braces and split by comma
		str = strings.Trim(str, "{}")
		if str == "" {
			*s = StringSlice{}
			return nil
		}
		*s = strings.Split(str, ",")
		return nil
	default:
		return fmt.Errorf("cannot scan %T into StringSlice", value)
	}
}

// Implement Valuer interface for database storage
func (s StringSlice) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "{}", nil
	}
	return "{" + strings.Join(s, ",") + "}", nil
}
