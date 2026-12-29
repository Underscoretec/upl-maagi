package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// TaxReportsReader performs the read-only queries backing TaxReportsService. All DB access is pgx
// here in infrastructure so the application service stays driver-free. The RLS-forced tax tables
// are read inside database.InTenantTx (tenant from the explicit arg or ctx); declaration /
// installment / payment entity reads delegate to the dedicated sqlc repos (reusing their mappers).
type TaxReportsReader struct {
	pool            *pgxpool.Pool
	declarationRepo *SqlcTaxDeclarationRepository
	installmentRepo *SqlcTaxInstallmentRepository
	paymentRepo     *SqlcTaxPaymentRepository
}

// NewTaxReportsReader builds the reader over the RLS-subject pgx pool.
func NewTaxReportsReader(pool *pgxpool.Pool) *TaxReportsReader {
	return &TaxReportsReader{
		pool:            pool,
		declarationRepo: NewSqlcTaxDeclarationRepository(pool),
		installmentRepo: NewSqlcTaxInstallmentRepository(pool),
		paymentRepo:     NewSqlcTaxPaymentRepository(pool),
	}
}

// OverdueInstallmentRow is a delinquency-report row: an overdue installment's money/date plus its
// declaration/account/owner/property context. (Flattened to the fields the report service reads —
// amount, paid, due_date — rather than embedding the whole installment entity.)
type OverdueInstallmentRow struct {
	Amount        sharedDomain.Money
	PaidAmount    sharedDomain.Money
	DueDate       time.Time
	DeclarationID sharedDomain.ID
	TaxAccountID  sharedDomain.ID
	OwnerCode     *string
	PropertyCode  *string
	PropertyName  *string
	TaxCenter     *string
}

// OwnerAggregationRow is an owner-status aggregation row for a tax year.
type OwnerAggregationRow struct {
	OwnerID       sharedDomain.ID
	OwnerCode     string
	PropertyCount int64
	TotalAssessed int64
	TotalPaid     int64
	LastPaymentAt *time.Time
}

// OwnerPropertyRow is a per-property tax detail row for an owner.
type OwnerPropertyRow struct {
	DeclarationID sharedDomain.ID
	PropertyID    *sharedDomain.ID
	PropertyCode  string
	PropertyName  *string
	TaxCenter     *string
	Assessed      int64
	Paid          int64
}

// DeclarationsByTenantYear returns all tax declarations for a tenant + year.
func (r *TaxReportsReader) DeclarationsByTenantYear(ctx context.Context, tenantID sharedDomain.ID, year int) ([]*domain.TaxDeclaration, error) {
	return r.declarationRepo.FindByTenantIDAndYear(ctx, tenantID, year)
}

// OwnerCodeByTaxAccountID resolves the owner_code for a property tax account.
func (r *TaxReportsReader) OwnerCodeByTaxAccountID(ctx context.Context, taxAccountID sharedDomain.ID) (*string, error) {
	var ownerCode *string
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT owner_code FROM tax.property_tax_accounts WHERE id = $1`,
			taxAccountID.String()).Scan(&ownerCode)
	})
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return ownerCode, err
}

// InstallmentsByAccountYear returns installments for a tax account + year.
func (r *TaxReportsReader) InstallmentsByAccountYear(ctx context.Context, taxAccountID sharedDomain.ID, year int) ([]*domain.TaxInstallment, error) {
	all, err := r.installmentRepo.FindByTaxAccountID(ctx, taxAccountID)
	if err != nil {
		return nil, err
	}
	out := make([]*domain.TaxInstallment, 0, len(all))
	for _, inst := range all {
		if inst.TaxYear == year {
			out = append(out, inst)
		}
	}
	return out, nil
}

// FindOverdueInstallments returns overdue installments (with owner/property context) for a tenant
// + year as of now.
func (r *TaxReportsReader) FindOverdueInstallments(ctx context.Context, tenantID sharedDomain.ID, year int, now time.Time) ([]OverdueInstallmentRow, error) {
	var out []OverdueInstallmentRow
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT
				COALESCE((ti.amount->>'amount')::bigint, 0),
				COALESCE(ti.amount->>'currency', 'XOF'),
				COALESCE((ti.paid_amount->>'amount')::bigint, 0),
				COALESCE(ti.paid_amount->>'currency', 'XOF'),
				ti.due_date,
				td.id AS declaration_id,
				td.tax_account_id,
				pta.owner_code,
				td.property_code,
				td.tax_center,
				p.title AS property_name
			FROM tax.tax_installments ti
			JOIN tax.tax_declarations td ON ti.tax_account_id = td.tax_account_id AND ti.tax_year = td.tax_year
			JOIN tax.property_tax_accounts pta ON td.tax_account_id = pta.id
			LEFT JOIN property.properties p ON td.property_id = p.id
			WHERE td.tenant_id = $1
			  AND ti.tax_year = $2
			  AND ti.due_date < $3
			  AND (ti.paid_amount->>'amount')::bigint < (ti.amount->>'amount')::bigint
			ORDER BY ti.due_date ASC`,
			tenantID.String(), year, now)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var row OverdueInstallmentRow
			var amt, paid int64
			var amtCur, paidCur string
			var declID, taxAcctID pgtype.UUID
			if err := rows.Scan(&amt, &amtCur, &paid, &paidCur, &row.DueDate,
				&declID, &taxAcctID, &row.OwnerCode, &row.PropertyCode, &row.TaxCenter, &row.PropertyName); err != nil {
				return err
			}
			row.Amount = sharedDomain.Money{Amount: amt, Currency: amtCur}
			row.PaidAmount = sharedDomain.Money{Amount: paid, Currency: paidCur}
			row.DeclarationID = pgUUIDToID(declID)
			row.TaxAccountID = pgUUIDToID(taxAcctID)
			out = append(out, row)
		}
		return rows.Err()
	})
	return out, err
}

