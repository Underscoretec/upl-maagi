package repositories

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// TaxStatementReader performs the read-only queries backing TaxStatementService. All DB access
// is pgx here in infrastructure so the application service stays driver-free. The RLS-forced tax
// tables are read inside database.InTenantTx (tenant from ctx); the installment/payment entity
// reads delegate to the dedicated sqlc repos (reusing their Money/jsonb mappers). SQL semantics
// are preserved verbatim, modulo two fixed bugs: AgencyInfo read tenant.tenants (the table is
// tenant.organizations) and owner.owners.address is jsonb (cast to text).
type TaxStatementReader struct {
	pool            *pgxpool.Pool
	installmentRepo *SqlcTaxInstallmentRepository
	paymentRepo     *SqlcTaxPaymentRepository
}

// NewTaxStatementReader builds the reader over the RLS-subject pgx pool.
func NewTaxStatementReader(pool *pgxpool.Pool) *TaxStatementReader {
	return &TaxStatementReader{
		pool:            pool,
		installmentRepo: NewSqlcTaxInstallmentRepository(pool),
		paymentRepo:     NewSqlcTaxPaymentRepository(pool),
	}
}

// OwnerDeclarationRow is a per-property declaration row for an owner statement.
type OwnerDeclarationRow struct {
	TaxAccountID    sharedDomain.ID
	PropertyCode    string
	TaxCenter       string
	AccountingPost  string
	AssessedAmount  int64
	PropertyName    string
	PropertyAddress string
}

// YearlyTotalsRow holds the collection totals for a yearly summary.
type YearlyTotalsRow struct {
	TotalAssessed    int64
	TotalCollected   int64
	DeclarationCount int64
	OwnerCount       int64
	PropertyCount    int64
}

// QuarterStatsRow holds per-quarter assessed/collected stats.
type QuarterStatsRow struct {
	Quarter      int
	Assessed     int64
	Collected    int64
	PaidCount    int64
	OverdueCount int64
}

// DelinquentRow holds a top-delinquent-account row.
type DelinquentRow struct {
	OwnerCode   string
	OwnerName   string
	AmountOwed  int64
	DaysPastDue int
}

// OwnerInfoRow holds owner contact fields for a statement header.
type OwnerInfoRow struct {
	FirstName   string
	LastName    string
	CompanyName string
	Salutation  string // the title code of an individual owner; empty for a company
	OwnerType   string
	Email       string
	Phone       string
	Address     string
}

// AgencyInfoRow holds tenant/agency contact fields for a statement header.
type AgencyInfoRow struct {
	Name    string
	Address string
	Phone   string
	Email   string
}

// OwnerStatementDeclarations returns the owner's declarations for a year.
func (r *TaxStatementReader) OwnerStatementDeclarations(ctx context.Context, tenantID sharedDomain.ID, ownerCode string, year int) ([]OwnerDeclarationRow, error) {
	var out []OwnerDeclarationRow
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT
				td.tax_account_id,
				COALESCE(td.property_code, ''),
				COALESCE(td.tax_center, ''),
				COALESCE(td.accounting_post, ''),
				COALESCE((td.assessed_amount->>'amount')::bigint, 0) AS assessed_amount,
				COALESCE(p.title, '') AS property_name,
				COALESCE(
					NULLIF(TRIM(CONCAT_WS(', ',
						NULLIF(p.address->>'street', ''),
						NULLIF(p.address->>'city', ''),
						NULLIF(p.address->>'country', '')
					)), ''),
					''
				) AS property_address
			FROM tax.tax_declarations td
			JOIN tax.property_tax_accounts pta ON td.tax_account_id = pta.id
			LEFT JOIN property.properties p ON td.property_id = p.id
			WHERE td.tenant_id = $1 AND pta.owner_code = $2 AND td.tax_year = $3`,
			tenantID.String(), ownerCode, year)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var row OwnerDeclarationRow
			var taxAcctID pgtype.UUID
			if err := rows.Scan(&taxAcctID, &row.PropertyCode, &row.TaxCenter, &row.AccountingPost,
				&row.AssessedAmount, &row.PropertyName, &row.PropertyAddress); err != nil {
				return err
			}
			row.TaxAccountID = pgUUIDToID(taxAcctID)
			out = append(out, row)
		}
		return rows.Err()
	})
	return out, err
}

// PaidSumByAccountYear returns the total paid (JSONB amount) for a tax account + year.
func (r *TaxStatementReader) PaidSumByAccountYear(ctx context.Context, taxAccountID sharedDomain.ID, year int) int64 {
	var paidSum int64
	_ = database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COALESCE(SUM((paid_amount->>'amount')::bigint), 0)
			FROM tax.tax_installments WHERE tax_account_id = $1 AND tax_year = $2`,
			taxAccountID.String(), year).Scan(&paidSum)
	})
	return paidSum
}

