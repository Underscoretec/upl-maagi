package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// CreatePaymentStatus creates a new renter payment status record.
func (r *OwnerPortalRepository) CreatePaymentStatus(ctx context.Context, paymentStatus *domain.RenterPaymentStatus) error {
	if err := paymentStatus.Validate(); err != nil {
		return fmt.Errorf("invalid payment status: %w", err)
	}
	now := time.Now().UTC()
	if paymentStatus.CreatedAt.IsZero() {
		paymentStatus.CreatedAt = now
	}
	paymentStatus.UpdatedAt = now
	updatedBy := paymentStatus.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = paymentStatus.CreatedBy
	}
	return database.InTenantTx(ctx, r.pilotPool, paymentStatus.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := ownerdb.New(tx).CreatePaymentStatus(ctx, ownerdb.CreatePaymentStatusParams{
				ID:                  pgconv.IDToPgUUID(paymentStatus.ID),
				OwnerID:             pgconv.IDToPgUUID(paymentStatus.OwnerID),
				PropertyID:          pgconv.IDToPgUUID(paymentStatus.PropertyID),
				RenterID:            pgconv.IDToPgUUID(paymentStatus.RenterID),
				RenterDisplayName:   paymentStatus.RenterDisplayName,
				UnitNumber:          pgconv.PgText(paymentStatus.UnitNumber),
				LeaseStartDate:      pgconv.PgDate(paymentStatus.LeaseStartDate),
				LeaseEndDate:        pgconv.PgDate(paymentStatus.LeaseEndDate),
				MonthlyRentAmount:   pgconv.PgNumeric(float64(paymentStatus.MonthlyRentAmount)),
				MonthlyRentCurrency: pgconv.PgText(paymentStatus.MonthlyRentCurrency),
				MonthYear:           pgconv.PgDate(paymentStatus.MonthYear),
				PaymentStatus:       string(paymentStatus.PaymentStatus),
				PaymentDate:         pgconv.PgTimestampPtr(paymentStatus.PaymentDate),
				DaysOverdue:         pgconv.PgInt4(paymentStatus.DaysOverdue),
				CreatedAt:           pgconv.PgTimestamptz(paymentStatus.CreatedAt),
				UpdatedAt:           pgconv.PgTimestamptz(paymentStatus.UpdatedAt),
				TenantID:            pgconv.IDToPgUUID(paymentStatus.TenantID),
				CreatedBy:           pgconv.IDToPgUUID(paymentStatus.CreatedBy),
				UpdatedBy:           pgconv.IDToPgUUID(updatedBy),
			}); err != nil {
				return fmt.Errorf("failed to create payment status: %w", err)
			}
			return nil
		})
}

// GetPaymentStatusByID retrieves a payment status by ID.
func (r *OwnerPortalRepository) GetPaymentStatusByID(ctx context.Context, tenantID, paymentStatusID sharedDomain.ID) (*domain.RenterPaymentStatus, error) {
	var result *domain.RenterPaymentStatus
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := ownerdb.New(tx).GetPaymentStatusByID(ctx, ownerdb.GetPaymentStatusByIDParams{
				ID: pgconv.IDToPgUUID(paymentStatusID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return sharedDomain.NewDomainError("payment_status_not_found", "Payment status not found")
			}
			if e != nil {
				return e
			}
			ps := paymentStatusFromRow(row)
			result = &ps
			enrichRenterSalutations(ctx, tx, []domain.RenterPaymentStatus{ps}, func(i int, sal string) { result.RenterSalutation = sal })
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetPaymentStatusesByOwner retrieves payment statuses for an owner with filtering
// (sqlc.narg optional filters + whitelisted CASE sort).
func (r *OwnerPortalRepository) GetPaymentStatusesByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters domain.PaymentStatusFilters) (*domain.PaginatedPaymentStatuses, error) {
	page, limit, offset := calculatePagination(filters.Page, filters.Limit)
	sortBy := filters.SortBy
	if sortBy == "" {
		sortBy = "month_year"
	}
	sortDesc := filters.SortOrder != "asc"

	var propertyID pgtype.UUID
	if filters.PropertyID != nil && !filters.PropertyID.IsEmpty() {
		propertyID = pgconv.IDToPgUUID(*filters.PropertyID)
	}
	var status pgtype.Text
	if filters.PaymentStatus.IsValid() {
		status = pgconv.PgText(string(filters.PaymentStatus))
	}

	var total int64
	var out []domain.RenterPaymentStatus
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := ownerdb.New(tx)
			n, e := q.CountPaymentStatusesByOwner(ctx, ownerdb.CountPaymentStatusesByOwnerParams{
				TenantID:      pgconv.IDToPgUUID(tenantID),
				OwnerID:       pgconv.IDToPgUUID(ownerID),
				PropertyID:    propertyID,
				PaymentStatus: status,
				MonthYearFrom: pgconv.PgDatePtr(filters.MonthYearFrom),
				MonthYearTo:   pgconv.PgDatePtr(filters.MonthYearTo),
			})
			if e != nil {
				return fmt.Errorf("failed to count payment statuses: %w", e)
			}
			total = n
			rows, e := q.ListPaymentStatusesByOwner(ctx, ownerdb.ListPaymentStatusesByOwnerParams{
				TenantID:      pgconv.IDToPgUUID(tenantID),
				OwnerID:       pgconv.IDToPgUUID(ownerID),
				PropertyID:    propertyID,
				PaymentStatus: status,
				MonthYearFrom: pgconv.PgDatePtr(filters.MonthYearFrom),
				MonthYearTo:   pgconv.PgDatePtr(filters.MonthYearTo),
				SortBy:        sortBy,
				SortDesc:      sortDesc,
				Lim:           int32(limit),
				Off:           int32(offset),
			})
			if e != nil {
				return fmt.Errorf("failed to get payment statuses: %w", e)
			}
			for _, row := range rows {
				out = append(out, paymentStatusFromRow(ownerdb.GetPaymentStatusByIDRow(row)))
			}
			enrichRenterSalutations(ctx, tx, out, func(i int, sal string) { out[i].RenterSalutation = sal })
			return nil
		})
	if err != nil {
		return nil, err
	}
	return buildPaginatedPaymentStatuses(out, total, page, limit), nil
}

