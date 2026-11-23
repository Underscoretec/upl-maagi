package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// OwnerPortalRepository implements the domain.OwnerPortalRepository interface on the
// RLS-fenced pgx pilot pool — entity CRUD via generated sqlc (ownerdb), the large
// cross-schema aggregation reads via hand-pgx. No GORM handle.
type OwnerPortalRepository struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerPortalRepository creates a new OwnerPortalRepository.
func NewOwnerPortalRepository(pilotPool *pgxpool.Pool) domain.OwnerPortalRepository {
	return &OwnerPortalRepository{pilotPool: pilotPool}
}

// portalCollect runs a read on the pilot pool (tenant-scoped) and collects rows into
// []T by position (struct field order must match the SELECT). Best-effort: any error
// yields nil, matching the prior GORM path where these reads degrade rather than fail.
func portalCollect[T any](ctx context.Context, r *OwnerPortalRepository, tenantID sharedDomain.ID, q string, args ...interface{}) []T {
	var out []T
	_ = database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := tx.Query(ctx, q, args...)
			if e != nil {
				return e
			}
			defer rows.Close()
			out, e = pgx.CollectRows(rows, pgx.RowToStructByPos[T])
			return e
		})
	return out
}

// portalScalar runs a single-row read on the pilot pool (tenant-scoped), scanning into
// dest. Best-effort (errors ignored) unless the caller inspects the returned error.
func (r *OwnerPortalRepository) portalScalar(ctx context.Context, tenantID sharedDomain.ID, q string, args []interface{}, dest ...interface{}) error {
	return database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, q, args...).Scan(dest...)
		})
}

// ========== Renter Payment Status Operations (sqlc) ==========

// paymentStatusFromRow maps a sqlc renter_payment_status row to the domain aggregate.
func paymentStatusFromRow(r ownerdb.GetPaymentStatusByIDRow) domain.RenterPaymentStatus {
	ps := domain.RenterPaymentStatus{
		OwnerID:             pgconv.PgUUIDToID(r.OwnerID),
		PropertyID:          pgconv.PgUUIDToID(r.PropertyID),
		RenterID:            pgconv.PgUUIDToID(r.RenterID),
		RenterDisplayName:   r.RenterDisplayName,
		UnitNumber:          r.UnitNumber,
		LeaseStartDate:      pgconv.DateToTime(r.LeaseStartDate),
		LeaseEndDate:        pgconv.DateToTime(r.LeaseEndDate),
		MonthlyRentAmount:   int64(pgconv.NumericToFloat(r.MonthlyRentAmount)),
		MonthlyRentCurrency: r.MonthlyRentCurrency,
		MonthYear:           pgconv.DateToTime(r.MonthYear),
		PaymentStatus:       domain.PaymentStatus(r.PaymentStatus),
		PaymentDate:         pgconv.TimePtrFromTimestamp(r.PaymentDate),
		DaysOverdue:         int(r.DaysOverdue),
	}
	ps.ID = pgconv.PgUUIDToID(r.ID)
	ps.TenantID = pgconv.PgUUIDToID(r.TenantID)
	ps.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	ps.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	ps.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	ps.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	return ps
}

// ========== Legal Document Operations ==========

// legalDocFromRow maps a sqlc legal_documents row to the domain aggregate. The
// table has no created_by/updated_by columns, so those Entity fields stay zero.
func legalDocFromRow(r ownerdb.GetLegalDocumentByIDRow) domain.LegalDocument {
	d := domain.LegalDocument{
		OwnerID:             pgconv.PgUUIDToID(r.OwnerID),
		PropertyID:          pgconv.PgUUIDToIDPtr(r.PropertyID),
		DocumentType:        domain.LegalDocumentType(r.DocumentType),
		DocumentTitle:       r.DocumentTitle,
		DocumentDescription: r.DocumentDescription,
		FileURL:             r.FileUrl,
		FileSize:            r.FileSize,
		MimeType:            r.MimeType,
		FileHash:            r.FileHash,
		UploadedAt:          pgconv.TimeFromTz(r.UploadedAt),
		UploadedBy:          pgconv.PgUUIDToIDPtr(r.UploadedBy),
		Metadata:            sharedDomain.JSONRaw(r.Metadata),
		Tags:                sharedDomain.JSONRaw(r.Tags),
	}
	d.ID = pgconv.PgUUIDToID(r.ID)
	d.TenantID = pgconv.PgUUIDToID(r.TenantID)
	d.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	d.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	return d
}

