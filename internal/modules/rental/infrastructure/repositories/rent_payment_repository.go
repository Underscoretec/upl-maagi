package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalsqlc "maagi/internal/modules/rental/infrastructure/sqlc"
	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// RentPaymentRepositoryImpl is the sqlc/pgx implementation of RentPaymentRepository
// over the RLS-fenced pilot pool. rental.rent_payments is FORCE row-level security;
// every method runs inside runInTenantTx (enlist-or-open), so it composes into a
// caller's ambient pgx unit-of-work (e.g. PaymentTxWriter's payment+outbox tx).
//
// The domain RentPayment maps a subset of the 59 columns — the legacy numeric
// mirrors (rent_amount/total_amount/paid_amount/…) are never written by the domain
// (GORM ignored them too) and keep their DB defaults; version is gorm:"-".
type RentPaymentRepositoryImpl struct {
	pool *pgxpool.Pool
}

func NewRentPaymentRepository(pool *pgxpool.Pool) rentalDomain.RentPaymentRepository {
	return &RentPaymentRepositoryImpl{pool: pool}
}

// ---- mappers ----

func moneyValueFromJSON(b []byte) domain.Money {
	var m domain.Money
	if len(b) == 0 {
		return m
	}
	_ = json.Unmarshal(b, &m)
	return m
}

func jsonToDatatypes(b []byte) json.RawMessage {
	if len(b) == 0 {
		return nil
	}
	return json.RawMessage(b)
}

func datatypesToJSON(j json.RawMessage) []byte {
	if len(j) == 0 {
		return nil
	}
	return []byte(j)
}

// strPtrToPgUUID renders an optional uuid-string into a pgtype.UUID (invalid on nil/blank).
func strPtrToPgUUID(s *string) pgtype.UUID {
	if s == nil || *s == "" {
		return pgtype.UUID{}
	}
	id, err := domain.ParseID(*s)
	if err != nil {
		return pgtype.UUID{}
	}
	return idToPgUUID(id)
}

// pgUUIDToStrPtr renders a nullable uuid column back to *string (uuid text).
func pgUUIDToStrPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	id := pgUUIDToID(u)
	s := id.String()
	return &s
}

func rentPaymentToDomain(m rentaldb.RentalRentPayment) (*rentalDomain.RentPayment, error) {
	p := &rentalDomain.RentPayment{
		LeaseID:                pgUUIDToID(m.LeaseID),
		AmountDue:              moneyValueFromJSON(m.AmountDue),
		AmountPaid:             moneyValueFromJSON(m.AmountPaid),
		DueDate:                dateFromPg(m.DueDate),
		PaidDate:               timePtrFromTz(m.PaidDate),
		Status:                 rentalDomain.PaymentStatus(pgTextVal(m.Status)),
		PaymentType:            rentalDomain.PaymentType(m.PaymentType),
		PaymentMethod:          pgTextToPtr(m.PaymentMethod),
		LateFeeAmount:          moneyValueFromJSON(m.LateFeeAmount),
		LateFeeApplied:         m.LateFeeApplied.Bool,
		FinancialTransactionID: pgUUIDToIDPtr(m.FinancialTransactionID),
		PaymentID:              pgUUIDToIDPtr(m.PaymentID),
		ExternalTransactionID:  pgTextToPtr(m.ExternalTransactionID),
		ProcessorResponse:      pgTextToPtr(m.ProcessorResponse),
		FailureReason:          pgTextToPtr(m.FailureReason),
		RefundAmount:           moneyValueFromJSON(m.RefundAmount),
		RefundReason:           pgTextVal(m.RefundReason),
		RefundedAt:             timePtrFromTz(m.RefundedAt),
		PaymentNotes:           pgTextToPtr(m.PaymentNotes),
		Metadata:               jsonToDatatypes(m.Metadata),
		Source:                 m.Source,
		LedgerStatus:           m.LedgerStatus,
		ImportJobID:            pgUUIDToStrPtr(m.ImportJobID),
		ClearanceStatus:        rentalDomain.ClearanceStatus(m.ClearanceStatus),
		ClearedAt:              timePtrFromTz(m.ClearedAt),
		ClearedBy:              pgUUIDToIDPtr(m.ClearedBy),
		ClearanceReference:     m.ClearanceReference,
		ReversedAt:             timePtrFromTz(m.ReversedAt),
		ReversedBy:             pgUUIDToIDPtr(m.ReversedBy),
		ReversalReason:         m.ReversalReason,
		UnappliedAmount:        int64FromNumeric(m.UnappliedAmount),
		PendingAmount:          int64FromNumeric(m.PendingAmount),
		PendingPaymentMethod:   m.PendingPaymentMethod,
		PendingTransactionID:   m.PendingTransactionID,
		PaymentKind:            rentalDomain.PaymentKind(m.PaymentKind),
		LineItems:              jsonToDatatypes(m.LineItems),
		PeriodIndex:            pgInt4ToPtr(m.PeriodIndex),
		Applications:           jsonToDatatypes(m.Applications),
		CreatedBy:              pgUUIDToID(m.CreatedBy),
		UpdatedBy:              pgUUIDToID(m.UpdatedBy),
	}
	p.ID = pgUUIDToID(m.ID)
	p.TenantID = pgUUIDToID(m.TenantID)
	p.CreatedAt = timeFromTz(m.CreatedAt)
	p.UpdatedAt = timeFromTz(m.UpdatedAt)
	return p, nil
}

