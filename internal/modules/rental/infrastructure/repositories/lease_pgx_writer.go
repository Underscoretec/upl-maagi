package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// lease_pgx_writer.go — ADDITIVE pgx write primitives for LeaseRepositoryImpl,
// added ALONGSIDE the GORM Create/Update in lease_repository.go (untouched). No
// caller is flipped in this stage; these methods are dormant until a caller
// opts into the pgx unit-of-work.
//
// The column set mirrors exactly what GORM's Create/Save persists for the
// rental.leases table: every non-`` / non-read-only (``) field
// on the Lease aggregate. Associations (Renter, Parties, RentPayments) are
// separate tables and are NOT written here, matching a bare row Create.
//
// Raw pgx (not sqlc) keeps the rental module free of new sqlc scaffolding for
// this table and mirrors the engagement/expense/disbursement writers.

// CreateOnTx inserts a new lease on a pgx transaction. Mirrors the GORM
// Create's column set. created_at/updated_at are stamped defensively if zero
// (the GORM path relied on autoCreateTime/autoUpdateTime).
func (r *LeaseRepositoryImpl) CreateOnTx(ctx context.Context, tx pgx.Tx, l *rentalDomain.Lease) error {
	monthlyRent, err := marshalLeaseJSONB(l.MonthlyRent)
	if err != nil {
		return err
	}
	securityDeposit, err := marshalLeaseJSONB(l.SecurityDeposit)
	if err != nil {
		return err
	}
	terms, err := marshalLeaseJSONB(l.LeaseTerms)
	if err != nil {
		return err
	}
	metadata, err := marshalLeaseJSONB(l.RentalConditions)
	if err != nil {
		return err
	}
	creditBalance, err := marshalLeaseJSONBPtr(l.CreditBalance)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	if l.CreatedAt.IsZero() {
		l.CreatedAt = now
	}
	if l.UpdatedAt.IsZero() {
		l.UpdatedAt = now
	}
	updatedBy := l.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = l.CreatedBy
	}

	withholdingFrom, withholdingTo := leaseWithholdingDates(l)
	const q = `
		INSERT INTO rental.leases
			(id, tenant_id, lease_number, property_id, engagement_id, unit_id, renter_id,
			 monthly_rent, security_deposit, start_date, end_date, signed_at,
			 move_in_date, move_out_date, terms, metadata, credit_balance,
			 import_grandfathered_at, lease_type, status, billing_mode,
			 first_payment_composition_choice, billing_anchor_date, contract_url,
			 send_portal_invite, special_conditions, termination_date,
			 created_by, updated_by, created_at, updated_at, deposit_custody,
			 withholding_from, withholding_to)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,
			$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34)`
	if _, err := tx.Exec(ctx, q,
		l.ID.String(), l.TenantID.String(), l.LeaseNumber, l.PropertyID.String(),
		leaseIDPtr(l.EngagementID), leaseIDPtr(l.UnitID), leaseIDPtr(l.RenterID),
		monthlyRent, securityDeposit, l.StartDate, l.EndDate, l.SignedDate,
		l.MoveInDate, l.MoveOutDate, terms, metadata, creditBalance,
		l.ImportGrandfatheredAt, l.LeaseType, leaseOrDefault(string(l.Status), "pending"), leaseOrDefault(string(l.BillingMode), "schedule"),
		leaseOrDefault(l.FirstPaymentCompositionChoice, "enregistrement"), l.BillingAnchorDate, l.ContractURL,
		l.SendPortalInvite, l.TerminationReason, l.TerminationDate,
		l.CreatedBy.String(), updatedBy.String(), l.CreatedAt, l.UpdatedAt,
		leaseOrDefault(string(l.DepositCustody), string(rentalDomain.DepositHeldByAgency)),
		withholdingFrom, withholdingTo,
	); err != nil {
		return fmt.Errorf("create lease (pgx): %w", err)
	}
	return nil
}

