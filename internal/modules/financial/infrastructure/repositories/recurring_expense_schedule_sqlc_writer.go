package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// recurring_expense_schedule_sqlc_writer.go holds the sqlc/pgx WRITE
// implementations for RecurringExpenseScheduleRepository (Phase B —
// GORM-exit). RecurringExpenseSchedule has no BeforeCreate/BeforeUpdate GORM
// hooks. amount/tax_amount/metadata are jsonb columns mapped directly to
// sharedDomain.Money / *sharedDomain.Money / sharedDomain.JSONMap via the
// sqlc.yaml column overrides, so the mappers below pass schedule.Amount /
// schedule.TaxAmount / schedule.Metadata straight through — no
// json.RawMessage round-trip needed (contrast recurring_schedule_sqlc_writer.go,
// a different table with no such overrides).
//
// Each method opens its OWN database.RunInTenantTx — Create/Update/Delete are
// standalone mutations at the repository level. Create's caller
// (RecurringExpenseScheduleService.Create) wraps it in its own GORM
// RunInTransaction together with an outbox.SaveEvent call for atomicity with
// the schedule-created event; see the file doc on RecurringExpenseScheduleRepository
// for why that stays a documented two-transaction trade-off for now.

// createSQLC inserts a new RecurringExpenseSchedule over the pilot pool.
func (r *RecurringExpenseScheduleRepository) createSQLC(ctx context.Context, schedule *domain.RecurringExpenseSchedule) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pilotPool, schedule.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreateRecurringExpenseSchedule(ctx, recurringExpenseScheduleToCreateParams(schedule))
		})
	if err != nil {
		return sharedDomain.NewDomainError(
			"recurring_expense_schedule_create_failed",
			fmt.Sprintf("failed to create recurring expense schedule: %s", err.Error()),
		)
	}
	return nil
}

// updateSQLC persists changes to an existing RecurringExpenseSchedule over the
// pilot pool, scoped by id AND tenant_id. Mirrors
// RecurringExpenseScheduleRepository.Update's RowsAffected==0 ⇒
// not-found-or-stale semantics.
func (r *RecurringExpenseScheduleRepository) updateSQLC(ctx context.Context, schedule *domain.RecurringExpenseSchedule) error {
	userRole := database.UserRoleFromContext(ctx)
	var rows int64
	err := database.InTenantTx(ctx, r.pilotPool, schedule.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := financialsqlc.NewQuerier(tx).UpdateRecurringExpenseSchedule(ctx, recurringExpenseScheduleToUpdateParams(schedule))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update recurring expense schedule: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewDomainError(
			"recurring_expense_schedule_not_found_or_stale",
			"recurring expense schedule not found or has been modified by another operation",
		)
	}
	return nil
}

// deleteSQLC removes a schedule by ID scoped to tenantID over the pilot pool.
func (r *RecurringExpenseScheduleRepository) deleteSQLC(ctx context.Context, id, tenantID sharedDomain.ID) error {
	userRole := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).DeleteRecurringExpenseSchedule(ctx, financialdb.DeleteRecurringExpenseScheduleParams{
				ID:       idToPgUUID(id),
				TenantID: idToPgUUID(tenantID),
			})
		})
	if err != nil {
		return fmt.Errorf("failed to delete recurring expense schedule: %w", err)
	}
	return nil
}

// recurringExpenseScheduleToCreateParams maps a domain.RecurringExpenseSchedule
// onto CreateRecurringExpenseSchedule's params, mirroring GORM's column set
// exactly (version has no matching domain field and is excluded, letting the
// table default of 1 apply).
func recurringExpenseScheduleToCreateParams(s *domain.RecurringExpenseSchedule) financialdb.CreateRecurringExpenseScheduleParams {
	return financialdb.CreateRecurringExpenseScheduleParams{
		ID:        idToPgUUID(s.ID),
		TenantID:  idToPgUUID(s.TenantID),
		CreatedAt: pgTimestamptzFromTime(s.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(s.UpdatedAt),
		CreatedBy: idToPgUUID(s.CreatedBy),
		UpdatedBy: idToPgUUID(s.UpdatedBy),

		Name:        s.Name,
		Description: s.Description,
		Category:    string(s.Category),
		BearerType:  string(s.BearerType),
		BearerID:    optionalPgUUID(s.BearerID),
		PropertyID:  optionalPgUUID(s.PropertyID),
		VendorID:    optionalPgUUID(s.VendorID),

		Amount:    s.Amount,
		TaxAmount: s.TaxAmount,

		Frequency:          string(s.Frequency),
		StartDate:          pgDateFromTime(s.StartDate),
		EndDate:            pgDateFromPtr(s.EndDate),
		NextGenerationDate: pgTimestamptzFromTime(s.NextGenerationDate),

		LastGeneratedAt:        pgTimestamptzFromPtr(s.LastGeneratedAt),
		LastGeneratedExpenseID: optionalPgUUID(s.LastGeneratedExpenseID),
		AutoApprove:            s.AutoApprove,
		Status:                 string(s.Status),

		FailureCount:      int32(s.FailureCount),
		LastFailureAt:     pgTimestamptzFromPtr(s.LastFailureAt),
		LastFailureReason: pgText(s.LastFailureReason),
		PausedAt:          pgTimestamptzFromPtr(s.PausedAt),
		PausedReason:      pgText(s.PausedReason),

		GeneratedCount: int32(s.GeneratedCount),
		Metadata:       s.Metadata,
	}
}

// recurringExpenseScheduleToUpdateParams mirrors recurringExpenseScheduleToCreateParams
// minus the immutable id/tenant_id/created_at/created_by columns (id/tenant_id
// are used for the WHERE, not SET).
func recurringExpenseScheduleToUpdateParams(s *domain.RecurringExpenseSchedule) financialdb.UpdateRecurringExpenseScheduleParams {
	return financialdb.UpdateRecurringExpenseScheduleParams{
		ID:        idToPgUUID(s.ID),
		TenantID:  idToPgUUID(s.TenantID),
		UpdatedAt: pgTimestamptzFromTime(s.UpdatedAt),
		UpdatedBy: idToPgUUID(s.UpdatedBy),

		Name:        s.Name,
		Description: s.Description,
		Category:    string(s.Category),
		BearerType:  string(s.BearerType),
		BearerID:    optionalPgUUID(s.BearerID),
		PropertyID:  optionalPgUUID(s.PropertyID),
		VendorID:    optionalPgUUID(s.VendorID),

		Amount:    s.Amount,
		TaxAmount: s.TaxAmount,

		Frequency:          string(s.Frequency),
		StartDate:          pgDateFromTime(s.StartDate),
		EndDate:            pgDateFromPtr(s.EndDate),
		NextGenerationDate: pgTimestamptzFromTime(s.NextGenerationDate),

		LastGeneratedAt:        pgTimestamptzFromPtr(s.LastGeneratedAt),
		LastGeneratedExpenseID: optionalPgUUID(s.LastGeneratedExpenseID),
		AutoApprove:            s.AutoApprove,
		Status:                 string(s.Status),

		FailureCount:      int32(s.FailureCount),
		LastFailureAt:     pgTimestamptzFromPtr(s.LastFailureAt),
		LastFailureReason: pgText(s.LastFailureReason),
		PausedAt:          pgTimestamptzFromPtr(s.PausedAt),
		PausedReason:      pgText(s.PausedReason),

		GeneratedCount: int32(s.GeneratedCount),
		Metadata:       s.Metadata,
	}
}
