package services

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"neolibreread/models"
	"neolibreread/utils"
	"os"
	"path/filepath"
	"time"
)

// ReportService handles report generation and management
type ReportService struct {
	db              *sql.DB
	resourceService *ResourceService
	idGenerator     *utils.IDGenerator
}

// NewReportService creates report service with dependencies
func NewReportService(db *sql.DB, resourceService *ResourceService) *ReportService {
	return &ReportService{
		db:              db,
		resourceService: resourceService,
		idGenerator:     utils.NewIDGenerator(),
	}
}

func (s *ReportService) CreateReport(request models.ReportCreateRequest, username string, isAdmin bool) (*models.Report, error) {
	// Handle optional dates
	var dateFrom, dateTo time.Time
	var err error

	if request.DateFrom != "" {
		dateFrom, err = time.Parse("2006-01-02", request.DateFrom)
		if err != nil {
			return nil, fmt.Errorf("invalid date from format: %v", err)
		}
	} else {
		// Default to beginning of time (epoch)
		dateFrom = time.Unix(0, 0)
	}

	if request.DateTo != "" {
		dateTo, err = time.Parse("2006-01-02", request.DateTo)
		if err != nil {
			return nil, fmt.Errorf("invalid date to format: %v", err)
		}
	} else {
		// Default to current time
		dateTo = time.Now()
	}

	// Create report model
	report := &models.Report{
		BaseEntity: models.BaseEntity{
			ID:        s.idGenerator.GenerateURLSafeID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Title:       request.Title,
		GeneratedBy: username,
		DateFrom:    dateFrom,
		DateTo:      dateTo,
		Format:      request.Format,
	}

	// Validate report
	if err := report.Validate(); err != nil {
		return nil, err
	}

	// Get resources based on scope and date range
	var resources []models.Resource
	if isAdmin && request.Scope == "all" {
		resources, err = s.getResourcesInDateRange(dateFrom, dateTo, "")
	} else {
		resources, err = s.getResourcesInDateRange(dateFrom, dateTo, username)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get resources: %v", err)
	}

	// Extract resource IDs
	resourceIDs := make([]string, len(resources))
	for i, resource := range resources {
		resourceIDs[i] = resource.ID
	}
	report.ResourceIDs = models.StringSlice(resourceIDs)

	// Generate report file
	filePath, err := s.generateReportFile(report, resources)
	if err != nil {
		return nil, fmt.Errorf("failed to generate report file: %v", err)
	}
	report.FilePath = filePath

	// Save to database
	if err := s.saveReport(report); err != nil {
		// Clean up file if database save fails
		os.Remove(filePath)
		return nil, fmt.Errorf("failed to save report: %v", err)
	}

	return report, nil
}

func (s *ReportService) GetReports(username string, isAdmin bool) ([]models.Report, error) {
	var query string
	var args []interface{}

	if isAdmin {
		query = `SELECT id, title, generated_by, date_from, date_to, format, resource_ids, file_path, created_at, updated_at 
				 FROM reports ORDER BY created_at DESC`
	} else {
		query = `SELECT id, title, generated_by, date_from, date_to, format, resource_ids, file_path, created_at, updated_at 
				 FROM reports WHERE generated_by = $1 ORDER BY created_at DESC`
		args = append(args, username)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []models.Report
	for rows.Next() {
		var report models.Report
		err := rows.Scan(
			&report.ID, &report.Title, &report.GeneratedBy,
			&report.DateFrom, &report.DateTo, &report.Format, &report.ResourceIDs,
			&report.FilePath, &report.CreatedAt, &report.UpdatedAt)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}

	return reports, nil
}

func (s *ReportService) GetReport(reportID, username string, isAdmin bool) (*models.Report, error) {
	var query string
	var args []interface{}

	if isAdmin {
		query = `SELECT id, title, generated_by, date_from, date_to, format, resource_ids, file_path, created_at, updated_at 
				 FROM reports WHERE id = $1`
		args = append(args, reportID)
	} else {
		query = `SELECT id, title, generated_by, date_from, date_to, format, resource_ids, file_path, created_at, updated_at 
				 FROM reports WHERE id = $1 AND generated_by = $2`
		args = append(args, reportID, username)
	}

	var report models.Report
	err := s.db.QueryRow(query, args...).Scan(
		&report.ID, &report.Title, &report.GeneratedBy,
		&report.DateFrom, &report.DateTo, &report.Format, &report.ResourceIDs,
		&report.FilePath, &report.CreatedAt, &report.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("report not found")
		}
		return nil, err
	}

	return &report, nil
}

func (s *ReportService) DeleteReport(reportID, username string, isAdmin bool) error {
	// First get the report to get the file path
	report, err := s.GetReport(reportID, username, isAdmin)
	if err != nil {
		return err
	}

	// Delete from database
	var query string
	var args []interface{}

	if isAdmin {
		query = `DELETE FROM reports WHERE id = $1`
		args = append(args, reportID)
	} else {
		query = `DELETE FROM reports WHERE id = $1 AND generated_by = $2`
		args = append(args, reportID, username)
	}

	result, err := s.db.Exec(query, args...)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("report not found or access denied")
	}

	// Delete the file
	if report.FilePath != "" {
		os.Remove(report.FilePath)
	}

	return nil
}