// applicationsOrEmpty renders the append-only journal for the NOT NULL jsonb
// applications column (nil/empty → '[]').
func applicationsOrEmpty(j json.RawMessage) json.RawMessage {
	if len(j) == 0 {
		return json.RawMessage("[]")
	}
	return json.RawMessage(j)
}

func (r *RentPaymentRepositoryImpl) createParams(p *rentalDomain.RentPayment) rentaldb.CreateRentPaymentParams {
	return rentaldb.CreateRentPaymentParams{
		ID:                     idToPgUUID(p.ID),
		TenantID:               idToPgUUID(p.TenantID),
		LeaseID:                idToPgUUID(p.LeaseID),
		AmountDue:              mustJSON(p.AmountDue),
		AmountPaid:             mustJSON(p.AmountPaid),
		DueDate:                pgDate(p.DueDate),
		PaidDate:               pgTimestamptzPtr(p.PaidDate),
		Status:                 pgText(string(p.Status)),
		PaymentType:            string(p.PaymentType),
		PaymentMethod:          pgTextPtr(p.PaymentMethod),
		LateFeeAmount:          mustJSON(p.LateFeeAmount),
		LateFeeApplied:         pgtype.Bool{Bool: p.LateFeeApplied, Valid: true},
		FinancialTransactionID: idPtrToPgUUID(p.FinancialTransactionID),
		PaymentID:              idPtrToPgUUID(p.PaymentID),
		ExternalTransactionID:  pgTextPtr(p.ExternalTransactionID),
		ProcessorResponse:      pgTextPtr(p.ProcessorResponse),
		FailureReason:          pgTextPtr(p.FailureReason),
		RefundAmount:           mustJSON(p.RefundAmount),
		RefundReason:           pgText(p.RefundReason),
		RefundedAt:             pgTimestamptzPtr(p.RefundedAt),
		PaymentNotes:           pgTextPtr(p.PaymentNotes),
		Metadata:               datatypesToJSON(p.Metadata),
		Source:                 leaseOrDefault(p.Source, "manual"),
		LedgerStatus:           leaseOrDefault(p.LedgerStatus, "posted"),
		ImportJobID:            strPtrToPgUUID(p.ImportJobID),
		ClearanceStatus:        leaseOrDefault(string(p.ClearanceStatus), "cleared"),
		ClearedAt:              pgTimestamptzPtr(p.ClearedAt),
		ClearedBy:              idPtrToPgUUID(p.ClearedBy),
		ClearanceReference:     p.ClearanceReference,
		ReversedAt:             pgTimestamptzPtr(p.ReversedAt),
		ReversedBy:             idPtrToPgUUID(p.ReversedBy),
		ReversalReason:         p.ReversalReason,
		UnappliedAmount:        pgNumericFromInt64(p.UnappliedAmount),
		PendingAmount:          pgNumericFromInt64(p.PendingAmount),
		PendingPaymentMethod:   p.PendingPaymentMethod,
		PendingTransactionID:   p.PendingTransactionID,
		PaymentKind:            leaseOrDefault(string(p.PaymentKind), "recurring"),
		LineItems:              datatypesToJSON(p.LineItems),
		PeriodIndex:            pgInt4Ptr(p.PeriodIndex),
		Applications:           applicationsOrEmpty(p.Applications),
		CreatedBy:              idToPgUUID(p.CreatedBy),
		UpdatedBy:              idToPgUUID(orZeroID(p.UpdatedBy, p.CreatedBy)),
		CreatedAt:              pgTimestamptzOrNow(p.CreatedAt),
		UpdatedAt:              pgTimestamptzOrNow(p.UpdatedAt),
	}
}

