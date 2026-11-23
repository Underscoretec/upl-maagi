package dto

import (
	"encoding/json"
	"fmt"

	rollupCmds "maagi/internal/modules/reporting/application/commands"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// SubmitAgencyRollupRequest is the HTTP request body for
// POST /api/v1/analytics/agency/reports.
//
// All fields use explicit json:"snake_case" tags (memory feedback_api_snake_case).
type SubmitAgencyRollupRequest struct {
	ReportType  string          `json:"report_type"`
	Granularity string          `json:"granularity"`
	Format      string          `json:"format"`
	Params      json.RawMessage `json:"params"`
}

// ToCommand converts the HTTP request into a validated SubmitAgencyRollupCommand,
// filling in tenantID and userID from the JWT context.
//
// It parses the discriminated Params field based on report_type, defaulting to an
// empty params struct when the caller omits the field entirely.
func (r *SubmitAgencyRollupRequest) ToCommand(tenantID, userID domain.ID) (rollupCmds.SubmitAgencyRollupCommand, error) {
	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:          tenantID,
		SubmittedByUserID: userID,
		ReportType:        reportingDomain.AgencyRollupReportType(r.ReportType),
		Granularity:       reportingDomain.AgencyRollupGranularity(r.Granularity),
		Format:            r.Format,
	}

	// Parse the per-type params. We need the report_type to know which struct to
	// unmarshal into. Validate() on the command will catch an invalid report_type
	// with a nice error message, so we only need to handle known types here.
	switch cmd.ReportType {
	case reportingDomain.RollupTypeRenterBalances:
		p := &rollupCmds.RenterBalancesParams{}
		if len(r.Params) > 0 {
			if err := json.Unmarshal(r.Params, p); err != nil {
				return rollupCmds.SubmitAgencyRollupCommand{},
					domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
						fmt.Sprintf("failed to parse params for report_type renter_balances: %s", err.Error()))
			}
		}
		cmd.Params = p

	case reportingDomain.RollupTypeOwnerDisbursements:
		p := &rollupCmds.OwnerDisbursementsParams{}
		if len(r.Params) > 0 {
			if err := json.Unmarshal(r.Params, p); err != nil {
				return rollupCmds.SubmitAgencyRollupCommand{},
					domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
						fmt.Sprintf("failed to parse params for report_type owner_disbursements: %s", err.Error()))
			}
		}
		cmd.Params = p

	case reportingDomain.RollupTypeExpensesByBearer:
		p := &rollupCmds.ExpensesByBearerParams{}
		if len(r.Params) > 0 {
			if err := json.Unmarshal(r.Params, p); err != nil {
				return rollupCmds.SubmitAgencyRollupCommand{},
					domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
						fmt.Sprintf("failed to parse params for report_type expenses_by_bearer: %s", err.Error()))
			}
		}
		cmd.Params = p

	default:
		// Unknown report_type — cmd.Validate() will return a clear error.
		cmd.Params = nil
	}

	return cmd, nil
}
