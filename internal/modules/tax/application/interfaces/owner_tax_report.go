package interfaces

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// owner_tax_report.go — the reads and writes behind the owner's tax report (property tax redesign P0.5c).

// Report triggers.
const (
	OwnerTaxReportSchedule = "schedule"
	OwnerTaxReportOnDemand = "on_demand"
)

// ReportSetAside is what the owner's funding plans set aside in one month, and what they could not.
type ReportSetAside struct {
	Month     time.Time
	Amount    int64
	Shortfall int64
	Currency  string
}

// ReportOwner is an owner with a tax file in a fiscal year: whether one of their taxpayer profiles is a legal entity
// (the report goes twice a year instead of quarterly) and whether the period's report exists.
type ReportOwner struct {
	OwnerID     domain.ID
	LegalEntity bool
	Reported    bool
}

// OwnerTaxReportRecord is a report generated for an owner: on its schedule (PeriodKey 2026-Q1, 2026-H1) or on demand.
type OwnerTaxReportRecord struct {
	ID         domain.ID
	TenantID   domain.ID
	OwnerID    domain.ID
	FiscalYear int
	PeriodKey  string
	Trigger    string
	DocumentID *domain.ID
	SentAt     *time.Time
	SentTo     string
	CreatedBy  *domain.ID
	CreatedAt  time.Time
}

// OwnerTaxReportRepository stores the reports and reads what only they need.
type OwnerTaxReportRepository interface {
	SetAsidesByMonth(ctx context.Context, tenantID, ownerID domain.ID, fiscalYear int) ([]ReportSetAside, error)
	OwnersWithTaxFiles(ctx context.Context, tenantID domain.ID, fiscalYear int, periodKeys []string) ([]ReportOwner, error)
	// Claim records a report; false when the owner's report of that period exists.
	Claim(ctx context.Context, r OwnerTaxReportRecord) (bool, error)
	SetDocument(ctx context.Context, tenantID, id domain.ID, documentID *domain.ID, sentAt *time.Time, sentTo string) error
	// Release frees a period whose report could not be generated.
	Release(ctx context.Context, tenantID, id domain.ID) error
	Get(ctx context.Context, tenantID, id domain.ID) (*OwnerTaxReportRecord, error)
	List(ctx context.Context, tenantID, ownerID domain.ID) ([]OwnerTaxReportRecord, error)
	ReceiptNumbers(ctx context.Context, tenantID domain.ID, ids []domain.ID) (map[domain.ID]string, error)
	// LatestTaxFileYear returns the latest fiscal year up to maxYear with a tax file (of the owner when given), 0 when none.
	LatestTaxFileYear(ctx context.Context, tenantID domain.ID, ownerID *domain.ID, maxYear int) (int, error)
}
