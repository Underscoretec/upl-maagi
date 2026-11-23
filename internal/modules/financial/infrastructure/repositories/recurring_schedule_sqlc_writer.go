package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// recurring_schedule_sqlc_writer.go holds the sqlc/pgx WRITE implementations
// for RecurringScheduleRepository (Phase B — GORM-exit). RecurringInvoiceSchedule
// has no BeforeCreate/BeforeUpdate GORM hooks. items_template/metadata/
// payment_methods/tags are json.RawMessage per the sqlc.yaml column overrides
// (this table has neither the shared JSONMap nor Money overrides), so the
// mappers marshal them explicitly with the same helpers invoice_pgx_writer.go
// uses (jsonRawMessageFromBytes / marshalJSONSlice).
//
// Each method opens its OWN database.RunInTenantTx — Create/Update/Delete are
// standalone mutations at every recurring_schedule_service.go call site (a
// plain ctx, no enclosing GORM transaction, no outbox event — a simpler shape
// than RecurringExpenseScheduleService.Create).
//
// GetByID/Delete/BulkUpdateStatus carry no tenantID parameter on the domain
// interface — same posture as RevenueRepository.Delete — so tenant scope for
// the RunInTenantTx wrapper comes from database.TenantFromContext(ctx).

// createSQLC inserts a new RecurringInvoiceSchedule over the pilot pool.
func (r *RecurringScheduleRepository) createSQLC(ctx context.Context, schedule *domain.RecurringInvoiceSchedule) error {
	userRole := database.UserRoleFromContext(ctx)
	params, err := recurringInvoiceScheduleToCreateParams(schedule)
	if err != nil {
		return fmt.Errorf("failed to create recurring schedule: %w", err)
	}
	err = database.RunInTenantTx(ctx, r.pilotPool, schedule.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreateRecurringInvoiceSchedule(ctx, params)
		})
	if err != nil {
		return fmt.Errorf("failed to create recurring schedule: %w", err)
	}
	return nil
}

// updateSQLC persists changes to an existing RecurringInvoiceSchedule over the
// pilot pool. Mirrors RecurringScheduleRepository.Update (db.Save(schedule)) —
// id/tenant_id/created_at/created_by are immutable and excluded from SET, same
// convention as UpdateDisbursement.
func (r *RecurringScheduleRepository) updateSQLC(ctx context.Context, schedule *domain.RecurringInvoiceSchedule) error {
	userRole := database.UserRoleFromContext(ctx)
	params, err := recurringInvoiceScheduleToUpdateParams(schedule)
	if err != nil {
		return fmt.Errorf("failed to update recurring schedule: %w", err)
	}
	err = database.RunInTenantTx(ctx, r.pilotPool, schedule.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := financialsqlc.NewQuerier(tx).UpdateRecurringInvoiceSchedule(ctx, params)
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update recurring schedule: %w", err)
	}
	return nil
}

// deleteSQLC removes a RecurringInvoiceSchedule by ID over the pilot pool. The
// domain interface carries no tenantID parameter (db.Delete(&domain.
// RecurringInvoiceSchedule{}, "id = ?", id) on the GORM path relied on
// RLS-only isolation), so tenant scope comes from database.TenantFromContext(ctx)
// — same source as getByIDSQLC. The query still carries an explicit tenant_id
// predicate as a defensive belt-and-braces measure.
func (r *RecurringScheduleRepository) deleteSQLC(ctx context.Context, id sharedDomain.ID) error {
	tenantIDStr := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)
	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		return fmt.Errorf("failed to delete recurring schedule: invalid tenant context: %w", err)
	}
	err = database.RunInTenantTx(ctx, r.pilotPool, tenantIDStr, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).DeleteRecurringInvoiceSchedule(ctx, financialdb.DeleteRecurringInvoiceScheduleParams{
				ID:       idToPgUUID(id),
				TenantID: idToPgUUID(tenantID),
			})
		})
	if err != nil {
		return fmt.Errorf("failed to delete recurring schedule: %w", err)
	}
	return nil
}