// ========== Owner Message Operations ==========

// msgFromRow maps a sqlc owner_messages row to the domain aggregate.
func msgFromRow(r ownerdb.GetMessageByIDRow) domain.OwnerMessage {
	m := domain.OwnerMessage{
		OwnerID:           pgconv.PgUUIDToID(r.OwnerID),
		SenderType:        domain.MessageParticipantType(r.SenderType),
		SenderID:          pgconv.PgUUIDToID(r.SenderID),
		RecipientType:     domain.MessageParticipantType(r.RecipientType),
		RecipientID:       pgconv.PgUUIDToID(r.RecipientID),
		Topic:             r.Topic,
		MessageText:       r.MessageText,
		DeliveryMethod:    domain.DeliveryMethod(r.DeliveryMethod),
		DeliveryStatus:    domain.DeliveryStatus(r.DeliveryStatus),
		Attachments:       sharedDomain.JSONRaw(r.Attachments),
		RelatedPropertyID: pgconv.PgUUIDToIDPtr(r.RelatedPropertyID),
		RelatedTenantID:   pgconv.PgUUIDToIDPtr(r.RelatedTenantID),
		ParentMessageID:   pgconv.PgUUIDToIDPtr(r.ParentMessageID),
		ReadAt:            pgconv.TimePtrFromTz(r.ReadAt),
		DeliveredAt:       pgconv.TimePtrFromTz(r.DeliveredAt),
	}
	m.ID = pgconv.PgUUIDToID(r.ID)
	m.TenantID = pgconv.PgUUIDToID(r.TenantID)
	m.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	m.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	m.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	m.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	return m
}

// ========== Owner Activity Operations ==========

// activityFromRow maps a sqlc owner_activities row to the domain aggregate. The
// table has no updated_at/version columns (those Entity fields stay zero).
func activityFromRow(r ownerdb.GetActivityByIDRow) domain.OwnerActivity {
	a := domain.OwnerActivity{
		OwnerID:             pgconv.PgUUIDToID(r.OwnerID),
		ActivityType:        domain.ActivityType(r.ActivityType),
		ActivityTitle:       r.ActivityTitle,
		ActivityDescription: r.ActivityDescription,
		RelatedEntityType:   r.RelatedEntityType,
		RelatedEntityID:     pgconv.PgUUIDToIDPtr(r.RelatedEntityID),
		RelatedPropertyID:   pgconv.PgUUIDToIDPtr(r.RelatedPropertyID),
		Metadata:            sharedDomain.JSONRaw(r.Metadata),
		Severity:            domain.ActivitySeverity(r.Severity),
		CreatedByUser:       pgconv.PgUUIDToIDPtr(r.CreatedBy),
	}
	a.ID = pgconv.PgUUIDToID(r.ID)
	a.TenantID = pgconv.PgUUIDToID(r.TenantID)
	a.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	a.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	return a
}

// ========== Home Dashboard Operations ==========

// ========== Helper Functions ==========

func calculatePagination(page, limit int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit
	return page, limit, offset
}

func buildPaginatedPaymentStatuses(statuses []domain.RenterPaymentStatus, total int64, page, limit int) *domain.PaginatedPaymentStatuses {
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	return &domain.PaginatedPaymentStatuses{
		PaymentStatuses: statuses,
		Total:           total,
		Page:            page,
		Limit:           limit,
		TotalPages:      totalPages,
		HasNext:         page < totalPages,
		HasPrevious:     page > 1,
	}
}

