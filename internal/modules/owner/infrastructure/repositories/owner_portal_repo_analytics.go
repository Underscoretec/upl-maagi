package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// GetOwnerAnalytics returns revenue and occupancy trend data for the last 6 months
// for all properties belonging to the given owner.
func (r *OwnerPortalRepository) GetOwnerAnalytics(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*domain.OwnerAnalytics, error) {
	analytics := &domain.OwnerAnalytics{}
	now := time.Now()

	ou := pgconv.IDToPgUUID(ownerID)
	te := pgconv.IDToPgUUID(tenantID)

	var totalUnits int64
	if err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var totalProperties, occupiedUnits, activeProperties, totalValue, forSaleCount int64
			if e := tx.QueryRow(ctx, `
				SELECT COUNT(DISTINCT po.property_id)
				FROM owner.property_owners po
				INNER JOIN property.properties p ON p.id = po.property_id AND p.tenant_id = po.tenant_id
				WHERE po.owner_id = $1 AND po.tenant_id = $2 AND po.is_active = true AND p.property_status != 'terminated'`,
				ou, te).Scan(&totalProperties); e != nil {
				return fmt.Errorf("failed to count owner properties: %w", e)
			}
			analytics.TotalProperties = int(totalProperties)

			if e := tx.QueryRow(ctx, `
				SELECT COALESCE(SUM(p.total_units), 0)
				FROM property.properties p
				INNER JOIN owner.property_owners po ON p.id = po.property_id AND p.tenant_id = po.tenant_id
				WHERE po.owner_id = $1 AND po.tenant_id = $2 AND po.is_active = true AND p.property_status != 'terminated'`,
				ou, te).Scan(&totalUnits); e != nil {
				return fmt.Errorf("failed to count total units: %w", e)
			}
			analytics.TotalUnits = int(totalUnits)

			if e := tx.QueryRow(ctx, `
				SELECT COUNT(*)
				FROM rental.leases l
				INNER JOIN owner.property_owners po ON po.property_id = l.property_id AND po.tenant_id = l.tenant_id
				INNER JOIN property.properties p ON p.id = l.property_id AND p.tenant_id = l.tenant_id
				WHERE po.owner_id = $1 AND po.tenant_id = $2 AND po.is_active = true
				  AND p.property_status != 'terminated' AND l.status = 'active'`,
				ou, te).Scan(&occupiedUnits); e != nil {
				return fmt.Errorf("failed to count occupied units: %w", e)
			}
			analytics.OccupiedUnits = int(occupiedUnits)
			analytics.AvailableUnits = analytics.TotalUnits - analytics.OccupiedUnits
			if analytics.TotalUnits > 0 {
				analytics.OccupancyRate = float64(analytics.OccupiedUnits) / float64(analytics.TotalUnits) * 100
			}

			// Property breakdown (best-effort scalar reads).
			_ = tx.QueryRow(ctx, `
				SELECT COUNT(DISTINCT p.id)
				FROM property.properties p
				INNER JOIN owner.property_owners po ON p.id = po.property_id AND p.tenant_id = po.tenant_id
				WHERE po.owner_id = $1 AND po.tenant_id = $2 AND po.is_active = true
				  AND p.property_status IN ('available', 'rented', 'partially_rented', 'fully_rented')`,
				ou, te).Scan(&activeProperties)
			analytics.ActiveProperties = int(activeProperties)

			_ = tx.QueryRow(ctx, `
				SELECT COALESCE(SUM((p.current_value->>'amount')::bigint), 0)
				FROM property.properties p
				INNER JOIN owner.property_owners po ON p.id = po.property_id AND p.tenant_id = po.tenant_id
				WHERE po.owner_id = $1 AND po.tenant_id = $2 AND po.is_active = true
				  AND p.property_status != 'terminated' AND p.current_value IS NOT NULL`,
				ou, te).Scan(&totalValue)
			analytics.TotalValue = totalValue

			_ = tx.QueryRow(ctx, `
				SELECT COUNT(DISTINCT p.id)
				FROM property.properties p
				INNER JOIN owner.property_owners po ON p.id = po.property_id AND p.tenant_id = po.tenant_id
				WHERE po.owner_id = $1 AND po.tenant_id = $2 AND po.is_active = true
				  AND p.property_status != 'terminated' AND p.property_type = 'land'`,
				ou, te).Scan(&forSaleCount)
			analytics.ForSaleCount = int(forSaleCount)
			analytics.ForRentCount = analytics.TotalProperties - analytics.ForSaleCount

			var currency string
			_ = tx.QueryRow(ctx, `
				SELECT COALESCE(l.monthly_rent->>'currency', 'XOF')
				FROM rental.leases l
				INNER JOIN owner.property_owners po ON po.property_id = l.property_id AND po.tenant_id = l.tenant_id
				WHERE po.owner_id = $1 AND po.tenant_id = $2 AND l.status = 'active'
				LIMIT 1`, ou, te).Scan(&currency)
			if currency == "" {
				currency = "XOF"
			}
			analytics.Currency = currency

			var monthlyRevenue float64
			if e := tx.QueryRow(ctx, `
				SELECT COALESCE(SUM((l.monthly_rent->>'amount')::numeric), 0)
				FROM rental.leases l
				INNER JOIN owner.property_owners po ON po.property_id = l.property_id AND po.tenant_id = l.tenant_id
				INNER JOIN property.properties p ON p.id = l.property_id AND p.tenant_id = l.tenant_id
				WHERE po.owner_id = $1 AND po.tenant_id = $2 AND po.is_active = true
				  AND p.property_status != 'terminated' AND l.status = 'active'`,
				ou, te).Scan(&monthlyRevenue); e != nil {
				return fmt.Errorf("failed to compute projected monthly revenue: %w", e)
			}
			analytics.MonthlyRevenue = monthlyRevenue
			return nil
		}); err != nil {
		return nil, err
	}

	// Collection-rate base: schedule-mode leases only — invoice-mode leases have no
	// rent_payments rows and are counted from financial.invoices below (IF-7).
	collectionBase := `FROM rental.rent_payments rp
		JOIN rental.leases l ON l.id = rp.lease_id
		LEFT JOIN property.units u ON u.id = l.unit_id
		WHERE rp.tenant_id = $1 AND COALESCE(u.property_id, l.property_id) IN (
			SELECT po.property_id FROM owner.property_owners po WHERE po.owner_id = $2 AND po.tenant_id = $3)
			AND l.deleted_at IS NULL AND l.billing_mode IS DISTINCT FROM 'invoice'
			AND rp.created_at >= $4`
	currentMonthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	if err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			// Revenue Trend: last 6 months.
			var revenueTrend []domain.MonthlyDataPoint
			for i := 5; i >= 0; i-- {
				monthStart := time.Date(now.Year(), now.Month()-time.Month(i), 1, 0, 0, 0, 0, time.UTC)
				monthEnd := monthStart.AddDate(0, 1, -1)
				monthLabel := monthStart.Format("2006-01")

				var actualRevenue float64
				_ = tx.QueryRow(ctx, `
					SELECT COALESCE(SUM(COALESCE((l.monthly_rent->>'amount')::numeric, 0)), 0)
					FROM rental.rent_payments rp
					JOIN rental.leases l ON l.id = rp.lease_id
					LEFT JOIN property.units u ON u.id = l.unit_id
					WHERE rp.tenant_id = $1 AND rp.status = 'paid'
					  AND COALESCE(u.property_id, l.property_id) IN (
						SELECT po.property_id FROM owner.property_owners po WHERE po.owner_id = $2 AND po.tenant_id = $3)
					  AND l.deleted_at IS NULL AND l.billing_mode IS DISTINCT FROM 'invoice'
					  AND rp.created_at >= $4 AND rp.created_at < $5`,
					te, ou, te, monthStart, monthStart.AddDate(0, 1, 0)).Scan(&actualRevenue)

				actualRevenue += r.invoiceModeRevenueForMonth(ctx, tx, ownerID, tenantID, monthStart, monthStart.AddDate(0, 1, 0))

				if actualRevenue > 0 {
					revenueTrend = append(revenueTrend, domain.MonthlyDataPoint{Month: monthLabel, Value: actualRevenue})
					continue
				}

				var projected float64
				if e := tx.QueryRow(ctx, `
					SELECT COALESCE(SUM((l.monthly_rent->>'amount')::numeric), 0)
					FROM rental.leases l
					INNER JOIN owner.property_owners po ON po.property_id = l.property_id AND po.tenant_id = l.tenant_id
					INNER JOIN property.properties p ON p.id = l.property_id AND p.tenant_id = l.tenant_id
					WHERE po.owner_id = $1 AND po.tenant_id = $2 AND po.is_active = true
					  AND p.property_status != 'terminated'
					  AND (l.status = 'active' OR (l.status = 'expired' AND l.start_date <= $3 AND l.end_date >= $4))`,
					ou, te, monthEnd, monthStart).Scan(&projected); e != nil {
					return fmt.Errorf("failed to compute projected revenue for %s: %w", monthLabel, e)
				}
				revenueTrend = append(revenueTrend, domain.MonthlyDataPoint{Month: monthLabel, Value: projected})
			}
			analytics.RevenueTrend = revenueTrend

			// Occupancy Trend: last 6 months.
			var occupancyTrend []domain.MonthlyDataPoint
			for i := 5; i >= 0; i-- {
				monthStart := time.Date(now.Year(), now.Month()-time.Month(i), 1, 0, 0, 0, 0, time.UTC)
				monthEnd := monthStart.AddDate(0, 1, -1)
				monthLabel := monthStart.Format("2006-01")

				var occupied int64
				if e := tx.QueryRow(ctx, `
					SELECT COUNT(*)
					FROM rental.leases l
					INNER JOIN owner.property_owners po ON po.property_id = l.property_id AND po.tenant_id = l.tenant_id
					INNER JOIN property.properties p ON p.id = l.property_id AND p.tenant_id = l.tenant_id
					WHERE po.owner_id = $1 AND po.tenant_id = $2 AND po.is_active = true
					  AND p.property_status != 'terminated'
					  AND (l.status = 'active' OR (l.status = 'expired' AND l.start_date <= $3 AND l.end_date >= $4))`,
					ou, te, monthEnd, monthStart).Scan(&occupied); e != nil {
					return fmt.Errorf("failed to compute occupancy for %s: %w", monthLabel, e)
				}
				var rate float64
				if totalUnits > 0 {
					rate = float64(occupied) / float64(totalUnits) * 100
				}
				occupancyTrend = append(occupancyTrend, domain.MonthlyDataPoint{Month: monthLabel, Value: rate})
			}
			analytics.OccupancyTrend = occupancyTrend

			// Collection Rate (best-effort schedule-mode counts + invoice-mode fold-in).
			var paidCount, pendingCount int64
			_ = tx.QueryRow(ctx, "SELECT COUNT(*) "+collectionBase+" AND rp.status IN ('paid', 'overpaid')",
				te, ou, te, currentMonthStart).Scan(&paidCount)
			_ = tx.QueryRow(ctx, "SELECT COUNT(*) "+collectionBase+" AND rp.status IN ('pending', 'overdue')",
				te, ou, te, currentMonthStart).Scan(&pendingCount)

			invPaid, invPending := r.invoiceModeCollectionCounts(ctx, tx, ownerID, tenantID, currentMonthStart)
			paidCount += invPaid
			pendingCount += invPending
			if totalBillable := paidCount + pendingCount; totalBillable > 0 {
				analytics.CollectionRate = float64(paidCount) / float64(totalBillable) * 100
			}
			return nil
		}); err != nil {
		return nil, err
	}

	return analytics, nil
}

