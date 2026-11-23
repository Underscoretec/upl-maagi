package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// owner_payment_schedule_pgx.go — FinancialRepository payment-schedule methods
// (owner GORM-exit Phase 3). These are STATIC queries → sqlc (ownerdb); the
// generated querier is bound to a database.InTenantTx / RunInTenantTx pgx tx
// (owner.payment_schedules is RLS-forced). Money (minimum_amount, hold_threshold)
// and the jsonb configuration column map directly via sqlc.yaml overrides.

func scheduleConfig(s *domain.PaymentSchedule) json.RawMessage {
	if len(s.Configuration) == 0 {
		return nil
	}
	return json.RawMessage(s.Configuration)
}

func (r *OwnerFinancialRepository) CreatePaymentSchedule(ctx context.Context, schedule *domain.PaymentSchedule) error {
	now := time.Now().UTC()
	if schedule.CreatedAt.IsZero() {
		schedule.CreatedAt = now
	}
	schedule.UpdatedAt = now
	updatedBy := schedule.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = schedule.CreatedBy
	}
	err := database.InTenantTx(ctx, r.pilotPool, schedule.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return ownerdb.New(tx).CreatePaymentSchedule(ctx, ownerdb.CreatePaymentScheduleParams{
				ID:                     pgconv.IDToPgUUID(schedule.ID),
				OwnerID:                pgconv.IDToPgUUID(schedule.OwnerID),
				ScheduleType:           string(schedule.ScheduleType),
				PaymentDay1:            int32(schedule.PaymentDay1),
				PaymentDay2:            int32(schedule.PaymentDay2),
				IsActive:               schedule.IsActive,
				AutoGenerate:           schedule.AutoGenerate,
				PreferredPaymentMethod: pgconv.PgText(schedule.PreferredPaymentMethod),
				BankAccountID:          pgconv.IDPtrToPgUUID(schedule.BankAccountID),
				LastExecuted:           pgconv.PgTimestamptzPtr(schedule.LastExecuted),
				NextExecution:          pgconv.PgTimestamptz(schedule.NextExecution),
				Configuration:          scheduleConfig(schedule),
				Notes:                  pgconv.PgText(schedule.Notes),
				TenantID:               pgconv.IDToPgUUID(schedule.TenantID),
				CreatedAt:              pgconv.PgTimestamptz(schedule.CreatedAt),
				UpdatedAt:              pgconv.PgTimestamptz(schedule.UpdatedAt),
				CreatedBy:              pgconv.IDToPgUUID(schedule.CreatedBy),
				UpdatedBy:              pgconv.IDOrNull(updatedBy),
				MinimumAmount:          schedule.MinimumAmount,
				HoldThreshold:          schedule.HoldThreshold,
			})
		})
	if err != nil {
		return fmt.Errorf("failed to create payment schedule: %w", err)
	}
	return nil
}

func (r *OwnerFinancialRepository) GetPaymentSchedule(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*domain.PaymentSchedule, error) {
	var result *domain.PaymentSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := ownerdb.New(tx).GetPaymentScheduleByOwner(ctx, ownerdb.GetPaymentScheduleByOwnerParams{
				OwnerID: pgconv.IDToPgUUID(ownerID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return sharedDomain.NewDomainError("schedule_not_found", "Payment schedule not found")
			}
			if e != nil {
				return e
			}
			result = scheduleFromGetRow(row)
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *OwnerFinancialRepository) UpdatePaymentSchedule(ctx context.Context, schedule *domain.PaymentSchedule) error {
	schedule.UpdatedAt = time.Now().UTC()
	updatedBy := schedule.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = schedule.CreatedBy
	}
	err := database.InTenantTx(ctx, r.pilotPool, schedule.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, e := ownerdb.New(tx).UpdatePaymentSchedule(ctx, ownerdb.UpdatePaymentScheduleParams{
				ID:                     pgconv.IDToPgUUID(schedule.ID),
				OwnerID:                pgconv.IDToPgUUID(schedule.OwnerID),
				ScheduleType:           string(schedule.ScheduleType),
				PaymentDay1:            int32(schedule.PaymentDay1),
				PaymentDay2:            int32(schedule.PaymentDay2),
				IsActive:               schedule.IsActive,
				AutoGenerate:           schedule.AutoGenerate,
				PreferredPaymentMethod: pgconv.PgText(schedule.PreferredPaymentMethod),
				BankAccountID:          pgconv.IDPtrToPgUUID(schedule.BankAccountID),
				LastExecuted:           pgconv.PgTimestamptzPtr(schedule.LastExecuted),
				NextExecution:          pgconv.PgTimestamptz(schedule.NextExecution),
				Configuration:          scheduleConfig(schedule),
				Notes:                  pgconv.PgText(schedule.Notes),
				UpdatedAt:              pgconv.PgTimestamptz(schedule.UpdatedAt),
				UpdatedBy:              pgconv.IDOrNull(updatedBy),
				MinimumAmount:          schedule.MinimumAmount,
				HoldThreshold:          schedule.HoldThreshold,
				TenantID:               pgconv.IDToPgUUID(schedule.TenantID),
			})
			if e != nil {
				return e
			}
			if n == 0 {
				return fmt.Errorf("payment schedule %s not found for update", schedule.ID)
			}
			return nil
		})
	if err != nil {
		return fmt.Errorf("failed to update payment schedule: %w", err)
	}
	return nil
}

func (r *OwnerFinancialRepository) GetSchedulesDueForExecution(ctx context.Context, tenantID sharedDomain.ID, executionDate time.Time) ([]domain.PaymentSchedule, error) {
	var out []domain.PaymentSchedule
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).ListSchedulesDueForExecution(ctx, ownerdb.ListSchedulesDueForExecutionParams{
				TenantID: pgconv.IDToPgUUID(tenantID), NextExecution: pgconv.PgTimestamptz(executionDate),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				out = append(out, *scheduleFromDueRow(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get schedules due for execution: %w", err)
	}
	return out, nil
}

// --- row → domain mappers (Get/List rows are structurally identical) ---

func scheduleFromGetRow(r ownerdb.GetPaymentScheduleByOwnerRow) *domain.PaymentSchedule {
	s := &domain.PaymentSchedule{
		OwnerID:                pgconv.PgUUIDToID(r.OwnerID),
		ScheduleType:           domain.PaymentScheduleType(r.ScheduleType),
		PaymentDay1:            int(r.PaymentDay1),
		PaymentDay2:            int(r.PaymentDay2),
		IsActive:               r.IsActive,
		AutoGenerate:           r.AutoGenerate,
		PreferredPaymentMethod: pgconv.PgTextVal(r.PreferredPaymentMethod),
		BankAccountID:          pgconv.PgUUIDToIDPtr(r.BankAccountID),
		LastExecuted:           pgconv.TimePtrFromTz(r.LastExecuted),
		NextExecution:          pgconv.TimeFromTz(r.NextExecution),
		Configuration:          sharedDomain.JSONRaw(r.Configuration),
		Notes:                  pgconv.PgTextVal(r.Notes),
		MinimumAmount:          r.MinimumAmount,
		HoldThreshold:          r.HoldThreshold,
	}
	s.ID = pgconv.PgUUIDToID(r.ID)
	s.TenantID = pgconv.PgUUIDToID(r.TenantID)
	s.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	s.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	s.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	s.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	return s
}

func scheduleFromDueRow(r ownerdb.ListSchedulesDueForExecutionRow) *domain.PaymentSchedule {
	return scheduleFromGetRow(ownerdb.GetPaymentScheduleByOwnerRow(r))
}
