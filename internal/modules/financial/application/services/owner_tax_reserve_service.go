package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_tax_reserve_service.go — property tax redesign P0.3 step 2 (docs/proposals/owner/tax/
// property-tax-management-redesign.md section 4.3). The posting primitive of the owner's tax reserve: money set
// aside for the owner's property tax stays in the agency client account and is ring-fenced in the ledger
// with the owner_bucket = tax_reserve dimension. Nothing here decides WHEN to set money aside: the deduction
// run (step 3) calls it.
//
// A set-aside posts two owner legs in one transaction, both of category owner_tax_reserve:
//
//	leg 0 (no bucket)     money leaves the owner's available funds   (stored negative)
//	leg 1 (tax_reserve)   money enters the reserve                   (stored positive)
//
// A release posts the mirror pair with category owner_tax_reserve_release. The pair nets to zero, so the owner's
// total balance (and financial.owner_accounts.balance) does not move; the reserve is the sum of the bucketed
// legs and has no stored balance. Leg 0 is also the statement line: the owner statement reads it as a line
// of purpose reserve_held labelled with the plan version.

// ErrTaxReserveInsufficient is returned when a release asks for more than the reserve holds.
var ErrTaxReserveInsufficient = sharedDomain.NewDomainError("tax_reserve_insufficient", "the owner's tax reserve holds less than the amount to release")

// OwnerTaxReserveLedger is the ledger port of the reserve posting.
type OwnerTaxReserveLedger interface {
	PostEntriesCtx(ctx context.Context, entries []*domain.LedgerEntry) error
	GetEntriesByTransactionID(ctx context.Context, transactionID, tenantID sharedDomain.ID) ([]*domain.LedgerEntry, error)
	// SumOwnerTaxReserved is the owner's tax reserve, read from the ledger.
	SumOwnerTaxReserved(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID) (sharedDomain.Money, error)
}

// OwnerTaxReserveService posts set-asides to and releases from an owner's tax reserve.
type OwnerTaxReserveService struct {
	ledger   OwnerTaxReserveLedger
	accounts domain.OwnerAccountRepository
	locker   OwnerAccountPgxWriter // optional row lock on the owner account
	tx       persistence.TxManager
	now      func() time.Time
}

// NewOwnerTaxReserveService builds the service. locker may be nil.
func NewOwnerTaxReserveService(ledger OwnerTaxReserveLedger, accounts domain.OwnerAccountRepository, tx persistence.TxManager, locker OwnerAccountPgxWriter) *OwnerTaxReserveService {
	return &OwnerTaxReserveService{ledger: ledger, accounts: accounts, tx: tx, locker: locker, now: time.Now}
}

// TaxReserveMovement is one set-aside or release.
type TaxReserveMovement struct {
	TenantID sharedDomain.ID
	OwnerID  sharedDomain.ID
	PostedBy sharedDomain.ID
	// Amount is a positive amount in the owner account's currency.
	Amount sharedDomain.Money
	// PlanID, PlanVersionID and PlanVersionNumber identify the approved plan version the movement runs under.
	PlanID            sharedDomain.ID
	PlanVersionID     sharedDomain.ID
	PlanVersionNumber int
	PropertyID        *sharedDomain.ID
	OccurredAt        time.Time // zero means now
	// IdempotencyKey groups the two legs (the ledger transaction id). Posting the same key again changes
	// nothing and returns the original posting with Replayed set.
	IdempotencyKey sharedDomain.ID
}

// TaxReservePosting is the result of a movement.
type TaxReservePosting struct {
	TransactionID sharedDomain.ID
	Replayed      bool
	// Reserved is the owner's tax reserve after the movement.
	Reserved sharedDomain.Money
}

// SetAside moves money from the owner's available funds into the tax reserve.
func (s *OwnerTaxReserveService) SetAside(ctx context.Context, m TaxReserveMovement) (*TaxReservePosting, error) {
	return s.post(ctx, m, true)
}

// Release moves money from the tax reserve back to the owner's available funds.
func (s *OwnerTaxReserveService) Release(ctx context.Context, m TaxReserveMovement) (*TaxReservePosting, error) {
	return s.post(ctx, m, false)
}

func (m TaxReserveMovement) validate() error {
	switch {
	case m.TenantID.IsEmpty() || m.OwnerID.IsEmpty() || m.PostedBy.IsEmpty():
		return sharedDomain.NewDomainError("invalid_tax_reserve_movement", "tenant, owner and poster are required")
	case m.Amount.Amount <= 0 || m.Amount.Currency == "":
		return sharedDomain.NewDomainError("invalid_amount", "amount must be positive and carry a currency")
	case m.IdempotencyKey.IsEmpty():
		return sharedDomain.NewDomainError("invalid_tax_reserve_movement", "an idempotency key is required")
	case m.PlanVersionID.IsEmpty() || m.PlanVersionNumber < 1:
		return sharedDomain.NewDomainError("invalid_tax_reserve_movement", "the plan version is required")
	}
	return nil
}

// ReserveLabel is the statement line label of a movement under a plan version.
func ReserveLabel(setAside bool, planVersion int) string {
	if setAside {
		return "Set aside for property tax (plan v" + strconv.Itoa(planVersion) + ")"
	}
	return "Tax reserve released (plan v" + strconv.Itoa(planVersion) + ")"
}

func (s *OwnerTaxReserveService) post(ctx context.Context, m TaxReserveMovement, setAside bool) (*TaxReservePosting, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	occurred := m.OccurredAt
	if occurred.IsZero() {
		occurred = s.now()
	}
	occurred = occurred.UTC()

	var out *TaxReservePosting
	err := s.tx.WithinTenantTx(ctx, m.TenantID.String(), func(ctx context.Context) error {
		acct, err := s.accounts.GetActiveByOwner(ctx, m.OwnerID, m.TenantID)
		if err != nil {
			return fmt.Errorf("owner account: %w", err)
		}
		if acct.Balance.Currency != "" && acct.Balance.Currency != m.Amount.Currency {
			return sharedDomain.NewDomainError("tax_reserve_currency_mismatch",
				fmt.Sprintf("owner account currency %q does not match amount currency %q", acct.Balance.Currency, m.Amount.Currency))
		}
		if s.locker != nil {
			// Serialize movements for one owner so a release cannot overdraw the reserve.
			if _, err := s.locker.GetByIDForUpdate(ctx, acct.ID, m.TenantID); err != nil {
				return fmt.Errorf("lock owner account: %w", err)
			}
		}
		if prior, err := s.ledger.GetEntriesByTransactionID(ctx, m.IdempotencyKey, m.TenantID); err != nil {
			return err
		} else if len(prior) > 0 {
			reserved, err := s.ledger.SumOwnerTaxReserved(ctx, acct.ID, m.TenantID)
			if err != nil {
				return err
			}
			out = &TaxReservePosting{TransactionID: m.IdempotencyKey, Replayed: true, Reserved: reserved}
			return nil
		}
		before, err := s.ledger.SumOwnerTaxReserved(ctx, acct.ID, m.TenantID)
		if err != nil {
			return err
		}
		if !setAside && before.Amount < m.Amount.Amount {
			return ErrTaxReserveInsufficient
		}

		entries, err := buildTaxReserveLegs(acct.ID, m, setAside, occurred)
		if err != nil {
			return err
		}
		if err := s.ledger.PostEntriesCtx(ctx, entries); err != nil {
			return fmt.Errorf("post tax reserve legs: %w", err)
		}
		after := before.Amount + m.Amount.Amount
		if !setAside {
			after = before.Amount - m.Amount.Amount
		}
		out = &TaxReservePosting{
			TransactionID: m.IdempotencyKey,
			Reserved:      sharedDomain.NewMoneyFromMinorUnits(after, m.Amount.Currency),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// buildTaxReserveLegs builds the two owner legs of a movement.
func buildTaxReserveLegs(accountID sharedDomain.ID, m TaxReserveMovement, setAside bool, occurred time.Time) ([]*domain.LedgerEntry, error) {
	category := domain.CategoryOwnerTaxReserve
	if !setAside {
		category = domain.CategoryOwnerTaxReserveRelease
	}
	label := ReserveLabel(setAside, m.PlanVersionNumber)
	meta, err := json.Marshal(map[string]any{
		"purpose":             string(domain.PurposeReserveHeld),
		"label":               label,
		"plan_id":             m.PlanID.String(),
		"plan_version_id":     m.PlanVersionID.String(),
		"plan_version_number": m.PlanVersionNumber,
	})
	if err != nil {
		return nil, err
	}
	zero := sharedDomain.NewMoneyFromMinorUnits(0, m.Amount.Currency)
	pos := sharedDomain.NewMoneyFromMinorUnits(m.Amount.Amount, m.Amount.Currency)
	neg := sharedDomain.NewMoneyFromMinorUnits(-m.Amount.Amount, m.Amount.Currency)

	// Set-aside: available funds out (leg 0), reserve in (leg 1). Release: the reverse.
	availAmt, availType := neg, domain.LedgerEntryTypePayment
	reserveAmt, reserveType := pos, domain.LedgerEntryTypeCredit
	if !setAside {
		availAmt, availType = pos, domain.LedgerEntryTypeCredit
		reserveAmt, reserveType = neg, domain.LedgerEntryTypePayment
	}

	mk := func(leg int16, et domain.LedgerEntryType, amt sharedDomain.Money, desc string, bucket *domain.OwnerBucket) (*domain.LedgerEntry, error) {
		e, err := domain.NewLedgerEntry(accountID, domain.AccountTypeOwner, et, category, desc, amt, zero,
			m.IdempotencyKey, m.TenantID, m.PostedBy, occurred)
		if err != nil {
			return nil, err
		}
		e.OwnerBucket = bucket
		e.WithSource(domain.SourceTypeOwnerTaxReserve, m.PlanVersionID).WithLegIndex(leg).WithMetadata(sharedDomain.JSONRaw(meta))
		if m.PropertyID != nil {
			e.WithProperty(*m.PropertyID)
		}
		return e, nil
	}
	bucket := domain.OwnerBucketTaxReserve
	leg0, err := mk(0, availType, availAmt, label, nil)
	if err != nil {
		return nil, err
	}
	leg1, err := mk(1, reserveType, reserveAmt, label+" — reserve", &bucket)
	if err != nil {
		return nil, err
	}
	return []*domain.LedgerEntry{leg0, leg1}, nil
}

// ReservedForAccount is the owner account's tax reserve, read from the ledger.
func (s *OwnerTaxReserveService) ReservedForAccount(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return s.ledger.SumOwnerTaxReserved(ctx, ownerAccountID, tenantID)
}

// ReservedForOwner is the owner's tax reserve, read from the ledger; zero when the owner has no account.
func (s *OwnerTaxReserveService) ReservedForOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	acct, err := s.accounts.GetActiveByOwner(ctx, ownerID, tenantID)
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("owner account: %w", err)
	}
	return s.ledger.SumOwnerTaxReserved(ctx, acct.ID, tenantID)
}
