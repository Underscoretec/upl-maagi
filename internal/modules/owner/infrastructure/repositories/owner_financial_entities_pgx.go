package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// owner_financial_entities_pgx.go — sqlc implementations of the FinancialRepository
// rental-income and adjustment methods (owner GORM-exit). These entities map
// cleanly to their tables (unlike owner_expenses, which has schema drift and stays
// GORM for now). Money columns (jsonb) round-trip via domain.Money (sqlc column
// overrides). GetXByPeriod joins owner_statements to filter by owner + period.

// ---- Rental incomes -------------------------------------------------------

func riFromRow(r ownerdb.GetRentalIncomesRow) *domain.OwnerRentalIncome {
	ri := &domain.OwnerRentalIncome{
		StatementID:       pgconv.PgUUIDToID(r.StatementID),
		PropertyID:        pgconv.PgUUIDToID(r.PropertyID),
		PropertyAddress:   r.PropertyAddress,
		PropertyReference: r.PropertyReference,
		MonthlyRent:       r.MonthlyRent,
		RentPeriod:        r.RentPeriod,
		DaysInPeriod:      int(r.DaysInPeriod),
		RentReceived:      r.RentReceived,
		PaidDate:          pgconv.TimePtrFromTz(r.PaidDate),
		PaymentReference:  r.PaymentReference,
		OutstandingAmount: r.OutstandingAmount,
		RenterID:          pgconv.PgUUIDToIDPtr(r.RenterID),
		RenterName:        r.RenterName,
		CommissionType:    domain.CommissionType(r.CommissionType),
		CommissionRate:    pgconv.NumericToFloat(r.CommissionRate),
		CommissionAmount:  r.CommissionAmount,
		Notes:             r.Notes,
	}
	ri.ID = pgconv.PgUUIDToID(r.ID)
	ri.TenantID = pgconv.PgUUIDToID(r.TenantID)
	ri.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	ri.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	ri.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	ri.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	return ri
}

func (r *OwnerFinancialRepository) CreateRentalIncome(ctx context.Context, income *domain.OwnerRentalIncome) error {
	now := time.Now().UTC()
	if income.CreatedAt.IsZero() {
		income.CreatedAt = now
	}
	income.UpdatedAt = now
	updatedBy := income.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = income.CreatedBy
	}
	err := database.InTenantTx(ctx, r.pilotPool, income.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return ownerdb.New(tx).CreateRentalIncome(ctx, ownerdb.CreateRentalIncomeParams{
				ID:                pgconv.IDToPgUUID(income.ID),
				StatementID:       pgconv.IDToPgUUID(income.StatementID),
				PropertyID:        pgconv.IDToPgUUID(income.PropertyID),
				PropertyAddress:   income.PropertyAddress,
				PropertyReference: pgconv.PgText(income.PropertyReference),
				RentPeriod:        income.RentPeriod,
				DaysInPeriod:      int32(income.DaysInPeriod),
				PaidDate:          pgconv.PgTimestamptzPtr(income.PaidDate),
				PaymentReference:  pgconv.PgText(income.PaymentReference),
				RenterID:          pgconv.IDPtrToPgUUID(income.RenterID),
				RenterName:        pgconv.PgText(income.RenterName),
				CommissionType:    string(income.CommissionType),
				CommissionRate:    pgconv.PgNumeric(income.CommissionRate),
				Notes:             pgconv.PgText(income.Notes),
				TenantID:          pgconv.IDToPgUUID(income.TenantID),
				CreatedAt:         pgconv.PgTimestamptz(income.CreatedAt),
				UpdatedAt:         pgconv.PgTimestamptz(income.UpdatedAt),
				CreatedBy:         pgconv.IDToPgUUID(income.CreatedBy),
				UpdatedBy:         pgconv.IDOrNull(updatedBy),
				MonthlyRent:       income.MonthlyRent,
				RentReceived:      income.RentReceived,
				OutstandingAmount: income.OutstandingAmount,
				CommissionAmount:  income.CommissionAmount,
			})
		})
	if err != nil {
		return fmt.Errorf("failed to create rental income: %w", err)
	}
	return nil
}

func (r *OwnerFinancialRepository) GetRentalIncomes(ctx context.Context, tenantID, statementID sharedDomain.ID) ([]domain.OwnerRentalIncome, error) {
	var out []domain.OwnerRentalIncome
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetRentalIncomes(ctx, ownerdb.GetRentalIncomesParams{
				StatementID: pgconv.IDToPgUUID(statementID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				out = append(out, *riFromRow(row))
			}
			enrichIncomeRenterSalutations(ctx, tx, out)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get rental incomes: %w", err)
	}
	return out, nil
}

func (r *OwnerFinancialRepository) GetRentalIncomesByPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, startDate, endDate time.Time) ([]domain.OwnerRentalIncome, error) {
	var out []domain.OwnerRentalIncome
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetRentalIncomesByPeriod(ctx, ownerdb.GetRentalIncomesByPeriodParams{
				TenantID:        pgconv.IDToPgUUID(tenantID),
				OwnerID:         pgconv.IDToPgUUID(ownerID),
				PeriodStartDate: pgconv.PgTimestamptz(startDate),
				PeriodEndDate:   pgconv.PgTimestamptz(endDate),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				out = append(out, *riFromRow(ownerdb.GetRentalIncomesRow(row)))
			}
			enrichIncomeRenterSalutations(ctx, tx, out)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get rental incomes: %w", err)
	}
	return out, nil
}

