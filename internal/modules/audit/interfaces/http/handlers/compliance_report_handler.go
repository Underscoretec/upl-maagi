package handlers

import (
	"bytes"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/audit/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ComplianceReportHandler handles compliance report HTTP requests
type ComplianceReportHandler struct {
	reportService *services.SensitiveDataReportService
	logger        domain.Logger
}

// NewComplianceReportHandler creates a new compliance report handler
func NewComplianceReportHandler(reportService *services.SensitiveDataReportService, logger domain.Logger) *ComplianceReportHandler {
	return &ComplianceReportHandler{
		reportService: reportService,
		logger:        logger,
	}
}

// GenerateReportRequest represents a report generation request
type GenerateReportRequest struct {
	StartDate          string `json:"start_date" binding:"required"`
	EndDate            string `json:"end_date" binding:"required"`
	UserID             string `json:"user_id,omitempty"`
	ResourceType       string `json:"resource_type,omitempty"`
	DataClassification string `json:"data_classification,omitempty"`
	AccessLevel        string `json:"access_level,omitempty"`
	IncludeDetails     bool   `json:"include_details"`
	Limit              int    `json:"limit,omitempty"`
}

// GenerateReport generates a sensitive data access compliance report
// @Summary Generate compliance report
// @Description Generates a comprehensive compliance report for sensitive data access
// @Tags Audit
// @Accept json
// @Produce json
// @Param request body GenerateReportRequest true "Report parameters"
// @Success 200 {object} services.SensitiveDataAccessReport
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/audit/reports/sensitive-data [post]
func (h *ComplianceReportHandler) GenerateReport(c *gin.Context) {
	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "tenant ID not found in context", nil)
		return
	}

	// Parse request
	var req GenerateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid request", err)
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid start_date format, expected YYYY-MM-DD", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid end_date format, expected YYYY-MM-DD", err)
		return
	}

	// End date should include the full day
	endDate = endDate.Add(24*time.Hour - time.Second)

	// Validate date range
	if endDate.Before(startDate) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "end_date must be after start_date", nil)
		return
	}

	// Limit to 90 days max
	if endDate.Sub(startDate).Hours()/24 > 90 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "date range cannot exceed 90 days", nil)
		return
	}

	// Build filter
	filter := services.ReportFilter{
		TenantID:           tenantID.(string),
		StartDate:          startDate,
		EndDate:            endDate,
		UserID:             req.UserID,
		ResourceType:       req.ResourceType,
		DataClassification: req.DataClassification,
		AccessLevel:        req.AccessLevel,
		IncludeDetails:     req.IncludeDetails,
		Limit:              req.Limit,
	}

	// Generate report
	report, err := h.reportService.GenerateReport(c.Request.Context(), filter)
	if err != nil {
		h.logger.Error("Failed to generate compliance report",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "tenant_id", Value: tenantID})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "report generation failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Compliance report generated successfully", report)
}

// ExportReportCSV exports a compliance report as CSV
// @Summary Export compliance report as CSV
// @Description Generates and exports a compliance report in CSV format
// @Tags Audit
// @Accept json
// @Produce text/csv
// @Param request body GenerateReportRequest true "Report parameters"
// @Success 200 {file} file
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/audit/reports/sensitive-data/export/csv [post]
func (h *ComplianceReportHandler) ExportReportCSV(c *gin.Context) {
	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "tenant ID not found in context", nil)
		return
	}

	// Parse request
	var req GenerateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid request", err)
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid start_date format", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid end_date format", err)
		return
	}
	endDate = endDate.Add(24*time.Hour - time.Second)

	// Build filter
	filter := services.ReportFilter{
		TenantID:           tenantID.(string),
		StartDate:          startDate,
		EndDate:            endDate,
		UserID:             req.UserID,
		ResourceType:       req.ResourceType,
		DataClassification: req.DataClassification,
		AccessLevel:        req.AccessLevel,
		IncludeDetails:     req.IncludeDetails,
		Limit:              req.Limit,
	}

	// Generate report
	report, err := h.reportService.GenerateReport(c.Request.Context(), filter)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "report generation failed", err)
		return
	}

	// Export to CSV
	var buf bytes.Buffer
	if err := h.reportService.ExportToCSV(report, &buf); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "export failed", err)
		return
	}

	// Set headers for CSV download
	filename := "sensitive-data-report-" + time.Now().Format("2006-01-02") + ".csv"
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", "text/csv")
	c.Data(http.StatusOK, "text/csv", buf.Bytes())
}

// ExportReportJSON exports a compliance report as JSON file
// @Summary Export compliance report as JSON
// @Description Generates and exports a compliance report in JSON format
// @Tags Audit
// @Accept json
// @Produce application/json
// @Param request body GenerateReportRequest true "Report parameters"
// @Success 200 {file} file
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/audit/reports/sensitive-data/export/json [post]
func (h *ComplianceReportHandler) ExportReportJSON(c *gin.Context) {
	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "tenant ID not found in context", nil)
		return
	}

	// Parse request
	var req GenerateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid request", err)
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid start_date format", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid end_date format", err)
		return
	}
	endDate = endDate.Add(24*time.Hour - time.Second)

	// Build filter
	filter := services.ReportFilter{
		TenantID:           tenantID.(string),
		StartDate:          startDate,
		EndDate:            endDate,
		UserID:             req.UserID,
		ResourceType:       req.ResourceType,
		DataClassification: req.DataClassification,
		AccessLevel:        req.AccessLevel,
		IncludeDetails:     req.IncludeDetails,
		Limit:              req.Limit,
	}

	// Generate report
	report, err := h.reportService.GenerateReport(c.Request.Context(), filter)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "report generation failed", err)
		return
	}

	// Export to JSON
	var buf bytes.Buffer
	if err := h.reportService.ExportToJSON(report, &buf); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "export failed", err)
		return
	}

	// Set headers for JSON download
	filename := "sensitive-data-report-" + time.Now().Format("2006-01-02") + ".json"
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, "application/json", buf.Bytes())
}

// GetEncryptionStatus returns current encryption compliance status
// @Summary Get encryption status
// @Description Returns the current encryption compliance status for sensitive data
// @Tags Audit
// @Produce json
// @Success 200 {object} services.EncryptionStatusReport
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/audit/encryption-status [get]
func (h *ComplianceReportHandler) GetEncryptionStatus(c *gin.Context) {
	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "tenant ID not found in context", nil)
		return
	}

	// Generate a minimal report to get encryption status
	filter := services.ReportFilter{
		TenantID:  tenantID.(string),
		StartDate: time.Now().AddDate(0, 0, -1), // Last 24 hours (minimal)
		EndDate:   time.Now(),
	}

	report, err := h.reportService.GenerateReport(c.Request.Context(), filter)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "report generation failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Encryption status retrieved", report.EncryptionStatus)
}

// Unused import guard - errors package is used for validation scenarios
var _ = errors.New
