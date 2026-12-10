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
	type renterUserRow struct {
		UserID            string `db:"user_id"`
		PreferredLanguage string `db:"preferred_language"`
	}

	var (
		leaseRows      []leaseRow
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

	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		var e error
		if leaseRows, e = portalCollect[leaseRow](ctx, tx, leasesSQL, renterID, tenantID); e != nil {
			return fmt.Errorf("failed to get dashboard leases: %w", e)
		}
		// Best-effort counts (errors intentionally ignored, matching the GORM path).
		maintCount, _ = portalScalar[int64](ctx, tx, maintCountSQL, tenantID, renterID, tenantID)
		if ru, ok, _ := portalOne[renterUserRow](ctx, tx, renterUserSQL, renterID, tenantID); ok {
			renterUser = ru
			if renterUser.UserID != "" {
				unreadMsgCount, _ = portalScalar[int64](ctx, tx, unreadMsgSQL, renterUser.UserID, tenantID)
			}
		}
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

	// Payment cards and money figures come from the renter's invoices; the
	// portal service fills them in (see RenterPortalService.GetRenterDashboard).
	var nextPayment *NextPaymentInfo
	recentPayments := []RecentPaymentInfo{}
	currency := "XOF"
	if len(leaseRows) > 0 && leaseRows[0].Currency != "" {
		currency = leaseRows[0].Currency
	}
	accountSummary := &RenterAccountSummary{Currency: currency}

	// Compute urgency banner — use the renter's preferred language, fall back to "en".
	bannerLang := i18n.ResolveLanguage("", renterUser.PreferredLanguage, "")

	urgencyBanner := BuildUrgencyBanner(nextPayment, leases, accountSummary, bannerLang)

	return &RenterDashboardData{
		Leases:             leases,
		NextPayment:        nextPayment,
		RecentPayments:     recentPayments,
		MaintenanceCount:   maintCount,
		UnreadMessageCount: unreadMsgCount,
		UrgencyBanner:      urgencyBanner,
		AccountSummary:     accountSummary,
		BannerLanguage:     bannerLang,
	}, nil
}

// BuildUrgencyBanner picks the dashboard banner: an overdue or due-within-7-days
// next payment first, else a lease ending within 30 days. Arrears over more
// than one month replace the message with the arrears total.
func BuildUrgencyBanner(next *NextPaymentInfo, leases []RenterLeaseInfo, summary *RenterAccountSummary, lang string) *UrgencyBannerInfo {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	var banner *UrgencyBannerInfo
	if next != nil {
		if dueDate, err := time.Parse("2006-01-02", next.DueDate); err == nil {
			daysLeft := int(dueDate.UTC().Truncate(24*time.Hour).Sub(today).Hours() / 24)
			amount := map[string]interface{}{"Amount": fmt.Sprintf("%.0f", next.Amount), "Currency": next.Currency}
			switch {
			case next.Status == "overdue":
				daysSince := -daysLeft
				if daysSince < 0 {
					daysSince = 0
				}
				banner = &UrgencyBannerInfo{Type: "overdue", Message: i18n.TPlural(lang, "UrgencyBannerOverdue", daysSince, amount)}
			case daysLeft <= 7:
				banner = &UrgencyBannerInfo{Type: "due_soon", Message: i18n.TPlural(lang, "UrgencyBannerDueSoon", daysLeft, amount)}
			}
			if banner != nil {
				banner.Amount = next.Amount
				banner.Currency = next.Currency
				banner.DueDate = next.DueDate
				banner.DaysLeft = daysLeft
				banner.LeaseID = next.LeaseID
			}
		}
	}
	if banner == nil {
		for _, l := range leases {
			end, err := time.Parse("2006-01-02", l.EndDate)
			if err != nil {
				continue
			}
			daysLeft := int(end.UTC().Truncate(24*time.Hour).Sub(today).Hours() / 24)
			if daysLeft >= 0 && daysLeft <= 30 {
				banner = &UrgencyBannerInfo{
					Type:     "lease_expiring",
					Message:  i18n.TPlural(lang, "UrgencyBannerLeaseExpiring", daysLeft, nil),
					DaysLeft: daysLeft,
					LeaseID:  l.LeaseID,
				}
				break
			}
		}
	}
	if banner != nil && summary != nil && summary.ArrearsCount > 0 {
		banner.TotalOutstanding = summary.TotalOutstanding
		banner.ArrearsMonths = summary.ArrearsCount
		if summary.ArrearsCount > 1 {
			banner.Message = i18n.TPlural(lang, "UrgencyBannerArrearsTotal", summary.ArrearsCount, map[string]interface{}{
				"Amount":   fmt.Sprintf("%.0f", summary.TotalOutstanding),
				"Currency": summary.Currency,
				"Months":   summary.ArrearsCount,
			})
		}
	}
	return banner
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