func mustJSON(m domain.Money) []byte {
	b, _ := json.Marshal(m)
	return b
}

func orZeroID(id, fallback domain.ID) domain.ID {
	if id.IsEmpty() {
		return fallback
	}
	return id
}

// ---- CRUD ----

func (r *RentPaymentRepositoryImpl) Create(ctx context.Context, payment *rentalDomain.RentPayment) error {
	if payment.CreatedAt.IsZero() {
		payment.CreatedAt = time.Now().UTC()
	}
	if payment.UpdatedAt.IsZero() {
		payment.UpdatedAt = time.Now().UTC()
	}
	return runInTenantTx(ctx, r.pool, payment.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return rentalsqlc.NewQuerier(tx).CreateRentPayment(ctx, r.createParams(payment))
	})
}

func (r *RentPaymentRepositoryImpl) CreateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	if len(payments) == 0 {
		return nil
	}
	return runInTenantTx(ctx, r.pool, payments[0].TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := rentalsqlc.NewQuerier(tx)
		for _, p := range payments {
			if p.CreatedAt.IsZero() {
				p.CreatedAt = time.Now().UTC()
			}
			if p.UpdatedAt.IsZero() {
				p.UpdatedAt = time.Now().UTC()
			}
			if err := q.CreateRentPayment(ctx, r.createParams(p)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *RentPaymentRepositoryImpl) Update(ctx context.Context, payment *rentalDomain.RentPayment) error {
	payment.UpdatedAt = time.Now().UTC()
	p := r.createParams(payment)
	return runInTenantTx(ctx, r.pool, payment.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return rentalsqlc.NewQuerier(tx).UpdateRentPayment(ctx, rentaldb.UpdateRentPaymentParams{
			ID:                     p.ID,
			LeaseID:                p.LeaseID,
			AmountDue:              p.AmountDue,
			AmountPaid:             p.AmountPaid,
			DueDate:                p.DueDate,
			PaidDate:               p.PaidDate,
			Status:                 p.Status,
			PaymentType:            p.PaymentType,
			PaymentMethod:          p.PaymentMethod,
			LateFeeAmount:          p.LateFeeAmount,
			LateFeeApplied:         p.LateFeeApplied,
			FinancialTransactionID: p.FinancialTransactionID,
			PaymentID:              p.PaymentID,
			ExternalTransactionID:  p.ExternalTransactionID,
			ProcessorResponse:      p.ProcessorResponse,
			FailureReason:          p.FailureReason,
			RefundAmount:           p.RefundAmount,
			RefundReason:           p.RefundReason,
			RefundedAt:             p.RefundedAt,
			PaymentNotes:           p.PaymentNotes,
			Metadata:               p.Metadata,
			Source:                 p.Source,
			LedgerStatus:           p.LedgerStatus,
			ImportJobID:            p.ImportJobID,
			ClearanceStatus:        p.ClearanceStatus,
			ClearedAt:              p.ClearedAt,
			ClearedBy:              p.ClearedBy,
			ClearanceReference:     p.ClearanceReference,
			ReversedAt:             p.ReversedAt,
			ReversedBy:             p.ReversedBy,
			ReversalReason:         p.ReversalReason,
			UnappliedAmount:        p.UnappliedAmount,
			PendingAmount:          p.PendingAmount,
			PendingPaymentMethod:   p.PendingPaymentMethod,
			PendingTransactionID:   p.PendingTransactionID,
			PaymentKind:            p.PaymentKind,
			LineItems:              p.LineItems,
			PeriodIndex:            p.PeriodIndex,
			Applications:           p.Applications,
			UpdatedBy:              p.UpdatedBy,
			UpdatedAt:              p.UpdatedAt,
		})
	})
}

func (r *RentPaymentRepositoryImpl) UpdateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	if len(payments) == 0 {
		return nil
	}
	return runInTenantTx(ctx, r.pool, payments[0].TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		// Enlist each Update into this one tx via ctx (WithPgxTx already stashed).
		for _, p := range payments {
			if err := r.Update(ctx, p); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *RentPaymentRepositoryImpl) Delete(ctx context.Context, id domain.ID) error {
	return runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return rentalsqlc.NewQuerier(tx).DeleteRentPayment(ctx, idToPgUUID(id))
	})
}