// CountActiveLegalProceedings counts non-resolved/dismissed legal proceedings for a tax account.
func (r *TaxReportsReader) CountActiveLegalProceedings(ctx context.Context, taxAccountID sharedDomain.ID) (int64, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM tax.tax_legal_proceedings
			WHERE tax_account_id = $1 AND status NOT IN ('resolved', 'dismissed')`,
			taxAccountID.String()).Scan(&count)
	})
	return count, err
}

// PaymentsByYear returns tax payments for a tenant within [start, end).
func (r *TaxReportsReader) PaymentsByYear(ctx context.Context, tenantID sharedDomain.ID, start, end time.Time) ([]domain.TaxPayment, error) {
	all, err := r.paymentRepo.FindByDateRange(ctx, tenantID, start.Format("2006-01-02"), end.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	out := make([]domain.TaxPayment, 0, len(all))
	for _, p := range all {
		out = append(out, *p)
	}
	return out, nil
}

// AggregateOwnerStatus returns owner-level assessed/paid aggregation for a year.
func (r *TaxReportsReader) AggregateOwnerStatus(ctx context.Context, tenantID sharedDomain.ID, year, limit, offset int) ([]OwnerAggregationRow, error) {
	var out []OwnerAggregationRow
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT
				pta.owner_id,
				pta.owner_code,
				COUNT(DISTINCT td.property_id) AS property_count,
				COALESCE(SUM((td.assessed_amount->>'amount')::bigint), 0) AS total_assessed,
				COALESCE(SUM(inst_totals.paid_total), 0) AS total_paid,
				MAX(tp.payment_date) AS last_payment_at
			FROM tax.tax_declarations td
			JOIN tax.property_tax_accounts pta ON td.tax_account_id = pta.id
			LEFT JOIN (
				SELECT ti.tax_account_id, ti.tax_year, SUM((ti.paid_amount->>'amount')::bigint) AS paid_total
				FROM tax.tax_installments ti
				GROUP BY ti.tax_account_id, ti.tax_year
			) inst_totals ON inst_totals.tax_account_id = td.tax_account_id AND inst_totals.tax_year = td.tax_year
			LEFT JOIN tax.tax_payments tp ON tp.tax_account_id = td.tax_account_id
			WHERE td.tenant_id = $1 AND td.tax_year = $2
			GROUP BY pta.owner_id, pta.owner_code
			ORDER BY total_assessed DESC
			LIMIT $3 OFFSET $4`,
			tenantID.String(), year, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var row OwnerAggregationRow
			var ownerID pgtype.UUID
			var lastPayment pgtype.Timestamptz
			if err := rows.Scan(&ownerID, &row.OwnerCode, &row.PropertyCount,
				&row.TotalAssessed, &row.TotalPaid, &lastPayment); err != nil {
				return err
			}
			row.OwnerID = pgUUIDToID(ownerID)
			row.LastPaymentAt = tstzToTimePtr(lastPayment)
			out = append(out, row)
		}
		return rows.Err()
	})
	return out, err
}

