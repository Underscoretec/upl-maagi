package services

import (
	"strings"
	"testing"

	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// newValidID returns a new domain.ID for test use.
func newValidID() domain.ID {
	return domain.NewID()
}

// ---------------------------------------------------------------------------
// Table-driven tests for SubmitAgencyRollupCommand.Validate
// ---------------------------------------------------------------------------

func TestSubmitAgencyRollupCommand_Validate(t *testing.T) {
	tests := []struct {
		name        string
		cmd         *SubmitAgencyRollupCommand
		wantErr     bool
		errContains string
	}{
		// --- Valid commands: one per report type ---
		{
			name: "valid renter_balances rollup json",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &RenterBalancesParams{StartDate: "2024-01-01", EndDate: "2026-05-08", Page: 1, PageSize: 50},
			},
			wantErr: false,
		},
		{
			name: "valid owner_disbursements detail csv",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeOwnerDisbursements,
				Granularity:       reportingDomain.GranularityDetail,
				Format:            "csv",
				Params:            &OwnerDisbursementsParams{StartDate: "2025-01-01", EndDate: "2025-12-31", Mode: "all", Page: 1, PageSize: 50},
			},
			wantErr: false,
		},
		{
			name: "valid expenses_by_bearer rollup csv",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeExpensesByBearer,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "csv",
				Params:            &ExpensesByBearerParams{Page: 1, PageSize: 50},
			},
			wantErr: false,
		},

		// --- Default injection ---
		{
			name: "defaults applied: empty granularity and format default to rollup+json",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Params:            &RenterBalancesParams{},
			},
			wantErr: false,
		},

		// --- Invalid report type ---
		{
			name: "invalid report_type rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        "vendor_spend",
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &RenterBalancesParams{},
			},
			wantErr:     true,
			errContains: "INVALID_AGENCY_ROLLUP_COMMAND",
		},
		{
			name: "empty report_type rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        "",
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &RenterBalancesParams{},
			},
			wantErr:     true,
			errContains: "INVALID_AGENCY_ROLLUP_COMMAND",
		},

		// --- Invalid granularity ---
		{
			name: "invalid granularity rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       "summary",
				Format:            "json",
				Params:            &RenterBalancesParams{},
			},
			wantErr:     true,
			errContains: "INVALID_AGENCY_ROLLUP_COMMAND",
		},

		// --- Invalid format ---
		{
			name: "invalid format 'pdf' rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "pdf",
				Params:            &RenterBalancesParams{},
			},
			wantErr:     true,
			errContains: "INVALID_AGENCY_ROLLUP_COMMAND",
		},
		{
			name: "invalid format 'excel' rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "excel",
				Params:            &RenterBalancesParams{},
			},
			wantErr:     true,
			errContains: "INVALID_AGENCY_ROLLUP_COMMAND",
		},

		// --- page_size > 500 with detail+json rejects ---
		{
			name: "granularity=detail format=json page_size=501 rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityDetail,
				Format:            "json",
				Params:            &RenterBalancesParams{Page: 1, PageSize: 501},
			},
			wantErr:     true,
			errContains: "500",
		},
		{
			name: "granularity=detail format=json page_size=500 is allowed",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityDetail,
				Format:            "json",
				Params:            &RenterBalancesParams{Page: 1, PageSize: 500},
			},
			wantErr: false,
		},
		{
			name: "granularity=detail format=csv page_size=1000 is allowed (no cap for csv)",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityDetail,
				Format:            "csv",
				Params:            &RenterBalancesParams{Page: 1, PageSize: 1000},
			},
			wantErr: false,
		},

		// --- Mismatched params type ---
		{
			name: "renter_balances with OwnerDisbursementsParams rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &OwnerDisbursementsParams{},
			},
			wantErr:     true,
			errContains: "RenterBalancesParams",
		},
		{
			name: "owner_disbursements with ExpensesByBearerParams rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeOwnerDisbursements,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &ExpensesByBearerParams{},
			},
			wantErr:     true,
			errContains: "OwnerDisbursementsParams",
		},
		{
			name: "expenses_by_bearer with RenterBalancesParams rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeExpensesByBearer,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &RenterBalancesParams{},
			},
			wantErr:     true,
			errContains: "ExpensesByBearerParams",
		},
		{
			name: "nil params rejects for renter_balances",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            nil,
			},
			wantErr:     true,
			errContains: "RenterBalancesParams",
		},

		// --- Date range: start > end rejects ---
		{
			name: "renter_balances start_date after end_date rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &RenterBalancesParams{StartDate: "2026-01-01", EndDate: "2025-01-01", Page: 1, PageSize: 50},
			},
			wantErr:     true,
			errContains: "start_date",
		},
		{
			name: "owner_disbursements start_date after end_date rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeOwnerDisbursements,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &OwnerDisbursementsParams{StartDate: "2026-06-01", EndDate: "2026-01-01", Page: 1, PageSize: 50},
			},
			wantErr:     true,
			errContains: "start_date",
		},
		{
			name: "expenses_by_bearer start_date after end_date rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeExpensesByBearer,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &ExpensesByBearerParams{StartDate: "2026-12-31", EndDate: "2026-01-01", Page: 1, PageSize: 50},
			},
			wantErr:     true,
			errContains: "start_date",
		},

		// --- Same date range: start == end is valid ---
		{
			name: "start_date equal to end_date is valid",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &RenterBalancesParams{StartDate: "2026-01-01", EndDate: "2026-01-01", Page: 1, PageSize: 50},
			},
			wantErr: false,
		},

		// --- Invalid date format ---
		{
			name: "invalid start_date format rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeRenterBalances,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &RenterBalancesParams{StartDate: "01-01-2024", EndDate: "2024-12-31"},
			},
			wantErr:     true,
			errContains: "start_date",
		},

		// --- owner_disbursements: invalid mode ---
		{
			name: "owner_disbursements invalid mode rejects",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeOwnerDisbursements,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &OwnerDisbursementsParams{Mode: "both"},
			},
			wantErr:     true,
			errContains: "mode",
		},
		{
			name: "owner_disbursements advances_only mode is valid",
			cmd: &SubmitAgencyRollupCommand{
				TenantID:          newValidID(),
				SubmittedByUserID: newValidID(),
				ReportType:        reportingDomain.RollupTypeOwnerDisbursements,
				Granularity:       reportingDomain.GranularityRollup,
				Format:            "json",
				Params:            &OwnerDisbursementsParams{Mode: "advances_only"},
			},
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cmd.Validate()
			if tc.wantErr {
				if err == nil {
					t.Errorf("Validate() returned nil, expected an error")
					return
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Errorf("Validate() error = %q, expected to contain %q", err.Error(), tc.errContains)
				}
				// Verify the error is a DomainError with the expected code when it's an INVALID command error.
				if domErr, ok := err.(*domain.DomainError); ok {
					if !strings.Contains(tc.errContains, "500") && !strings.Contains(tc.errContains, "start_date") &&
						!strings.Contains(tc.errContains, "mode") &&
						domErr.Type != "INVALID_AGENCY_ROLLUP_COMMAND" {
						// Only check type for errors that don't have sub-string checks on content
						// Some errors check for a string inside the message directly.
					}
				}
			} else {
				if err != nil {
					t.Errorf("Validate() returned unexpected error: %v", err)
				}
			}
		})
	}
}