// ---- helpers for read fan-out ----

func (r *RentPaymentRepositoryImpl) one(ctx context.Context, tenant, notFoundKey string, notFoundNil bool, fn func(*rentaldb.Queries) ([]rentaldb.RentalRentPayment, error)) (*rentalDomain.RentPayment, error) {
	var out *rentalDomain.RentPayment
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(rentalsqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		p, e := rentPaymentToDomain(rows[0])
		if e != nil {
			return e
		}
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		if notFoundNil {
			return nil, nil
		}
		return nil, domain.NewNotFoundError("RentPayment", notFoundKey)
	}
	return out, nil
}

func (r *RentPaymentRepositoryImpl) many(ctx context.Context, tenant string, fn func(*rentaldb.Queries) ([]rentaldb.RentalRentPayment, error)) ([]*rentalDomain.RentPayment, error) {
	var out []*rentalDomain.RentPayment
	err := runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(rentalsqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		for i := range rows {
			p, e := rentPaymentToDomain(rows[i])
			if e != nil {
				return e
			}
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

// ---- reads ----

func (r *RentPaymentRepositoryImpl) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.RentPayment, error) {
	return r.one(ctx, database.TenantFromContext(ctx), id.String(), false, func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.GetRentPaymentByID(ctx, idToPgUUID(id))
	})
}

func (r *RentPaymentRepositoryImpl) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	return r.one(ctx, tenantID.String(), id.String(), false, func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.GetRentPaymentByIDTenant(ctx, rentaldb.GetRentPaymentByIDTenantParams{ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *RentPaymentRepositoryImpl) FindByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindRentPaymentsByLease(ctx, rentaldb.FindRentPaymentsByLeaseParams{LeaseID: idToPgUUID(leaseID), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *RentPaymentRepositoryImpl) FindUnlinkedPayments(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindUnlinkedRentPayments(ctx, rentaldb.FindUnlinkedRentPaymentsParams{TenantID: idToPgUUID(tenantID), LedgerStatus: string(rentalDomain.LedgerStatusUnlinked)})
	})
}

func (r *RentPaymentRepositoryImpl) FindByLeaseAndStatus(ctx context.Context, leaseID domain.ID, status rentalDomain.PaymentStatus, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindRentPaymentsByLeaseAndStatus(ctx, rentaldb.FindRentPaymentsByLeaseAndStatusParams{LeaseID: idToPgUUID(leaseID), Status: pgText(string(status)), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *RentPaymentRepositoryImpl) FindOverduePayments(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindOverdueRentPayments(ctx, rentaldb.FindOverdueRentPaymentsParams{
			TenantID: idToPgUUID(tenantID),
			Status:   pgText(string(rentalDomain.PaymentStatusOverdue)),
			Status_2: pgText(string(rentalDomain.PaymentStatusPending)),
			DueDate:  pgDate(time.Now()),
		})
	})
}

func (r *RentPaymentRepositoryImpl) FindPendingPayments(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindPendingRentPayments(ctx, rentaldb.FindPendingRentPaymentsParams{Status: pgText(string(rentalDomain.PaymentStatusPending)), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *RentPaymentRepositoryImpl) FindPaymentsDueInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindRentPaymentsDueInRange(ctx, rentaldb.FindRentPaymentsDueInRangeParams{DueDate: pgDate(startDate), DueDate_2: pgDate(endDate), TenantID: idToPgUUID(tenantID)})
	})
}

func (r *RentPaymentRepositoryImpl) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RentPayment, error) {
	lim := int32(limit)
	if limit <= 0 {
		lim = 2147483647 // no limit
	}
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.ListRentPayments(ctx, rentaldb.ListRentPaymentsParams{TenantID: idToPgUUID(tenantID), Limit: lim, Offset: int32(offset)})
	})
}

func (r *RentPaymentRepositoryImpl) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	var n int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		v, e := rentalsqlc.NewQuerier(tx).CountRentPayments(ctx, idToPgUUID(tenantID))
		n = v
		return e
	})
	return n, err
}

func (r *RentPaymentRepositoryImpl) FindByImportJobID(ctx context.Context, importJobID string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		jobID := importJobID
		return q.FindRentPaymentsByImportJobID(ctx, rentaldb.FindRentPaymentsByImportJobIDParams{TenantID: idToPgUUID(tenantID), ImportJobID: strPtrToPgUUID(&jobID)})
	})
}