// UpdateOnTx persists changes to an existing lease on a pgx transaction, scoped
// by id AND tenant_id (RLS also scopes tenant). Mirrors the GORM Save's mutable
// column set and stamps updated_at, matching autoUpdateTime.
func (r *LeaseRepositoryImpl) UpdateOnTx(ctx context.Context, tx pgx.Tx, l *rentalDomain.Lease) error {
	monthlyRent, err := marshalLeaseJSONB(l.MonthlyRent)
	if err != nil {
		return err
	}
	securityDeposit, err := marshalLeaseJSONB(l.SecurityDeposit)
	if err != nil {
		return err
	}
	terms, err := marshalLeaseJSONB(l.LeaseTerms)
	if err != nil {
		return err
	}
	metadata, err := marshalLeaseJSONB(l.RentalConditions)
	if err != nil {
		return err
	}
	creditBalance, err := marshalLeaseJSONBPtr(l.CreditBalance)
	if err != nil {
		return err
	}

	l.UpdatedAt = time.Now().UTC()
	updatedBy := l.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = l.CreatedBy
	}

	withholdingFrom, withholdingTo := leaseWithholdingDates(l)
	const q = `
		UPDATE rental.leases SET
			lease_number = $2, property_id = $3, engagement_id = $4, unit_id = $5,
			renter_id = $6, monthly_rent = $7, security_deposit = $8, start_date = $9,
			end_date = $10, signed_at = $11, move_in_date = $12, move_out_date = $13,
			terms = $14, metadata = $15, credit_balance = $16,
			import_grandfathered_at = $17, lease_type = $18, status = $19,
			billing_mode = $20, first_payment_composition_choice = $21,
			billing_anchor_date = $22, contract_url = $23, send_portal_invite = $24,
			special_conditions = $25, termination_date = $26, updated_by = $27,
			updated_at = $28, deposit_custody = $30,
			withholding_from = $31, withholding_to = $32
		WHERE id = $1 AND tenant_id = $29`
	ct, err := tx.Exec(ctx, q,
		l.ID.String(), l.LeaseNumber, l.PropertyID.String(), leaseIDPtr(l.EngagementID),
		leaseIDPtr(l.UnitID), leaseIDPtr(l.RenterID), monthlyRent, securityDeposit,
		l.StartDate, l.EndDate, l.SignedDate, l.MoveInDate, l.MoveOutDate,
		terms, metadata, creditBalance, l.ImportGrandfatheredAt,
		l.LeaseType, leaseOrDefault(string(l.Status), "pending"), leaseOrDefault(string(l.BillingMode), "schedule"),
		leaseOrDefault(l.FirstPaymentCompositionChoice, "enregistrement"), l.BillingAnchorDate, l.ContractURL,
		l.SendPortalInvite, l.TerminationReason, l.TerminationDate,
		updatedBy.String(), l.UpdatedAt, l.TenantID.String(),
		leaseOrDefault(string(l.DepositCustody), string(rentalDomain.DepositHeldByAgency)),
		withholdingFrom, withholdingTo,
	)
	if err != nil {
		return fmt.Errorf("update lease (pgx): %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.NewNotFoundError("Lease", l.ID.String())
	}
	return nil
}

// CreateCtx is the ctx-only sibling of CreateOnTx: it composes into a caller's
// ambient pgx tx when present, else opens its own tenant-scoped tx.
func (r *LeaseRepositoryImpl) CreateCtx(ctx context.Context, l *rentalDomain.Lease) error {
	return database.InTenantTx(ctx, r.pilotPool, l.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, l)
		})
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx.
func (r *LeaseRepositoryImpl) UpdateCtx(ctx context.Context, l *rentalDomain.Lease) error {
	return database.InTenantTx(ctx, r.pilotPool, l.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, l)
		})
}

// leaseOrDefault mirrors GORM's `default:` tag behavior: GORM omits an empty
// string field that has a default tag, so the DB default applies. The pgx writer
// sends every column explicitly, so an empty value would be written literally.
// For status (a rental.lease_status enum), an empty string is an invalid enum input;
// for billing_mode / first_payment_composition_choice (NOT NULL varchar with a
// non-empty DB default), an empty value diverges from the GORM-persisted row.
// Coalescing empty → the column's DB default reproduces the GORM-persisted value.
//
// NOTE: lease_type also has a CHECK constraint but has NO DB default, so there is
// no safe value to coalesce to — it is always set by the domain constructor and
// an empty value fails NOT NULL identically on both the GORM and pgx paths.
func leaseOrDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// leaseIDPtr renders an optional *domain.ID for a nullable uuid column: nil
// pointer → SQL NULL (pgx encodes nil), else the uuid string.
func leaseIDPtr(id *domain.ID) interface{} {
	if id == nil {
		return nil
	}
	return id.String()
}

// marshalLeaseJSONB renders a value object for a NOT NULL jsonb column. The
// lease value objects (Money, LeaseTerms, RentalConditions) all serialise via
// plain json.Marshal, matching their driver.Valuer implementations.
func marshalLeaseJSONB(v interface{}) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal lease jsonb: %w", err)
	}
	return b, nil
}

// marshalLeaseJSONBPtr renders an optional value object for a nullable jsonb
// column: nil pointer → SQL NULL (not '{}'), matching GORM's handling of a nil
// *LeaseSettings / *LeaseCredit.
func marshalLeaseJSONBPtr(v interface{}) (interface{}, error) {
	switch p := v.(type) {
	case *rentalDomain.LeaseSettings:
		if p == nil {
			return nil, nil
		}
		return marshalLeaseJSONB(*p)
	case *rentalDomain.LeaseCredit:
		if p == nil {
			return nil, nil
		}
		return marshalLeaseJSONB(*p)
	default:
		return nil, fmt.Errorf("marshalLeaseJSONBPtr: unsupported type %T", v)
	}
}

// leaseWithholdingDates returns the withholding period's columns (both nil without withholding).
func leaseWithholdingDates(l *rentalDomain.Lease) (from, to *time.Time) {
	if l.RentWithholding == nil {
		return nil, nil
	}
	f := l.RentWithholding.From
	return &f, l.RentWithholding.To
}
