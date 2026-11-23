package services

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// reportReader loads the DB-backed sections of a compliance report (summary,
// breakdowns, encryption status, detailed events). The concrete impl
// (repositories.SensitiveDataReportReader) owns the persistence driver, keeping
// this service free of one.
type reportReader interface {
	LoadReport(ctx context.Context, filter ReportFilter, report *SensitiveDataAccessReport) error
}

// SensitiveDataReportService generates compliance reports for sensitive data access
type SensitiveDataReportService struct {
	reader reportReader
	logger domain.Logger
}

// NewSensitiveDataReportService creates a new compliance report service
func NewSensitiveDataReportService(reader reportReader, logger domain.Logger) *SensitiveDataReportService {
	return &SensitiveDataReportService{
		reader: reader,
		logger: logger,
	}
}

// ReportFilter defines filters for compliance reports
type ReportFilter struct {
	TenantID           string    `json:"tenant_id,omitempty"`
	StartDate          time.Time `json:"start_date"`
	EndDate            time.Time `json:"end_date"`
	UserID             string    `json:"user_id,omitempty"`
	ResourceType       string    `json:"resource_type,omitempty"`
	DataClassification string    `json:"data_classification,omitempty"`
	AccessLevel        string    `json:"access_level,omitempty"`
	SuccessOnly        *bool     `json:"success_only,omitempty"`
	IncludeDetails     bool      `json:"include_details"`
	Limit              int       `json:"limit,omitempty"`
}

// SensitiveDataAccessReport represents a comprehensive compliance report
type SensitiveDataAccessReport struct {
	// Report metadata
	ReportID     string    `json:"report_id"`
	GeneratedAt  time.Time `json:"generated_at"`
	GeneratedBy  string    `json:"generated_by,omitempty"`
	TenantID     string    `json:"tenant_id,omitempty"`
	ReportPeriod Period    `json:"report_period"`

	// Summary statistics
	Summary ReportSummary `json:"summary"`

	// Breakdowns
	ByClassification map[string]ClassificationBreakdown `json:"by_classification"`
	ByResourceType   map[string]ResourceTypeBreakdown   `json:"by_resource_type"`
	ByUser           []UserAccessSummary                `json:"by_user"`
	ByDay            []DailyAccessSummary               `json:"by_day"`

	// Anomalies and alerts
	Anomalies []AccessAnomaly `json:"anomalies,omitempty"`

	// Detailed events (if requested)
	Events []AccessEventDetail `json:"events,omitempty"`

	// Encryption status
	EncryptionStatus EncryptionStatusReport `json:"encryption_status"`
}

// Period represents a time period
type Period struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	Days      int       `json:"days"`
}

// ReportSummary contains aggregate statistics
type ReportSummary struct {
	TotalAccesses      int64   `json:"total_accesses"`
	UniqueUsers        int64   `json:"unique_users"`
	UniqueResources    int64   `json:"unique_resources"`
	SuccessfulAccesses int64   `json:"successful_accesses"`
	FailedAccesses     int64   `json:"failed_accesses"`
	MaskedAccesses     int64   `json:"masked_accesses"`
	UnmaskedAccesses   int64   `json:"unmasked_accesses"`
	CriticalDataAccess int64   `json:"critical_data_access"`
	HighDataAccess     int64   `json:"high_data_access"`
	DataExports        int64   `json:"data_exports"`
	FailureRate        float64 `json:"failure_rate_percent"`
	UnmaskedRate       float64 `json:"unmasked_rate_percent"`
}

// ClassificationBreakdown shows access by data classification
type ClassificationBreakdown struct {
	Classification string `json:"classification"`
	TotalAccesses  int64  `json:"total_accesses"`
	UniqueUsers    int64  `json:"unique_users"`
	MaskedAccess   int64  `json:"masked_access"`
	UnmaskedAccess int64  `json:"unmasked_access"`
	FailedAccess   int64  `json:"failed_access"`
}