// bulkUpdateStatusSQLC mirrors RecurringScheduleRepository.BulkUpdateStatus
// (Model(&domain.RecurringInvoiceSchedule{}).Where("id IN (?)", scheduleIDs).
// Update("status", status)) — no tenant_id predicate at all on the GORM path
// (RLS-only isolation), so tenant scope for the RunInTenantTx wrapper comes
// from database.TenantFromContext(ctx), matching deleteSQLC.
func (r *RecurringScheduleRepository) bulkUpdateStatusSQLC(ctx context.Context, scheduleIDs []sharedDomain.ID, status domain.RecurringScheduleStatus) error {
	tenantIDStr := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	ids := make([]pgtype.UUID, 0, len(scheduleIDs))
	for _, id := range scheduleIDs {
		ids = append(ids, idToPgUUID(id))
	}

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantIDStr, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).BulkUpdateRecurringInvoiceScheduleStatus(ctx, financialdb.BulkUpdateRecurringInvoiceScheduleStatusParams{
				Status: string(status),
				Ids:    ids,
			})
		})
	if err != nil {
		return fmt.Errorf("failed to bulk update status: %w", err)
	}
	return nil
}

// recurringInvoiceScheduleToCreateParams maps a domain.RecurringInvoiceSchedule
// onto CreateRecurringInvoiceSchedule's params, mirroring GORM's column set
// exactly. deleted_at/version have no matching domain field and are excluded,
// letting the table defaults (NULL, 1) apply.
func recurringInvoiceScheduleToCreateParams(s *domain.RecurringInvoiceSchedule) (financialdb.CreateRecurringInvoiceScheduleParams, error) {
	taxRate, err := pgNumericFromFloat(s.TaxRate)
	if err != nil {
		return financialdb.CreateRecurringInvoiceScheduleParams{}, fmt.Errorf("tax_rate: %w", err)
	}
	paymentMethods, err := marshalJSONSlice(s.PaymentMethods)
	if err != nil {
		return financialdb.CreateRecurringInvoiceScheduleParams{}, fmt.Errorf("payment_methods: %w", err)
	}
	tags, err := marshalJSONSlice(s.Tags)
	if err != nil {
		return financialdb.CreateRecurringInvoiceScheduleParams{}, fmt.Errorf("tags: %w", err)
	}

	return financialdb.CreateRecurringInvoiceScheduleParams{
		ID:        idToPgUUID(s.ID),
		TenantID:  idToPgUUID(s.TenantID),
		CreatedAt: pgTimestamptzFromTime(s.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(s.UpdatedAt),
		CreatedBy: idToPgUUID(s.CreatedBy),
		UpdatedBy: idToPgUUID(s.UpdatedBy),

		Name:               s.Name,
		Description:        pgText(s.Description),
		ClientID:           idToPgUUID(s.ClientID),
		ClientName:         s.ClientName,
		ClientEmail:        pgText(s.ClientEmail),
		ClientPhone:        pgText(s.ClientPhone),
		InvoiceTitle:       s.InvoiceTitle,
		InvoiceDescription: pgText(s.InvoiceDescription),
		Currency:           s.Currency,

		Frequency:          string(s.Frequency),
		IntervalValue:      int32(s.Interval),
		StartDate:          pgDateFromTime(s.StartDate),
		EndDate:            pgDateFromPtr(s.EndDate),
		NextGenerationDate: pgTimestamptzFromTime(s.NextGeneration),

		DaysInAdvance: pgInt4(s.DaysInAdvance),
		DueDaysOffset: pgInt4(s.DueDaysOffset),
		AutoSend:      pgBool(s.AutoSend),

		Status:            string(s.Status),
		MaxOccurrences:    pgInt4FromPtr(s.MaxOccurrences),
		CurrentOccurrence: pgInt4(s.CurrentOccurrence),

		PropertyID: optionalPgUUID(s.PropertyID),
		ContractID: optionalPgUUID(s.ContractID),
		ProjectID:  optionalPgUUID(s.ProjectID),

		ItemsTemplate:  jsonRawMessageFromBytes(s.ItemsTemplate),
		TaxRate:        taxRate,
		PaymentTerms:   pgText(s.PaymentTerms),
		PaymentMethods: paymentMethods,

		Template: pgText(s.Template),
		Language: pgText(s.Language),
		Notes:    pgText(s.Notes),
		Terms:    pgText(s.Terms),

		LastGeneratedAt: pgTimestamptzFromPtr(s.LastGeneratedAt),
		LastInvoiceID:   optionalPgUUID(s.LastInvoiceID),
		TotalGenerated:  pgInt4(s.TotalGenerated),

		LastError:    pgText(s.LastError),
		FailureCount: pgInt4(s.FailureCount),

		Tags:     tags,
		Metadata: jsonRawMessageFromBytes(s.Metadata),
	}, nil
}

// recurringInvoiceScheduleToUpdateParams mirrors
// recurringInvoiceScheduleToCreateParams minus the immutable id/tenant_id/
// created_at/created_by columns (id/tenant_id are used for the WHERE, not SET).
func recurringInvoiceScheduleToUpdateParams(s *domain.RecurringInvoiceSchedule) (financialdb.UpdateRecurringInvoiceScheduleParams, error) {
	taxRate, err := pgNumericFromFloat(s.TaxRate)
	if err != nil {
		return financialdb.UpdateRecurringInvoiceScheduleParams{}, fmt.Errorf("tax_rate: %w", err)
	}
	paymentMethods, err := marshalJSONSlice(s.PaymentMethods)
	if err != nil {
		return financialdb.UpdateRecurringInvoiceScheduleParams{}, fmt.Errorf("payment_methods: %w", err)
	}
	tags, err := marshalJSONSlice(s.Tags)
	if err != nil {
		return financialdb.UpdateRecurringInvoiceScheduleParams{}, fmt.Errorf("tags: %w", err)
	}

	return financialdb.UpdateRecurringInvoiceScheduleParams{
		ID:        idToPgUUID(s.ID),
		TenantID:  idToPgUUID(s.TenantID),
		UpdatedAt: pgTimestamptzFromTime(s.UpdatedAt),
		UpdatedBy: idToPgUUID(s.UpdatedBy),

		Name:               s.Name,
		Description:        pgText(s.Description),
		ClientID:           idToPgUUID(s.ClientID),
		ClientName:         s.ClientName,
		ClientEmail:        pgText(s.ClientEmail),
		ClientPhone:        pgText(s.ClientPhone),
		InvoiceTitle:       s.InvoiceTitle,
		InvoiceDescription: pgText(s.InvoiceDescription),
		Currency:           s.Currency,

		Frequency:          string(s.Frequency),
		IntervalValue:      int32(s.Interval),
		StartDate:          pgDateFromTime(s.StartDate),
		EndDate:            pgDateFromPtr(s.EndDate),
		NextGenerationDate: pgTimestamptzFromTime(s.NextGeneration),

		DaysInAdvance: pgInt4(s.DaysInAdvance),
		DueDaysOffset: pgInt4(s.DueDaysOffset),
		AutoSend:      pgBool(s.AutoSend),

		Status:            string(s.Status),
		MaxOccurrences:    pgInt4FromPtr(s.MaxOccurrences),
		CurrentOccurrence: pgInt4(s.CurrentOccurrence),

		PropertyID: optionalPgUUID(s.PropertyID),
		ContractID: optionalPgUUID(s.ContractID),
		ProjectID:  optionalPgUUID(s.ProjectID),

		ItemsTemplate:  jsonRawMessageFromBytes(s.ItemsTemplate),
		TaxRate:        taxRate,
		PaymentTerms:   pgText(s.PaymentTerms),
		PaymentMethods: paymentMethods,

		Template: pgText(s.Template),
		Language: pgText(s.Language),
		Notes:    pgText(s.Notes),
		Terms:    pgText(s.Terms),

		LastGeneratedAt: pgTimestamptzFromPtr(s.LastGeneratedAt),
		LastInvoiceID:   optionalPgUUID(s.LastInvoiceID),
		TotalGenerated:  pgInt4(s.TotalGenerated),

		LastError:    pgText(s.LastError),
		FailureCount: pgInt4(s.FailureCount),

		Tags:     tags,
		Metadata: jsonRawMessageFromBytes(s.Metadata),
	}, nil
}

// pgBool wraps a Go bool as a non-NULL pgtype.Bool. GORM writes the zero value
// false (not NULL) for a non-pointer bool column, so this is always Valid —
// the write-direction twin of pgBoolToBool in recurring_schedule_sqlc_reader.go.
func pgBool(b bool) pgtype.Bool { return pgtype.Bool{Bool: b, Valid: true} }
