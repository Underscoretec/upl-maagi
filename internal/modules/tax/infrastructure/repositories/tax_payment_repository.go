package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// SqlcTaxPaymentRepository is the sqlc/pgx implementation of
// interfaces.TaxPaymentRepository. tax.tax_payments is FORCE ROW LEVEL SECURITY, so every
// method runs through database.InTenantTx (ambient tenant tx if present, else a fresh
// tenant-scoped tx). Money is stored as split *_amount/*_currency columns; this repo
// packs/unpacks them to domain.Money inline, replacing the GORM AfterFind/BeforeCreate/
// BeforeUpdate hooks. The id/reference reads carry no tenant filter — RLS scopes them,
// matching the GORM path. created_by carries the processor id (ProcessedBy).
type SqlcTaxPaymentRepository struct {
	pool *pgxpool.Pool
}

// NewSqlcTaxPaymentRepository creates a new sqlc/pgx tax payment repository.
func NewSqlcTaxPaymentRepository(pool *pgxpool.Pool) *SqlcTaxPaymentRepository {
	return &SqlcTaxPaymentRepository{pool: pool}
}

var _ interfaces.TaxPaymentRepository = (*SqlcTaxPaymentRepository)(nil)

// Save inserts a new tax payment.
func (r *SqlcTaxPaymentRepository) Save(ctx context.Context, payment *domain.TaxPayment) error {
	return database.InTenantTx(ctx, r.pool, payment.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			meta, err := json.Marshal(payment.Metadata)
			if err != nil {
				return err
			}
			return taxsqlc.NewQuerier(tx).CreateTaxPayment(ctx, taxdb.CreateTaxPaymentParams{
				ID:                          idToPgUUID(payment.ID),
				TenantID:                    idToPgUUID(payment.TenantID),
				TaxAccountID:                idToPgUUID(payment.TaxAccountID),
				PropertyID:                  idToPgUUID(payment.PropertyID),
				PaymentNumber:               payment.PaymentNumber,
				PaymentReference:            pgText(payment.PaymentReference),
				ReceiptNumber:               pgText(payment.ReceiptNumber),
				TaxYear:                     int32(payment.TaxYear),
				Quarter:                     pgInt4FromIntPtr(payment.Quarter),
				PaymentAmountAmount:         payment.Amount.Amount,
				PaymentAmountCurrency:       pgCurrency(payment.Amount.Currency),
				PaymentDate:                 pgDate(payment.PaymentDate),
				PaymentMethod:               pgText(string(payment.PaymentMethod)),
				PaymentType:                 payment.PaymentType,
				PaidBy:                      payment.PaidBy,
				PayerName:                   pgText(payment.PayerName),
				PayerID:                     idPtrToPgUUID(payment.PayerID),
				Status:                      pgText(string(payment.PaymentStatus)),
				AllocatedToPenaltyAmount:    pgInt8(payment.PenaltyAmount.Amount),
				AllocatedToPenaltyCurrency:  pgCurrency(payment.PenaltyAmount.Currency),
				AllocatedToInterestAmount:   pgInt8(payment.InterestAmount.Amount),
				AllocatedToInterestCurrency: pgCurrency(payment.InterestAmount.Currency),
				IsLate:                      pgBool(payment.IsLate),
				DaysLate:                    pgInt4(payment.DaysLate),
				Notes:                       pgText(payment.Notes),
				Metadata:                    meta,
				CreatedAt:                   pgTimestamptz(payment.CreatedAt),
				UpdatedAt:                   pgTimestamptz(payment.UpdatedAt),
				CreatedBy:                   idToPgUUID(createdByID(payment)),
				UpdatedBy:                   idToPgUUID(payment.UpdatedBy),
			})
		})
}