// ResourceTypeBreakdown shows access by resource type
type ResourceTypeBreakdown struct {
	ResourceType  string `json:"resource_type"`
	TotalAccesses int64  `json:"total_accesses"`
	UniqueUsers   int64  `json:"unique_users"`
	ViewAccess    int64  `json:"view_access"`
	ModifyAccess  int64  `json:"modify_access"`
	ExportAccess  int64  `json:"export_access"`
}

// UserAccessSummary shows access summary per user
type UserAccessSummary struct {
	UserID               string   `json:"user_id"`
	TotalAccesses        int64    `json:"total_accesses"`
	CriticalDataAccesses int64    `json:"critical_data_accesses"`
	UnmaskedAccesses     int64    `json:"unmasked_accesses"`
	FailedAccesses       int64    `json:"failed_accesses"`
	ResourceTypes        []string `json:"resource_types"`
	LastAccess           string   `json:"last_access"`
}

// DailyAccessSummary shows daily access patterns
type DailyAccessSummary struct {
	Date           string `json:"date"`
	TotalAccesses  int64  `json:"total_accesses"`
	UniqueUsers    int64  `json:"unique_users"`
	FailedAccesses int64  `json:"failed_accesses"`
}

// AccessAnomaly represents a detected anomaly
type AccessAnomaly struct {
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	UserID      string    `json:"user_id,omitempty"`
	ResourceID  string    `json:"resource_id,omitempty"`
	Timestamp   time.Time `json:"timestamp"`
	Details     string    `json:"details,omitempty"`
}

// AccessEventDetail contains detailed event information
type AccessEventDetail struct {
	EventID        string    `json:"event_id"`
	Timestamp      time.Time `json:"timestamp"`
	UserID         string    `json:"user_id"`
	ResourceType   string    `json:"resource_type"`
	ResourceID     string    `json:"resource_id"`
	Action         string    `json:"action"`
	AccessLevel    string    `json:"access_level"`
	Classification string    `json:"classification"`
	Success        bool      `json:"success"`
	FailureReason  string    `json:"failure_reason,omitempty"`
	IPAddress      string    `json:"ip_address,omitempty"`
}

// EncryptionStatusReport shows encryption compliance
type EncryptionStatusReport struct {
	FieldEncryption    FieldEncryptionStatus    `json:"field_encryption"`
	DocumentEncryption DocumentEncryptionStatus `json:"document_encryption"`
}

// FieldEncryptionStatus shows field-level encryption status
type FieldEncryptionStatus struct {
	TotalSensitiveRecords      int64   `json:"total_sensitive_records"`
	EncryptedRecords           int64   `json:"encrypted_records"`
	UnencryptedRecords         int64   `json:"unencrypted_records"`
	EncryptionComplianceRate   float64 `json:"encryption_compliance_rate_percent"`
	CurrentKeyVersion          int     `json:"current_key_version"`
	RecordsNeedingReEncryption int64   `json:"records_needing_re_encryption"`
}

// DocumentEncryptionStatus shows document encryption status
type DocumentEncryptionStatus struct {
	TotalSensitiveDocuments  int64   `json:"total_sensitive_documents"`
	EncryptedDocuments       int64   `json:"encrypted_documents"`
	UnencryptedDocuments     int64   `json:"unencrypted_documents"`
	EncryptionComplianceRate float64 `json:"encryption_compliance_rate_percent"`
	TotalSizeBytes           int64   `json:"total_size_bytes"`
	EncryptedSizeBytes       int64   `json:"encrypted_size_bytes"`
}

