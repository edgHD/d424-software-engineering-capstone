package services

import (
	"database/sql"
	"fmt"
	"neolibreread/models"
	"strings"
	"time"
)

// ResourceService handles resource database operations
type ResourceService struct {
	*BaseService
}

// NewResourceService creates resource service with database connection
func NewResourceService(db *sql.DB) *ResourceService {
	return &ResourceService{
		BaseService: NewBaseService(db, "resources"),
	}
}

// Create implements Service interface for Resource
func (s *ResourceService) Create(entity models.Entity) error {
	resource, ok := entity.(*models.Resource)
	if !ok {
		return fmt.Errorf("invalid entity type")
	}

	if err := resource.Validate(); err != nil {
		return err
	}

	resource.SetUpdatedAt(time.Now())

	query := `
		INSERT INTO resources (id, title, author, publication_date, type, tags, description, url, uploader, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	_, err := s.db.Exec(query, resource.ID, resource.Title, resource.Author,
		resource.PublicationDate, resource.Type, resource.Tags, resource.Description,
		resource.URL, resource.Uploader, resource.CreatedAt, resource.UpdatedAt)

	return err
}

// GetByID implements Service interface for Resource
func (s *ResourceService) GetByID(id string) (models.Entity, error) {
	resource := &models.Resource{}
	query := `
		SELECT id, title, author, publication_date, type, tags, description, url, uploader, created_at, updated_at
		FROM resources WHERE id = $1`

	row := s.db.QueryRow(query, id)
	err := row.Scan(&resource.ID, &resource.Title, &resource.Author,
		&resource.PublicationDate, &resource.Type, &resource.Tags, &resource.Description,
		&resource.URL, &resource.Uploader, &resource.CreatedAt, &resource.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return resource, nil
}

// Update implements Service interface for Resource
func (s *ResourceService) Update(id string, entity models.Entity) error {
	resource, ok := entity.(*models.Resource)
	if !ok {
		return fmt.Errorf("invalid entity type")
	}

	if err := resource.Validate(); err != nil {
		return err
	}

	resource.SetUpdatedAt(time.Now())

	query := `
		UPDATE resources 
		SET title = $2, author = $3, publication_date = $4, type = $5, tags = $6, description = $7, url = $8, updated_at = $9
		WHERE id = $1`

	_, err := s.db.Exec(query, id, resource.Title, resource.Author,
		resource.PublicationDate, resource.Type, resource.Tags, resource.Description,
		resource.URL, resource.UpdatedAt)

	return err
}

// Delete implements Service interface for Resource
func (s *ResourceService) Delete(id string) error {
	query := `DELETE FROM resources WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// GetWithFilters provides advanced search functionality with pagination
func (s *ResourceService) GetWithFilters(filters models.ResourceSearchFilters) (*models.PaginatedResourceResponse, error) {
	// Build WHERE clause dynamically based on filters
	var conditions []string
	var args []interface{}
	argIndex := 1

	if filters.Title != "" {
		conditions = append(conditions, fmt.Sprintf("title ILIKE $%d", argIndex))
		args = append(args, "%"+filters.Title+"%")
		argIndex++
	}

	if filters.Author != "" {
		conditions = append(conditions, fmt.Sprintf("author ILIKE $%d", argIndex))
		args = append(args, "%"+filters.Author+"%")
		argIndex++
	}

	if filters.Type != "" {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, filters.Type)
		argIndex++
	}

	if filters.Uploader != "" {
		conditions = append(conditions, fmt.Sprintf("uploader ILIKE $%d", argIndex))
		args = append(args, "%"+filters.Uploader+"%")
		argIndex++
	}

	if filters.Tags != "" {
		conditions = append(conditions, fmt.Sprintf("$%d = ANY(tags)", argIndex))
		args = append(args, filters.Tags)
		argIndex++
	}

	if filters.DateFrom != "" {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, filters.DateFrom)
		argIndex++
	}

	if filters.DateTo != "" {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, filters.DateTo+" 23:59:59")
		argIndex++
	}

	// Build WHERE clause
	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total records
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM resources %s", whereClause)
	var total int
	err := s.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, err
	}

	// Set default pagination
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.Limit < 1 {
		filters.Limit = 12
	}

	// Calculate pagination
	totalPages := (total + filters.Limit - 1) / filters.Limit
	offset := (filters.Page - 1) * filters.Limit

	// Build main query with pagination
	query := fmt.Sprintf(`
		SELECT id, title, author, publication_date, type, tags, description, url, uploader, created_at, updated_at
		FROM resources %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, whereClause, argIndex, argIndex+1)

	args = append(args, filters.Limit, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var resources []models.Resource
	for rows.Next() {
		resource := models.Resource{}
		err := rows.Scan(&resource.ID, &resource.Title, &resource.Author,
			&resource.PublicationDate, &resource.Type, &resource.Tags, &resource.Description,
			&resource.URL, &resource.Uploader, &resource.CreatedAt, &resource.UpdatedAt)
		if err != nil {
			return nil, err
		}
		resources = append(resources, resource)
	}

	return &models.PaginatedResourceResponse{
		Resources: resources,
		Pagination: models.Pagination{
			Page:       filters.Page,
			Limit:      filters.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// GetByUploader gets resources by uploader username
func (s *ResourceService) GetByUploader(username string) ([]*models.Resource, error) {
	query := `
		SELECT id, title, author, publication_date, type, tags, description, url, uploader, created_at, updated_at
		FROM resources WHERE uploader = $1
		ORDER BY created_at DESC`

	rows, err := s.db.Query(query, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var resources []*models.Resource
	for rows.Next() {
		resource := &models.Resource{}
		err := rows.Scan(&resource.ID, &resource.Title, &resource.Author,
			&resource.PublicationDate, &resource.Type, &resource.Tags, &resource.Description,
			&resource.URL, &resource.Uploader, &resource.CreatedAt, &resource.UpdatedAt)
		if err != nil {
			return nil, err
		}
		resources = append(resources, resource)
	}

	return resources, nil
}

// GetByDateRange gets resources within a date range (for reports)
func (s *ResourceService) GetByDateRange(from, to time.Time, uploader string) ([]*models.Resource, error) {
	var query string
	var args []interface{}

	if uploader != "" {
		// User-specific resources
		query = `
			SELECT id, title, author, publication_date, type, tags, description, url, uploader, created_at, updated_at
			FROM resources 
			WHERE created_at >= $1 AND created_at <= $2 AND uploader = $3
			ORDER BY created_at DESC`
		args = []interface{}{from, to, uploader}
	} else {
		// All resources (admin)
		query = `
			SELECT id, title, author, publication_date, type, tags, description, url, uploader, created_at, updated_at
			FROM resources 
			WHERE created_at >= $1 AND created_at <= $2
			ORDER BY created_at DESC`
		args = []interface{}{from, to}
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var resources []*models.Resource
	for rows.Next() {
		resource := &models.Resource{}
		err := rows.Scan(&resource.ID, &resource.Title, &resource.Author,
			&resource.PublicationDate, &resource.Type, &resource.Tags, &resource.Description,
			&resource.URL, &resource.Uploader, &resource.CreatedAt, &resource.UpdatedAt)
		if err != nil {
			return nil, err
		}
		resources = append(resources, resource)
	}

	return resources, nil
}

// DeleteByUploader deletes all resources by a specific uploader
func (s *ResourceService) DeleteByUploader(username string) error {
	query := `DELETE FROM resources WHERE uploader = $1`
	_, err := s.db.Exec(query, username)
	return err
}
