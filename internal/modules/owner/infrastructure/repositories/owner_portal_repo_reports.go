package repositories

import (
	"context"
	"database/sql"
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

// GetOwnerStatements retrieves paginated owner statements
func (r *OwnerPortalRepository) GetOwnerStatements(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters domain.PortalStatementFilters) (*domain.PaginatedPortalStatements, error) {
	// Set defaults
	page := filters.Page
	if page < 1 {
		page = 1
	}
	limit := filters.Limit
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	// Build query
	query := `
		SELECT
			id,
			statement_number,
			period_month,
			period_year,
			period_start_date,
			period_end_date,
			(gross_rental_income->>'amount')::BIGINT,
			gross_rental_income->>'currency',
			(total_expenses->>'amount')::BIGINT,
			total_expenses->>'currency',
			(net_amount->>'amount')::BIGINT,
			net_amount->>'currency',
			(amount_due->>'amount')::BIGINT,
			amount_due->>'currency',
			status,
			issued_date,
			due_date,
			paid_date
		FROM owner.owner_statements
		WHERE owner_id = $1 AND tenant_id = $2
	`

	args := []interface{}{pgconv.IDToPgUUID(ownerID), pgconv.IDToPgUUID(tenantID)}
	if filters.Year > 0 {
		query += fmt.Sprintf(" AND period_year = $%d", len(args)+1)
		args = append(args, filters.Year)
	}
	if filters.Month > 0 {
		query += fmt.Sprintf(" AND period_month = $%d", len(args)+1)
		args = append(args, filters.Month)
	}
	if filters.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", len(args)+1)
		args = append(args, filters.Status)
	}

	countQuery := "SELECT COUNT(*) FROM (" + query + ") as count_query"
	query += fmt.Sprintf(" ORDER BY period_year DESC, period_month DESC, issued_date DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	pagedArgs := append(append([]interface{}{}, args...), limit, offset)

	var total int64
	var statements []domain.OwnerStatementSummary
	txErr := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if e := tx.QueryRow(ctx, countQuery, args...).Scan(&total); e != nil {
				return fmt.Errorf("failed to count statements: %w", e)
			}
			rows, e := tx.Query(ctx, query, pagedArgs...)
			if e != nil {
				return fmt.Errorf("failed to query statements: %w", e)
			}
			defer rows.Close()
			for rows.Next() {
				var stmt domain.OwnerStatementSummary
				var grossIncomeAmt, totalExpensesAmt, netAmountAmt, amountDueAmt int64
				var grossIncomeCurr, totalExpensesCurr, netAmountCurr, amountDueCurr string
				var paidDate sql.NullTime

				err := rows.Scan(
					&stmt.ID,
					&stmt.StatementNumber,
					&stmt.PeriodMonth,
					&stmt.PeriodYear,
					&stmt.PeriodStartDate,
					&stmt.PeriodEndDate,
					&grossIncomeAmt,
					&grossIncomeCurr,
					&totalExpensesAmt,
					&totalExpensesCurr,
					&netAmountAmt,
					&netAmountCurr,
					&amountDueAmt,
					&amountDueCurr,
					&stmt.Status,
					&stmt.IssuedDate,
					&stmt.DueDate,
					&paidDate,
				)
				if err != nil {
					return fmt.Errorf("failed to scan statement: %w", err)
				}

				// Convert amounts from cents to float
				stmt.GrossIncome = domain.MoneyAmount{Amount: float64(grossIncomeAmt) / 100, Currency: grossIncomeCurr}
				stmt.TotalExpenses = domain.MoneyAmount{Amount: float64(totalExpensesAmt) / 100, Currency: totalExpensesCurr}
				stmt.NetAmount = domain.MoneyAmount{Amount: float64(netAmountAmt) / 100, Currency: netAmountCurr}
				stmt.AmountDue = domain.MoneyAmount{Amount: float64(amountDueAmt) / 100, Currency: amountDueCurr}

				if paidDate.Valid {
					stmt.PaidDate = &paidDate.Time
				}

				statements = append(statements, stmt)
			}
			return rows.Err()
		})
	if txErr != nil {
		return nil, txErr
	}

	if statements == nil {
		statements = []domain.OwnerStatementSummary{}
	}

	// Calculate pagination metadata
	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &domain.PaginatedPortalStatements{
		Statements:  statements,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// GetOwnerAgreements retrieves paginated management agreements for an owner
func (r *OwnerPortalRepository) GetOwnerAgreements(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters domain.PortalAgreementFilters) (*domain.PaginatedPortalAgreements, error) {
	// Set defaults
	page := filters.Page
	if page < 1 {
		page = 1
	}
	limit := filters.Limit
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	// Build base query
	query := `
		SELECT
			ma.id,
			ma.agreement_type,
			ma.status,
			ma.start_date,
			ma.end_date,
			ma.signed_by_owner_at,
			ma.management_fee_type,
			COALESCE(ma.management_fee_percentage, ma.management_fee_fixed_amount) as fee_value,
			ma.payment_frequency,
			ma.termination_notice_days,
			ma.auto_renewal,
			ma.created_at,
			ma.updated_at
		FROM owner.management_agreements ma
		WHERE ma.owner_id = $1
		  AND ma.tenant_id = $2
	`

	args := []interface{}{pgconv.IDToPgUUID(ownerID), pgconv.IDToPgUUID(tenantID)}
	filterClause := ""
	if filters.Status != "" {
		filterClause += fmt.Sprintf(" AND ma.status = $%d", len(args)+1)
		args = append(args, filters.Status)
	}
	if filters.PropertyID != nil {
		filterClause += fmt.Sprintf(" AND ma.property_ids @> ARRAY[$%d::uuid]", len(args)+1)
		args = append(args, pgconv.IDToPgUUID(*filters.PropertyID))
	}
	query += filterClause
	query += fmt.Sprintf(" ORDER BY ma.created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	pagedArgs := append(append([]interface{}{}, args...), limit, offset)

	countQuery := "SELECT COUNT(*) FROM owner.management_agreements ma WHERE ma.owner_id = $1 AND ma.tenant_id = $2" + filterClause

	var agreements []domain.OwnerAgreementDetail
	var total int64
	txErr := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := tx.Query(ctx, query, pagedArgs...)
			if e != nil {
				return fmt.Errorf("failed to query agreements: %w", e)
			}
			defer rows.Close()
			for rows.Next() {
				var agreement domain.OwnerAgreementDetail
				var endDate, signedDate sql.NullTime

				err := rows.Scan(
					&agreement.ID,
					&agreement.AgreementType,
					&agreement.Status,
					&agreement.StartDate,
					&endDate,
					&signedDate,
					&agreement.ManagementFeeType,
					&agreement.ManagementFeeValue,
					&agreement.Terms.PaymentTerms,
					&agreement.Terms.NoticePeriodDays,
					&agreement.Terms.AutoRenewal,
					&agreement.CreatedAt,
					&agreement.UpdatedAt,
				)
				if err != nil {
					return fmt.Errorf("failed to scan agreement: %w", err)
				}

				if endDate.Valid {
					agreement.EndDate = &endDate.Time
				}
				if signedDate.Valid {
					agreement.SignedDate = &signedDate.Time
				}

				// Initialize empty arrays
				agreement.Properties = []domain.AgreementProperty{}
				agreement.Terms.ResponsibilitiesOwner = []string{}
				agreement.Terms.ResponsibilitiesAgency = []string{}

				// Calculate renewal info if agreement has end date
				if agreement.EndDate != nil {
					daysUntilExpiry := int(time.Until(*agreement.EndDate).Hours() / 24)
					canRenew := daysUntilExpiry > 0 && daysUntilExpiry <= 90 // Can renew within 90 days

					renewalInfo := &domain.RenewalInfo{
						CanRenew:      canRenew,
						ExpiresInDays: daysUntilExpiry,
					}

					if canRenew {
						deadline := agreement.EndDate.AddDate(0, 0, -agreement.Terms.NoticePeriodDays)
						renewalInfo.RenewalDeadline = &deadline
					}

					agreement.RenewalInfo = renewalInfo
				}

				agreements = append(agreements, agreement)
			}
			if e := rows.Err(); e != nil {
				return e
			}
			if e := tx.QueryRow(ctx, countQuery, args...).Scan(&total); e != nil {
				return fmt.Errorf("failed to count agreements: %w", e)
			}
			return nil
		})
	if txErr != nil {
		return nil, txErr
	}

	// Calculate pagination metadata
	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &domain.PaginatedPortalAgreements{
		Agreements:  agreements,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// GetOwnerAgreementByID retrieves detailed information about a specific agreement
func (r *OwnerPortalRepository) GetOwnerAgreementByID(ctx context.Context, tenantID, ownerID, agreementID sharedDomain.ID) (*domain.OwnerAgreementDetail, error) {
	// Query agreement details
	query := `
		SELECT
			ma.id,
			ma.agreement_type,
			ma.status,
			ma.start_date,
			ma.end_date,
			ma.signed_by_owner_at,
			ma.management_fee_type,
			COALESCE(ma.management_fee_percentage, ma.management_fee_fixed_amount) as fee_value,
			ma.payment_frequency,
			ma.termination_notice_days,
			ma.auto_renewal,
			ma.property_ids::text[],
			ma.created_at,
			ma.updated_at
		FROM owner.management_agreements ma
		WHERE ma.id = $1
		  AND ma.owner_id = $2
		  AND ma.tenant_id = $3
	`

	var agreement domain.OwnerAgreementDetail
	var endDate, signedDate sql.NullTime
	var propIDs []string

	if err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			e := tx.QueryRow(ctx, query, pgconv.IDToPgUUID(agreementID), pgconv.IDToPgUUID(ownerID), pgconv.IDToPgUUID(tenantID)).Scan(
				&agreement.ID,
				&agreement.AgreementType,
				&agreement.Status,
				&agreement.StartDate,
				&endDate,
				&signedDate,
				&agreement.ManagementFeeType,
				&agreement.ManagementFeeValue,
				&agreement.Terms.PaymentTerms,
				&agreement.Terms.NoticePeriodDays,
				&agreement.Terms.AutoRenewal,
				&propIDs,
				&agreement.CreatedAt,
				&agreement.UpdatedAt,
			)
			if errors.Is(e, pgx.ErrNoRows) {
				return fmt.Errorf("agreement not found")
			}
			if e != nil {
				return fmt.Errorf("failed to get agreement: %w", e)
			}
			if endDate.Valid {
				agreement.EndDate = &endDate.Time
			}
			if signedDate.Valid {
				agreement.SignedDate = &signedDate.Time
			}
			// Fetch property details (best-effort).
			if len(propIDs) > 0 {
				propRows, e := tx.Query(ctx, `
					SELECT id, title, CONCAT(address, ', ', city) as address
					FROM property.properties
					WHERE tenant_id = $1 AND id = ANY($2::uuid[])`,
					pgconv.IDToPgUUID(tenantID), propIDs)
				if e == nil {
					defer propRows.Close()
					agreement.Properties = []domain.AgreementProperty{}
					for propRows.Next() {
						var prop domain.AgreementProperty
						var propIDStr string
						if scanErr := propRows.Scan(&propIDStr, &prop.Title, &prop.Address); scanErr == nil {
							if id, perr := sharedDomain.ParseID(propIDStr); perr == nil {
								prop.PropertyID = id
								agreement.Properties = append(agreement.Properties, prop)
							}
						}
					}
				}
			}
			return nil
		}); err != nil {
		return nil, err
	}

	// Initialize empty arrays if nil
	if agreement.Properties == nil {
		agreement.Properties = []domain.AgreementProperty{}
	}

	// Set responsibilities (these would typically come from a JSON field or related table)
	agreement.Terms.ResponsibilitiesOwner = []string{
		"Maintain property in good condition",
		"Provide access for inspections and repairs",
		"Cover major repairs and structural maintenance",
	}
	agreement.Terms.ResponsibilitiesAgency = []string{
		"Find and screen tenants",
		"Collect rent and manage payments",
		"Handle tenant communications",
		"Coordinate routine maintenance and repairs",
	}

	// Calculate renewal info
	if agreement.EndDate != nil {
		daysUntilExpiry := int(time.Until(*agreement.EndDate).Hours() / 24)
		canRenew := daysUntilExpiry > 0 && daysUntilExpiry <= 90

		renewalInfo := &domain.RenewalInfo{
			CanRenew:      canRenew,
			ExpiresInDays: daysUntilExpiry,
		}

		if canRenew {
			deadline := agreement.EndDate.AddDate(0, 0, -agreement.Terms.NoticePeriodDays)
			renewalInfo.RenewalDeadline = &deadline

			newEndDate := agreement.EndDate.AddDate(1, 0, 0) // 1 year renewal
			renewalInfo.ProposedNewEndDate = &newEndDate
		}

		agreement.RenewalInfo = renewalInfo
	}

	return &agreement, nil
}