// Update updates an existing tax payment (updated_at bumped to NOW()).
func (r *SqlcTaxPaymentRepository) Update(ctx context.Context, payment *domain.TaxPayment) error {
	return database.InTenantTx(ctx, r.pool, payment.TenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			meta, err := json.Marshal(payment.Metadata)
			if err != nil {
				return err
			}
			rows, err := taxsqlc.NewQuerier(tx).UpdateTaxPayment(ctx, taxdb.UpdateTaxPaymentParams{
				ID:                          idToPgUUID(payment.ID),
				TaxAccountID:                idToPgUUID(payment.TaxAccountID),
				PropertyID:                  idToPgUUID(payment.PropertyID),
				PaymentNumber:               payment.PaymentNumber,
				PaymentReference:            pgText(payment.PaymentReference),
				ReceiptNumber:               pgText(payment.ReceiptNumber),
				TaxYear:                     int32(payment.TaxYear),
				Quarter:                     pgInt4FromIntPtr(payment.Quarter),
				PaymentAmountAmount:         payment.Amount.Amount,
				PaymentAmountCurrency:       pgCurrency(payment.Amount.Currency),
				PaymentDate:                 pgDate(payment.PaymentDate),
				PaymentMethod:               pgText(string(payment.PaymentMethod)),
				PaymentType:                 payment.PaymentType,
				PaidBy:                      payment.PaidBy,
				PayerName:                   pgText(payment.PayerName),
				PayerID:                     idPtrToPgUUID(payment.PayerID),
				Status:                      pgText(string(payment.PaymentStatus)),
				AllocatedToPenaltyAmount:    pgInt8(payment.PenaltyAmount.Amount),
				AllocatedToPenaltyCurrency:  pgCurrency(payment.PenaltyAmount.Currency),
				AllocatedToInterestAmount:   pgInt8(payment.InterestAmount.Amount),
				AllocatedToInterestCurrency: pgCurrency(payment.InterestAmount.Currency),
				IsLate:                      pgBool(payment.IsLate),
				DaysLate:                    pgInt4(payment.DaysLate),
				Notes:                       pgText(payment.Notes),
				Metadata:                    meta,
			})
			if err != nil {
				return err
			}
			if rows == 0 {
				return sharedDomain.NewNotFoundError("TaxPayment", payment.ID.String())
			}
			return nil
		})
}

// FindByID retrieves a tax payment by ID (RLS-scoped to the ctx tenant).
func (r *SqlcTaxPaymentRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*domain.TaxPayment, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxPayment, error) {
		return q.GetTaxPaymentByID(ctx, idToPgUUID(id))
	}, id.String())
}

// FindByPaymentReference finds a payment by reference.
func (r *SqlcTaxPaymentRepository) FindByPaymentReference(ctx context.Context, reference string) (*domain.TaxPayment, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxPayment, error) {
		return q.GetTaxPaymentByReference(ctx, pgText(reference))
	}, reference)
}

// FindByReceiptNumber finds a payment by receipt number.
func (r *SqlcTaxPaymentRepository) FindByReceiptNumber(ctx context.Context, receiptNumber string) (*domain.TaxPayment, error) {
	return r.one(ctx, func(q *taxdb.Queries) (taxdb.TaxTaxPayment, error) {
		return q.GetTaxPaymentByReceiptNumber(ctx, pgText(receiptNumber))
	}, receiptNumber)
}

// Delete deletes a tax payment by ID (RLS-scoped to the ctx tenant).
func (r *SqlcTaxPaymentRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := taxsqlc.NewQuerier(tx).DeleteTaxPayment(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			if rows == 0 {
				return sharedDomain.NewNotFoundError("TaxPayment", id.String())
			}
			return nil
		})
}

// FindByTaxAccountID finds payments by tax account ID.
func (r *SqlcTaxPaymentRepository) FindByTaxAccountID(ctx context.Context, taxAccountID sharedDomain.ID) ([]*domain.TaxPayment, error) {
	return r.many(ctx, database.TenantFromContext(ctx), func(q *taxdb.Queries) ([]taxdb.TaxTaxPayment, error) {
		return q.FindTaxPaymentsByTaxAccountID(ctx, idToPgUUID(taxAccountID))
	})
}

