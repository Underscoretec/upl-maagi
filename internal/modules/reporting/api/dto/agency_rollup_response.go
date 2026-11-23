package dto

import (
	"encoding/json"
	"fmt"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
)

// AgencyRollupJobLinks holds the HATEOAS links for a job response.
// All fields use explicit json:"snake_case" tags (memory feedback_api_snake_case).
type AgencyRollupJobLinks struct {
	Self   string `json:"self"`
	Result string `json:"result"`
}

// AgencyRollupJobResponse is the public API shape for a ReportExecution created
// through the agency rollup submission flow. It maps to both the 202 submission
// response and the GET status snapshot response.
//
// All fields use explicit json:"snake_case" tags (memory feedback_api_snake_case).
type AgencyRollupJobResponse struct {
	JobID           string                          `json:"job_id"`
	ReportType      string                          `json:"report_type"`
	Granularity     string                          `json:"granularity"`
	Format          string                          `json:"format"`
	Status          reportingDomain.ExecutionStatus `json:"status"`
	SubmittedAt     time.Time                       `json:"submitted_at"`
	SubmittedBy     string                          `json:"submitted_by"`
	StartedAt       *time.Time                      `json:"started_at,omitempty"`
	CompletedAt     *time.Time                      `json:"completed_at,omitempty"`
	DurationMS      *int64                          `json:"duration_ms,omitempty"`
	RowCount        int64                           `json:"row_count,omitempty"`
	ResultURL       string                          `json:"result_url,omitempty"`
	ResultExpiresAt *time.Time                      `json:"result_expires_at,omitempty"`
	ResultData      json.RawMessage                 `json:"result_data,omitempty"`
	ErrorMessage    string                          `json:"error_message,omitempty"`
	Params          json.RawMessage                 `json:"params,omitempty"`
	Inlined         bool                            `json:"inlined,omitempty"`
	Links           AgencyRollupJobLinks            `json:"_links"`
}

// ToAgencyRollupJobResponse maps a domain ReportExecution to its public API shape.
// inlined=true means the result was computed synchronously and result_data is already
// populated; in that case we include it in the response.
func ToAgencyRollupJobResponse(exec *reportingDomain.ReportExecution, inlined bool) AgencyRollupJobResponse {
	// Links point at the canonical /reporting/jobs surface (the legacy
	// /analytics/agency/reports alias is deprecated).
	selfURL := fmt.Sprintf("/api/v1/reporting/jobs/%s", exec.ID.String())
	resultURL := fmt.Sprintf("/api/v1/reporting/jobs/%s/result", exec.ID.String())

	submittedBy := exec.ExecutedBy.String()
	if exec.SubmittedByUserID != nil {
		submittedBy = exec.SubmittedByUserID.String()
	}

	resp := AgencyRollupJobResponse{
		JobID:           exec.ID.String(),
		ReportType:      exec.ReportType,
		Granularity:     exec.Granularity,
		Format:          exec.Format,
		Status:          exec.Status,
		SubmittedAt:     exec.StartedAt,
		SubmittedBy:     submittedBy,
		RowCount:        exec.ResultCount,
		ErrorMessage:    exec.ErrorMessage,
		Params:          exec.Parameters,
		ResultExpiresAt: exec.ResultExpiresAt,
		Links: AgencyRollupJobLinks{
			Self:   selfURL,
			Result: resultURL,
		},
	}

	// started_at is always set (the service records it at row creation time).
	resp.StartedAt = &exec.StartedAt

	if exec.CompletedAt != nil {
		resp.CompletedAt = exec.CompletedAt
		durationMS := exec.Duration / int64(time.Millisecond)
		resp.DurationMS = &durationMS
	}

	if exec.OutputURL != "" {
		resp.ResultURL = resultURL // always the API URL, not the raw storage URL
	} else if exec.Status == reportingDomain.StatusCompleted {
		resp.ResultURL = resultURL
	}

	// For inlined responses, include result_data so the client doesn't need an
	// additional GET /result request. `inlined` is surfaced explicitly so
	// callers detect the fast path from the body (the endpoint is always 202).
	resp.Inlined = inlined
	if inlined {
		resp.ResultData = exec.ResultData
	}

	return resp
}

// ---------------------------------------------------------------------------
// Catalogue response types
// ---------------------------------------------------------------------------

// AgencyRollupCatalogueEntry describes one report type in the static catalogue.
// All fields use explicit json:"snake_case" tags (memory feedback_api_snake_case).
type AgencyRollupCatalogueEntry struct {
	ID                     string   `json:"id"`
	DisplayNameKey         string   `json:"display_name_key"`
	DescriptionKey         string   `json:"description_key"`
	SupportedGranularities []string `json:"supported_granularities"`
	SupportedFormats       []string `json:"supported_formats"`
	ParamsSchemaRef        string   `json:"params_schema_ref"`
}

// AgencyRollupCatalogueResponse wraps the list of catalogue entries.
// All fields use explicit json:"snake_case" tags (memory feedback_api_snake_case).
type AgencyRollupCatalogueResponse struct {
	ReportTypes []AgencyRollupCatalogueEntry `json:"report_types"`
}

// staticCatalogue is the hardcoded catalogue returned by GET .../catalogue.
// It never changes at runtime — it is the exhaustive list of v1 report types.
var staticCatalogue = AgencyRollupCatalogueResponse{
	ReportTypes: []AgencyRollupCatalogueEntry{
		{
			ID:                     "renter_balances",
			DisplayNameKey:         "reports.agency.renter_balances.display_name",
			DescriptionKey:         "reports.agency.renter_balances.description",
			SupportedGranularities: []string{"rollup", "detail"},
			SupportedFormats:       []string{"json", "csv"},
			ParamsSchemaRef:        "/api/v1/analytics/agency/reports/catalogue/renter_balances/params",
		},
		{
			ID:                     "owner_disbursements",
			DisplayNameKey:         "reports.agency.owner_disbursements.display_name",
			DescriptionKey:         "reports.agency.owner_disbursements.description",
			SupportedGranularities: []string{"rollup", "detail"},
			SupportedFormats:       []string{"json", "csv"},
			ParamsSchemaRef:        "/api/v1/analytics/agency/reports/catalogue/owner_disbursements/params",
		},
		{
			ID:                     "expenses_by_bearer",
			DisplayNameKey:         "reports.agency.expenses_by_bearer.display_name",
			DescriptionKey:         "reports.agency.expenses_by_bearer.description",
			SupportedGranularities: []string{"rollup", "detail"},
			SupportedFormats:       []string{"json", "csv"},
			ParamsSchemaRef:        "/api/v1/analytics/agency/reports/catalogue/expenses_by_bearer/params",
		},
	},
}

// GetStaticCatalogue returns the immutable report type catalogue.
func GetStaticCatalogue() AgencyRollupCatalogueResponse {
	return staticCatalogue
}