// GetEngagementsByOwner returns the owner's engagements with the agency (engagement.engagements: rental,
// sales and tax), newest first. Drafts are the agency's work in progress and are left out.
func (r *OwnerPortalRepository) GetEngagementsByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, filter domain.OwnerEngagementFilter) ([]domain.OwnerEngagement, error) {
	optText := func(v string) pgtype.Text { return pgtype.Text{String: v, Valid: v != ""} }
	engagements := []domain.OwnerEngagement{}
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).ListOwnerPortalEngagements(ctx, ownerdb.ListOwnerPortalEngagementsParams{
				TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID),
				EngagementType: optText(filter.Type), Status: optText(filter.Status),
			})
			if e != nil {
				return fmt.Errorf("failed to query engagements: %w", e)
			}
			for _, row := range rows {
				eng := domain.OwnerEngagement{
					ID: pgconv.PgUUIDToID(row.ID), Status: row.Status, StartDate: row.StartDate.Time,
					FeeType: row.FeeType, FeeValue: row.FeeValue, PropertyTitle: row.PropertyTitle,
					Reference: row.Reference, CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
				}
				if row.EndDate.Valid {
					end := row.EndDate.Time
					eng.EndDate = &end
				}
				if row.PropertyID.Valid {
					id := pgconv.PgUUIDToID(row.PropertyID)
					eng.PropertyID = &id
					eng.PropertiesCount = 1
				}
				switch row.EngagementType {
				case "sales":
					eng.EngagementType = domain.OwnerEngagementTypeSales
				case "tax":
					eng.EngagementType = domain.OwnerEngagementTypeTax
				default:
					eng.EngagementType = domain.OwnerEngagementTypeRental
				}
				engagements = append(engagements, eng)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return engagements, nil
}