// FindByTaxYear finds payments by tax year.
func (r *SqlcTaxPaymentRepository) FindByTaxYear(ctx context.Context, tenantID sharedDomain.ID, taxYear int) ([]*domain.TaxPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxPayment, error) {
		return q.FindTaxPaymentsByTaxYear(ctx, taxdb.FindTaxPaymentsByTaxYearParams{
			TenantID: idToPgUUID(tenantID), TaxYear: int32(taxYear),
		})
	})
}

// FindByDateRange finds payments within a date range (string dates, as the GORM path).
func (r *SqlcTaxPaymentRepository) FindByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate string) ([]*domain.TaxPayment, error) {
	from, err := parseDate(startDate)
	if err != nil {
		return nil, err
	}
	to, err := parseDate(endDate)
	if err != nil {
		return nil, err
	}
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxPayment, error) {
		return q.FindTaxPaymentsByDateRange(ctx, taxdb.FindTaxPaymentsByDateRangeParams{
			TenantID: idToPgUUID(tenantID), PaymentDate: from, PaymentDate_2: to,
		})
	})
}

// FindByStatus finds payments by status.
func (r *SqlcTaxPaymentRepository) FindByStatus(ctx context.Context, tenantID sharedDomain.ID, status domain.PaymentStatus) ([]*domain.TaxPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxPayment, error) {
		return q.FindTaxPaymentsByStatus(ctx, taxdb.FindTaxPaymentsByStatusParams{
			TenantID: idToPgUUID(tenantID), Status: pgText(string(status)),
		})
	})
}

// FindLatePayments finds late payments.
func (r *SqlcTaxPaymentRepository) FindLatePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.TaxPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *taxdb.Queries) ([]taxdb.TaxTaxPayment, error) {
		return q.FindLateTaxPayments(ctx, idToPgUUID(tenantID))
	})
}

// GetPaymentSummary retrieves payment summary for a tax year.
func (r *SqlcTaxPaymentRepository) GetPaymentSummary(ctx context.Context, tenantID sharedDomain.ID, taxYear int) (*domain.PaymentSummary, error) {
	var out *domain.PaymentSummary
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := taxsqlc.NewQuerier(tx).GetTaxPaymentSummary(ctx, taxdb.GetTaxPaymentSummaryParams{
				TenantID: idToPgUUID(tenantID), TaxYear: int32(taxYear),
			})
			if err != nil {
				return err
			}
			cur := currencyOrDefault(row.Currency)
			rate := float64(0)
			if row.TotalPayments > 0 {
				rate = float64(row.LatePayments) / float64(row.TotalPayments) * 100
			}
			out = &domain.PaymentSummary{
				TaxYear:         taxYear,
				TotalPayments:   row.TotalPayments,
				TotalAmount:     sharedDomain.Money{Amount: row.TotalAmount, Currency: cur},
				PenaltyAmount:   sharedDomain.Money{Amount: row.PenaltyAmount, Currency: cur},
				LatePayments:    row.LatePayments,
				LatePaymentRate: rate,
			}
			return nil
		})
	return out, err
}

// GetRevenueByPeriod retrieves revenue summary for a period.
func (r *SqlcTaxPaymentRepository) GetRevenueByPeriod(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (*domain.RevenueSummary, error) {
	var out *domain.RevenueSummary
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := taxsqlc.NewQuerier(tx).GetTaxRevenueByPeriod(ctx, taxdb.GetTaxRevenueByPeriodParams{
				TenantID:      idToPgUUID(tenantID),
				PaymentDate:   pgDate(startDate),
				PaymentDate_2: pgDate(endDate),
			})
			if err != nil {
				return err
			}
			cur := currencyOrDefault(row.Currency)
			avg := int64(0)
			if row.PaymentCount > 0 {
				avg = row.TotalRevenue / row.PaymentCount
			}
			out = &domain.RevenueSummary{
				StartDate:      startDate,
				EndDate:        endDate,
				TotalRevenue:   sharedDomain.Money{Amount: row.TotalRevenue, Currency: cur},
				PaymentCount:   row.PaymentCount,
				AveragePayment: sharedDomain.Money{Amount: avg, Currency: cur},
				PenaltyRevenue: sharedDomain.Money{Amount: row.PenaltyRevenue, Currency: cur},
			}
			return nil
		})
	return out, err
}

