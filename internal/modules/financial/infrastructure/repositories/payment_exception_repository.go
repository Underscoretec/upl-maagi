package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/application/services"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PaymentExceptionRepository reads the records behind the Payment Center's "Approvals and
// exceptions" queue (payment_exceptions.sql) and stores who handles each item. It implements
// services.PaymentExceptionStore.
type PaymentExceptionRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPaymentExceptionRepository builds the repository.
func NewPaymentExceptionRepository(pilotPool *pgxpool.Pool) *PaymentExceptionRepository {
	return &PaymentExceptionRepository{pilotPool: pilotPool}
}

var _ services.PaymentExceptionStore = (*PaymentExceptionRepository)(nil)

func (r *PaymentExceptionRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q financialdb.Querier) error) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return fn(financialsqlc.NewQuerier(tx))
		})
}

// ListRecords returns advances waiting for approval and disbursements waiting for a signature,
// missing bank details, or failed since failedSince.
func (r *PaymentExceptionRepository) ListRecords(ctx context.Context, tenantID sharedDomain.ID, failedSince time.Time) ([]services.PaymentException, error) {
	out := []services.PaymentException{}
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListPaymentExceptionRecords(ctx, financialdb.ListPaymentExceptionRecordsParams{
			TenantID: idToPgUUID(tenantID), FailedSince: pgTimestamptzFromTime(failedSince),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			item := services.PaymentException{
				Kind: row.Kind, EntityID: fundsUUIDString(row.EntityID), PayeeType: row.PayeeType,
				PayeeID: fundsUUIDString(row.PayeeID), PayeeName: row.PayeeName, PayeeSalutation: row.PayeeSalutation, Amount: row.Amount,
				Currency: row.Currency, Reference: row.Reference, BatchID: batchUUIDPtr(row.BatchID), Detail: row.Detail,
				Description: row.Description, Category: row.Category,
			}
			if row.Since.Valid {
				t := row.Since.Time.UTC()
				item.Since = &t
			}
			out = append(out, item)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list payment exception records: %w", err)
	}
	return out, nil
}

// ListStates returns what is stored per item (assignee, note, resolution), by item key.
func (r *PaymentExceptionRepository) ListStates(ctx context.Context, tenantID sharedDomain.ID) (map[string]services.PaymentExceptionState, error) {
	out := map[string]services.PaymentExceptionState{}
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListPaymentExceptionAssignments(ctx, idToPgUUID(tenantID))
		if err != nil {
			return err
		}
		for _, row := range rows {
			st := services.PaymentExceptionState{
				AssigneeName: row.AssigneeName, Note: row.Note, NoteBy: row.NoteByName,
				Resolution: row.Resolution, ResolvedBy: row.ResolvedByName,
			}
			if row.AssigneeID.Valid {
				st.AssigneeID = fundsUUIDString(row.AssigneeID)
			}
			if row.NoteAt.Valid {
				t := row.NoteAt.Time.UTC()
				st.NoteAt = &t
			}
			if row.ResolvedAmount.Valid {
				v := row.ResolvedAmount.Int64
				st.ResolvedAmount = &v
			}
			if row.ResolvedAt.Valid {
				t := row.ResolvedAt.Time.UTC()
				st.ResolvedAt = &t
			}
			out[row.ItemKey] = st
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list payment exception states: %w", err)
	}
	return out, nil
}

// SetNote records the item's note.
func (r *PaymentExceptionRepository) SetNote(ctx context.Context, tenantID sharedDomain.ID, key, note string, by sharedDomain.ID) error {
	return r.run(ctx, tenantID, func(q financialdb.Querier) error {
		return q.UpsertPaymentExceptionNote(ctx, financialdb.UpsertPaymentExceptionNoteParams{
			TenantID: idToPgUUID(tenantID), ItemKey: key, Note: note, NoteBy: idToPgUUID(by),
		})
	})
}

// SetResolution records a resolution at an amount, or reopens the item when resolution is empty.
func (r *PaymentExceptionRepository) SetResolution(ctx context.Context, tenantID sharedDomain.ID, key, resolution string, amount int64, by sharedDomain.ID) error {
	params := financialdb.UpsertPaymentExceptionResolutionParams{TenantID: idToPgUUID(tenantID), ItemKey: key}
	if resolution != "" {
		params.Resolution = pgtype.Text{String: resolution, Valid: true}
		params.ResolvedAmount = pgtype.Int8{Int64: amount, Valid: true}
		params.ResolvedBy = idToPgUUID(by)
	}
	return r.run(ctx, tenantID, func(q financialdb.Querier) error {
		return q.UpsertPaymentExceptionResolution(ctx, params)
	})
}

// Assign records who handles an item, replacing any earlier assignment.
func (r *PaymentExceptionRepository) Assign(ctx context.Context, tenantID sharedDomain.ID, key string, assigneeID, assignedBy sharedDomain.ID) error {
	return r.run(ctx, tenantID, func(q financialdb.Querier) error {
		return q.UpsertPaymentExceptionAssignment(ctx, financialdb.UpsertPaymentExceptionAssignmentParams{
			TenantID: idToPgUUID(tenantID), ItemKey: key, AssigneeID: idToPgUUID(assigneeID), AssignedBy: idToPgUUID(assignedBy),
		})
	})
}

// Unassign takes an item back to the agency queue.
func (r *PaymentExceptionRepository) Unassign(ctx context.Context, tenantID sharedDomain.ID, key string) error {
	return r.run(ctx, tenantID, func(q financialdb.Querier) error {
		return q.DeletePaymentExceptionAssignment(ctx, financialdb.DeletePaymentExceptionAssignmentParams{
			TenantID: idToPgUUID(tenantID), ItemKey: key,
		})
	})
}