func (r *RentPaymentRepositoryImpl) FindByLedgerStatus(ctx context.Context, ledgerStatus string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return r.many(ctx, tenantID.String(), func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindRentPaymentsByLedgerStatus(ctx, rentaldb.FindRentPaymentsByLedgerStatusParams{TenantID: idToPgUUID(tenantID), LedgerStatus: ledgerStatus})
	})
}

func (r *RentPaymentRepositoryImpl) FindByLeaseAndDueDate(ctx context.Context, leaseID domain.ID, dueDate time.Time, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	return r.one(ctx, tenantID.String(), "", true, func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindRentPaymentByLeaseAndDueDate(ctx, rentaldb.FindRentPaymentByLeaseAndDueDateParams{LeaseID: idToPgUUID(leaseID), TenantID: idToPgUUID(tenantID), DueDate: pgDate(dueDate)})
	})
}

func (r *RentPaymentRepositoryImpl) FindOpeningBalanceByLease(ctx context.Context, leaseID domain.ID, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	return r.one(ctx, tenantID.String(), "", true, func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindOpeningBalanceByLease(ctx, rentaldb.FindOpeningBalanceByLeaseParams{LeaseID: idToPgUUID(leaseID), TenantID: idToPgUUID(tenantID), PaymentType: string(rentalDomain.PaymentTypeOpeningBalance)})
	})
}

func (r *RentPaymentRepositoryImpl) FindFirstPaymentByLease(ctx context.Context, leaseID, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	return r.one(ctx, tenantID.String(), "", true, func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindFirstPaymentByLease(ctx, rentaldb.FindFirstPaymentByLeaseParams{LeaseID: idToPgUUID(leaseID), TenantID: idToPgUUID(tenantID), PaymentKind: string(rentalDomain.PaymentKindFirstPayment)})
	})
}

func (r *RentPaymentRepositoryImpl) FindOldestUnpaidRecurring(ctx context.Context, leaseID domain.ID, currency string, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	statuses := []string{
		string(rentalDomain.PaymentStatusPending),
		string(rentalDomain.PaymentStatusPartial),
		string(rentalDomain.PaymentStatusOverdue),
	}
	return r.one(ctx, tenantID.String(), "", true, func(q *rentaldb.Queries) ([]rentaldb.RentalRentPayment, error) {
		return q.FindOldestUnpaidRecurring(ctx, rentaldb.FindOldestUnpaidRecurringParams{
			LeaseID:     idToPgUUID(leaseID),
			TenantID:    idToPgUUID(tenantID),
			PaymentKind: string(rentalDomain.PaymentKindRecurring),
			Column4:     statuses,
			Column5:     currency,
		})
	})
}

// FindRecurringByIndex — dynamic optional status filter, so raw pgx.
func (r *RentPaymentRepositoryImpl) FindRecurringByIndex(ctx context.Context, leaseID domain.ID, periodIndex int, currency string, statuses []rentalDomain.PaymentStatus, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	sqlText := `SELECT * FROM rental.rent_payments
		WHERE lease_id = $1 AND tenant_id = $2 AND payment_kind = $3 AND period_index = $4
		  AND (amount_due->>'currency') = $5`
	args := []interface{}{leaseID.String(), tenantID.String(), string(rentalDomain.PaymentKindRecurring), periodIndex, currency}
	if len(statuses) > 0 {
		ss := make([]string, len(statuses))
		for i, s := range statuses {
			ss[i] = string(s)
		}
		args = append(args, ss)
		sqlText += fmt.Sprintf(" AND status = ANY($%d::text[])", len(args))
	}
	sqlText += " LIMIT 1"

	var out *rentalDomain.RentPayment
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, sqlText, args...)
		if e != nil {
			return e
		}
		defer rows.Close()
		items, e := pgx.CollectRows(rows, pgx.RowToStructByName[rentaldb.RentalRentPayment])
		if e != nil {
			return e
		}
		if len(items) == 0 {
			return nil
		}
		p, e := rentPaymentToDomain(items[0])
		if e != nil {
			return e
		}
		out = p
		return nil
	})
	return out, err
}

// ---- dynamic Search (raw pgx) ----