func buildPaginatedLegalDocuments(documents []domain.LegalDocument, total int64, page, limit int) *domain.PaginatedLegalDocuments {
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	return &domain.PaginatedLegalDocuments{
		Documents:   documents,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}
}

func buildPaginatedMessages(messages []domain.OwnerMessage, total int64, page, limit int) *domain.PaginatedMessages {
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	return &domain.PaginatedMessages{
		Messages:    messages,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}
}

func buildPaginatedActivities(activities []domain.OwnerActivity, total int64, page, limit int) *domain.PaginatedActivities {
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	return &domain.PaginatedActivities{
		Activities:  activities,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}
}

// ========== Financial Operations ==========

// GetOwnerPaymentSchedule retrieves the owner's payment schedule
// SKIPPED: This endpoint is not needed per requirement
/*
func (r *OwnerPortalRepository) GetOwnerPaymentSchedule(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*domain.OwnerPaymentSchedule, error) {
	// Query payment schedule
	query := `
		SELECT
			ps.schedule_type,
			ps.payment_day,
			ps.payment_method,
			ps.next_payment_date,
			fa.bank_name,
			fa.account_number,
			o.owner_name
		FROM owner.payment_schedules ps
		LEFT JOIN owner.owner_financial_accounts fa ON ps.bank_account_id = fa.id
		LEFT JOIN owner.owners o ON ps.owner_id = o.id
		WHERE ps.owner_id = ? AND ps.tenant_id = ? AND ps.is_active = true
		LIMIT 1
	`

	var scheduleType, paymentMethod string
	var paymentDay int
	var nextPaymentDate sql.NullTime
	var bankName, accountNumber, ownerName sql.NullString

	err := database.GetDB(ctx, r.db).Raw(query, ownerID, tenantID).
		Row().Scan(&scheduleType, &paymentDay, &paymentMethod, &nextPaymentDate, &bankName, &accountNumber, &ownerName)

	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get payment schedule: %w", err)
	}

	// If no schedule found, return default
	if err == sql.ErrNoRows {
		scheduleType = "monthly"
		paymentDay = 15
		paymentMethod = "bank_transfer"
	}

	schedule := &domain.OwnerPaymentSchedule{
		ScheduleType:     scheduleType,
		PaymentDay:       paymentDay,
		PaymentMethod:    paymentMethod,
		UpcomingPayments: []domain.UpcomingPayment{},
	}

	// Add bank account if available
	if bankName.Valid && accountNumber.Valid {
		// Mask account number (show last 4 digits)
		masked := "****" + accountNumber.String[len(accountNumber.String)-4:]
		if len(accountNumber.String) < 4 {
			masked = "****"
		}

		schedule.BankAccount = &domain.BankAccountSummary{
			BankName:      bankName.String,
			AccountNumber: masked,
			AccountHolder: ownerName.String,
		}
	}

	// Calculate upcoming payments
	if nextPaymentDate.Valid {
		// Get estimated amount from recent statements
		var estimatedAmount int64
		estimateQuery := `
			SELECT COALESCE(AVG((amount_due->>'amount')::BIGINT), 0)
			FROM owner.owner_statements
			WHERE owner_id = ? AND tenant_id = ? AND status = 'paid'
			ORDER BY period_year DESC, period_month DESC
			LIMIT 3
		`
		database.GetDB(ctx, r.db).Raw(estimateQuery, ownerID, tenantID).Scan(&estimatedAmount)

		schedule.UpcomingPayments = append(schedule.UpcomingPayments, domain.UpcomingPayment{
			PaymentDate: nextPaymentDate.Time,
			EstimatedAmount: domain.MoneyAmount{
				Amount:   float64(estimatedAmount) / 100,
				Currency: "XOF",
			},
			Status: "scheduled",
		})
	}

	return schedule, nil
}
*/

// ========== Agreement Operations ==========

// ========== Engagement Operations ==========

// ========== Analytics Operations ==========

