package domain

// lease_settlement.go — the persisted move-out final settlement ("solde de tout
// compte"): an agency-produced Ressources/Dépenses ledger whose signed net can be
// a refund to the renter OR a balance the renter owes. Composes the (ephemeral)
// SettlementCalculation math for the deposit + outstanding, then lets the agency
// add utility bills and restoration works. See
// docs/proposals/agency/move-out-inspection-and-settlement.md §4.

import (
	"context"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// SettlementSection groups a settlement line (all sections are Dépenses; the
// security deposit is the sole Ressource, held on the aggregate).
type SettlementSection string

const (
	SettlementSectionUnpaidRent   SettlementSection = "unpaid_rent"       // Loyer impayé
	SettlementSectionCharges      SettlementSection = "charges"           // Charges locatives / lease-break
	SettlementSectionUtilityBills SettlementSection = "utility_bills"     // Solde factures (CIE/SODECI…)
	SettlementSectionRestoration  SettlementSection = "restoration_works" // Travaux de remise en état
	SettlementSectionOther        SettlementSection = "other"
)

// SettlementLineSource records whether a line was auto-pulled or agency-entered.
type SettlementLineSource string

const (
	SettlementLineSourceAuto   SettlementLineSource = "auto"
	SettlementLineSourceManual SettlementLineSource = "manual"
)

// SettlementStatus is the lifecycle of the solde (agency finalize is the only gate).
type SettlementStatus string

const (
	SettlementStatusDraft     SettlementStatus = "draft"
	SettlementStatusShared    SettlementStatus = "shared"
	SettlementStatusFinalized SettlementStatus = "finalized"
)

// SettlementDirection is the sign of the net solde.
type SettlementDirection string

const (
	SettlementDirectionRefund SettlementDirection = "refund_to_renter" // deposit exceeds charges
	SettlementDirectionOwed   SettlementDirection = "owed_by_renter"   // charges exceed deposit
	SettlementDirectionZero   SettlementDirection = "zero"
)

// SettlementLine is one Dépense line (grouped by Section).
type SettlementLine struct {
	domain.BaseEntity

	SettlementID   domain.ID            `json:"settlement_id"`
	Section        SettlementSection    `json:"section"`
	Label          string               `json:"label"`
	Amount         domain.Money         `json:"amount"`
	Source         SettlementLineSource `json:"source"`
	BaremeRef      string               `json:"bareme_ref,omitempty"`
	EvidenceFileID *domain.ID           `json:"evidence_file_id,omitempty"`
	WorkOrderID    *domain.ID           `json:"work_order_id,omitempty"`
}

// LeaseSettlement is the persisted solde de tout compte aggregate.
type LeaseSettlement struct {
	domain.BaseEntity

	LeaseID           domain.ID        `json:"lease_id"`
	MoveEventID       *domain.ID       `json:"move_event_id,omitempty"`
	RenterID          domain.ID        `json:"renter_id"`
	PropertyID        domain.ID        `json:"property_id"`
	SecurityDeposit   domain.Money     `json:"security_deposit"` // the sole Ressource
	Lines             []SettlementLine `json:"lines"`
	Status            SettlementStatus `json:"status"`
	RefundDeadline    *time.Time       `json:"refund_deadline,omitempty"`
	ExitInspectionRef string           `json:"exit_inspection_ref,omitempty"`
	Notes             string           `json:"notes,omitempty"`
	FinalizedAt       *time.Time       `json:"finalized_at,omitempty"`
}

// Currency returns the settlement currency (deposit's, defaulting XOF).
func (s *LeaseSettlement) Currency() string {
	if s.SecurityDeposit.Currency != "" {
		return s.SecurityDeposit.Currency
	}
	return "XOF"
}

// ExpensesTotal sums all Dépense lines (minor units).
func (s *LeaseSettlement) ExpensesTotal() domain.Money {
	total := int64(0)
	for _, l := range s.Lines {
		total += l.Amount.Amount
	}
	return domain.Money{Amount: total, Currency: s.Currency()}
}

// ResourcesTotal is the security deposit (the sole Ressource today).
func (s *LeaseSettlement) ResourcesTotal() domain.Money {
	return domain.Money{Amount: s.SecurityDeposit.Amount, Currency: s.Currency()}
}

// Solde is Ressources − Dépenses (signed: positive = refund to renter).
func (s *LeaseSettlement) Solde() domain.Money {
	return domain.Money{Amount: s.SecurityDeposit.Amount - s.ExpensesTotal().Amount, Currency: s.Currency()}
}

// Direction classifies the net solde.
func (s *LeaseSettlement) Direction() SettlementDirection {
	net := s.Solde().Amount
	switch {
	case net > 0:
		return SettlementDirectionRefund
	case net < 0:
		return SettlementDirectionOwed
	default:
		return SettlementDirectionZero
	}
}

// IsTerminal reports whether the settlement is finalized (no further edits).
func (s *LeaseSettlement) IsTerminal() bool {
	return s.Status == SettlementStatusFinalized
}

// NormalizeLines trims labels and drops zero/blank lines (keeps the ledger clean).
func (s *LeaseSettlement) NormalizeLines() {
	out := make([]SettlementLine, 0, len(s.Lines))
	for _, l := range s.Lines {
		l.Label = strings.TrimSpace(l.Label)
		if l.Label == "" || l.Amount.Amount == 0 {
			continue
		}
		if l.Section == "" {
			l.Section = SettlementSectionOther
		}
		if l.Source == "" {
			l.Source = SettlementLineSourceManual
		}
		out = append(out, l)
	}
	s.Lines = out
}

// LeaseSettlementRepository persists the move-out settlement aggregate.
type LeaseSettlementRepository interface {
	// FindByMoveEvent returns the settlement for a move-out (nil if none yet).
	FindByMoveEvent(ctx context.Context, tenantID, moveEventID domain.ID) (*LeaseSettlement, error)
	// FindByID returns a settlement by id (nil if absent).
	FindByID(ctx context.Context, tenantID, id domain.ID) (*LeaseSettlement, error)
	// Upsert saves the settlement + replaces its lines (one tx).
	Upsert(ctx context.Context, s *LeaseSettlement) error
}