func (s *ReportService) getResourcesInDateRange(dateFrom, dateTo time.Time, username string) ([]models.Resource, error) {
	var query string
	var args []interface{}
	argIndex := 1

	if username != "" {
		query = `SELECT id, title, author, publication_date, type, tags, description, url, uploader, created_at, updated_at 
				 FROM resources WHERE uploader = $1`
		args = append(args, username)
		argIndex++
	} else {
		query = `SELECT id, title, author, publication_date, type, tags, description, url, uploader, created_at, updated_at 
				 FROM resources WHERE 1=1`
	}

	query += fmt.Sprintf(" AND created_at >= $%d AND created_at <= $%d ORDER BY created_at DESC", argIndex, argIndex+1)
	args = append(args, dateFrom, dateTo)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var resources []models.Resource
	for rows.Next() {
		var resource models.Resource
		err := rows.Scan(
			&resource.ID, &resource.Title, &resource.Author, &resource.PublicationDate,
			&resource.Type, &resource.Tags, &resource.Description, &resource.URL,
			&resource.Uploader, &resource.CreatedAt, &resource.UpdatedAt)
		if err != nil {
			return nil, err
		}
		resources = append(resources, resource)
	}

	return resources, nil
}

func (s *ReportService) generateReportFile(report *models.Report, resources []models.Resource) (string, error) {
	// Create reports directory if it doesn't exist
	reportsDir := "reports"
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		return "", err
	}

	fileName := report.GetFileName()
	filePath := filepath.Join(reportsDir, fileName)

	switch report.Format {
	case models.ReportFormatCSV:
		return filePath, s.generateCSVFile(filePath, resources)
	case models.ReportFormatJSON:
		return filePath, s.generateJSONFile(filePath, resources)
	default:
		return "", fmt.Errorf("unsupported format: %s", report.Format)
	}
}

func (s *ReportService) generateCSVFile(filePath string, resources []models.Resource) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"ID", "Title", "Author", "Publication Date", "Type", "Tags", "Description", "URL", "Uploader", "Created At"}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data
	for _, resource := range resources {
		record := []string{
			resource.ID,
			resource.Title,
			resource.Author,
			resource.PublicationDate.Format("2006-01-02"),
			string(resource.Type),
			fmt.Sprintf("%v", []string(resource.Tags)),
			resource.Description,
			resource.URL,
			resource.Uploader,
			resource.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func (s *ReportService) generateJSONFile(filePath string, resources []models.Resource) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(resources)
}

func (s *ReportService) saveReport(report *models.Report) error {
	query := `INSERT INTO reports (id, title, generated_by, date_from, date_to, format, resource_ids, file_path, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := s.db.Exec(query,
		report.ID, report.Title, report.GeneratedBy,
		report.DateFrom, report.DateTo, report.Format, report.ResourceIDs,
		report.FilePath, report.CreatedAt, report.UpdatedAt)

	return err
}