// GenerateReport generates a comprehensive compliance report
func (s *SensitiveDataReportService) GenerateReport(ctx context.Context, filter ReportFilter) (*SensitiveDataAccessReport, error) {
	startTime := time.Now()

	report := &SensitiveDataAccessReport{
		ReportID:    domain.NewID().String(),
		GeneratedAt: startTime,
		TenantID:    filter.TenantID,
		ReportPeriod: Period{
			StartDate: filter.StartDate,
			EndDate:   filter.EndDate,
			Days:      int(filter.EndDate.Sub(filter.StartDate).Hours() / 24),
		},
		ByClassification: make(map[string]ClassificationBreakdown),
		ByResourceType:   make(map[string]ResourceTypeBreakdown),
	}

	// Load all DB-backed sections (summary, breakdowns, encryption status, and
	// detailed events when requested). The reader logs and skips individual
	// section failures, yielding a partial report.
	if s.reader != nil {
		if err := s.reader.LoadReport(ctx, filter, report); err != nil {
			s.logger.Error("Failed to load compliance report data", domain.Field{Key: "error", Value: err.Error()})
			// Continue with partial report
		}
	}

	// Detect anomalies from the populated summary/user breakdowns (pure — no DB).
	s.detectAnomalies(report)

	duration := time.Since(startTime)
	s.logger.Info("Compliance report generated",
		domain.Field{Key: "report_id", Value: report.ReportID},
		domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
		domain.Field{Key: "total_accesses", Value: report.Summary.TotalAccesses})

	return report, nil
}

// detectAnomalies identifies potential security anomalies
func (s *SensitiveDataReportService) detectAnomalies(report *SensitiveDataAccessReport) {
	// High failure rate anomaly
	if report.Summary.FailureRate > 10 {
		report.Anomalies = append(report.Anomalies, AccessAnomaly{
			Type:        "high_failure_rate",
			Severity:    "HIGH",
			Description: fmt.Sprintf("High access failure rate detected: %.1f%%", report.Summary.FailureRate),
			Timestamp:   report.GeneratedAt,
			Details:     fmt.Sprintf("%d failed out of %d total accesses", report.Summary.FailedAccesses, report.Summary.TotalAccesses),
		})
	}

	// High unmasked access rate
	if report.Summary.UnmaskedRate > 20 {
		report.Anomalies = append(report.Anomalies, AccessAnomaly{
			Type:        "high_unmasked_rate",
			Severity:    "MEDIUM",
			Description: fmt.Sprintf("High rate of unmasked data access: %.1f%%", report.Summary.UnmaskedRate),
			Timestamp:   report.GeneratedAt,
			Details:     fmt.Sprintf("%d unmasked out of %d total accesses", report.Summary.UnmaskedAccesses, report.Summary.TotalAccesses),
		})
	}

	// Users with high critical data access
	for _, user := range report.ByUser {
		if user.CriticalDataAccesses > 100 {
			report.Anomalies = append(report.Anomalies, AccessAnomaly{
				Type:        "high_critical_access",
				Severity:    "MEDIUM",
				Description: fmt.Sprintf("User with high critical data access count"),
				UserID:      user.UserID,
				Timestamp:   report.GeneratedAt,
				Details:     fmt.Sprintf("%d critical data accesses", user.CriticalDataAccesses),
			})
		}
	}

	// Users with high failure count
	for _, user := range report.ByUser {
		if user.FailedAccesses > 10 && float64(user.FailedAccesses)/float64(user.TotalAccesses) > 0.2 {
			report.Anomalies = append(report.Anomalies, AccessAnomaly{
				Type:        "user_high_failures",
				Severity:    "HIGH",
				Description: "User with high access failure rate",
				UserID:      user.UserID,
				Timestamp:   report.GeneratedAt,
				Details:     fmt.Sprintf("%d failed out of %d attempts (%.1f%%)", user.FailedAccesses, user.TotalAccesses, float64(user.FailedAccesses)/float64(user.TotalAccesses)*100),
			})
		}
	}

	// Sort anomalies by severity
	severityOrder := map[string]int{"CRITICAL": 0, "HIGH": 1, "MEDIUM": 2, "LOW": 3}
	sort.Slice(report.Anomalies, func(i, j int) bool {
		return severityOrder[report.Anomalies[i].Severity] < severityOrder[report.Anomalies[j].Severity]
	})
}