// CountDistinctOwners counts distinct owners with declarations for a year.
func (r *TaxReportsReader) CountDistinctOwners(ctx context.Context, tenantID sharedDomain.ID, year int) (int64, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COUNT(DISTINCT pta.owner_id)
			FROM tax.tax_declarations td
			JOIN tax.property_tax_accounts pta ON td.tax_account_id = pta.id
			WHERE td.tenant_id = $1 AND td.tax_year = $2`,
			tenantID.String(), year).Scan(&count)
	})
	return count, err
}

// CountOverdueInstallmentsByOwner counts overdue installments for an owner + year. (Fixes the
// prior GORM query, which referenced a non-existent ti.year column and compared the paid/amount
// jsonb values directly instead of their ->>'amount' bigints.)
func (r *TaxReportsReader) CountOverdueInstallmentsByOwner(ctx context.Context, ownerID sharedDomain.ID, year int, now time.Time) (int64, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COUNT(*)
			FROM tax.tax_installments ti
			JOIN tax.tax_declarations td ON ti.tax_account_id = td.tax_account_id AND ti.tax_year = td.tax_year
			JOIN tax.property_tax_accounts pta ON td.tax_account_id = pta.id
			WHERE pta.owner_id = $1
			  AND ti.tax_year = $2
			  AND ti.due_date < $3
			  AND (ti.paid_amount->>'amount')::bigint < (ti.amount->>'amount')::bigint`,
			ownerID.String(), year, now).Scan(&count)
	})
	return count, err
}

// LookupOwnerNameByCode resolves an owner's display name by owner code, falling back to the code
// when the owner or name is unavailable.
func (r *TaxReportsReader) LookupOwnerNameByCode(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) string {
	if ownerCode == "" {
		return ""
	}
	var firstName, lastName, companyName, ownerType string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COALESCE(first_name, ''), COALESCE(last_name, ''), COALESCE(company_name, ''), owner_type
			FROM owner.owners WHERE tenant_id = $1 AND owner_code = $2`,
			tenantID.String(), ownerCode).Scan(&firstName, &lastName, &companyName, &ownerType)
	})
	if err != nil {
		return ownerCode
	}
	if sharedDomain.IsOrganizationCategory(ownerType) {
		if companyName != "" {
			return companyName
		}
	}
	name := firstName
	if lastName != "" {
		if name != "" {
			name += " "
		}
		name += lastName
	}
	if name == "" {
		return ownerCode
	}
	return name
}

// LookupOwnerSalutationByCode returns the owner's title code when the owner is an
// individual; empty for a company or any other non-individual, or when not found.
func (r *TaxReportsReader) LookupOwnerSalutationByCode(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) string {
	if ownerCode == "" {
		return ""
	}
	var salutation string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COALESCE(CASE WHEN COALESCE(NULLIF(owner_type,''),'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(salutation,'') END, '')
			FROM owner.owners WHERE tenant_id = $1 AND owner_code = $2`,
			tenantID.String(), ownerCode).Scan(&salutation)
	})
	if err != nil {
		return ""
	}
	return salutation
}

// OwnerPropertyRows returns per-property tax detail rows for an owner + year.
func (r *TaxReportsReader) OwnerPropertyRows(ctx context.Context, tenantID sharedDomain.ID, ownerCode string, year int) ([]OwnerPropertyRow, error) {
	var out []OwnerPropertyRow
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT
				td.id AS declaration_id,
				td.property_id,
				COALESCE(td.property_code, ''),
				p.title AS property_name,
				td.tax_center,
				COALESCE((td.assessed_amount->>'amount')::bigint, 0) AS assessed,
				COALESCE(inst_totals.paid_total, 0) AS paid
			FROM tax.tax_declarations td
			JOIN tax.property_tax_accounts pta ON td.tax_account_id = pta.id
			LEFT JOIN property.properties p ON td.property_id = p.id
			LEFT JOIN (
				SELECT ti.tax_account_id, ti.tax_year, SUM((ti.paid_amount->>'amount')::bigint) AS paid_total
				FROM tax.tax_installments ti
				GROUP BY ti.tax_account_id, ti.tax_year
			) inst_totals ON inst_totals.tax_account_id = td.tax_account_id AND inst_totals.tax_year = td.tax_year
			WHERE td.tenant_id = $1 AND pta.owner_code = $2 AND td.tax_year = $3
			ORDER BY td.property_code`,
			tenantID.String(), ownerCode, year)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var row OwnerPropertyRow
			var declID, propID pgtype.UUID
			if err := rows.Scan(&declID, &propID, &row.PropertyCode, &row.PropertyName,
				&row.TaxCenter, &row.Assessed, &row.Paid); err != nil {
				return err
			}
			row.DeclarationID = pgUUIDToID(declID)
			row.PropertyID = pgUUIDToIDPtr(propID)
			out = append(out, row)
		}
		return rows.Err()
	})
	return out, err
}
