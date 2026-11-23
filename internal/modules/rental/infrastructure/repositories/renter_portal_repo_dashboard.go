package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
)

// GetRenterDashboard returns aggregated dashboard data for the authenticated renter.
func (r *RenterPortalRepository) GetRenterDashboard(ctx context.Context, renterID, tenantID domain.ID) (*RenterDashboardData, error) {
	type leaseRow struct {
		LeaseID         string    `db:"lease_id"`
		LeaseNumber     string    `db:"lease_number"`
		Status          string    `db:"status"`
		PropertyID      string    `db:"property_id"`
		PropertyName    string    `db:"property_name"`
		Address         string    `db:"address"`
		UnitID          *string   `db:"unit_id"`
		UnitNumber      *string   `db:"unit_number"`
		UnitType        *string   `db:"unit_type"`
		FloorNumber     *int      `db:"floor_number"`
		Bedrooms        *int      `db:"bedrooms"`
		Bathrooms       *int      `db:"bathrooms"`
		TotalArea       *float64  `db:"total_area"`
		DaysUntilExpiry *int      `db:"days_until_expiry"`
		MonthlyRent     float64   `db:"monthly_rent"`
		Currency        string    `db:"currency"`
		PaymentDay      int       `db:"payment_day"`
		StartDate       time.Time `db:"start_date"`
		EndDate         time.Time `db:"end_date"`
		BillingMode     string    `db:"billing_mode"`
	}
	type nextPayRow struct {
		PaymentID string    `db:"payment_id"`
		LeaseID   string    `db:"lease_id"`
		DueDate   time.Time `db:"due_date"`
		Amount    float64   `db:"amount"`
		Currency  string    `db:"currency"`
		Status    string    `db:"status"`
	}
	type recentPayRow struct {
		PaymentID   string     `db:"payment_id"`
		LeaseID     string     `db:"lease_id"`
		Amount      float64    `db:"amount"`
		Currency    string     `db:"currency"`
		PaymentDate *time.Time `db:"payment_date"`
		DueDate     time.Time  `db:"due_date"`
		Status      string     `db:"status"`
	}
	type renterUserRow struct {
		UserID            string `db:"user_id"`
		PreferredLanguage string `db:"preferred_language"`
	}

	var (
		leaseRows      []leaseRow
		nextPay        nextPayRow
		nextPayFound   bool
		recentPayRows  []recentPayRow
		maintCount     int64
		unreadMsgCount int64
		renterUser     renterUserRow
	)

	leasesSQL := `
		SELECT
			l.id::text                                                          AS lease_id,
			l.lease_number                                                      AS lease_number,
			l.status::text                                                      AS status,
			p.id::text                                                          AS property_id,
			COALESCE(p.title, p.property_code, 'Property')                      AS property_name,
			COALESCE(p.address->>'street', p.address->>'city', '')             AS address,
			u.id::text                                                          AS unit_id,
			u.unit_number                                                       AS unit_number,
			u.unit_type,
			u.floor_number,
			u.bedrooms,
			u.bathrooms,
			u.total_area,
			(l.end_date - CURRENT_DATE)::int                                   AS days_until_expiry,
			COALESCE((l.monthly_rent->>'amount')::numeric, 0) + COALESCE((SELECT SUM((fee->'amount'->>'amount')::numeric) FROM jsonb_array_elements(COALESCE(l.metadata->'fees'->'recurring_fees', '[]'::jsonb)) fee), 0) AS monthly_rent,
			COALESCE(l.monthly_rent->>'currency', l.currency, 'XOF')          AS currency,
			COALESCE(l.payment_day, 1)                                         AS payment_day,
			l.start_date,
			l.end_date,
			COALESCE(l.billing_mode, 'schedule')                               AS billing_mode
		FROM rental.leases l
		JOIN property.properties p ON p.id = l.property_id
		LEFT JOIN property.units u ON u.id = l.unit_id
		WHERE l.renter_id = ?
		  AND l.tenant_id = ?
		  AND l.status = 'active'
		  AND l.deleted_at IS NULL
		ORDER BY l.created_at DESC
	`
	nextPaySQL := `
		SELECT
			rp.id::text                                                                               AS payment_id,
			rp.lease_id::text                                                                         AS lease_id,
			COALESCE(rp.due_date, rp.period_start, rp.created_at)                                    AS due_date,
			COALESCE(NULLIF((rp.amount_due->>'amount')::numeric, 0),
			         NULLIF(rp.rent_amount, 0),
			         (l.monthly_rent->>'amount')::numeric,
			         0)                                                                               AS amount,
			COALESCE(rp.amount_due->>'currency', l.monthly_rent->>'currency', 'XOF')                 AS currency,
			rp.status::text                                                                           AS status
		FROM rental.rent_payments rp
		JOIN rental.leases l ON l.id = rp.lease_id
		WHERE l.renter_id = ?
		  AND l.tenant_id = ?
		  AND rp.status IN ('pending', 'overdue')
		  AND l.deleted_at IS NULL
		ORDER BY COALESCE(rp.due_date, rp.period_start) ASC
		LIMIT 1
	`
	recentPaySQL := `
		SELECT
			rp.id::text                                                                               AS payment_id,
			rp.lease_id::text                                                                         AS lease_id,
			COALESCE(NULLIF((rp.amount_due->>'amount')::numeric, 0),
			         NULLIF(rp.rent_amount, 0),
			         (l.monthly_rent->>'amount')::numeric,
			         0)                                                                               AS amount,
			COALESCE(rp.amount_due->>'currency', l.monthly_rent->>'currency', 'XOF')                 AS currency,
			rp.payment_date                                                                           AS payment_date,
			COALESCE(rp.due_date, rp.period_start, rp.created_at)                                    AS due_date,
			rp.status::text                                                                           AS status
		FROM rental.rent_payments rp
		JOIN rental.leases l ON l.id = rp.lease_id
		WHERE l.renter_id = ?
		  AND l.tenant_id = ?
		  AND l.deleted_at IS NULL
		ORDER BY COALESCE(rp.due_date, rp.period_start) DESC
		LIMIT 5
	`
	maintCountSQL := `
		SELECT COUNT(*)
		FROM maintenance.maintenance_requests mr
		WHERE mr.tenant_id = ?
		  AND mr.property_id IN (
		      SELECT l.property_id FROM rental.leases l
		      WHERE l.renter_id = ? AND l.tenant_id = ? AND l.deleted_at IS NULL
		  )
		  AND mr.status NOT IN ('completed', 'cancelled')
	`
	unreadMsgSQL := `
		SELECT COALESCE(SUM(cp.unread_count), 0)
		FROM messaging.conversation_participants cp
		JOIN messaging.conversations c ON c.id = cp.conversation_id
		WHERE cp.user_id = ?
		  AND c.tenant_id = ?
		  AND c.deleted_at IS NULL
	`
	renterUserSQL := `
		SELECT
			r.user_id::text                              AS user_id,
			COALESCE(u.preferred_language, '')           AS preferred_language
		FROM rental.renters r
		LEFT JOIN identity.users u ON u.id = r.user_id
		WHERE r.id = ? AND r.tenant_id = ?
		LIMIT 1
	`

	var accountSummary *RenterAccountSummary
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		var e error
		if leaseRows, e = portalCollect[leaseRow](ctx, tx, leasesSQL, renterID, tenantID); e != nil {
			return fmt.Errorf("failed to get dashboard leases: %w", e)
		}
		if np, ok, npErr := portalOne[nextPayRow](ctx, tx, nextPaySQL, renterID, tenantID); npErr == nil && ok {
			nextPay = np
			nextPayFound = np.PaymentID != ""
		}
		if recentPayRows, e = portalCollect[recentPayRow](ctx, tx, recentPaySQL, renterID, tenantID); e != nil {
			return fmt.Errorf("failed to get recent payments: %w", e)
		}
		// Best-effort counts (errors intentionally ignored, matching the GORM path).
		maintCount, _ = portalScalar[int64](ctx, tx, maintCountSQL, tenantID, renterID, tenantID)
		if ru, ok, _ := portalOne[renterUserRow](ctx, tx, renterUserSQL, renterID, tenantID); ok {
			renterUser = ru
			if renterUser.UserID != "" {
				unreadMsgCount, _ = portalScalar[int64](ctx, tx, unreadMsgSQL, renterUser.UserID, tenantID)
			}
		}
		accountSummary, _ = r.getAccountSummaryTx(ctx, tx, renterID, tenantID)
		return nil
	})
	if err != nil {
		return nil, err
	}

	leases := make([]RenterLeaseInfo, 0, len(leaseRows))
	for _, row := range leaseRows {
		leases = append(leases, RenterLeaseInfo{
			LeaseID:         row.LeaseID,
			LeaseNumber:     row.LeaseNumber,
			Status:          row.Status,
			PropertyID:      row.PropertyID,
			PropertyName:    row.PropertyName,
			Address:         row.Address,
			UnitID:          row.UnitID,
			UnitNumber:      row.UnitNumber,
			UnitType:        row.UnitType,
			FloorNumber:     row.FloorNumber,
			Bedrooms:        row.Bedrooms,
			Bathrooms:       row.Bathrooms,
			TotalArea:       row.TotalArea,
			DaysUntilExpiry: row.DaysUntilExpiry,
			MonthlyRent:     row.MonthlyRent,
			Currency:        row.Currency,
			PaymentDay:      row.PaymentDay,
			StartDate:       row.StartDate.Format("2006-01-02"),
			EndDate:         row.EndDate.Format("2006-01-02"),
			BillingMode:     row.BillingMode,
		})
	}

	var nextPayment *NextPaymentInfo
	if nextPayFound {
		nextPayment = &NextPaymentInfo{
			PaymentID: nextPay.PaymentID,
			LeaseID:   nextPay.LeaseID,
			DueDate:   nextPay.DueDate.Format("2006-01-02"),
			Amount:    nextPay.Amount,
			Currency:  nextPay.Currency,
			Status:    nextPay.Status,
		}
	}

	recentPayments := make([]RecentPaymentInfo, 0, len(recentPayRows))
	for _, row := range recentPayRows {
		info := RecentPaymentInfo{
			PaymentID: row.PaymentID,
			LeaseID:   row.LeaseID,
			Amount:    row.Amount,
			Currency:  row.Currency,
			DueDate:   row.DueDate.Format("2006-01-02"),
			Status:    row.Status,
		}
		if row.PaymentDate != nil {
			d := row.PaymentDate.Format("2006-01-02")
			info.PaymentDate = &d
		}
		recentPayments = append(recentPayments, info)
	}

	// Compute urgency banner — use the renter's preferred language, fall back to "en".
	bannerLang := i18n.ResolveLanguage("", renterUser.PreferredLanguage, "")

	var urgencyBanner *UrgencyBannerInfo
	if nextPayment != nil {
		today := time.Now().UTC().Truncate(24 * time.Hour)
		dueDate, parseErr := time.Parse("2006-01-02", nextPayment.DueDate)
		if parseErr == nil {
			daysLeft := int(dueDate.UTC().Truncate(24*time.Hour).Sub(today).Hours() / 24)
			if nextPayment.Status == "overdue" {
				daysSince := -daysLeft
				if daysSince < 0 {
					daysSince = 0
				}
				urgencyBanner = &UrgencyBannerInfo{
					Type:     "overdue",
					Message:  i18n.TPlural(bannerLang, "UrgencyBannerOverdue", daysSince, map[string]interface{}{"Amount": fmt.Sprintf("%.0f", nextPayment.Amount), "Currency": nextPayment.Currency}),
					Amount:   nextPayment.Amount,
					Currency: nextPayment.Currency,
					DueDate:  nextPayment.DueDate,
					DaysLeft: daysLeft,
					LeaseID:  nextPayment.LeaseID,
				}
			} else if daysLeft <= 7 {
				urgencyBanner = &UrgencyBannerInfo{
					Type:     "due_soon",
					Message:  i18n.TPlural(bannerLang, "UrgencyBannerDueSoon", daysLeft, map[string]interface{}{"Amount": fmt.Sprintf("%.0f", nextPayment.Amount), "Currency": nextPayment.Currency}),
					Amount:   nextPayment.Amount,
					Currency: nextPayment.Currency,
					DueDate:  nextPayment.DueDate,
					DaysLeft: daysLeft,
					LeaseID:  nextPayment.LeaseID,
				}
			}
		}
	}
	if urgencyBanner == nil {
		today := time.Now().UTC().Truncate(24 * time.Hour)
		for _, row := range leaseRows {
			daysLeft := int(row.EndDate.UTC().Truncate(24*time.Hour).Sub(today).Hours() / 24)
			if daysLeft >= 0 && daysLeft <= 30 {
				urgencyBanner = &UrgencyBannerInfo{
					Type:     "lease_expiring",
					Message:  i18n.TPlural(bannerLang, "UrgencyBannerLeaseExpiring", daysLeft, nil),
					DaysLeft: daysLeft,
					LeaseID:  row.LeaseID,
				}
				break
			}
		}
	}

	if urgencyBanner != nil && accountSummary != nil && accountSummary.ArrearsCount > 0 {
		urgencyBanner.TotalOutstanding = accountSummary.TotalOutstanding
		urgencyBanner.ArrearsMonths = accountSummary.ArrearsCount
		if accountSummary.ArrearsCount > 1 {
			urgencyBanner.Message = i18n.TPlural(bannerLang, "UrgencyBannerArrearsTotal", accountSummary.ArrearsCount, map[string]interface{}{
				"Amount":   fmt.Sprintf("%.0f", accountSummary.TotalOutstanding),
				"Currency": accountSummary.Currency,
				"Months":   accountSummary.ArrearsCount,
			})
		}
	}

	return &RenterDashboardData{
		Leases:             leases,
		NextPayment:        nextPayment,
		RecentPayments:     recentPayments,
		MaintenanceCount:   maintCount,
		UnreadMessageCount: unreadMsgCount,
		UrgencyBanner:      urgencyBanner,
		AccountSummary:     accountSummary,
	}, nil
}

