package domain

import (
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// DeductionType represents the type of settlement deduction
type DeductionType string

const (
	DeductionTypeUnpaidRent     DeductionType = "unpaid_rent"
	DeductionTypeLateFees       DeductionType = "late_fees"
	DeductionTypeRepairCost     DeductionType = "repair_cost"
	DeductionTypeUtilityBill    DeductionType = "utility_bill"
	DeductionTypeCleaningFee    DeductionType = "cleaning_fee"
	DeductionTypeKeyReplacement DeductionType = "key_replacement"
	DeductionTypeLeaseBreakFee  DeductionType = "lease_break_fee"
	DeductionTypeOther          DeductionType = "other"
)

// ValidDeductionTypes returns all valid deduction types
var ValidDeductionTypes = map[DeductionType]bool{
	DeductionTypeUnpaidRent:     true,
	DeductionTypeLateFees:       true,
	DeductionTypeRepairCost:     true,
	DeductionTypeUtilityBill:    true,
	DeductionTypeCleaningFee:    true,
	DeductionTypeKeyReplacement: true,
	DeductionTypeLeaseBreakFee:  true,
	DeductionTypeOther:          true,
}

// SettlementDeduction represents a single deduction from the security deposit
type SettlementDeduction struct {
	Type                 DeductionType `json:"type"`
	Description          string        `json:"description"`
	Amount               domain.Money  `json:"amount"`
	Reference            string        `json:"reference,omitempty"`
	DocumentURL          string        `json:"document_url,omitempty"`
	AcknowledgedByRenter bool          `json:"acknowledged_by_renter"`
}

// Validate ensures the deduction is valid
func (d *SettlementDeduction) Validate() error {
	if !ValidDeductionTypes[d.Type] {
		return fmt.Errorf("invalid_deduction_type: %s", d.Type)
	}
	if d.Description == "" {
		return fmt.Errorf("deduction_description_required")
	}
	if d.Amount.Amount <= 0 {
		return fmt.Errorf("deduction_amount_must_be_positive")
	}
	return nil
}

// SettlementCalculation is a value object representing the "solde de tout compte"
// calculation for a terminated lease. It is not persisted — it is computed on demand
// and published as a domain event when finalized.
type SettlementCalculation struct {
	LeaseID             domain.ID             `json:"lease_id"`
	RenterID            domain.ID             `json:"renter_id"`
	OwnerID             domain.ID             `json:"owner_id"`
	PropertyID          domain.ID             `json:"property_id"`
	UnitID              *domain.ID            `json:"unit_id,omitempty"`
	TerminationDate     time.Time             `json:"termination_date"`
	ExitInventoryDate   *time.Time            `json:"exit_inventory_date,omitempty"`
	SecurityDepositHeld domain.Money          `json:"security_deposit_held"`
	Deductions          []SettlementDeduction `json:"deductions"`
	DeductionsTotal     domain.Money          `json:"deductions_total"`
	NetBalance          domain.Money          `json:"net_balance"`
	CalculatedBy        domain.ID             `json:"calculated_by"`
	CalculatedAt        time.Time             `json:"calculated_at"`
	Notes               string                `json:"notes,omitempty"`
	Finalized           bool                  `json:"finalized"`
}

// NewSettlementCalculation creates a new settlement calculation for a terminated lease
func NewSettlementCalculation(
	leaseID, renterID, ownerID, propertyID domain.ID,
	unitID *domain.ID,
	terminationDate time.Time,
	exitInventoryDate *time.Time,
	securityDepositHeld domain.Money,
	calculatedBy domain.ID,
) (*SettlementCalculation, error) {
	if leaseID.IsEmpty() {
		return nil, fmt.Errorf("invalid_lease_id")
	}
	if renterID.IsEmpty() {
		return nil, fmt.Errorf("invalid_renter_id")
	}
	if ownerID.IsEmpty() {
		return nil, fmt.Errorf("invalid_owner_id")
	}
	if propertyID.IsEmpty() {
		return nil, fmt.Errorf("invalid_property_id")
	}
	if terminationDate.IsZero() {
		return nil, fmt.Errorf("invalid_termination_date")
	}
	if calculatedBy.IsEmpty() {
		return nil, fmt.Errorf("invalid_calculated_by")
	}

	currency := securityDepositHeld.Currency
	if currency == "" {
		currency = "XOF"
	}

	return &SettlementCalculation{
		LeaseID:             leaseID,
		RenterID:            renterID,
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		UnitID:              unitID,
		TerminationDate:     terminationDate,
		ExitInventoryDate:   exitInventoryDate,
		SecurityDepositHeld: securityDepositHeld,
		Deductions:          make([]SettlementDeduction, 0),
		DeductionsTotal:     domain.Money{Amount: 0, Currency: currency},
		NetBalance:          domain.Money{Amount: securityDepositHeld.Amount, Currency: currency},
		CalculatedBy:        calculatedBy,
		CalculatedAt:        time.Now(),
		Finalized:           false,
	}, nil
}

// AddDeduction adds a deduction to the settlement calculation and recalculates
func (sc *SettlementCalculation) AddDeduction(deduction SettlementDeduction) error {
	if sc.Finalized {
		return fmt.Errorf("settlement_already_finalized")
	}

	if err := deduction.Validate(); err != nil {
		return err
	}

	if deduction.Amount.Currency != sc.SecurityDepositHeld.Currency {
		return fmt.Errorf("currency_mismatch: deduction currency %s does not match settlement currency %s",
			deduction.Amount.Currency, sc.SecurityDepositHeld.Currency)
	}

	sc.Deductions = append(sc.Deductions, deduction)
	sc.Calculate()
	return nil
}

// Calculate computes DeductionsTotal and NetBalance from the current deductions
// NetBalance = SecurityDepositHeld - DeductionsTotal
// Positive NetBalance = agency owes renter (refund)
// Negative NetBalance = renter owes agency (debt)
func (sc *SettlementCalculation) Calculate() {
	currency := sc.SecurityDepositHeld.Currency
	total := int64(0)
	for _, d := range sc.Deductions {
		total += d.Amount.Amount
	}
	sc.DeductionsTotal = domain.Money{Amount: total, Currency: currency}
	sc.NetBalance = domain.Money{
		Amount:   sc.SecurityDepositHeld.Amount - total,
		Currency: currency,
	}
}

// Finalize marks the settlement as finalized, preventing further modifications
func (sc *SettlementCalculation) Finalize() error {
	if sc.Finalized {
		return fmt.Errorf("settlement_already_finalized")
	}
	sc.Calculate()
	sc.Finalized = true
	return nil
}

// IsRefundDue returns true if the agency owes the renter money (positive net balance)
func (sc *SettlementCalculation) IsRefundDue() bool {
	return sc.NetBalance.Amount > 0
}

// IsPaymentDue returns true if the renter owes the agency money (negative net balance)
func (sc *SettlementCalculation) IsPaymentDue() bool {
	return sc.NetBalance.Amount < 0
}

// IsZeroBalance returns true if the settlement is exactly balanced
func (sc *SettlementCalculation) IsZeroBalance() bool {
	return sc.NetBalance.Amount == 0
}

// GetAmountOwedByRenter returns the absolute amount the renter owes (only if negative balance)
func (sc *SettlementCalculation) GetAmountOwedByRenter() domain.Money {
	if sc.NetBalance.Amount >= 0 {
		return domain.Money{Amount: 0, Currency: sc.NetBalance.Currency}
	}
	return domain.Money{Amount: -sc.NetBalance.Amount, Currency: sc.NetBalance.Currency}
}

// GetRefundAmount returns the amount to refund to the renter (only if positive balance)
func (sc *SettlementCalculation) GetRefundAmount() domain.Money {
	if sc.NetBalance.Amount <= 0 {
		return domain.Money{Amount: 0, Currency: sc.NetBalance.Currency}
	}
	return sc.NetBalance
}