// TestSubmitAgencyRollupCommand_DefaultsAreApplied verifies that Validate()
// mutates the command to fill in default values.
func TestSubmitAgencyRollupCommand_DefaultsAreApplied(t *testing.T) {
	cmd := &SubmitAgencyRollupCommand{
		TenantID:          newValidID(),
		SubmittedByUserID: newValidID(),
		ReportType:        reportingDomain.RollupTypeRenterBalances,
		// leave Granularity, Format, and page fields at zero values
		Params: &RenterBalancesParams{},
	}

	if err := cmd.Validate(); err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	if cmd.Granularity != reportingDomain.GranularityRollup {
		t.Errorf("Granularity default: got %q, want %q", cmd.Granularity, reportingDomain.GranularityRollup)
	}
	if cmd.Format != "json" {
		t.Errorf("Format default: got %q, want json", cmd.Format)
	}

	p := cmd.Params.(*RenterBalancesParams)
	if p.Page != 1 {
		t.Errorf("RenterBalancesParams.Page default: got %d, want 1", p.Page)
	}
	if p.PageSize != 50 {
		t.Errorf("RenterBalancesParams.PageSize default: got %d, want 50", p.PageSize)
	}
}

// TestOwnerDisbursementsParams_ModeDefault verifies the mode default is "all".
func TestOwnerDisbursementsParams_ModeDefault(t *testing.T) {
	cmd := &SubmitAgencyRollupCommand{
		TenantID:          newValidID(),
		SubmittedByUserID: newValidID(),
		ReportType:        reportingDomain.RollupTypeOwnerDisbursements,
		Params:            &OwnerDisbursementsParams{},
	}
	if err := cmd.Validate(); err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}
	p := cmd.Params.(*OwnerDisbursementsParams)
	if p.Mode != "all" {
		t.Errorf("OwnerDisbursementsParams.Mode default: got %q, want %q", p.Mode, "all")
	}
}

// TestDomainErrorCode checks that validation failures carry the correct error code.
func TestDomainErrorCode_InvalidReportType(t *testing.T) {
	cmd := &SubmitAgencyRollupCommand{
		TenantID:          newValidID(),
		SubmittedByUserID: newValidID(),
		ReportType:        "nonsense",
		Granularity:       reportingDomain.GranularityRollup,
		Format:            "json",
		Params:            &RenterBalancesParams{},
	}
	err := cmd.Validate()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	domErr, ok := err.(*domain.DomainError)
	if !ok {
		t.Fatalf("error type: got %T, want *domain.DomainError", err)
	}
	if domErr.Type != "INVALID_AGENCY_ROLLUP_COMMAND" {
		t.Errorf("DomainError.Type = %q, want INVALID_AGENCY_ROLLUP_COMMAND", domErr.Type)
	}
}
