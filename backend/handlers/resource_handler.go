package handlers

import (
	"fmt"
	"neolibreread/models"
	"neolibreread/services"
	"neolibreread/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ResourceHandler manages resource and report operations
type ResourceHandler struct {
	resourceService *services.ResourceService
	userService     *services.UserService
	reportService   *services.ReportService
	idGenerator     *utils.IDGenerator
	validator       *utils.Validator
	timeUtils       *utils.TimeUtils
	responseHelper  *utils.ResponseHelper
}

// NewResourceHandler creates resource handler with dependencies
func NewResourceHandler(resourceService *services.ResourceService, userService *services.UserService, reportService *services.ReportService) *ResourceHandler {
	return &ResourceHandler{
		resourceService: resourceService,
		userService:     userService,
		reportService:   reportService,
		idGenerator:     utils.NewIDGenerator(),
		validator:       utils.NewValidator(),
		timeUtils:       utils.NewTimeUtils(),
		responseHelper:  utils.NewResponseHelper(),
	}
}

// GetResources retrieves resources with search and pagination
func (h *ResourceHandler) GetResources(c *gin.Context) {
	var filters models.ResourceSearchFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid query parameters"))
		return
	}

	result, err := h.resourceService.GetWithFilters(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to fetch resources"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(result, "Resources retrieved successfully"))
}

// GetResource retrieves single resource by ID
func (h *ResourceHandler) GetResource(c *gin.Context) {
	id := c.Param("id")

	entity, err := h.resourceService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, h.responseHelper.ErrorResponse("Resource not found"))
		return
	}

	resource := entity.(*models.Resource)
	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(resource, "Resource retrieved successfully"))
}

// CreateResource adds new resource with ownership
func (h *ResourceHandler) CreateResource(c *gin.Context) {
	var req models.ResourceCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid request data"))
		return
	}

	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("Authentication required"))
		return
	}

	// Parse publication date
	pubDate, err := h.timeUtils.FormatDateForDB(req.PublicationDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid publication date format"))
		return
	}

	// Create resource entity
	resource := &models.Resource{
		BaseEntity: models.BaseEntity{
			ID:        h.idGenerator.GenerateURLSafeID(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Title:           req.Title,
		Author:          req.Author,
		PublicationDate: pubDate,
		Type:            req.Type,
		Tags:            req.Tags,
		Description:     req.Description,
		URL:             req.URL,
		Uploader:        username.(string),
	}

	// Save resource
	if err := h.resourceService.Create(resource); err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to create resource"))
		return
	}

	c.JSON(http.StatusCreated, h.responseHelper.SuccessResponse(resource, "Resource created successfully"))
}

// UpdateResource modifies existing resource with permission check
func (h *ResourceHandler) UpdateResource(c *gin.Context) {
	id := c.Param("id")
	var req models.ResourceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid request data"))
		return
	}

	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("Authentication required"))
		return
	}

	// Get existing resource
	entity, err := h.resourceService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, h.responseHelper.ErrorResponse("Resource not found"))
		return
	}

	resource := entity.(*models.Resource)

	// Check permissions
	user, err := h.userService.GetByUsername(username.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("User not found"))
		return
	}

	if !user.CanEditResource(resource) {
		c.JSON(http.StatusForbidden, h.responseHelper.ErrorResponse("Permission denied"))
		return
	}

	// Update fields if provided
	if req.Title != "" {
		resource.Title = req.Title
	}
	if req.Author != "" {
		resource.Author = req.Author
	}
	if req.PublicationDate != "" {
		pubDate, err := h.timeUtils.FormatDateForDB(req.PublicationDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid publication date format"))
			return
		}
		resource.PublicationDate = pubDate
	}
	if req.Type != "" {
		resource.Type = req.Type
	}
	if req.Tags != nil {
		resource.Tags = req.Tags
	}
	if req.Description != "" {
		resource.Description = req.Description
	}
	if req.URL != "" {
		resource.URL = req.URL
	}

	// Update resource
	if err := h.resourceService.Update(id, resource); err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to update resource"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(resource, "Resource updated successfully"))
}

// DeleteResource removes resource with ownership validation
func (h *ResourceHandler) DeleteResource(c *gin.Context) {
	id := c.Param("id")
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("Authentication required"))
		return
	}

	// Get existing resource
	entity, err := h.resourceService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, h.responseHelper.ErrorResponse("Resource not found"))
		return
	}

	resource := entity.(*models.Resource)

	// Check permissions
	user, err := h.userService.GetByUsername(username.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("User not found"))
		return
	}

	if !user.CanDeleteResource(resource) {
		c.JSON(http.StatusForbidden, h.responseHelper.ErrorResponse("Permission denied"))
		return
	}

	// Delete resource
	if err := h.resourceService.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to delete resource"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(nil, "Resource deleted successfully"))
}