// UpdatePaymentStatus updates an existing payment status.
func (r *OwnerPortalRepository) UpdatePaymentStatus(ctx context.Context, paymentStatus *domain.RenterPaymentStatus) error {
	if err := paymentStatus.Validate(); err != nil {
		return fmt.Errorf("invalid payment status: %w", err)
	}
	paymentStatus.UpdatedAt = time.Now().UTC()
	updatedBy := paymentStatus.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = paymentStatus.CreatedBy
	}
	return database.InTenantTx(ctx, r.pilotPool, paymentStatus.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := ownerdb.New(tx).UpdatePaymentStatus(ctx, ownerdb.UpdatePaymentStatusParams{
				ID:                  pgconv.IDToPgUUID(paymentStatus.ID),
				OwnerID:             pgconv.IDToPgUUID(paymentStatus.OwnerID),
				PropertyID:          pgconv.IDToPgUUID(paymentStatus.PropertyID),
				RenterID:            pgconv.IDToPgUUID(paymentStatus.RenterID),
				RenterDisplayName:   paymentStatus.RenterDisplayName,
				UnitNumber:          pgconv.PgText(paymentStatus.UnitNumber),
				LeaseStartDate:      pgconv.PgDate(paymentStatus.LeaseStartDate),
				LeaseEndDate:        pgconv.PgDate(paymentStatus.LeaseEndDate),
				MonthlyRentAmount:   pgconv.PgNumeric(float64(paymentStatus.MonthlyRentAmount)),
				MonthlyRentCurrency: pgconv.PgText(paymentStatus.MonthlyRentCurrency),
				MonthYear:           pgconv.PgDate(paymentStatus.MonthYear),
				PaymentStatus:       string(paymentStatus.PaymentStatus),
				PaymentDate:         pgconv.PgTimestampPtr(paymentStatus.PaymentDate),
				DaysOverdue:         pgconv.PgInt4(paymentStatus.DaysOverdue),
				UpdatedAt:           pgconv.PgTimestamptz(paymentStatus.UpdatedAt),
				UpdatedBy:           pgconv.IDToPgUUID(updatedBy),
				TenantID:            pgconv.IDToPgUUID(paymentStatus.TenantID),
			}); err != nil {
				return fmt.Errorf("failed to update payment status: %w", err)
			}
			return nil
		})
}

// DeletePaymentStatus deletes a payment status by ID.
func (r *OwnerPortalRepository) DeletePaymentStatus(ctx context.Context, tenantID, paymentStatusID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := ownerdb.New(tx).DeletePaymentStatus(ctx, ownerdb.DeletePaymentStatusParams{
				ID: pgconv.IDToPgUUID(paymentStatusID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("failed to delete payment status: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("payment_status_not_found", "Payment status not found")
			}
			return nil
		})
}

// GetOverduePayments retrieves all overdue payments for an owner.
func (r *OwnerPortalRepository) GetOverduePayments(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]domain.RenterPaymentStatus, error) {
	var payments []domain.RenterPaymentStatus
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetOverduePayments(ctx, ownerdb.GetOverduePaymentsParams{
				TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				payments = append(payments, paymentStatusFromRow(ownerdb.GetPaymentStatusByIDRow(row)))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get overdue payments: %w", err)
	}
	return payments, nil
}

// enrichRenterSalutations reads the title of each payment status's renter (a person's
// title code; none for a company) and hands it to set. Best-effort: a failed read
// leaves the titles empty rather than failing the portal read.
func enrichRenterSalutations(ctx context.Context, tx pgx.Tx, items []domain.RenterPaymentStatus, set func(i int, salutation string)) {
	if len(items) == 0 {
		return
	}
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.RenterID.String())
	}
	byID := readSalutations(ctx, tx, `
		SELECT r.id::text,
		       COALESCE(CASE WHEN COALESCE(r.renter_type,'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(r.salutation,'') END, '')
		FROM rental.renters r
		WHERE r.id = ANY($1::uuid[])`, ids)
	for i, it := range items {
		set(i, byID[it.RenterID.String()])
	}
}
