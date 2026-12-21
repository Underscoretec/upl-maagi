package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// DeclarationListFilter selects one page of a tenant's declarations for a tax year. Empty
// strings and a zero Quarter mean "not filtered". AsOf is the instant the payment status is
// worked out at (see domain.DeclarationPaymentStatus).
type DeclarationListFilter struct {
	TenantID    sharedDomain.ID
	Year        int
	AsOf        time.Time
	Search      string
	Status      string // paid | partial | due | overdue
	Quarter     int    // 1-4
	TaxCenter   string
	LegalStatus string // none | a legal proceeding case type
	OwnerCode   string
	Limit       int
	Offset      int
}

// DeclarationListRow is one declaration of the page, with its owner and property resolved.
type DeclarationListRow struct {
	ID                     sharedDomain.ID
	TaxAccountID           sharedDomain.ID
	DeclarationNumber      string
	FilingReference        string
	TaxYear                int
	DeclaredAmount         sharedDomain.Money
	AssessedAmount         sharedDomain.Money
	PreviousArrears        sharedDomain.Money
	Penalties              sharedDomain.Money
	Status                 domain.DeclarationStatus
	TaxCenter              string
	PropertyID             *sharedDomain.ID
	PropertyCode           string
	PropertyName           string
	OwnerCode              string
	OwnerName              string
	OwnerSalutation        string
	AccountNumberEncrypted []byte
	PaymentStatus          string
	LegalCaseType          string
	OwnerDeclarationCount  int64
	CreatedAt              time.Time
}

// DeclarationStatusCounts counts declarations per payment status over every filter but status.
type DeclarationStatusCounts struct {
	Paid    int64
	Partial int64
	Due     int64
	Overdue int64
}

// DeclarationListPage is one page plus the number of matching declarations and the counts.
type DeclarationListPage struct {
	Rows   []DeclarationListRow
	Total  int64
	Counts DeclarationStatusCounts
}

func optText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgText(s)
}

// ListPage returns one page of the Declarations screen in a single query (ListTaxDeclarationsPage).
func (r *SqlcTaxDeclarationRepository) ListPage(ctx context.Context, f DeclarationListFilter) (*DeclarationListPage, error) {
	params := taxdb.ListTaxDeclarationsPageParams{
		AsOf:        pgTimestamptz(f.AsOf),
		TenantID:    idToPgUUID(f.TenantID),
		TaxYear:     int32(f.Year),
		TaxCenter:   optText(f.TaxCenter),
		OwnerCode:   optText(f.OwnerCode),
		LegalStatus: optText(f.LegalStatus),
		Search:      optText(f.Search),
		Status:      optText(f.Status),
		PageOffset:  int32(f.Offset),
		PageLimit:   int32(f.Limit),
	}
	if f.Quarter > 0 {
		params.Quarter = pgInt4(f.Quarter)
	}

	page := &DeclarationListPage{}
	err := database.InTenantTx(ctx, r.pool, f.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := taxsqlc.NewQuerier(tx).ListTaxDeclarationsPage(ctx, params)
			if err != nil {
				return err
			}
			page.Rows = make([]DeclarationListRow, 0, len(rows))
			for i, row := range rows {
				if i == 0 {
					page.Total = row.Total
					page.Counts = DeclarationStatusCounts{
						Paid: row.PaidCount, Partial: row.PartialCount, Due: row.DueCount, Overdue: row.OverdueCount,
					}
				}
				if !row.ID.Valid {
					continue // empty page: the row only carries the totals
				}
				out, err := declarationListRow(row)
				if err != nil {
					return err
				}
				page.Rows = append(page.Rows, out)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return page, nil
}

// ListTaxCenters returns the distinct tax centres used by a tenant's declarations for a year.
func (r *SqlcTaxDeclarationRepository) ListTaxCenters(ctx context.Context, tenantID sharedDomain.ID, year int) ([]string, error) {
	var out []string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			out, err = taxsqlc.NewQuerier(tx).ListTaxDeclarationTaxCenters(ctx, taxdb.ListTaxDeclarationTaxCentersParams{
				TenantID: idToPgUUID(tenantID), TaxYear: int32(year),
			})
			return err
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func declarationListRow(row taxdb.ListTaxDeclarationsPageRow) (DeclarationListRow, error) {
	declared, err := moneyFromJSON(row.DeclaredAmount)
	if err != nil {
		return DeclarationListRow{}, err
	}
	assessed, err := moneyFromJSON(row.AssessedAmount)
	if err != nil {
		return DeclarationListRow{}, err
	}
	arrears, err := moneyFromJSON(row.PreviousArrears)
	if err != nil {
		return DeclarationListRow{}, err
	}
	penalties, err := moneyFromJSON(row.Penalties)
	if err != nil {
		return DeclarationListRow{}, err
	}
	return DeclarationListRow{
		ID:                     pgUUIDToID(row.ID),
		TaxAccountID:           pgUUIDToID(row.TaxAccountID),
		DeclarationNumber:      textVal(row.DeclarationNumber),
		FilingReference:        textVal(row.FilingReference),
		TaxYear:                int(row.TaxYear.Int32),
		DeclaredAmount:         declared,
		AssessedAmount:         assessed,
		PreviousArrears:        arrears,
		Penalties:              penalties,
		Status:                 domain.DeclarationStatus(textVal(row.Status)),
		TaxCenter:              textVal(row.TaxCenter),
		PropertyID:             pgUUIDToIDPtr(row.PropertyID),
		PropertyCode:           textVal(row.PropertyCode),
		PropertyName:           textVal(row.PropertyName),
		OwnerCode:              textVal(row.OwnerCode),
		OwnerName:              row.OwnerName,
		OwnerSalutation:        row.OwnerSalutation,
		AccountNumberEncrypted: row.AccountNumberEncrypted,
		PaymentStatus:          row.PaymentStatus,
		LegalCaseType:          textVal(row.LegalCaseType),
		OwnerDeclarationCount:  row.OwnerDeclarationCount.Int64,
		CreatedAt:              tstzToTime(row.CreatedAt),
	}, nil
}

// FindByTaxAccountsAndYear returns the installments of the given tax accounts for one year,
// grouped by account in screen order (quarter, installment number, due date).
func (r *SqlcTaxInstallmentRepository) FindByTaxAccountsAndYear(ctx context.Context, tenantID sharedDomain.ID, taxYear int, accountIDs []sharedDomain.ID) (map[sharedDomain.ID][]*domain.TaxInstallment, error) {
	out := make(map[sharedDomain.ID][]*domain.TaxInstallment, len(accountIDs))
	if len(accountIDs) == 0 {
		return out, nil
	}
	ids := make([]pgtype.UUID, len(accountIDs))
	for i, id := range accountIDs {
		ids[i] = idToPgUUID(id)
	}
	list, err := r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxInstallment, error) {
		return q.FindTaxInstallmentsByAccountsAndYear(ctx, taxdb.FindTaxInstallmentsByAccountsAndYearParams{
			TenantID: idToPgUUID(tenantID), TaxYear: int32(taxYear), TaxAccountIds: ids,
		})
	})
	if err != nil {
		return nil, err
	}
	for _, inst := range list {
		out[inst.TaxAccountID] = append(out[inst.TaxAccountID], inst)
	}
	return out, nil
}