// ---- Adjustments ----------------------------------------------------------

func adjFromRow(r ownerdb.GetAdjustmentsRow) *domain.OwnerAdjustment {
	a := &domain.OwnerAdjustment{
		StatementID:    pgconv.PgUUIDToID(r.StatementID),
		AdjustmentType: domain.OwnerAdjustmentType(r.AdjustmentType),
		Description:    r.Description,
		Amount:         r.Amount,
		IsCredit:       r.IsCredit,
		ReferenceID:    pgconv.PgUUIDToIDPtr(r.ReferenceID),
		ReferenceType:  r.ReferenceType,
		IsApproved:     r.IsApproved,
		ApprovedBy:     pgconv.PgUUIDToIDPtr(r.ApprovedBy),
		ApprovedAt:     pgconv.TimePtrFromTz(r.ApprovedAt),
		Reason:         r.Reason,
		Notes:          r.Notes,
	}
	a.ID = pgconv.PgUUIDToID(r.ID)
	a.TenantID = pgconv.PgUUIDToID(r.TenantID)
	a.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	a.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	a.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	a.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	return a
}

func (r *OwnerFinancialRepository) CreateAdjustment(ctx context.Context, adjustment *domain.OwnerAdjustment) error {
	now := time.Now().UTC()
	if adjustment.CreatedAt.IsZero() {
		adjustment.CreatedAt = now
	}
	adjustment.UpdatedAt = now
	updatedBy := adjustment.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = adjustment.CreatedBy
	}
	err := database.InTenantTx(ctx, r.pilotPool, adjustment.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return ownerdb.New(tx).CreateAdjustment(ctx, ownerdb.CreateAdjustmentParams{
				ID:             pgconv.IDToPgUUID(adjustment.ID),
				StatementID:    pgconv.IDToPgUUID(adjustment.StatementID),
				AdjustmentType: string(adjustment.AdjustmentType),
				Description:    adjustment.Description,
				IsCredit:       adjustment.IsCredit,
				ReferenceID:    pgconv.IDPtrToPgUUID(adjustment.ReferenceID),
				ReferenceType:  pgconv.PgText(adjustment.ReferenceType),
				IsApproved:     pgconv.PgBool(adjustment.IsApproved),
				ApprovedBy:     pgconv.IDPtrToPgUUID(adjustment.ApprovedBy),
				ApprovedAt:     pgconv.PgTimestamptzPtr(adjustment.ApprovedAt),
				Reason:         adjustment.Reason,
				Notes:          pgconv.PgText(adjustment.Notes),
				TenantID:       pgconv.IDToPgUUID(adjustment.TenantID),
				CreatedAt:      pgconv.PgTimestamptz(adjustment.CreatedAt),
				UpdatedAt:      pgconv.PgTimestamptz(adjustment.UpdatedAt),
				CreatedBy:      pgconv.IDToPgUUID(adjustment.CreatedBy),
				UpdatedBy:      pgconv.IDOrNull(updatedBy),
				Amount:         adjustment.Amount,
			})
		})
	if err != nil {
		return fmt.Errorf("failed to create adjustment: %w", err)
	}
	return nil
}

func (r *OwnerFinancialRepository) GetAdjustments(ctx context.Context, tenantID, statementID sharedDomain.ID) ([]domain.OwnerAdjustment, error) {
	var out []domain.OwnerAdjustment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetAdjustments(ctx, ownerdb.GetAdjustmentsParams{
				StatementID: pgconv.IDToPgUUID(statementID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				out = append(out, *adjFromRow(row))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get adjustments: %w", err)
	}
	return out, nil
}

func (r *OwnerFinancialRepository) GetAdjustmentsByPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, startDate, endDate time.Time) ([]domain.OwnerAdjustment, error) {
	var out []domain.OwnerAdjustment
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetAdjustmentsByPeriod(ctx, ownerdb.GetAdjustmentsByPeriodParams{
				TenantID:        pgconv.IDToPgUUID(tenantID),
				OwnerID:         pgconv.IDToPgUUID(ownerID),
				PeriodStartDate: pgconv.PgTimestamptz(startDate),
				PeriodEndDate:   pgconv.PgTimestamptz(endDate),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				out = append(out, *adjFromRow(ownerdb.GetAdjustmentsRow(row)))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get adjustments: %w", err)
	}
	return out, nil
}

func (r *OwnerFinancialRepository) ApproveAdjustment(ctx context.Context, tenantID, adjustmentID, approvedBy sharedDomain.ID) error {
	now := time.Now().UTC()
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, e := ownerdb.New(tx).ApproveAdjustment(ctx, ownerdb.ApproveAdjustmentParams{
				ID:         pgconv.IDToPgUUID(adjustmentID),
				TenantID:   pgconv.IDToPgUUID(tenantID),
				ApprovedBy: pgconv.IDOrNull(approvedBy),
				ApprovedAt: pgconv.PgTimestamptz(now),
			})
			if e != nil {
				return e
			}
			if n == 0 {
				return sharedDomain.NewDomainError("adjustment_not_found", "Adjustment not found")
			}
			return nil
		})
	if err != nil {
		return fmt.Errorf("failed to approve adjustment: %w", err)
	}
	return nil
}
