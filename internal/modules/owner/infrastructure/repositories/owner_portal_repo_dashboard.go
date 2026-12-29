package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// GetOwnerHomeDashboard retrieves aggregated dashboard data for the owner portal home.
func (r *OwnerPortalRepository) GetOwnerHomeDashboard(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*domain.OwnerHomeDashboard, error) {
	var profile domain.OwnerProfileSummary
	var totalPaid, pendingAmount float64
	var lastPaymentDate *time.Time
	var overdueCount, expiringAgreements, pendingDocs int64
	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	expiryThreshold := time.Now().AddDate(0, 0, 60)

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			// Owner profile.
			var firstName, lastName, companyName, email, status string
			if e := tx.QueryRow(ctx, `
				SELECT COALESCE(first_name,''), COALESCE(last_name,''), COALESCE(company_name,''),
				       email, COALESCE(status,'active')
				FROM owner.owners WHERE id=$1 AND tenant_id=$2`,
				ownerID.String(), tenantID.String()).Scan(&firstName, &lastName, &companyName, &email, &status); e != nil {
				if errors.Is(e, pgx.ErrNoRows) {
					return sharedDomain.NewDomainError("owner_not_found", "Owner not found")
				}
				return fmt.Errorf("failed to get owner: %w", e)
			}
			ownerName := firstName + " " + lastName
			if companyName != "" {
				ownerName = companyName
			}

			var propertyCount int64
			if e := tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM owner.property_owners WHERE owner_id=$1 AND tenant_id=$2`,
				ownerID.String(), tenantID.String()).Scan(&propertyCount); e != nil {
				return fmt.Errorf("failed to count properties: %w", e)
			}
			profile = domain.OwnerProfileSummary{
				ID: ownerID, Name: ownerName, Email: email,
				TotalProperties: int(propertyCount), Status: status,
			}

			// Paid sum + pending sum from renter_payment_status.
			if e := tx.QueryRow(ctx, `
				SELECT COALESCE(SUM(monthly_rent_amount),0) FROM owner.renter_payment_status
				WHERE owner_id=$1 AND tenant_id=$2 AND payment_status='paid'`,
				ownerID.String(), tenantID.String()).Scan(&totalPaid); e != nil {
				return fmt.Errorf("failed to calculate paid amount: %w", e)
			}
			if e := tx.QueryRow(ctx, `
				SELECT COALESCE(SUM(monthly_rent_amount),0) FROM owner.renter_payment_status
				WHERE owner_id=$1 AND tenant_id=$2 AND payment_status IN ('overdue','pending')`,
				ownerID.String(), tenantID.String()).Scan(&pendingAmount); e != nil {
				return fmt.Errorf("failed to calculate pending amount: %w", e)
			}

			// Most recent paid month (best-effort).
			var lpd time.Time
			if e := tx.QueryRow(ctx, `
				SELECT month_year FROM owner.renter_payment_status
				WHERE owner_id=$1 AND tenant_id=$2 AND payment_status='paid'
				ORDER BY month_year DESC LIMIT 1`,
				ownerID.String(), tenantID.String()).Scan(&lpd); e == nil {
				lastPaymentDate = &lpd
			}

			if e := tx.QueryRow(ctx, `
				SELECT COUNT(*) FROM owner.renter_payment_status
				WHERE owner_id=$1 AND tenant_id=$2 AND payment_status='overdue'`,
				ownerID.String(), tenantID.String()).Scan(&overdueCount); e != nil {
				return fmt.Errorf("failed to count overdue payments: %w", e)
			}

			// Expiring agreements (best-effort — ignore errors, matching prior behaviour).
			_ = tx.QueryRow(ctx, `
				SELECT COUNT(*) FROM owner.management_agreements
				WHERE owner_id=$1 AND tenant_id=$2 AND status='active'
				  AND end_date <= $3 AND end_date >= $4`,
				ownerID.String(), tenantID.String(), expiryThreshold, time.Now()).Scan(&expiringAgreements)

			if e := tx.QueryRow(ctx, `
				SELECT COUNT(*) FROM owner.legal_documents
				WHERE owner_id=$1 AND tenant_id=$2 AND uploaded_at >= $3`,
				ownerID.String(), tenantID.String(), sevenDaysAgo).Scan(&pendingDocs); e != nil {
				return fmt.Errorf("failed to count pending documents: %w", e)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}

	// Estimate next payment date (15th of next month).
	nextMonth := time.Now().AddDate(0, 1, 0)
	nextPaymentDate := time.Date(nextMonth.Year(), nextMonth.Month(), 15, 0, 0, 0, 0, time.UTC)
	financialSummary := domain.FinancialSummary{
		CurrentBalance:  domain.MoneyAmount{Amount: totalPaid, Currency: "XOF"},
		PendingPayments: domain.MoneyAmount{Amount: pendingAmount, Currency: "XOF"},
		LastPaymentDate: lastPaymentDate,
		NextPaymentDate: &nextPaymentDate,
	}

	recentActivities, err := r.GetRecentActivities(ctx, tenantID, ownerID, 5)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent activities: %w", err)
	}
	unreadCount, err := r.GetUnreadMessageCount(ctx, tenantID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get unread message count: %w", err)
	}

	return &domain.OwnerHomeDashboard{
		OwnerProfile:     profile,
		FinancialSummary: financialSummary,
		RecentActivities: recentActivities,
		Alerts: domain.DashboardAlerts{
			UnreadMessages:     int(unreadCount),
			OverduePayments:    int(overdueCount),
			ExpiringAgreements: int(expiringAgreements),
			PendingDocuments:   int(pendingDocs),
		},
	}, nil
}

// GetOwnerProperties retrieves all properties owned by the authenticated owner with lease and agreement information
func (r *OwnerPortalRepository) GetOwnerProperties(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters domain.PropertyFilters) (*domain.PaginatedProperties, error) {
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

	// Build complex query joining property, ownership, lease, and agreement data
	query := `
		SELECT
			p.id as property_id,
			p.title,
			p.address,
			p.city,
			p.region,
			p.country,
			p.property_type,
			p.property_status,
			po.ownership_percentage,
			tps.renter_display_name,
			CASE WHEN COALESCE(rr.renter_type,'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(rr.salutation,'') END AS renter_salutation,
			tps.lease_start_date,
			tps.lease_end_date,
			tps.monthly_rent_amount,
			tps.monthly_rent_currency,
			tps.payment_status,
			a.id as agreement_id,
			a.status as agreement_status,
			a.management_fee_type,
			COALESCE(a.management_fee_percentage, a.management_fee_fixed_amount) as commission_value
		FROM owner.property_owners po
		INNER JOIN property.properties p ON po.property_id = p.id AND p.tenant_id = po.tenant_id
		LEFT JOIN owner.renter_payment_status tps ON tps.property_id = p.id
			AND tps.owner_id = po.owner_id
			AND tps.renter_id = po.tenant_id
			AND tps.month_year = (
				SELECT MAX(month_year)
				FROM owner.renter_payment_status
				WHERE property_id = p.id AND owner_id = po.owner_id AND renter_id = po.tenant_id
			)
		LEFT JOIN rental.renters rr ON rr.id = tps.renter_id
		LEFT JOIN owner.management_agreements a ON a.property_ids @> ARRAY[p.id]
			AND a.owner_id = po.owner_id
			AND a.tenant_id = po.tenant_id
			AND a.status = 'active'
		WHERE po.owner_id = $1
		  AND po.tenant_id = $2
	`

	// $1 owner, $2 tenant (uuid-typed), optional $3 status, then LIMIT/OFFSET.
	args := []interface{}{pgconv.IDToPgUUID(ownerID), pgconv.IDToPgUUID(tenantID)}
	if filters.Status != "" {
		query += fmt.Sprintf(" AND p.property_status = $%d", len(args)+1)
		args = append(args, filters.Status)
	}

	countQuery := `
		SELECT COUNT(DISTINCT po.id)
		FROM owner.property_owners po
		INNER JOIN property.properties p ON po.property_id = p.id AND p.tenant_id = po.tenant_id
		WHERE po.owner_id = $1 AND po.tenant_id = $2
	`
	countArgs := []interface{}{pgconv.IDToPgUUID(ownerID), pgconv.IDToPgUUID(tenantID)}
	if filters.Status != "" {
		countQuery += " AND p.property_status = $3"
		countArgs = append(countArgs, filters.Status)
	}

	query += fmt.Sprintf(" ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, limit, offset)

	var total int64
	var properties []domain.OwnerProperty
	txErr := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if e := tx.QueryRow(ctx, countQuery, countArgs...).Scan(&total); e != nil {
				return fmt.Errorf("failed to count properties: %w", e)
			}
			rows, e := tx.Query(ctx, query, args...)
			if e != nil {
				return fmt.Errorf("failed to query properties: %w", e)
			}
			defer rows.Close()
			for rows.Next() {
				var prop domain.OwnerProperty
				var addressJSON []byte
				var tenantName, tenantSalutation, paymentStatus, propertyType, propertyStatus sql.NullString
				var leaseStart, leaseEnd sql.NullTime
				var monthlyRentAmount sql.NullFloat64
				var monthlyRentCurrency sql.NullString
				var agreementID, agreementStatus, commissionType sql.NullString
				var commissionValue sql.NullFloat64
				// Nullable columns scanned through pointers. (po.is_active used to be selected and scanned
				// into the string prop.Status, which failed every owner that has a property.)
				var region *string
				var ownershipPercentage *float64

				err := rows.Scan(
					&prop.PropertyID,
					&prop.Title,
					&addressJSON,
					&prop.Address.City,
					&region,
					&prop.Address.Country,
					&propertyType,
					&propertyStatus,
					&ownershipPercentage,
					&tenantName,
					&tenantSalutation,
					&leaseStart,
					&leaseEnd,
					&monthlyRentAmount,
					&monthlyRentCurrency,
					&paymentStatus,
					&agreementID,
					&agreementStatus,
					&commissionType,
					&commissionValue,
				)
				if err != nil {
					return fmt.Errorf("failed to scan property row: %w", err)
				}

				// Parse address JSON
				if len(addressJSON) > 0 {
					var addr map[string]interface{}
					if err := json.Unmarshal(addressJSON, &addr); err == nil {
						if street, ok := addr["street"].(string); ok {
							prop.Address.Street = street
						}
						if postalCode, ok := addr["postal_code"].(string); ok {
							prop.Address.PostalCode = postalCode
						}
					}
				}

				if region != nil {
					prop.Address.Region = *region
				}
				if ownershipPercentage != nil {
					prop.OwnershipPercentage = *ownershipPercentage
				}
				// Set property type and status
				if propertyType.Valid {
					prop.PropertyType = propertyType.String
				}
				if propertyStatus.Valid {
					prop.Status = propertyStatus.String
				}

				// Build current lease if exists
				if tenantName.Valid && leaseStart.Valid && leaseEnd.Valid {
					lease := &domain.CurrentLease{
						TenantDisplayName: tenantName.String,
						TenantSalutation:  tenantSalutation.String,
						LeaseStartDate:    leaseStart.Time,
						LeaseEndDate:      leaseEnd.Time,
					}

					// Set monthly rent from separate columns
					if monthlyRentAmount.Valid {
						lease.MonthlyRent.Amount = monthlyRentAmount.Float64
					}
					if monthlyRentCurrency.Valid {
						lease.MonthlyRent.Currency = monthlyRentCurrency.String
					} else {
						lease.MonthlyRent.Currency = "XOF" // Default currency
					}

					if paymentStatus.Valid {
						lease.PaymentStatus = paymentStatus.String
					}

					prop.CurrentLease = lease
				}

				// Build management agreement if exists
				if agreementID.Valid {
					agmtID, err := sharedDomain.ParseID(agreementID.String)
					if err == nil {
						agreement := &domain.AgreementSummary{
							ID: agmtID,
						}
						if agreementStatus.Valid {
							agreement.Status = agreementStatus.String
						}
						if commissionType.Valid {
							agreement.CommissionType = commissionType.String
						}
						if commissionValue.Valid {
							agreement.CommissionValue = commissionValue.Float64
						}
						prop.ManagementAgreement = agreement
					}
				}

				properties = append(properties, prop)
			}
			return rows.Err()
		})
	if txErr != nil {
		return nil, txErr
	}

	// Handle empty results
	if properties == nil {
		properties = []domain.OwnerProperty{}
	}

	// Calculate pagination metadata
	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &domain.PaginatedProperties{
		Properties:  properties,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// GetOwnerFinancialBalance calculates the owner's current financial position
func (r *OwnerPortalRepository) GetOwnerFinancialBalance(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*domain.OwnerFinancialBalance, error) {
	// Query to calculate financial balances from owner_statements
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN status = 'paid' THEN (amount_due->>'amount')::BIGINT ELSE 0 END), 0) as current_balance,
			COALESCE(SUM(CASE WHEN status IN ('finalized', 'sent') AND paid_date IS NULL THEN (amount_due->>'amount')::BIGINT ELSE 0 END), 0) as pending_credits,
			COALESCE(MAX(updated_at), NOW()) as last_updated
		FROM owner.owner_statements
		WHERE owner_id = $1 AND tenant_id = $2
	`

	var currentBalance, pendingCredits int64
	var lastUpdated time.Time

	if err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, query, pgconv.IDToPgUUID(ownerID), pgconv.IDToPgUUID(tenantID)).
				Scan(&currentBalance, &pendingCredits, &lastUpdated)
		}); err != nil {
		return nil, fmt.Errorf("failed to calculate financial balance: %w", err)
	}

	// For now, pending_debits is 0 (would need owner.owner_expenses table)
	pendingDebits := int64(0)
	projectedBalance := currentBalance + pendingCredits - pendingDebits

	// Convert from cents to float (stored as bigint in cents)
	return &domain.OwnerFinancialBalance{
		CurrentBalance: domain.MoneyAmount{
			Amount:   float64(currentBalance) / 100,
			Currency: "XOF",
		},
		PendingCredits: domain.MoneyAmount{
			Amount:   float64(pendingCredits) / 100,
			Currency: "XOF",
		},
		PendingDebits: domain.MoneyAmount{
			Amount:   float64(pendingDebits) / 100,
			Currency: "XOF",
		},
		ProjectedBalance: domain.MoneyAmount{
			Amount:   float64(projectedBalance) / 100,
			Currency: "XOF",
		},
		LastUpdated: lastUpdated,
	}, nil
}