// GetMaintenanceByOwner returns all maintenance requests for properties owned by the given owner.
func (r *OwnerPortalRepository) GetMaintenanceByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, propertyID *sharedDomain.ID) ([]domain.OwnerMaintenanceRequest, error) {
	type rawRow struct {
		ID            sharedDomain.ID
		PropertyID    sharedDomain.ID
		PropertyName  string
		Title         string
		Description   string
		Status        string
		Priority      string
		Category      string
		CreatedAt     time.Time
		UpdatedAt     time.Time
		EstimatedCost float64
		ActualCost    float64
	}

	whereClause := `COALESCE(u.property_id, mr.property_id) IN (
		              SELECT po.property_id FROM owner.property_owners po
		              WHERE po.owner_id = $1 AND po.tenant_id = $2
		            )`
	args := []interface{}{pgconv.IDToPgUUID(ownerID), pgconv.IDToPgUUID(tenantID)}
	if propertyID != nil && !propertyID.IsEmpty() {
		whereClause += ` AND COALESCE(u.property_id, mr.property_id) = $3`
		args = append(args, pgconv.IDToPgUUID(*propertyID))
	}

	var rows []rawRow
	query := fmt.Sprintf(`SELECT mr.id,
		            COALESCE(u.property_id, mr.property_id) AS property_id,
		            COALESCE(p.title, mr.property_id::text) AS property_name,
		            mr.title,
		            COALESCE(mr.description, '')           AS description,
		            mr.status,
		            COALESCE(mr.priority, '')              AS priority,
		            COALESCE(mr.category, '')              AS category,
		            mr.created_at,
		            mr.updated_at,
		            COALESCE((mr.estimated_cost->>'amount')::FLOAT, 0) AS estimated_cost,
		            COALESCE((mr.actual_cost->>'amount')::FLOAT, 0)    AS actual_cost
		     FROM   maintenance.maintenance_requests mr
		     LEFT  JOIN property.units u ON u.id = mr.unit_id
		     LEFT  JOIN property.properties p
		            ON p.id = COALESCE(u.property_id, mr.property_id)
		     WHERE  %s
		     ORDER  BY mr.created_at DESC
		     LIMIT  50`, whereClause)

	if err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			pgRows, e := tx.Query(ctx, query, args...)
			if e != nil {
				return e
			}
			defer pgRows.Close()
			for pgRows.Next() {
				var row rawRow
				if scanErr := pgRows.Scan(
					&row.ID, &row.PropertyID, &row.PropertyName, &row.Title, &row.Description,
					&row.Status, &row.Priority, &row.Category, &row.CreatedAt, &row.UpdatedAt,
					&row.EstimatedCost, &row.ActualCost,
				); scanErr != nil {
					return scanErr
				}
				rows = append(rows, row)
			}
			return pgRows.Err()
		}); err != nil {
		return nil, fmt.Errorf("failed to get maintenance requests for owner: %w", err)
	}

	requests := make([]domain.OwnerMaintenanceRequest, 0, len(rows))
	for _, row := range rows {
		requests = append(requests, domain.OwnerMaintenanceRequest{
			ID:            row.ID,
			PropertyID:    row.PropertyID,
			PropertyName:  row.PropertyName,
			Title:         row.Title,
			Description:   row.Description,
			Status:        row.Status,
			Priority:      row.Priority,
			Category:      row.Category,
			CreatedAt:     row.CreatedAt,
			UpdatedAt:     row.UpdatedAt,
			EstimatedCost: row.EstimatedCost,
			ActualCost:    row.ActualCost,
		})
	}

	return requests, nil
}