// GetRenterLeases returns paginated leases for the renter.
func (r *RenterPortalRepository) GetRenterLeases(ctx context.Context, renterID, tenantID domain.ID, filters LeaseFilters) (*PaginatedRenterLeases, error) {
	page, limit, offset := renterPortalPaginate(filters.Page, filters.Limit)

	whereClause := "l.renter_id = ? AND l.tenant_id = ? AND l.deleted_at IS NULL"
	args := []interface{}{renterID, tenantID}
	if filters.Status != "" {
		whereClause += " AND l.status = ?"
		args = append(args, filters.Status)
	}

	type leaseRow struct {
		LeaseID         string    `db:"lease_id"`
		LeaseNumber     string    `db:"lease_number"`
		Status          string    `db:"status"`
		PropertyID      string    `db:"property_id"`
		PropertyName    string    `db:"property_name"`
		Address         string    `db:"address"`
		UnitID          *string   `db:"unit_id"`
		UnitNumber      *string   `db:"unit_number"`
		UnitType        *string   `db:"unit_type"`
		FloorNumber     *int      `db:"floor_number"`
		Bedrooms        *int      `db:"bedrooms"`
		Bathrooms       *int      `db:"bathrooms"`
		TotalArea       *float64  `db:"total_area"`
		DaysUntilExpiry *int      `db:"days_until_expiry"`
		MonthlyRent     float64   `db:"monthly_rent"`
		Currency        string    `db:"currency"`
		PaymentDay      int       `db:"payment_day"`
		StartDate       time.Time `db:"start_date"`
		EndDate         time.Time `db:"end_date"`
		AutoRenew       bool      `db:"auto_renew"`
		ContractURL     *string   `db:"contract_url"`
		CreatedAt       time.Time `db:"created_at"`
	}

	var total int64
	var rows []leaseRow
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		var e error
		if total, e = portalScalar[int64](ctx, tx, fmt.Sprintf("SELECT COUNT(*) FROM rental.leases l WHERE %s", whereClause), args...); e != nil {
			return fmt.Errorf("failed to count leases: %w", e)
		}
		querySQL := fmt.Sprintf(`
			SELECT
				l.id::text                                                          AS lease_id,
				l.lease_number,
				l.status::text                                                      AS status,
				p.id::text                                                          AS property_id,
				COALESCE(p.title, p.property_code, 'Property')                      AS property_name,
				COALESCE(p.address->>'street', p.address->>'city', '')             AS address,
				u.id::text                                                          AS unit_id,
				u.unit_number,
				u.unit_type,
				u.floor_number,
				u.bedrooms,
				u.bathrooms,
				u.total_area,
				(l.end_date - CURRENT_DATE)::int                                   AS days_until_expiry,
				COALESCE((l.monthly_rent->>'amount')::numeric, 0) + COALESCE((SELECT SUM((fee->'amount'->>'amount')::numeric) FROM jsonb_array_elements(COALESCE(l.metadata->'fees'->'recurring_fees', '[]'::jsonb)) fee), 0) AS monthly_rent,
				COALESCE(l.monthly_rent->>'currency', l.currency, 'XOF')          AS currency,
				COALESCE(l.payment_day, 1)                                         AS payment_day,
				l.start_date,
				l.end_date,
				COALESCE(l.auto_renew, false)                                      AS auto_renew,
				l.contract_url,
				l.created_at
			FROM rental.leases l
			JOIN property.properties p ON p.id = l.property_id
			LEFT JOIN property.units u ON u.id = l.unit_id
			WHERE %s
			ORDER BY l.start_date DESC
			LIMIT ? OFFSET ?
		`, whereClause)
		pageArgs := append(append([]interface{}{}, args...), limit, offset)
		if rows, e = portalCollect[leaseRow](ctx, tx, querySQL, pageArgs...); e != nil {
			return fmt.Errorf("failed to get leases: %w", e)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	leases := make([]RenterLeaseDetail, 0, len(rows))
	for _, row := range rows {
		leases = append(leases, RenterLeaseDetail{
			LeaseID:         row.LeaseID,
			LeaseNumber:     row.LeaseNumber,
			Status:          row.Status,
			PropertyID:      row.PropertyID,
			PropertyName:    row.PropertyName,
			Address:         row.Address,
			UnitID:          row.UnitID,
			UnitNumber:      row.UnitNumber,
			UnitType:        row.UnitType,
			FloorNumber:     row.FloorNumber,
			Bedrooms:        row.Bedrooms,
			Bathrooms:       row.Bathrooms,
			TotalArea:       row.TotalArea,
			DaysUntilExpiry: row.DaysUntilExpiry,
			MonthlyRent:     row.MonthlyRent,
			Currency:        row.Currency,
			PaymentDay:      row.PaymentDay,
			StartDate:       row.StartDate.Format("2006-01-02"),
			EndDate:         row.EndDate.Format("2006-01-02"),
			AutoRenew:       row.AutoRenew,
			ContractURL:     row.ContractURL,
			CreatedAt:       row.CreatedAt.Format(time.RFC3339),
		})
	}

	totalPages := renterPortalTotalPages(total, limit)
	return &PaginatedRenterLeases{
		Leases:      leases,
		Page:        page,
		Limit:       limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// GetRenterPayments returns paginated payment history for the renter.
func (r *RenterPortalRepository) GetRenterPayments(ctx context.Context, renterID, tenantID domain.ID, filters PaymentFilters) (*PaginatedRenterPayments, error) {
	page, limit, offset := renterPortalPaginate(filters.Page, filters.Limit)

	whereClause := "l.renter_id = ? AND l.tenant_id = ? AND l.deleted_at IS NULL"
	args := []interface{}{renterID, tenantID}
	if filters.Year > 0 {
		whereClause += " AND EXTRACT(YEAR FROM COALESCE(rp.due_date, rp.period_start)) = ?"
		args = append(args, filters.Year)
	}
	if filters.LeaseID != nil && !filters.LeaseID.IsEmpty() {
		whereClause += " AND rp.lease_id = ?"
		args = append(args, *filters.LeaseID)
	}
	if filters.Status != "" {
		whereClause += " AND rp.status = ?"
		args = append(args, filters.Status)
	}

	type payRow struct {
		PaymentID      string     `db:"payment_id"`
		LeaseID        string     `db:"lease_id"`
		PropertyName   string     `db:"property_name"`
		PeriodStart    time.Time  `db:"period_start"`
		PeriodEnd      time.Time  `db:"period_end"`
		DueDate        time.Time  `db:"due_date"`
		Amount         float64    `db:"amount"`
		Currency       string     `db:"currency"`
		PaidAmount     float64    `db:"paid_amount"`
		Balance        float64    `db:"balance"`
		Status         string     `db:"status"`
		PaymentDate    *time.Time `db:"payment_date"`
		PaymentMethod  *string    `db:"payment_method"`
		Reference      *string    `db:"reference"`
		LateFeeAmount  float64    `db:"late_fee_amount"`
		LateFeeApplied bool       `db:"late_fee_applied"`
		TotalWithFees  float64    `db:"total_with_fees"`
		PaymentType    string     `db:"payment_type"`
	}

	var total int64
	var rows []payRow
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		var e error
		countSQL := fmt.Sprintf(`
			SELECT COUNT(*)
			FROM rental.rent_payments rp
			JOIN rental.leases l ON l.id = rp.lease_id
			WHERE %s
		`, whereClause)
		if total, e = portalScalar[int64](ctx, tx, countSQL, args...); e != nil {
			return fmt.Errorf("failed to count payments: %w", e)
		}
		querySQL := fmt.Sprintf(`
			SELECT
				rp.id::text                                                                              AS payment_id,
				rp.lease_id::text                                                                        AS lease_id,
				COALESCE(p.title, p.property_code, 'Property')                                           AS property_name,
				rp.period_start,
				rp.period_end,
				COALESCE(rp.due_date, rp.period_start, rp.created_at)                                   AS due_date,
				COALESCE(NULLIF((rp.amount_due->>'amount')::numeric, 0),
				         NULLIF(rp.rent_amount, 0),
				         (l.monthly_rent->>'amount')::numeric,
				         0)                                                                              AS amount,
				COALESCE(rp.amount_due->>'currency', l.monthly_rent->>'currency', 'XOF')                AS currency,
				COALESCE(rp.paid_amount, 0)                                                             AS paid_amount,
				COALESCE(rp.total_amount, 0) - COALESCE(rp.paid_amount, 0)                              AS balance,
				rp.status::text                                                                         AS status,
				rp.payment_date,
				COALESCE(rp.payment_method, fp.payment_method)                                          AS payment_method,
				rp.reference_number                                                                     AS reference,
				COALESCE((rp.late_fee_amount->>'amount')::numeric, 0)                                   AS late_fee_amount,
				COALESCE(rp.late_fee_applied, false)                                                    AS late_fee_applied,
				COALESCE(NULLIF((rp.amount_due->>'amount')::numeric, 0),
				         NULLIF(rp.rent_amount, 0),
				         (l.monthly_rent->>'amount')::numeric,
				         0) + COALESCE((rp.late_fee_amount->>'amount')::numeric, 0)                     AS total_with_fees,
				COALESCE(rp.payment_type, '')                                                           AS payment_type
			FROM rental.rent_payments rp
			JOIN rental.leases l ON l.id = rp.lease_id
			JOIN property.properties p ON p.id = l.property_id
			-- rp.payment_method is null for rows settled via the cross-module
			-- payment.completed event bridge (HandlePaymentCompleted marks the row
			-- paid but historically didn't carry the method through). Fall back to
			-- the settling financial.payments row via rp.payment_id (FK, indexed) —
			-- same tenant tx/GUC as rp/l, so FORCE RLS on financial.payments (also
			-- keyed on app.current_tenant()) is satisfied without a SECURITY DEFINER
			-- function; fp.tenant_id is repeated in the ON clause as a defence-in-depth
			-- belt-and-braces check, not a substitute for RLS.
			LEFT JOIN financial.payments fp ON fp.id = rp.payment_id AND fp.tenant_id = l.tenant_id
			WHERE %s
			ORDER BY COALESCE(rp.due_date, rp.period_start) DESC
			LIMIT ? OFFSET ?
		`, whereClause)
		pageArgs := append(append([]interface{}{}, args...), limit, offset)
		if rows, e = portalCollect[payRow](ctx, tx, querySQL, pageArgs...); e != nil {
			return fmt.Errorf("failed to get payments: %w", e)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	payments := make([]RenterPaymentDetail, 0, len(rows))
	for _, row := range rows {
		detail := RenterPaymentDetail{
			PaymentID:      row.PaymentID,
			LeaseID:        row.LeaseID,
			PropertyName:   row.PropertyName,
			PeriodStart:    row.PeriodStart.Format("2006-01-02"),
			PeriodEnd:      row.PeriodEnd.Format("2006-01-02"),
			DueDate:        row.DueDate.Format("2006-01-02"),
			Amount:         row.Amount,
			Currency:       row.Currency,
			PaidAmount:     row.PaidAmount,
			Balance:        row.Balance,
			Status:         row.Status,
			PaymentMethod:  row.PaymentMethod,
			Reference:      row.Reference,
			LateFeeAmount:  row.LateFeeAmount,
			LateFeeApplied: row.LateFeeApplied,
			TotalWithFees:  row.TotalWithFees,
			PaymentType:    row.PaymentType,
		}
		if row.PaymentDate != nil {
			d := row.PaymentDate.Format("2006-01-02")
			detail.PaymentDate = &d
		}
		payments = append(payments, detail)
	}

	totalPages := renterPortalTotalPages(total, limit)
	return &PaginatedRenterPayments{
		Payments:    payments,
		Page:        page,
		Limit:       limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}