func (r *RentPaymentRepositoryImpl) buildSearchWhere(criteria rentalDomain.PaymentSearchCriteria) (string, []interface{}) {
	clauses := []string{"tenant_id = $1"}
	args := []interface{}{criteria.TenantID.String()}
	add := func(cond string, val interface{}) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf(cond, len(args)))
	}
	if criteria.LeaseID != nil {
		add("lease_id = $%d", criteria.LeaseID.String())
	}
	if criteria.Status != nil {
		add("status = $%d", string(*criteria.Status))
	}
	if criteria.DueDateFrom != nil {
		add("due_date >= $%d", *criteria.DueDateFrom)
	}
	if criteria.DueDateTo != nil {
		add("due_date <= $%d", *criteria.DueDateTo)
	}
	if criteria.PaidDateFrom != nil {
		add("paid_date >= $%d", *criteria.PaidDateFrom)
	}
	if criteria.PaidDateTo != nil {
		add("paid_date <= $%d", *criteria.PaidDateTo)
	}
	if criteria.MinAmount != nil {
		add("CAST(amount_due->>'amount' AS BIGINT) >= $%d", *criteria.MinAmount)
	}
	if criteria.MaxAmount != nil {
		add("CAST(amount_due->>'amount' AS BIGINT) <= $%d", *criteria.MaxAmount)
	}
	if criteria.Currency != "" {
		add("amount_due->>'currency' = $%d", criteria.Currency)
	}
	if criteria.PaymentMethod != nil {
		add("payment_method = $%d", *criteria.PaymentMethod)
	}
	if criteria.OverdueOnly {
		args = append(args, string(rentalDomain.PaymentStatusOverdue))
		i1 := len(args)
		args = append(args, string(rentalDomain.PaymentStatusPending))
		i2 := len(args)
		args = append(args, time.Now())
		i3 := len(args)
		clauses = append(clauses, fmt.Sprintf("(status = $%d OR (status = $%d AND due_date < $%d))", i1, i2, i3))
	}
	if criteria.LateFeeApplied != nil {
		add("late_fee_applied = $%d", *criteria.LateFeeApplied)
	}
	return "WHERE " + joinAnd(clauses), args
}

var sortableRentPaymentColumns = map[string]bool{
	"due_date": true, "paid_date": true, "created_at": true, "updated_at": true, "status": true,
}