// --- shared read helpers ---------------------------------------------------------

func (r *SqlcTaxPaymentRepository) one(ctx context.Context, get func(*taxdb.Queries) (taxdb.TaxTaxPayment, error), notFoundKey string) (*domain.TaxPayment, error) {
	var out *domain.TaxPayment
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := get(taxsqlc.NewQuerier(tx))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewNotFoundError("TaxPayment", notFoundKey)
				}
				return err
			}
			p, err := taxPaymentToDomain(row)
			if err != nil {
				return err
			}
			out = p
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SqlcTaxPaymentRepository) many(ctx context.Context, tenantID string, list func(*taxdb.Queries) ([]taxdb.TaxTaxPayment, error)) ([]*domain.TaxPayment, error) {
	var out []*domain.TaxPayment
	err := database.InTenantTx(ctx, r.pool, tenantID, role(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := list(taxsqlc.NewQuerier(tx))
			if err != nil {
				return err
			}
			out = make([]*domain.TaxPayment, 0, len(rows))
			for _, row := range rows {
				p, err := taxPaymentToDomain(row)
				if err != nil {
					return err
				}
				out = append(out, p)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// taxPaymentToDomain maps a row to the domain aggregate, reconstructing the Money value
// objects from the split columns (the inline equivalent of the GORM AfterFind hook).
func taxPaymentToDomain(row taxdb.TaxTaxPayment) (*domain.TaxPayment, error) {
	p := &domain.TaxPayment{
		TaxAccountID:     pgUUIDToID(row.TaxAccountID),
		PropertyID:       pgUUIDToID(row.PropertyID),
		TenantID:         pgUUIDToID(row.TenantID),
		PaymentNumber:    row.PaymentNumber,
		PaymentReference: textVal(row.PaymentReference),
		ReceiptNumber:    textVal(row.ReceiptNumber),
		TaxYear:          int(row.TaxYear),
		Amount:           money(row.PaymentAmountAmount, row.PaymentAmountCurrency),
		PaymentDate:      row.PaymentDate.Time,
		PaymentMethod:    domain.PaymentMethod(textVal(row.PaymentMethod)),
		PaymentType:      row.PaymentType,
		PaidBy:           row.PaidBy,
		PayerName:        textVal(row.PayerName),
		PaymentStatus:    domain.PaymentStatus(textVal(row.Status)),
		PenaltyAmount:    money(row.AllocatedToPenaltyAmount.Int64, row.AllocatedToPenaltyCurrency),
		InterestAmount:   money(row.AllocatedToInterestAmount.Int64, row.AllocatedToInterestCurrency),
		IsLate:           row.IsLate.Bool,
		DaysLate:         int(row.DaysLate.Int32),
		Notes:            textVal(row.Notes),
	}
	p.ID = pgUUIDToID(row.ID)
	p.TenantID = pgUUIDToID(row.TenantID)
	p.CreatedAt = tstzToTime(row.CreatedAt)
	p.UpdatedAt = tstzToTime(row.UpdatedAt)
	p.CreatedBy = pgUUIDToID(row.CreatedBy)
	p.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedBy.Valid {
		pb := pgUUIDToID(row.CreatedBy)
		p.ProcessedBy = &pb
	}
	if row.Quarter.Valid {
		q := int(row.Quarter.Int32)
		p.Quarter = &q
	}
	if row.PayerID.Valid {
		pid := pgUUIDToID(row.PayerID)
		p.PayerID = &pid
	}
	if len(row.Metadata) > 0 {
		if err := json.Unmarshal(row.Metadata, &p.Metadata); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// createdByID resolves the created_by value: the processor id when set (the service sets
// ProcessedBy), otherwise the aggregate's CreatedBy. (ProcessedBy and CreatedBy both map
// to the created_by column.)
func createdByID(p *domain.TaxPayment) sharedDomain.ID {
	if p.ProcessedBy != nil && !p.ProcessedBy.IsEmpty() {
		return *p.ProcessedBy
	}
	return p.CreatedBy
}
