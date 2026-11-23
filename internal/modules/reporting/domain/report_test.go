package domain

import (
	"encoding/json"
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

func TestReport_CanBeExecutedBy(t *testing.T) {
	userID := domain.NewID()
	otherUserID := domain.NewID()

	tests := []struct {
		name     string
		report   *Report
		userID   domain.ID
		userRole string
		expected bool
	}{
		{
			name: "owner can execute",
			report: &Report{
				CreatedBy:  userID,
				Visibility: VisibilityPrivate,
			},
			userID:   userID,
			userRole: "user",
			expected: true,
		},
		{
			name: "public report can be executed by anyone",
			report: &Report{
				CreatedBy:  otherUserID,
				Visibility: VisibilityPublic,
			},
			userID:   userID,
			userRole: "user",
			expected: true,
		},
		{
			name: "tenant report can be executed by admin",
			report: &Report{
				CreatedBy:  otherUserID,
				Visibility: VisibilityTenant,
			},
			userID:   userID,
			userRole: "admin",
			expected: true,
		},
		{
			name: "tenant report can be executed by agent",
			report: &Report{
				CreatedBy:  otherUserID,
				Visibility: VisibilityTenant,
			},
			userID:   userID,
			userRole: "agent",
			expected: true,
		},
		{
			name: "tenant report cannot be executed by regular user",
			report: &Report{
				CreatedBy:  otherUserID,
				Visibility: VisibilityTenant,
			},
			userID:   userID,
			userRole: "user",
			expected: false,
		},
		{
			name: "private report cannot be executed by others",
			report: &Report{
				CreatedBy:  otherUserID,
				Visibility: VisibilityPrivate,
			},
			userID:   userID,
			userRole: "admin",
			expected: false,
		},
		{
			name: "shared report returns false (simplified implementation)",
			report: &Report{
				CreatedBy:  otherUserID,
				Visibility: VisibilityShared,
			},
			userID:   userID,
			userRole: "user",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.report.CanBeExecutedBy(tt.userID, tt.userRole)
			if result != tt.expected {
				t.Errorf("CanBeExecutedBy() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestReport_HasScheduling(t *testing.T) {
	tests := []struct {
		name     string
		report   *Report
		expected bool
	}{
		{
			name: "not scheduled when IsScheduled is false",
			report: &Report{
				IsScheduled: false,
				Schedule:    nil,
			},
			expected: false,
		},
		{
			name: "not scheduled when Schedule is nil",
			report: &Report{
				IsScheduled: true,
				Schedule:    nil,
			},
			expected: false,
		},
		{
			name: "scheduled when both IsScheduled is true and Schedule exists",
			report: &Report{
				IsScheduled: true,
				Schedule:    json.RawMessage(`{"frequency": "daily"}`),
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.report.HasScheduling()
			if result != tt.expected {
				t.Errorf("HasScheduling() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestReportExecution_CalculateDuration(t *testing.T) {
	execution := &ReportExecution{
		Duration: int64(5 * time.Second),
	}

	result := execution.CalculateDuration()
	expected := 5 * time.Second

	if result != expected {
		t.Errorf("CalculateDuration() = %v, want %v", result, expected)
	}
}

func TestReportExecution_StatusMethods(t *testing.T) {
	tests := []struct {
		name     string
		status   ExecutionStatus
		expected map[string]bool
	}{
		{
			name:   "completed status",
			status: StatusCompleted,
			expected: map[string]bool{
				"IsCompleted": true,
				"IsFailed":    false,
				"IsRunning":   false,
			},
		},
		{
			name:   "failed status",
			status: StatusFailed,
			expected: map[string]bool{
				"IsCompleted": false,
				"IsFailed":    true,
				"IsRunning":   false,
			},
		},
		{
			name:   "running status",
			status: StatusRunning,
			expected: map[string]bool{
				"IsCompleted": false,
				"IsFailed":    false,
				"IsRunning":   true,
			},
		},
		{
			name:   "pending status",
			status: StatusPending,
			expected: map[string]bool{
				"IsCompleted": false,
				"IsFailed":    false,
				"IsRunning":   false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			execution := &ReportExecution{Status: tt.status}

			if execution.IsCompleted() != tt.expected["IsCompleted"] {
				t.Errorf("IsCompleted() = %v, want %v", execution.IsCompleted(), tt.expected["IsCompleted"])
			}
			if execution.IsFailed() != tt.expected["IsFailed"] {
				t.Errorf("IsFailed() = %v, want %v", execution.IsFailed(), tt.expected["IsFailed"])
			}
			if execution.IsRunning() != tt.expected["IsRunning"] {
				t.Errorf("IsRunning() = %v, want %v", execution.IsRunning(), tt.expected["IsRunning"])
			}
		})
	}
}

func TestReportExecution_MarkAsCompleted(t *testing.T) {
	startTime := time.Now().Add(-5 * time.Second)
	execution := &ReportExecution{
		StartedAt: startTime,
		Status:    StatusRunning,
	}

	execution.MarkAsCompleted()

	if execution.Status != StatusCompleted {
		t.Errorf("Status = %v, want %v", execution.Status, StatusCompleted)
	}

	if execution.CompletedAt == nil {
		t.Error("CompletedAt should not be nil")
	}

	if execution.Duration <= 0 {
		t.Error("Duration should be greater than 0")
	}

	expectedDuration := execution.CompletedAt.Sub(startTime).Nanoseconds()
	if execution.Duration != expectedDuration {
		t.Errorf("Duration = %v, want %v", execution.Duration, expectedDuration)
	}
}

func TestReportExecution_MarkAsFailed(t *testing.T) {
	startTime := time.Now().Add(-3 * time.Second)
	execution := &ReportExecution{
		StartedAt: startTime,
		Status:    StatusRunning,
	}

	errorMsg := "Database connection failed"
	errorDetails := map[string]interface{}{
		"error_code": "DB_CONNECTION_ERROR",
		"timestamp":  time.Now(),
	}

	execution.MarkAsFailed(errorMsg, errorDetails)

	if execution.Status != StatusFailed {
		t.Errorf("Status = %v, want %v", execution.Status, StatusFailed)
	}

	if execution.CompletedAt == nil {
		t.Error("CompletedAt should not be nil")
	}

	if execution.ErrorMessage != errorMsg {
		t.Errorf("ErrorMessage = %v, want %v", execution.ErrorMessage, errorMsg)
	}

	if execution.ErrorDetails == nil {
		t.Error("ErrorDetails should not be nil")
	}

	if execution.Duration <= 0 {
		t.Error("Duration should be greater than 0")
	}
}

func TestReportExecution_MarkAsRunning(t *testing.T) {
	execution := &ReportExecution{
		Status: StatusPending,
	}

	execution.MarkAsRunning()

	if execution.Status != StatusRunning {
		t.Errorf("Status = %v, want %v", execution.Status, StatusRunning)
	}
}

func TestReportTemplate_IncrementUsage(t *testing.T) {
	template := &ReportTemplate{
		UsageCount: 5,
	}

	template.IncrementUsage()

	if template.UsageCount != 6 {
		t.Errorf("UsageCount = %v, want %v", template.UsageCount, 6)
	}
}

func TestValidateReportType(t *testing.T) {
	tests := []struct {
		name       string
		reportType ReportType
		expected   bool
	}{
		{"valid tabular", ReportTypeTabular, true},
		{"valid chart", ReportTypeChart, true},
		{"valid dashboard", ReportTypeDashboard, true},
		{"valid summary", ReportTypeSummary, true},
		{"valid custom", ReportTypeCustom, true},
		{"invalid type", ReportType("invalid"), false},
		{"empty type", ReportType(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateReportType(tt.reportType)
			if result != tt.expected {
				t.Errorf("ValidateReportType(%v) = %v, want %v", tt.reportType, result, tt.expected)
			}
		})
	}
}

func TestValidateReportCategory(t *testing.T) {
	tests := []struct {
		name     string
		category ReportCategory
		expected bool
	}{
		{"valid financial", CategoryFinancial, true},
		{"valid property", CategoryProperty, true},
		{"valid listing", CategoryListing, true},
		{"valid rental", CategoryRental, true},
		{"valid maintenance", CategoryMaintenance, true},
		{"valid user", CategoryUser, true},
		{"valid analytics", CategoryAnalytics, true},
		{"valid compliance", CategoryCompliance, true},
		{"invalid category", ReportCategory("invalid"), false},
		{"empty category", ReportCategory(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateReportCategory(tt.category)
			if result != tt.expected {
				t.Errorf("ValidateReportCategory(%v) = %v, want %v", tt.category, result, tt.expected)
			}
		})
	}
}

func TestValidateReportVisibility(t *testing.T) {
	tests := []struct {
		name       string
		visibility ReportVisibility
		expected   bool
	}{
		{"valid private", VisibilityPrivate, true},
		{"valid shared", VisibilityShared, true},
		{"valid public", VisibilityPublic, true},
		{"valid tenant", VisibilityTenant, true},
		{"invalid visibility", ReportVisibility("invalid"), false},
		{"empty visibility", ReportVisibility(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateReportVisibility(tt.visibility)
			if result != tt.expected {
				t.Errorf("ValidateReportVisibility(%v) = %v, want %v", tt.visibility, result, tt.expected)
			}
		})
	}
}

func TestValidateExportFormat(t *testing.T) {
	tests := []struct {
		name     string
		format   ExportFormat
		expected bool
	}{
		{"valid json", FormatJSON, true},
		{"valid csv", FormatCSV, true},
		{"valid pdf", FormatPDF, true},
		{"valid excel", FormatExcel, true},
		{"invalid format", ExportFormat("invalid"), false},
		{"empty format", ExportFormat(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateExportFormat(tt.format)
			if result != tt.expected {
				t.Errorf("ValidateExportFormat(%v) = %v, want %v", tt.format, result, tt.expected)
			}
		})
	}
}

func TestReport_TableName(t *testing.T) {
	report := Report{}
	// TableName returns schema-qualified name for proper multi-schema database organization
	expected := "reporting.reports"
	if report.TableName() != expected {
		t.Errorf("TableName() = %v, want %v", report.TableName(), expected)
	}
}

func TestReportExecution_TableName(t *testing.T) {
	execution := ReportExecution{}
	// TableName returns schema-qualified name for proper multi-schema database organization
	expected := "reporting.report_executions"
	if execution.TableName() != expected {
		t.Errorf("TableName() = %v, want %v", execution.TableName(), expected)
	}
}

func TestReportTemplate_TableName(t *testing.T) {
	template := ReportTemplate{}
	// TableName returns schema-qualified name for proper multi-schema database organization
	expected := "reporting.report_templates"
	if template.TableName() != expected {
		t.Errorf("TableName() = %v, want %v", template.TableName(), expected)
	}
}