// GetAnnualStatement assembles the full annual owner account statement for the given year.
//
// Deprecated: As of Phase C of the owner-statements-unification work, the
// recovery side of the annual statement (Properties[], Collections,
// BalanceToRemit, per-tenant monthly cells) is sourced from the canonical
// aggregator via OwnerPortalService.GetAnnualStatement, which loops
// aggregator.Aggregate() 12 times per year. This repository method remains in
// place to provide the disbursement-side fields (CumulativeRemitted,
// OutstandingBalance), Expenses[], ExpenseTotals, KPIs, and the owner-header
// data — those concerns stay on the SQL path per decisions.md Q4.
//
// The aggregator-driven service overwrites the recovery-side fields after
// calling this repo method. Do NOT call this method directly from new code;
// route all annual-statement requests through OwnerPortalService so the
// aggregator-driven projection runs uniformly.
//
// Slated for removal once the disbursement-side query is split into its own
// dedicated repo method (tracked as a Phase D follow-up).
func (r *OwnerPortalRepository) GetAnnualStatement(ctx context.Context, tenantID, ownerID sharedDomain.ID, year int) (*domain.AnnualOwnerStatement, error) {
	stmt := &domain.AnnualOwnerStatement{
		Year:        year,
		GeneratedAt: time.Now().UTC(),
		Currency:    "XOF",
	}

	ou := pgconv.IDToPgUUID(ownerID)
	te := pgconv.IDToPgUUID(tenantID)

	// Owner info
	var firstName, lastName, companyName string
	var ownerCode *string
	if err := r.portalScalar(ctx, tenantID,
		`SELECT COALESCE(first_name,''), COALESCE(last_name,''), COALESCE(company_name,''), owner_code
		 FROM owner.owners WHERE id = $1 AND tenant_id = $2`,
		[]interface{}{ou, te}, &firstName, &lastName, &companyName, &ownerCode); err != nil {
		return nil, fmt.Errorf("failed to fetch owner info: %w", err)
	}
	ownerName := firstName + " " + lastName
	if companyName != "" {
		ownerName = companyName
	}
	stmt.Owner.Name = ownerName
	if ownerCode != nil && *ownerCode != "" {
		stmt.Owner.Code = *ownerCode
	}

	// Properties belonging to this owner
	type propertyRow struct {
		PropertyID   sharedDomain.ID
		PropertyName string
	}
	propRows := portalCollect[propertyRow](ctx, r, tenantID, `
		SELECT p.id, COALESCE(p.title, p.id::text) AS title
		FROM property.properties p
		WHERE p.id IN (SELECT po.property_id FROM owner.property_owners po WHERE po.owner_id = $1 AND po.tenant_id = $2)
		  AND p.property_status != 'terminated'`, ou, te)

	// Tenant payment rows for the year
	type paymentRow struct {
		PropertyID    sharedDomain.ID
		TenantName    string
		MonthlyRent   float64
		DepositAmount float64
		PaymentMonth  int
		PaidAmount    float64
		PaymentStatus string
	}
	var payRows []paymentRow
	yearStart := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	yearEnd := time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)

	payRows = portalCollect[paymentRow](ctx, r, tenantID, `
		SELECT COALESCE(ut.property_id, l.property_id)                                     AS property_id,
		       COALESCE(NULLIF(r.company_name, ''), r.first_name || ' ' || r.last_name, 'Locataire') AS tenant_name,
		       COALESCE((l.monthly_rent->>'amount')::numeric, 0)                           AS monthly_rent,
		       COALESCE((l.security_deposit->>'amount')::numeric, 0)                       AS deposit_amount,
		       EXTRACT(MONTH FROM COALESCE(rp.due_date, rp.period_start, rp.created_at))::INT AS payment_month,
		       CASE WHEN rp.status IN ('paid', 'overpaid')
		            THEN LEAST(
		                   COALESCE(NULLIF((rp.amount_paid->>'amount')::numeric, 0), NULLIF(rp.rent_amount, 0), (l.monthly_rent->>'amount')::numeric, 0),
		                   COALESCE((rp.amount_due->>'amount')::numeric, 0) +
		                       COALESCE((rp.late_fee_amount->>'amount')::numeric, 0)
		                 )
		            ELSE 0 END                                                             AS paid_amount,
		       COALESCE(rp.status, 'pending')                                              AS payment_status
		FROM   rental.leases l
		LEFT   JOIN property.units ut ON ut.id = l.unit_id
		INNER  JOIN owner.property_owners po
		       ON  po.property_id = COALESCE(ut.property_id, l.property_id)
		       AND po.tenant_id   = l.tenant_id
		LEFT   JOIN rental.renters r ON r.id = l.renter_id
		LEFT   JOIN rental.rent_payments rp
		       ON  rp.lease_id  = l.id
		       AND COALESCE(rp.due_date, rp.period_start, rp.created_at) >= $1
		       AND COALESCE(rp.due_date, rp.period_start, rp.created_at) <  $2
		WHERE  po.owner_id  = $3
		  AND  po.tenant_id = $4
		  AND  l.tenant_id  = $5
		  AND  l.status     != 'cancelled'
		ORDER  BY COALESCE(ut.property_id, l.property_id), tenant_name, payment_month
	`, yearStart, yearEnd, ou, te, te)

	// Prior-year arrears
	type arrearsRow struct {
		PropertyID sharedDomain.ID
		TenantName string
		Arrears    float64
	}
	var arrRows []arrearsRow
	prevYearStart := time.Date(year-1, 1, 1, 0, 0, 0, 0, time.UTC)
	prevYearEnd := yearStart

	arrRows = portalCollect[arrearsRow](ctx, r, tenantID, `
		SELECT COALESCE(ut.property_id, l.property_id) AS property_id,
		       COALESCE(NULLIF(r.company_name, ''), r.first_name || ' ' || r.last_name, 'Locataire') AS tenant_name,
		       COALESCE(SUM(
		           CASE WHEN rp.status = 'overdue'
		                THEN COALESCE(NULLIF((rp.amount_due->>'amount')::numeric, 0), NULLIF(rp.rent_amount, 0), (l.monthly_rent->>'amount')::numeric, 0)
		                ELSE 0 END
		       ), 0) AS arrears
		FROM   rental.leases l
		LEFT   JOIN property.units ut ON ut.id = l.unit_id
		INNER  JOIN owner.property_owners po
		       ON  po.property_id = COALESCE(ut.property_id, l.property_id)
		       AND po.tenant_id   = l.tenant_id
		LEFT   JOIN rental.renters r ON r.id = l.renter_id
		LEFT   JOIN rental.rent_payments rp
		       ON  rp.lease_id = l.id
		       AND COALESCE(rp.due_date, rp.period_start, rp.created_at) >= $1
		       AND COALESCE(rp.due_date, rp.period_start, rp.created_at) <  $2
		WHERE  po.owner_id  = $3
		  AND  po.tenant_id = $4
		  AND  l.tenant_id  = $5
		  AND  l.status     != 'cancelled'
		  AND  l.start_date <  $6
		GROUP  BY COALESCE(ut.property_id, l.property_id),
		          COALESCE(NULLIF(r.company_name, ''), r.first_name || ' ' || r.last_name, 'Locataire')
	`, prevYearStart, prevYearEnd, ou, te, te, yearStart)
	arrearsMap := make(map[string]float64)
	for _, ar := range arrRows {
		if ar.Arrears > 0 {
			k := ar.PropertyID.String() + "|" + ar.TenantName
			arrearsMap[k] = ar.Arrears
		}
	}

	// Arrears-recovery payments
	type recoveryRow struct {
		TenantName   string
		PaymentMonth int
		PaidAmount   float64
	}
	var recRows []recoveryRow
	recRows = portalCollect[recoveryRow](ctx, r, tenantID, `
		SELECT COALESCE(NULLIF(r.company_name, ''), r.first_name || ' ' || r.last_name, 'Locataire') AS tenant_name,
		       EXTRACT(MONTH FROM COALESCE(rp.due_date, rp.period_start, rp.created_at))::INT AS payment_month,
		       LEAST(
		         COALESCE(NULLIF((rp.amount_paid->>'amount')::numeric, 0), NULLIF(rp.paid_amount, 0), 0),
		         COALESCE((rp.amount_due->>'amount')::numeric, 0) +
		             COALESCE((rp.late_fee_amount->>'amount')::numeric, 0)
		       ) AS paid_amount
		FROM   rental.rent_payments rp
		INNER  JOIN rental.leases l ON l.id = rp.lease_id
		LEFT   JOIN property.units ut ON ut.id = l.unit_id
		INNER  JOIN owner.property_owners po
		       ON  po.property_id = COALESCE(ut.property_id, l.property_id)
		       AND po.tenant_id   = l.tenant_id
		LEFT   JOIN rental.renters r ON r.id = l.renter_id
		WHERE  po.owner_id      = $1
		  AND  po.tenant_id     = $2
		  AND  rp.status        IN ('paid', 'overpaid')
		  AND  COALESCE(rp.due_date, rp.period_start, rp.created_at) >= $3
		  AND  COALESCE(rp.due_date, rp.period_start, rp.created_at) <  $4
		  AND  COALESCE(rp.due_date, rp.period_start, rp.created_at) <  l.start_date
	`, ou, te, yearStart, yearEnd)

	for _, rec := range recRows {
		stmt.ArrearsRecovered = append(stmt.ArrearsRecovered, domain.ArrearsRecoveredRow{
			TenantName:     rec.TenantName,
			OriginPeriod:   fmt.Sprintf("%d", year-1),
			RecoveredMonth: rec.PaymentMonth,
			Amount:         rec.PaidAmount,
		})
	}
	if stmt.ArrearsRecovered == nil {
		stmt.ArrearsRecovered = []domain.ArrearsRecoveredRow{}
	}

	// Build PropertyStatement sections
	type tenantKey struct {
		PropertyID sharedDomain.ID
		Name       string
	}
	monthlyPaid := make(map[tenantKey][12]float64)
	tenantRent := make(map[tenantKey]float64)
	tenantDeposit := make(map[tenantKey]float64)
	orderedTenants := make(map[sharedDomain.ID][]string)

	for _, pr := range payRows {
		tk := tenantKey{PropertyID: pr.PropertyID, Name: pr.TenantName}
		months := monthlyPaid[tk]
		if pr.PaymentMonth >= 1 && pr.PaymentMonth <= 12 {
			months[pr.PaymentMonth-1] += pr.PaidAmount
		}
		monthlyPaid[tk] = months
		if _, seen := tenantRent[tk]; !seen {
			tenantRent[tk] = pr.MonthlyRent
			tenantDeposit[tk] = pr.DepositAmount
		}
		alreadySeen := false
		for _, n := range orderedTenants[pr.PropertyID] {
			if n == pr.TenantName {
				alreadySeen = true
				break
			}
		}
		if !alreadySeen {
			orderedTenants[pr.PropertyID] = append(orderedTenants[pr.PropertyID], pr.TenantName)
		}
	}

	propNameMap := make(map[sharedDomain.ID]string)
	for _, pr := range propRows {
		propNameMap[pr.PropertyID] = pr.PropertyName
	}

	var grandCollections domain.MonthlyTotals
	var allProperties []domain.PropertyStatement
	totalTenants := 0
	delinquentTenants := 0

	for _, pr := range propRows {
		tenantNames := orderedTenants[pr.PropertyID]
		var propSubtotal domain.MonthlyTotals
		var tenantRows []domain.TenantRow

		for _, name := range tenantNames {
			tk := tenantKey{PropertyID: pr.PropertyID, Name: name}
			months := monthlyPaid[tk]
			rent := tenantRent[tk]
			deposit := tenantDeposit[tk]
			arrears := arrearsMap[pr.PropertyID.String()+"|"+name]

			var rowTotal float64
			var monthPtrs [12]*float64
			for i := 0; i < 12; i++ {
				v := months[i]
				if v > 0 {
					cv := v
					monthPtrs[i] = &cv
				}
				rowTotal += v
				propSubtotal.Months[i] += v
				grandCollections.Months[i] += v
			}
			propSubtotal.Total += rowTotal
			grandCollections.Total += rowTotal

			tr := domain.TenantRow{
				TenantName:  name,
				MonthlyRent: rent,
				Deposit:     deposit,
				Arrears:     arrears,
				Months:      monthPtrs,
				Total:       rowTotal,
				IsVacant:    rent == 0,
			}
			tenantRows = append(tenantRows, tr)
			totalTenants++
			if arrears > 0 {
				delinquentTenants++
			}
		}

		if tenantRows == nil {
			tenantRows = []domain.TenantRow{}
		}

		allProperties = append(allProperties, domain.PropertyStatement{
			PropertyID:   pr.PropertyID,
			PropertyName: pr.PropertyName,
			Tenants:      tenantRows,
			Subtotal:     propSubtotal,
		})
	}

	if allProperties == nil {
		allProperties = []domain.PropertyStatement{}
	}
	stmt.Properties = allProperties
	stmt.Collections = grandCollections

	// Expenses
	type expenseRow struct {
		Category    string
		Description string
		Amount      float64
		ExpenseDate time.Time
	}
	expRows := portalCollect[expenseRow](ctx, r, tenantID, `
		SELECT COALESCE(category, 'other')                AS category,
		       COALESCE(description, '')                   AS description,
		       COALESCE((amount->>'amount')::FLOAT, 0)    AS amount,
		       expense_date
		FROM   owner.owner_expenses
		WHERE  owner_id    = $1
		  AND  tenant_id   = $2
		  AND  expense_date >= $3
		  AND  expense_date <  $4
		ORDER  BY category, expense_date
	`, ou, te, yearStart, yearEnd)

	categoryMonths := make(map[string][12]float64)
	categoryDetails := make(map[string][]domain.ExpenseDetail)
	categoryOrder := []string{}
	for _, ex := range expRows {
		cat := ex.Category
		m := int(ex.ExpenseDate.Month()) - 1
		months := categoryMonths[cat]
		months[m] += ex.Amount
		categoryMonths[cat] = months
		categoryDetails[cat] = append(categoryDetails[cat], domain.ExpenseDetail{
			Date:        ex.ExpenseDate.Format("2006-01-02"),
			Description: ex.Description,
			Amount:      ex.Amount,
		})
		alreadySeen := false
		for _, c := range categoryOrder {
			if c == cat {
				alreadySeen = true
				break
			}
		}
		if !alreadySeen {
			categoryOrder = append(categoryOrder, cat)
		}
	}

	var commissionRate float64
	_ = r.portalScalar(ctx, tenantID, `
		SELECT COALESCE(management_fee_percentage, 0)
		FROM   owner.management_agreements
		WHERE  owner_id  = $1
		  AND  tenant_id = $2
		  AND  status    = 'active'
		ORDER  BY created_at DESC
		LIMIT  1
	`, []interface{}{ou, te}, &commissionRate)

	var commissionMonths [12]float64
	if commissionRate > 0 {
		for i := 0; i < 12; i++ {
			commissionMonths[i] = grandCollections.Months[i] * commissionRate / 100
		}
		categoryOrder = append([]string{"commission"}, categoryOrder...)
		categoryMonths["commission"] = commissionMonths
	}

	var expenseCategories []domain.ExpenseCategory
	var expenseTotals domain.MonthlyTotals

	for _, cat := range categoryOrder {
		months := categoryMonths[cat]
		var catTotal float64
		for i := 0; i < 12; i++ {
			catTotal += months[i]
			expenseTotals.Months[i] += months[i]
		}
		expenseTotals.Total += catTotal

		label := cat
		switch cat {
		case "commission":
			label = fmt.Sprintf("Commission agence (%.0f%%)", commissionRate)
		case "maintenance", "works":
			label = "Travaux & réparations"
		case "tax", "taxes":
			label = "Impôts fonciers"
		case "other":
			label = "Autres frais"
		}

		expenseCategories = append(expenseCategories, domain.ExpenseCategory{
			Label:   label,
			Months:  months,
			Total:   catTotal,
			Details: categoryDetails[cat],
		})
	}

	if expenseCategories == nil {
		expenseCategories = []domain.ExpenseCategory{}
	}
	stmt.Expenses = expenseCategories
	stmt.ExpenseTotals = expenseTotals

	// Balance to remit
	var balanceToRemit domain.MonthlyTotals
	for i := 0; i < 12; i++ {
		balanceToRemit.Months[i] = grandCollections.Months[i] - expenseTotals.Months[i]
		balanceToRemit.Total += balanceToRemit.Months[i]
	}
	stmt.BalanceToRemit = balanceToRemit

	var cumulative float64
	_ = r.portalScalar(ctx, tenantID, `
		SELECT COALESCE(SUM((amount_due->>'amount')::NUMERIC), 0)
		FROM   owner.owner_statements
		WHERE  owner_id    = $1
		  AND  tenant_id   = $2
		  AND  period_year = $3
		  AND  status      = 'paid'
	`, []interface{}{ou, te, year}, &cumulative)
	stmt.CumulativeRemitted = cumulative
	stmt.OutstandingBalance = balanceToRemit.Total - cumulative

	// KPIs
	var expectedRent float64
	_ = r.portalScalar(ctx, tenantID, `
		SELECT COALESCE(SUM(
		    (l.monthly_rent->>'amount')::numeric *
		    GREATEST(0,
		        EXTRACT(MONTH FROM LEAST(l.end_date, $1::date)) -
		        EXTRACT(MONTH FROM GREATEST(l.start_date, $2::date)) + 1
		    )
		), 0)
		FROM   rental.leases l
		LEFT   JOIN property.units ut ON ut.id = l.unit_id
		INNER  JOIN owner.property_owners po
		       ON  po.property_id = COALESCE(ut.property_id, l.property_id)
		       AND po.tenant_id   = l.tenant_id
		WHERE  po.owner_id  = $3
		  AND  po.tenant_id = $4
		  AND  l.status     != 'cancelled'
		  AND  l.start_date <  $5
		  AND  (l.end_date IS NULL OR l.end_date >= $6)
	`, []interface{}{yearEnd, yearStart, ou, te, yearEnd, yearStart}, &expectedRent)

	recoveryRate := float64(0)
	if expectedRent > 0 {
		recoveryRate = grandCollections.Total / expectedRent * 100
	}
	netYield := float64(0)
	if expectedRent > 0 {
		netYield = (grandCollections.Total - expenseTotals.Total) / expectedRent * 100
	}

	bestMonth := 1
	bestVal := grandCollections.Months[0]
	for i := 1; i < 12; i++ {
		if grandCollections.Months[i] > bestVal {
			bestVal = grandCollections.Months[i]
			bestMonth = i + 1
		}
	}

	occupancyRate := float64(0)
	if totalTenants > 0 {
		occupiedCount := 0
		for _, ps := range allProperties {
			for _, tr := range ps.Tenants {
				if !tr.IsVacant {
					occupiedCount++
				}
			}
		}
		occupancyRate = float64(occupiedCount) / float64(totalTenants) * 100
	}

	stmt.KPIs = domain.StatementKPIs{
		RecoveryRate:      recoveryRate,
		NetYield:          netYield,
		BestMonth:         bestMonth,
		DelinquentTenants: delinquentTenants,
		TotalTenants:      totalTenants,
		OccupancyRate:     occupancyRate,
	}

	return stmt, nil
}