// ExportToCSV exports the report to CSV format
func (s *SensitiveDataReportService) ExportToCSV(report *SensitiveDataAccessReport, writer io.Writer) error {
	csvWriter := csv.NewWriter(writer)
	defer csvWriter.Flush()

	// Write header
	headers := []string{
		"Report ID", "Generated At", "Period Start", "Period End",
		"Total Accesses", "Unique Users", "Successful", "Failed",
		"Masked", "Unmasked", "Critical Data", "High Data", "Data Exports",
		"Failure Rate %", "Unmasked Rate %",
		"Field Encryption %", "Document Encryption %",
	}
	if err := csvWriter.Write(headers); err != nil {
		return err
	}

	// Write summary row
	row := []string{
		report.ReportID,
		report.GeneratedAt.Format(time.RFC3339),
		report.ReportPeriod.StartDate.Format("2006-01-02"),
		report.ReportPeriod.EndDate.Format("2006-01-02"),
		fmt.Sprintf("%d", report.Summary.TotalAccesses),
		fmt.Sprintf("%d", report.Summary.UniqueUsers),
		fmt.Sprintf("%d", report.Summary.SuccessfulAccesses),
		fmt.Sprintf("%d", report.Summary.FailedAccesses),
		fmt.Sprintf("%d", report.Summary.MaskedAccesses),
		fmt.Sprintf("%d", report.Summary.UnmaskedAccesses),
		fmt.Sprintf("%d", report.Summary.CriticalDataAccess),
		fmt.Sprintf("%d", report.Summary.HighDataAccess),
		fmt.Sprintf("%d", report.Summary.DataExports),
		fmt.Sprintf("%.2f", report.Summary.FailureRate),
		fmt.Sprintf("%.2f", report.Summary.UnmaskedRate),
		fmt.Sprintf("%.2f", report.EncryptionStatus.FieldEncryption.EncryptionComplianceRate),
		fmt.Sprintf("%.2f", report.EncryptionStatus.DocumentEncryption.EncryptionComplianceRate),
	}
	if err := csvWriter.Write(row); err != nil {
		return err
	}

	// Write section separator
	csvWriter.Write([]string{})
	csvWriter.Write([]string{"--- By Classification ---"})
	csvWriter.Write([]string{"Classification", "Total", "Users", "Masked", "Unmasked", "Failed"})

	for class, data := range report.ByClassification {
		row := []string{
			class,
			fmt.Sprintf("%d", data.TotalAccesses),
			fmt.Sprintf("%d", data.UniqueUsers),
			fmt.Sprintf("%d", data.MaskedAccess),
			fmt.Sprintf("%d", data.UnmaskedAccess),
			fmt.Sprintf("%d", data.FailedAccess),
		}
		csvWriter.Write(row)
	}

	// Write user section
	csvWriter.Write([]string{})
	csvWriter.Write([]string{"--- By User (Top 50) ---"})
	csvWriter.Write([]string{"User ID", "Total", "Critical", "Unmasked", "Failed", "Resource Types", "Last Access"})

	for _, user := range report.ByUser {
		row := []string{
			user.UserID,
			fmt.Sprintf("%d", user.TotalAccesses),
			fmt.Sprintf("%d", user.CriticalDataAccesses),
			fmt.Sprintf("%d", user.UnmaskedAccesses),
			fmt.Sprintf("%d", user.FailedAccesses),
			strings.Join(user.ResourceTypes, "; "),
			user.LastAccess,
		}
		csvWriter.Write(row)
	}

	// Write anomalies section
	if len(report.Anomalies) > 0 {
		csvWriter.Write([]string{})
		csvWriter.Write([]string{"--- Anomalies ---"})
		csvWriter.Write([]string{"Type", "Severity", "Description", "User ID", "Details"})

		for _, anomaly := range report.Anomalies {
			row := []string{
				anomaly.Type,
				anomaly.Severity,
				anomaly.Description,
				anomaly.UserID,
				anomaly.Details,
			}
			csvWriter.Write(row)
		}
	}

	return nil
}

// ExportToJSON exports the report to JSON format
func (s *SensitiveDataReportService) ExportToJSON(report *SensitiveDataAccessReport, writer io.Writer) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}
