// Package commands contains the submission command types for agency-wide
// financial roll-up reports. This package is intentionally separate from the
// services package to break the import cycle:
//
//	services → aggregators (for result types)
//	aggregators → commands (for SubmitAgencyRollupCommand and params)
//	commands → (no dependency on services or aggregators)
package commands

import (
	"fmt"
	"strings"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// SubmitAgencyRollupCommand carries everything needed to enqueue an agency-wide
// financial roll-up job. It is validated by Validate() before being passed to
// AgencyRollupService.Submit.
type SubmitAgencyRollupCommand struct {
	TenantID          domain.ID                               `json:"tenant_id"`
	SubmittedByUserID domain.ID                               `json:"submitted_by_user_id"`
	ReportType        reportingDomain.AgencyRollupReportType  `json:"report_type"`
	Granularity       reportingDomain.AgencyRollupGranularity `json:"granularity"`
	Format            string                                  `json:"format"` // "json" | "csv"
	Params            interface{}                             `json:"params"`
}

// Validate performs all up-front validation on the command.
func (c *SubmitAgencyRollupCommand) Validate() error {
	if c.Granularity == "" {
		c.Granularity = reportingDomain.GranularityRollup
	}
	if c.Format == "" {
		c.Format = "json"
	}

	if !c.ReportType.IsValid() {
		return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
			fmt.Sprintf("report_type %q is not valid; must be one of: %s",
				c.ReportType, joinReportTypes(reportingDomain.ValidAgencyRollupReportTypes)))
	}

	if !c.Granularity.IsValid() {
		return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
			fmt.Sprintf("granularity %q is not valid; must be one of: rollup, detail",
				c.Granularity))
	}

	if c.Format != "json" && c.Format != "csv" {
		return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
			fmt.Sprintf("format %q is not valid; must be json or csv", c.Format))
	}

	switch c.ReportType {
	case reportingDomain.RollupTypeRenterBalances:
		p, ok := c.Params.(*RenterBalancesParams)
		if !ok {
			return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
				"params must be *RenterBalancesParams for report_type renter_balances")
		}
		if err := p.validate(c.Granularity, c.Format); err != nil {
			return err
		}

	case reportingDomain.RollupTypeOwnerDisbursements:
		p, ok := c.Params.(*OwnerDisbursementsParams)
		if !ok {
			return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
				"params must be *OwnerDisbursementsParams for report_type owner_disbursements")
		}
		if err := p.validate(c.Granularity, c.Format); err != nil {
			return err
		}

	case reportingDomain.RollupTypeExpensesByBearer:
		p, ok := c.Params.(*ExpensesByBearerParams)
		if !ok {
			return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
				"params must be *ExpensesByBearerParams for report_type expenses_by_bearer")
		}
		if err := p.validate(c.Granularity, c.Format); err != nil {
			return err
		}
	}

	return nil
}

func joinReportTypes(types []reportingDomain.AgencyRollupReportType) string {
	s := make([]string, len(types))
	for i, t := range types {
		s[i] = string(t)
	}
	return strings.Join(s, ", ")
}

// ---------------------------------------------------------------------------
// Per-type params structs
// ---------------------------------------------------------------------------

// RenterBalancesParams carries submission parameters for report_type=renter_balances.
type RenterBalancesParams struct {
	StartDate      string     `json:"start_date"`
	EndDate        string     `json:"end_date"`
	ImportJobID    *domain.ID `json:"import_job_id"`
	Source         string     `json:"source"`
	Status         []string   `json:"status"`
	RenterID       *domain.ID `json:"renter_id"`
	MinOutstanding *int64     `json:"min_outstanding"`
	Page           int        `json:"page"`
	PageSize       int        `json:"page_size"`
}

func (p *RenterBalancesParams) applyDefaults() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 50
	}
}

func (p *RenterBalancesParams) validate(granularity reportingDomain.AgencyRollupGranularity, format string) error {
	p.applyDefaults()
	if err := validateDateRange(p.StartDate, p.EndDate); err != nil {
		return err
	}
	return validatePageParams(p.Page, p.PageSize, granularity, format)
}

// OwnerDisbursementsParams carries submission parameters for report_type=owner_disbursements.
type OwnerDisbursementsParams struct {
	StartDate   string     `json:"start_date"`
	EndDate     string     `json:"end_date"`
	Mode        string     `json:"mode"` // "advances_only" | "ledger_only" | "all"
	ImportJobID *domain.ID `json:"import_job_id"`
	OwnerID     *domain.ID `json:"owner_id"`
	Page        int        `json:"page"`
	PageSize    int        `json:"page_size"`
}

func (p *OwnerDisbursementsParams) applyDefaults() {
	if p.Mode == "" {
		p.Mode = "all"
	}
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 50
	}
}

func (p *OwnerDisbursementsParams) validate(granularity reportingDomain.AgencyRollupGranularity, format string) error {
	p.applyDefaults()
	switch p.Mode {
	case "advances_only", "ledger_only", "all":
	default:
		return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
			fmt.Sprintf("mode %q is not valid for owner_disbursements; must be advances_only, ledger_only, or all", p.Mode))
	}
	if err := validateDateRange(p.StartDate, p.EndDate); err != nil {
		return err
	}
	return validatePageParams(p.Page, p.PageSize, granularity, format)
}

// ExpensesByBearerParams carries submission parameters for report_type=expenses_by_bearer.
type ExpensesByBearerParams struct {
	StartDate   string     `json:"start_date"`
	EndDate     string     `json:"end_date"`
	BearerType  string     `json:"bearer_type"`
	SourceType  string     `json:"source_type"`
	ImportJobID *domain.ID `json:"import_job_id"`
	Category    []string   `json:"category"`
	Page        int        `json:"page"`
	PageSize    int        `json:"page_size"`
}

func (p *ExpensesByBearerParams) applyDefaults() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 50
	}
}

func (p *ExpensesByBearerParams) validate(granularity reportingDomain.AgencyRollupGranularity, format string) error {
	p.applyDefaults()
	if err := validateDateRange(p.StartDate, p.EndDate); err != nil {
		return err
	}
	return validatePageParams(p.Page, p.PageSize, granularity, format)
}

// ---------------------------------------------------------------------------
// Shared validation helpers
// ---------------------------------------------------------------------------

const dateLayout = "2006-01-02"

func validateDateRange(startDate, endDate string) error {
	if startDate == "" || endDate == "" {
		return nil
	}
	start, err := time.Parse(dateLayout, startDate)
	if err != nil {
		return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
			fmt.Sprintf("start_date %q is not a valid date (expected YYYY-MM-DD)", startDate))
	}
	end, err := time.Parse(dateLayout, endDate)
	if err != nil {
		return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
			fmt.Sprintf("end_date %q is not a valid date (expected YYYY-MM-DD)", endDate))
	}
	if start.After(end) {
		return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
			fmt.Sprintf("start_date %s must not be after end_date %s", startDate, endDate))
	}
	return nil
}

func validatePageParams(page, pageSize int, granularity reportingDomain.AgencyRollupGranularity, format string) error {
	if page < 1 {
		return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND", "page must be >= 1")
	}
	if pageSize < 1 {
		return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND", "page_size must be >= 1")
	}
	if granularity == reportingDomain.GranularityDetail && format == "json" && pageSize > 500 {
		return domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND",
			fmt.Sprintf("page_size %d exceeds the maximum of 500 for granularity=detail + format=json", pageSize))
	}
	return nil
}