// invoiceModeCollectionCounts returns the paid/pending invoice counts for an
// owner's invoice-mode leases with a period on/after `since` (IF-7). Invoice-mode
// leases have no rental.rent_payments rows, so GetOwnerAnalytics' collection-rate
// query is blind to them; this folds them back in. An invoice is "paid" when
// fully settled (outstanding <= 0), else pending — mirroring the schedule-mode
// paid/pending split. billing_mode is the gate: with generation OFF no lease is
// invoice-mode, so this returns 0/0. Errors are treated as no invoice-mode
// activity (dashboard analytics degrade rather than fail).
func (r *OwnerPortalRepository) invoiceModeCollectionCounts(ctx context.Context, tx pgx.Tx, ownerID, tenantID sharedDomain.ID, since time.Time) (paid, pending int64) {
	if err := tx.QueryRow(ctx, `
		WITH owner_inv_leases AS (
			SELECT l.id
			FROM rental.leases l
			LEFT JOIN property.units u ON u.id = l.unit_id
			JOIN owner.property_owners po
			  ON po.property_id = COALESCE(u.property_id, l.property_id) AND po.tenant_id = l.tenant_id
			WHERE po.owner_id = $1 AND po.tenant_id = $2
			  AND l.billing_mode = 'invoice' AND l.deleted_at IS NULL
		)
		SELECT
			COUNT(*) FILTER (WHERE (i.outstanding_amount->>'amount')::bigint <= 0) AS paid,
			COUNT(*) FILTER (WHERE (i.outstanding_amount->>'amount')::bigint  > 0) AS pending
		FROM financial.invoices i
		WHERE i.tenant_id = $3 AND i.status NOT IN ('draft', 'cancelled')
		  AND i.period_start >= $4
		  AND (i.lease_id IN (SELECT id FROM owner_inv_leases)
		       OR i.contract_id IN (SELECT id FROM owner_inv_leases))
	`, pgconv.IDToPgUUID(ownerID), pgconv.IDToPgUUID(tenantID), pgconv.IDToPgUUID(tenantID), since).Scan(&paid, &pending); err != nil {
		return 0, 0
	}
	return paid, pending
}

// invoiceModeRevenueForMonth returns the realized revenue proxy for an owner's
// invoice-mode leases in [from, to) (IF-7): a lease's monthly_rent counts as
// realized in the month it had a settlement allocation applied (clearance-date),
// mirroring the schedule-mode "monthly_rent when paid" proxy. Errors degrade to 0.
func (r *OwnerPortalRepository) invoiceModeRevenueForMonth(ctx context.Context, tx pgx.Tx, ownerID, tenantID sharedDomain.ID, from, to time.Time) float64 {
	var revenue float64
	if err := tx.QueryRow(ctx, `
		WITH owner_inv_leases AS (
			SELECT l.id, l.monthly_rent
			FROM rental.leases l
			LEFT JOIN property.units u ON u.id = l.unit_id
			JOIN owner.property_owners po
			  ON po.property_id = COALESCE(u.property_id, l.property_id) AND po.tenant_id = l.tenant_id
			WHERE po.owner_id = $1 AND po.tenant_id = $2
			  AND l.billing_mode = 'invoice' AND l.deleted_at IS NULL
		)
		SELECT COALESCE(SUM((oil.monthly_rent->>'amount')::numeric), 0)
		FROM owner_inv_leases oil
		WHERE EXISTS (
			SELECT 1 FROM financial.payment_allocations a
			JOIN financial.invoices i ON i.id = a.invoice_id
			WHERE (i.lease_id = oil.id OR i.contract_id = oil.id) AND i.tenant_id = $3
			  AND a.applied_at >= $4 AND a.applied_at < $5
		)
	`, pgconv.IDToPgUUID(ownerID), pgconv.IDToPgUUID(tenantID), pgconv.IDToPgUUID(tenantID), from, to).Scan(&revenue); err != nil {
		return 0
	}
	return revenue
}

// ========== Maintenance Operations ==========

// ========== Annual Statement Operations ==========