// GetUserResources retrieves all resources by specific uploader
func (h *ResourceHandler) GetUserResources(c *gin.Context) {
	username := c.Param("username")

	resources, err := h.resourceService.GetByUploader(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to fetch user resources"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(resources, "User resources retrieved successfully"))
}

// GenerateReport creates usage report for authenticated user
func (h *ResourceHandler) GenerateReport(c *gin.Context) {
	// Get user info from context
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("User not authenticated"))
		return
	}

	role, roleExists := c.Get("role")
	if !roleExists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("User role not found"))
		return
	}

	usernameStr := username.(string)
	roleStr := role.(string)
	isAdmin := roleStr == "admin"

	// Parse request body
	var request models.ReportCreateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Invalid request body"))
		return
	}

	// Generate report
	report, err := h.reportService.CreateReport(request, usernameStr, isAdmin)
	if err != nil {
		fmt.Printf("Error generating report: %v\n", err)
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to generate report"))
		return
	}

	response := models.ReportResponse{
		ID:          report.ID,
		Title:       report.Title,
		GeneratedBy: report.GeneratedBy,
		GeneratedAt: report.CreatedAt,
		DateFrom:    report.DateFrom,
		DateTo:      report.DateTo,
		Format:      report.Format,
		ResourceIDs: report.ResourceIDs,
		DownloadURL: fmt.Sprintf("/api/reports/%s/download", report.ID),
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(response, "Report generated successfully"))
}

// GetReports retrieves user reports with admin access control
func (h *ResourceHandler) GetReports(c *gin.Context) {
	// Get user info from context
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("User not authenticated"))
		return
	}

	role, roleExists := c.Get("role")
	if !roleExists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("User role not found"))
		return
	}

	usernameStr := username.(string)
	roleStr := role.(string)
	isAdmin := roleStr == "admin"

	reports, err := h.reportService.GetReports(usernameStr, isAdmin)
	if err != nil {
		fmt.Printf("Error fetching reports: %v\n", err)
		c.JSON(http.StatusInternalServerError, h.responseHelper.ErrorResponse("Failed to fetch reports"))
		return
	}

	// Convert to response format
	var responses []models.ReportResponse
	for _, report := range reports {
		responses = append(responses, models.ReportResponse{
			ID:          report.ID,
			Title:       report.Title,
			GeneratedBy: report.GeneratedBy,
			GeneratedAt: report.CreatedAt,
			DateFrom:    report.DateFrom,
			DateTo:      report.DateTo,
			Format:      report.Format,
			ResourceIDs: report.ResourceIDs,
			DownloadURL: fmt.Sprintf("/api/reports/%s/download", report.ID),
		})
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(responses, "Reports retrieved successfully"))
}

// DownloadReport serves report file with permission validation
func (h *ResourceHandler) DownloadReport(c *gin.Context) {
	reportID := c.Param("id")
	if reportID == "" {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Report ID is required"))
		return
	}

	// Get user info from context
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("User not authenticated"))
		return
	}

	role, roleExists := c.Get("role")
	if !roleExists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("User role not found"))
		return
	}

	usernameStr := username.(string)
	roleStr := role.(string)
	isAdmin := roleStr == "admin"

	// Get report
	report, err := h.reportService.GetReport(reportID, usernameStr, isAdmin)
	if err != nil {
		fmt.Printf("Error fetching report: %v\n", err)
		c.JSON(http.StatusNotFound, h.responseHelper.ErrorResponse("Report not found"))
		return
	}

	// Serve the file
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", report.GetFileName()))

	switch report.Format {
	case models.ReportFormatCSV:
		c.Header("Content-Type", "text/csv")
	case models.ReportFormatJSON:
		c.Header("Content-Type", "application/json")
	}

	c.File(report.FilePath)
}

// DeleteReport removes report with ownership verification
func (h *ResourceHandler) DeleteReport(c *gin.Context) {
	reportID := c.Param("id")
	if reportID == "" {
		c.JSON(http.StatusBadRequest, h.responseHelper.ErrorResponse("Report ID is required"))
		return
	}

	// Get user info from context
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("User not authenticated"))
		return
	}

	role, roleExists := c.Get("role")
	if !roleExists {
		c.JSON(http.StatusUnauthorized, h.responseHelper.ErrorResponse("User role not found"))
		return
	}

	usernameStr := username.(string)
	roleStr := role.(string)
	isAdmin := roleStr == "admin"

	err := h.reportService.DeleteReport(reportID, usernameStr, isAdmin)
	if err != nil {
		fmt.Printf("Error deleting report: %v\n", err)
		c.JSON(http.StatusNotFound, h.responseHelper.ErrorResponse("Report not found or access denied"))
		return
	}

	c.JSON(http.StatusOK, h.responseHelper.SuccessResponse(nil, "Report deleted successfully"))
}