func (r *RentPaymentRepositoryImpl) Search(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	where, args := r.buildSearchWhere(criteria)
	orderBy := "ORDER BY due_date DESC"
	if criteria.SortBy != "" && sortableRentPaymentColumns[criteria.SortBy] {
		dir := "DESC"
		if criteria.SortOrder == "asc" {
			dir = "ASC"
		}
		orderBy = "ORDER BY " + criteria.SortBy + " " + dir
	}
	sqlText := "SELECT * FROM rental.rent_payments " + where + " " + orderBy
	if criteria.Limit > 0 {
		args = append(args, criteria.Limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if criteria.Offset > 0 {
		args = append(args, criteria.Offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	var out []*rentalDomain.RentPayment
	err := runInTenantTx(ctx, r.pool, criteria.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, sqlText, args...)
		if e != nil {
			return e
		}
		defer rows.Close()
		items, e := pgx.CollectRows(rows, pgx.RowToStructByName[rentaldb.RentalRentPayment])
		if e != nil {
			return e
		}
		for i := range items {
			p, e := rentPaymentToDomain(items[i])
			if e != nil {
				return e
			}
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

func (r *RentPaymentRepositoryImpl) SearchCount(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) (int64, error) {
	where, args := r.buildSearchWhere(criteria)
	var n int64
	err := runInTenantTx(ctx, r.pool, criteria.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, "SELECT COUNT(*) FROM rental.rent_payments "+where, args...).Scan(&n)
	})
	return n, err
}

// ---- aggregates (raw pgx) ----

func (r *RentPaymentRepositoryImpl) GetTotalCollected(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (domain.Money, error) {
	var amount int64
	var currency string
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COALESCE(SUM(CAST(amount_paid->>'amount' AS BIGINT)), 0), COALESCE(MAX(amount_paid->>'currency'), '')
			FROM rental.rent_payments
			WHERE tenant_id = $1 AND paid_date BETWEEN $2 AND $3 AND status = $4`,
			tenantID.String(), startDate, endDate, string(rentalDomain.PaymentStatusPaid)).Scan(&amount, &currency)
	})
	if err != nil {
		return domain.Money{}, err
	}
	return domain.Money{Amount: amount, Currency: currency}, nil
}

func (r *RentPaymentRepositoryImpl) GetTotalOutstanding(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (domain.Money, error) {
	var amount int64
	var currency string
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COALESCE(SUM(
				CAST(amount_due->>'amount' AS BIGINT) +
				CAST(late_fee_amount->>'amount' AS BIGINT) -
				CAST(amount_paid->>'amount' AS BIGINT)), 0),
				COALESCE(MAX(amount_due->>'currency'), '')
			FROM rental.rent_payments
			WHERE tenant_id = $1 AND due_date BETWEEN $2 AND $3 AND status = ANY($4::text[])`,
			tenantID.String(), startDate, endDate, []string{
				string(rentalDomain.PaymentStatusPending),
				string(rentalDomain.PaymentStatusOverdue),
				string(rentalDomain.PaymentStatusPartial),
			}).Scan(&amount, &currency)
	})
	if err != nil {
		return domain.Money{}, err
	}
	return domain.Money{Amount: amount, Currency: currency}, nil
}

func (r *RentPaymentRepositoryImpl) GetCollectionRate(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (float64, error) {
	var totalDue, totalCollected int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
				COALESCE(SUM(CAST(amount_due->>'amount' AS BIGINT) + CAST(late_fee_amount->>'amount' AS BIGINT)), 0),
				COALESCE(SUM(CAST(amount_paid->>'amount' AS BIGINT)), 0)
			FROM rental.rent_payments
			WHERE tenant_id = $1 AND due_date BETWEEN $2 AND $3`,
			tenantID.String(), startDate, endDate).Scan(&totalDue, &totalCollected)
	})
	if err != nil {
		return 0, err
	}
	if totalDue == 0 {
		return 0, nil
	}
	return float64(totalCollected) / float64(totalDue), nil
}

func (r *RentPaymentRepositoryImpl) UpdatePendingAmounts(ctx context.Context, leaseID, tenantID domain.ID, newAmount domain.Money) error {
	return runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE rental.rent_payments
			SET amount_due = jsonb_build_object('amount', $1::bigint, 'currency', $2::text),
			    updated_at = NOW()
			WHERE lease_id = $3 AND tenant_id = $4
			  AND status IN ('pending', 'overdue')
			  AND COALESCE((amount_paid->>'amount')::bigint, 0) = 0`,
			newAmount.Amount, newAmount.Currency, leaseID.String(), tenantID.String())
		if err != nil {
			return fmt.Errorf("failed to update pending payment amounts: %w", err)
		}
		return nil
	})
}

func (r *RentPaymentRepositoryImpl) GetLeasePaymentSummary(ctx context.Context, leaseID, tenantID domain.ID, from, to time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	var agg struct {
		totalDue, totalPaid, totalPenalties float64
		paymentsExpected, received, overdue int
		currency                            string
	}
	var monthlyRent float64
	var leaseCurrency string
	var metadata []byte

	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		if e := tx.QueryRow(ctx, `
			SELECT
				COALESCE(SUM((amount_due->>'amount')::numeric), 0),
				COALESCE(SUM((amount_paid->>'amount')::numeric), 0),
				COALESCE(SUM(CASE WHEN late_fee_applied = true THEN (late_fee_amount->>'amount')::numeric ELSE 0 END), 0),
				COUNT(*),
				COUNT(*) FILTER (WHERE status IN ('paid','partial','overpaid')),
				COUNT(*) FILTER (WHERE status = 'overdue' OR (status = 'pending' AND due_date < NOW())),
				COALESCE(MODE() WITHIN GROUP (ORDER BY amount_due->>'currency'), 'XOF')
			FROM rental.rent_payments
			WHERE lease_id = $1 AND tenant_id = $2 AND due_date BETWEEN $3 AND $4`,
			leaseID.String(), tenantID.String(), from, to).Scan(
			&agg.totalDue, &agg.totalPaid, &agg.totalPenalties,
			&agg.paymentsExpected, &agg.received, &agg.overdue, &agg.currency); e != nil {
			return e
		}
		// Lease metadata for the breakdown.
		return tx.QueryRow(ctx, `
			SELECT (monthly_rent->>'amount')::numeric, monthly_rent->>'currency', metadata
			FROM rental.leases WHERE id = $1 AND tenant_id = $2`,
			leaseID.String(), tenantID.String()).Scan(&monthlyRent, &leaseCurrency, &metadata)
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	currency := agg.currency
	if currency == "" {
		if leaseCurrency != "" {
			currency = leaseCurrency
		} else {
			currency = "XOF"
		}
	}

	var breakdown *rentalDomain.PaymentBreakdown
	if monthlyRent > 0 {
		breakdown = &rentalDomain.PaymentBreakdown{BaseRent: monthlyRent}
		if len(metadata) > 0 {
			breakdown.Charges = parseRecurringCharges(metadata)
			for _, c := range breakdown.Charges {
				breakdown.RecurringCharges += c.Amount
			}
		}
		breakdown.TotalMonthly = breakdown.BaseRent + breakdown.RecurringCharges
	}

	totalArrears := agg.totalDue - agg.totalPaid
	if totalArrears < 0 {
		totalArrears = 0
	}
	totalOutstanding := totalArrears + agg.totalPenalties
	var collectionRate float64
	if agg.totalDue > 0 {
		raw := (agg.totalPaid / agg.totalDue) * 100
		collectionRate = float64(int(raw*10+0.5)) / 10
	}

	return &rentalDomain.LeasePaymentSummary{
		Period:           rentalDomain.PaymentSummaryPeriod{From: from.Format("2006-01-02"), To: to.Format("2006-01-02")},
		TotalDue:         agg.totalDue,
		TotalPaid:        agg.totalPaid,
		TotalArrears:     totalArrears,
		TotalPenalties:   agg.totalPenalties,
		TotalOutstanding: totalOutstanding,
		CollectionRate:   collectionRate,
		PaymentsExpected: agg.paymentsExpected,
		PaymentsReceived: agg.received,
		PaymentsOverdue:  agg.overdue,
		Currency:         currency,
		Breakdown:        breakdown,
	}, nil
}