// InstallmentsByAccountYear returns installments for a tax account + year, ordered by number.
func (r *TaxStatementReader) InstallmentsByAccountYear(ctx context.Context, taxAccountID sharedDomain.ID, year int) []taxDomain.TaxInstallment {
	all, err := r.installmentRepo.FindByTaxAccountID(ctx, taxAccountID)
	if err != nil {
		return nil
	}
	out := make([]taxDomain.TaxInstallment, 0, len(all))
	for _, inst := range all {
		if inst.TaxYear == year {
			out = append(out, *inst)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].InstallmentNumber < out[j].InstallmentNumber })
	return out
}

// PaymentsByAccountInYear returns payments for a tax account within [start, end).
func (r *TaxStatementReader) PaymentsByAccountInYear(ctx context.Context, taxAccountID sharedDomain.ID, start, end time.Time) []taxDomain.TaxPayment {
	all, err := r.paymentRepo.FindByTaxAccountID(ctx, taxAccountID)
	if err != nil {
		return nil
	}
	out := make([]taxDomain.TaxPayment, 0, len(all))
	for _, p := range all {
		if !p.PaymentDate.Before(start) && p.PaymentDate.Before(end) {
			out = append(out, *p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PaymentDate.After(out[j].PaymentDate) })
	return out
}

// YearlyTotals returns collection totals for a tenant + year.
func (r *TaxStatementReader) YearlyTotals(ctx context.Context, tenantID sharedDomain.ID, year int) YearlyTotalsRow {
	var totals YearlyTotalsRow
	_ = database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
				COALESCE(SUM((td.assessed_amount->>'amount')::bigint), 0) AS total_assessed,
				COALESCE(SUM(inst_totals.paid_total), 0) AS total_collected,
				COUNT(*) AS declaration_count,
				COUNT(DISTINCT pta.owner_code) AS owner_count,
				COUNT(DISTINCT td.property_id) AS property_count
			FROM tax.tax_declarations td
			JOIN tax.property_tax_accounts pta ON td.tax_account_id = pta.id
			LEFT JOIN (
				SELECT ti.tax_account_id, ti.tax_year, SUM((ti.paid_amount->>'amount')::bigint) AS paid_total
				FROM tax.tax_installments ti
				GROUP BY ti.tax_account_id, ti.tax_year
			) inst_totals ON inst_totals.tax_account_id = td.tax_account_id AND inst_totals.tax_year = td.tax_year
			WHERE td.tenant_id = $1 AND td.tax_year = $2`,
			tenantID.String(), year).Scan(
			&totals.TotalAssessed, &totals.TotalCollected, &totals.DeclarationCount,
			&totals.OwnerCount, &totals.PropertyCount)
	})
	return totals
}

// QuarterlyBreakdown returns per-quarter assessed/collected stats for a tenant + year.
func (r *TaxStatementReader) QuarterlyBreakdown(ctx context.Context, tenantID sharedDomain.ID, year int) []QuarterStatsRow {
	var out []QuarterStatsRow
	_ = database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT
				ti.installment_number AS quarter,
				COALESCE(SUM((ti.amount->>'amount')::bigint), 0) AS assessed,
				COALESCE(SUM((ti.paid_amount->>'amount')::bigint), 0) AS collected,
				COUNT(*) FILTER (WHERE ti.payment_status = 'paid') AS paid_count,
				COUNT(*) FILTER (WHERE ti.payment_status = 'overdue') AS overdue_count
			FROM tax.tax_installments ti
			JOIN tax.tax_declarations td ON ti.tax_account_id = td.tax_account_id AND ti.tax_year = td.tax_year
			WHERE td.tenant_id = $1 AND ti.tax_year = $2
			GROUP BY ti.installment_number
			ORDER BY ti.installment_number`,
			tenantID.String(), year)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var q QuarterStatsRow
			if err := rows.Scan(&q.Quarter, &q.Assessed, &q.Collected, &q.PaidCount, &q.OverdueCount); err != nil {
				return err
			}
			out = append(out, q)
		}
		return rows.Err()
	})
	return out
}