// GetOwnerFinancialSummary retrieves financial summary for a period
func (r *OwnerPortalRepository) GetOwnerFinancialSummary(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters domain.FinancialSummaryFilters) (*domain.OwnerFinancialSummary, error) {
	// Default to current month if not specified
	startDate := filters.StartDate
	endDate := filters.EndDate
	if startDate.IsZero() {
		now := time.Now()
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		endDate = startDate.AddDate(0, 1, 0).Add(-time.Second)
	}

	// Query to aggregate income and expenses
	query := `
		SELECT
			COALESCE(SUM((gross_rental_income->>'amount')::BIGINT), 0) as rental_income,
			COALESCE(SUM((total_expenses->>'amount')::BIGINT), 0) as total_expenses,
			COALESCE(SUM((agency_commission->>'amount')::BIGINT), 0) as management_fees,
			COALESCE(SUM((tax_amount->>'amount')::BIGINT), 0) as taxes,
			COALESCE(SUM((net_amount->>'amount')::BIGINT), 0) as net_amount,
			COUNT(DISTINCT property_id) as properties_count
		FROM owner.owner_statements os
		LEFT JOIN LATERAL (
			SELECT UNNEST(
				CASE
					WHEN os.metadata->>'property_ids' IS NOT NULL
					THEN ARRAY(SELECT jsonb_array_elements_text(os.metadata->'property_ids')::uuid)
					ELSE ARRAY[]::uuid[]
				END
			) as property_id
		) props ON true
		WHERE os.owner_id = $1
		  AND os.tenant_id = $2
		  AND os.period_start_date >= $3
		  AND os.period_end_date <= $4
		  AND os.status IN ('draft', 'finalized', 'sent', 'paid')
	`

	var rentalIncome, totalExpenses, managementFees, taxes, netAmount int64
	var propertiesCount int

	if err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, query, pgconv.IDToPgUUID(ownerID), pgconv.IDToPgUUID(tenantID), startDate, endDate).
				Scan(&rentalIncome, &totalExpenses, &managementFees, &taxes, &netAmount, &propertiesCount)
		}); err != nil {
		return nil, fmt.Errorf("failed to get financial summary: %w", err)
	}

	// Calculate other expenses (total - management - taxes)
	otherExpenses := totalExpenses - managementFees - taxes
	if otherExpenses < 0 {
		otherExpenses = 0
	}

	return &domain.OwnerFinancialSummary{
		Period: domain.FinancialPeriod{
			StartDate: startDate,
			EndDate:   endDate,
		},
		Income: domain.FinancialIncomeSummary{
			RentalIncome: domain.MoneyAmount{Amount: float64(rentalIncome) / 100, Currency: "XOF"},
			OtherIncome:  domain.MoneyAmount{Amount: 0, Currency: "XOF"},
			Total:        domain.MoneyAmount{Amount: float64(rentalIncome) / 100, Currency: "XOF"},
		},
		Expenses: domain.FinancialExpenseSummary{
			Maintenance:    domain.MoneyAmount{Amount: 0, Currency: "XOF"}, // Would need expenses table
			ManagementFees: domain.MoneyAmount{Amount: float64(managementFees) / 100, Currency: "XOF"},
			Taxes:          domain.MoneyAmount{Amount: float64(taxes) / 100, Currency: "XOF"},
			Other:          domain.MoneyAmount{Amount: float64(otherExpenses) / 100, Currency: "XOF"},
			Total:          domain.MoneyAmount{Amount: float64(totalExpenses) / 100, Currency: "XOF"},
		},
		NetIncome:       domain.MoneyAmount{Amount: float64(netAmount) / 100, Currency: "XOF"},
		PropertiesCount: propertiesCount,
	}, nil
}