func parseRecurringCharges(metadata []byte) []rentalDomain.ChargeItem {
	var root struct {
		Fees struct {
			RecurringFees []struct {
				Name      string `json:"name"`
				Frequency string `json:"frequency"`
				Amount    struct {
					Amount float64 `json:"amount"`
				} `json:"amount"`
			} `json:"recurring_fees"`
		} `json:"fees"`
	}
	if err := json.Unmarshal(metadata, &root); err != nil {
		return nil
	}
	var charges []rentalDomain.ChargeItem
	for _, fee := range root.Fees.RecurringFees {
		if fee.Frequency == "monthly" && fee.Amount.Amount > 0 {
			charges = append(charges, rentalDomain.ChargeItem{Name: fee.Name, Amount: fee.Amount.Amount})
		}
	}
	return charges
}

// FindApplicationByReceiptID — raw pgx: lateral over the applications journal.
func (r *RentPaymentRepositoryImpl) FindApplicationByReceiptID(ctx context.Context, leaseID domain.ID, receiptID string, tenantID domain.ID) ([]rentalDomain.ApplicationLocation, error) {
	var out []rentalDomain.ApplicationLocation
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `
			SELECT rp.id::text, rp.period_index,
			       ((app.value->'amount'->>'amount')::bigint),
			       (app.value->'amount'->>'currency'),
			       (app.value->>'received_at')::timestamptz
			FROM rental.rent_payments rp
			CROSS JOIN LATERAL jsonb_array_elements(rp.applications) AS app
			WHERE rp.lease_id = $1 AND rp.tenant_id = $2 AND (app.value->>'receipt_id') = $3
			ORDER BY rp.period_index NULLS LAST`,
			leaseID.String(), tenantID.String(), receiptID)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var idStr, currency string
			var periodIndex *int
			var applied int64
			var receivedAt time.Time
			if e := rows.Scan(&idStr, &periodIndex, &applied, &currency, &receivedAt); e != nil {
				return e
			}
			pid, e := domain.ParseID(idStr)
			if e != nil {
				return fmt.Errorf("FindApplicationByReceiptID: bad UUID %q: %w", idStr, e)
			}
			idx := 0
			if periodIndex != nil {
				idx = *periodIndex
			}
			out = append(out, rentalDomain.ApplicationLocation{
				RentPaymentID: pid,
				PeriodIndex:   idx,
				AppliedAmount: domain.Money{Amount: applied, Currency: currency},
				ReceivedAt:    receivedAt,
			})
		}
		return rows.Err()
	})
	return out, err
}

func joinAnd(clauses []string) string {
	out := ""
	for i, c := range clauses {
		if i > 0 {
			out += " AND "
		}
		out += c
	}
	return out
}