// TopDelinquents returns the top 10 delinquent accounts for a tenant + year.
func (r *TaxStatementReader) TopDelinquents(ctx context.Context, tenantID sharedDomain.ID, year int) []DelinquentRow {
	var out []DelinquentRow
	_ = database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT
				pta.owner_code,
				COALESCE(o.first_name || ' ' || o.last_name, o.company_name, pta.owner_code) AS owner_name,
				SUM((td.assessed_amount->>'amount')::bigint) - COALESCE(SUM(inst_totals.paid_total), 0) AS amount_owed,
				EXTRACT(DAY FROM NOW() - MIN(ti.due_date))::int AS days_past_due
			FROM tax.tax_declarations td
			JOIN tax.property_tax_accounts pta ON td.tax_account_id = pta.id
			LEFT JOIN owner.owners o ON pta.owner_id = o.id
			LEFT JOIN (
				SELECT ti2.tax_account_id, ti2.tax_year, SUM((ti2.paid_amount->>'amount')::bigint) AS paid_total
				FROM tax.tax_installments ti2
				GROUP BY ti2.tax_account_id, ti2.tax_year
			) inst_totals ON inst_totals.tax_account_id = td.tax_account_id AND inst_totals.tax_year = td.tax_year
			LEFT JOIN tax.tax_installments ti ON ti.tax_account_id = td.tax_account_id
				AND ti.tax_year = td.tax_year
				AND ti.due_date < NOW()
				AND (ti.paid_amount->>'amount')::bigint < (ti.amount->>'amount')::bigint
			WHERE td.tenant_id = $1 AND td.tax_year = $2
			GROUP BY pta.owner_code, o.first_name, o.last_name, o.company_name
			HAVING SUM((td.assessed_amount->>'amount')::bigint) > COALESCE(SUM(inst_totals.paid_total), 0)
			ORDER BY amount_owed DESC
			LIMIT 10`,
			tenantID.String(), year)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d DelinquentRow
			if err := rows.Scan(&d.OwnerCode, &d.OwnerName, &d.AmountOwed, &d.DaysPastDue); err != nil {
				return err
			}
			out = append(out, d)
		}
		return rows.Err()
	})
	return out
}

// OwnerInfo returns owner contact fields by owner code.
func (r *TaxStatementReader) OwnerInfo(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) (OwnerInfoRow, error) {
	var owner OwnerInfoRow
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
				COALESCE(first_name, ''), COALESCE(last_name, ''), COALESCE(company_name, ''),
				owner_type, email, COALESCE(phone, ''), COALESCE(address::text, ''),
				COALESCE(CASE WHEN COALESCE(NULLIF(owner_type,''),'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(salutation,'') END, '')
			FROM owner.owners
			WHERE tenant_id = $1 AND owner_code = $2`,
			tenantID.String(), ownerCode).Scan(
			&owner.FirstName, &owner.LastName, &owner.CompanyName, &owner.OwnerType,
			&owner.Email, &owner.Phone, &owner.Address, &owner.Salutation)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return owner, err
	}
	return owner, err
}

// AgencyInfo returns the agency/organization name for a statement header. (The prior GORM code
// queried tenant.tenants, which does not exist — the table is tenant.organizations, which holds
// only the name; address/phone/email are not modelled there, so they come back empty.)
func (r *TaxStatementReader) AgencyInfo(ctx context.Context, tenantID sharedDomain.ID) (AgencyInfoRow, error) {
	var agency AgencyInfoRow
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenant.organizations WHERE id = $1`,
			tenantID.String()).Scan(&agency.Name)
	})
	return agency, err
}
