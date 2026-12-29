package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	rentalDomain "maagi/internal/modules/rental/domain"
	rentalsqlc "maagi/internal/modules/rental/infrastructure/sqlc"
	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// lease_pgx_queries.go — completes the GORM-exit for LeaseRepositoryImpl. Reads
// reuse scanLeaseRow (lease_pgx_reader.go) — base-only reads select the
// rental.leases columns plus NULL enrichment slots, enriched reads join
// property/unit/renter. Writes reuse CreateOnTx/UpdateOnTx. Not-found on a
// single-row read returns domain.NewNotFoundError, matching GORM First().
//
// rental.leases has a deleted_at column but the Lease aggregate has NO
// gorm.DeletedAt field, so GORM performs HARD deletes and does not auto-filter
// deleted rows — only FindActiveByRenterID filters deleted_at explicitly. The
// pgx path mirrors that exactly.

func (r *LeaseRepositoryImpl) leaseTenant(ctx context.Context) string {
	return database.TenantFromContext(ctx)
}

// manyLeasesBase runs a base-only (no join) multi-row read.
func (r *LeaseRepositoryImpl) manyLeasesBase(ctx context.Context, tenant, whereSuffix, orderBy string, args ...interface{}) ([]*rentalDomain.Lease, error) {
	sqlText := "SELECT" + leaseBaseColumns + "," + leaseNullEnrichment + " FROM rental.leases WHERE " + whereSuffix + " " + orderBy
	var out []*rentalDomain.Lease
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, args...)
			if qErr != nil {
				return qErr
			}
			for rows.Next() {
				l, sErr := scanLeaseRow(rows)
				if sErr != nil {
					rows.Close()
					return sErr
				}
				out = append(out, l)
			}
			rows.Close()
			if rErr := rows.Err(); rErr != nil {
				return rErr
			}
			return r.hydrateLeaseOverridesFromStore(ctx, tx, out)
		})
	return out, err
}

// oneLeaseEnriched runs a single-row join-enriched read (property/unit/renter).
func (r *LeaseRepositoryImpl) oneLeaseEnriched(ctx context.Context, tenant, notFoundKey, whereSuffix string, args ...interface{}) (*rentalDomain.Lease, error) {
	sqlText := "SELECT" + leaseSelectColumns + leaseFromClause + " WHERE " + whereSuffix + " LIMIT 1"
	var out *rentalDomain.Lease
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, args...)
			if qErr != nil {
				return qErr
			}
			if !rows.Next() {
				rErr := rows.Err()
				rows.Close()
				if rErr != nil {
					return rErr
				}
				return domain.NewNotFoundError("Lease", notFoundKey)
			}
			l, sErr := scanLeaseRow(rows)
			if sErr != nil {
				rows.Close()
				return sErr
			}
			rows.Close()
			if rErr := rows.Err(); rErr != nil {
				return rErr
			}
			out = l
			return r.hydrateLeaseOverridesFromStore(ctx, tx, []*rentalDomain.Lease{out})
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// oneLeaseBaseWithParties runs a single-row base read then loads its lease
// parties (replicating GORM's Preload("Parties")).
func (r *LeaseRepositoryImpl) oneLeaseBaseWithParties(ctx context.Context, tenant, notFoundKey, whereSuffix string, args ...interface{}) (*rentalDomain.Lease, error) {
	sqlText := "SELECT" + leaseBaseColumns + "," + leaseNullEnrichment + " FROM rental.leases WHERE " + whereSuffix + " LIMIT 1"
	var out *rentalDomain.Lease
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, args...)
			if qErr != nil {
				return qErr
			}
			l, sErr := (func() (*rentalDomain.Lease, error) {
				defer rows.Close()
				if !rows.Next() {
					if rErr := rows.Err(); rErr != nil {
						return nil, rErr
					}
					return nil, domain.NewNotFoundError("Lease", notFoundKey)
				}
				lease, e := scanLeaseRow(rows)
				if e != nil {
					return nil, e
				}
				return lease, rows.Err()
			})()
			if sErr != nil {
				return sErr
			}
			parties, pErr := loadLeaseParties(ctx, tx, l.ID)
			if pErr != nil {
				return pErr
			}
			l.Parties = parties
			out = l
			return r.hydrateLeaseOverridesFromStore(ctx, tx, []*rentalDomain.Lease{out})
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// leasePartyColumns is the explicit projection for rental.lease_parties; order
// matches scanLeaseParty.
const leasePartyColumns = `
	id::text, tenant_id::text, lease_id::text, COALESCE(renter_id::text, ''), role,
	responsible_share, is_active, joined_at, left_at, COALESCE(leave_reason,''),
	has_signed, signed_at, COALESCE(signature_url,''), COALESCE(notes,''),
	created_by::text, updated_by::text, created_at, updated_at,
	COALESCE(salutation,''), COALESCE(full_name,''), COALESCE(phone,''), COALESCE(email,'')`

// loadLeaseParties loads all parties for a lease (active or not), matching
// GORM's Preload("Parties").
func loadLeaseParties(ctx context.Context, tx pgx.Tx, leaseID domain.ID) ([]rentalDomain.LeaseParty, error) {
	rows, err := tx.Query(ctx,
		"SELECT"+leasePartyColumns+" FROM rental.lease_parties WHERE lease_id = $1 ORDER BY created_at ASC",
		leaseID.String())
	if err != nil {
		return nil, fmt.Errorf("load lease parties (pgx): %w", err)
	}
	defer rows.Close()
	var parties []rentalDomain.LeaseParty
	for rows.Next() {
		p, sErr := scanLeaseParty(rows)
		if sErr != nil {
			return nil, sErr
		}
		parties = append(parties, p)
	}
	return parties, rows.Err()
}

func scanLeaseParty(rows pgx.Rows) (rentalDomain.LeaseParty, error) {
	var (
		idStr, tenantIDStr, leaseIDStr, renterIDStr, createdByStr string
		updatedByStr                                              sql.NullString
		role, leaveReason, signatureURL, notes                    string
		salutation, fullName, phone, email                        string
		responsibleShare                                          sql.NullInt32
		isActive, hasSigned                                       bool
		joinedAt, createdAt, updatedAt                            time.Time
		leftAt, signedAt                                          sql.NullTime
	)
	if err := rows.Scan(
		&idStr, &tenantIDStr, &leaseIDStr, &renterIDStr, &role,
		&responsibleShare, &isActive, &joinedAt, &leftAt, &leaveReason,
		&hasSigned, &signedAt, &signatureURL, &notes,
		&createdByStr, &updatedByStr, &createdAt, &updatedAt,
		&salutation, &fullName, &phone, &email,
	); err != nil {
		return rentalDomain.LeaseParty{}, err
	}
	p := rentalDomain.LeaseParty{
		Role:         rentalDomain.PartyRole(role),
		IsActive:     isActive,
		JoinedAt:     joinedAt,
		LeaveReason:  leaveReason,
		HasSigned:    hasSigned,
		SignatureURL: signatureURL,
		Notes:        notes,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
		Salutation:   salutation,
		FullName:     fullName,
		Phone:        phone,
		Email:        email,
	}
	var err error
	if p.ID, err = domain.ParseID(idStr); err != nil {
		return rentalDomain.LeaseParty{}, err
	}
	if p.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return rentalDomain.LeaseParty{}, err
	}
	if p.LeaseID, err = domain.ParseID(leaseIDStr); err != nil {
		return rentalDomain.LeaseParty{}, err
	}
	if renterIDStr != "" { // a named person party has no renter
		if p.RenterID, err = domain.ParseID(renterIDStr); err != nil {
			return rentalDomain.LeaseParty{}, err
		}
	}
	if p.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return rentalDomain.LeaseParty{}, err
	}
	if p.UpdatedBy, err = nullIDPtr(updatedByStr); err != nil {
		return rentalDomain.LeaseParty{}, err
	}
	if responsibleShare.Valid {
		v := int(responsibleShare.Int32)
		p.ResponsibleShare = &v
	}
	p.LeftAt = nullTimePtr(leftAt)
	p.SignedAt = nullTimePtr(signedAt)
	return p, nil
}

// ---- Interface methods ----

func (r *LeaseRepositoryImpl) Create(ctx context.Context, lease *rentalDomain.Lease) error {
	return database.InTenantTx(ctx, r.pilotPool, lease.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			// One active lease per unit (matches the GORM pre-insert check).
			if lease.Status == rentalDomain.LeaseStatusActive && lease.UnitID != nil {
				var n int64
				if err := tx.QueryRow(ctx,
					"SELECT COUNT(*) FROM rental.leases WHERE unit_id = $1 AND tenant_id = $2 AND status = $3 AND id != $4",
					lease.UnitID.String(), lease.TenantID.String(), string(rentalDomain.LeaseStatusActive), lease.ID.String()).Scan(&n); err != nil {
					return err
				}
				if n > 0 {
					return fmt.Errorf("cannot create active lease: unit already has an active lease")
				}
			}
			return r.CreateOnTx(ctx, tx, lease)
		})
}

func (r *LeaseRepositoryImpl) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.Lease, error) {
	return r.oneLeaseBaseWithParties(ctx, r.leaseTenant(ctx), id.String(), "id = $1", id.String())
}

func (r *LeaseRepositoryImpl) Update(ctx context.Context, lease *rentalDomain.Lease) error {
	return r.UpdateCtx(ctx, lease)
}

func (r *LeaseRepositoryImpl) UpdateLeaseParty(ctx context.Context, party *rentalDomain.LeaseParty) error {
	return database.InTenantTx(ctx, r.pilotPool, party.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx,
				`UPDATE rental.lease_parties
				 SET is_active = $3, left_at = $4, leave_reason = $5, updated_by = $6, updated_at = $7
				 WHERE id = $1 AND tenant_id = $2`,
				party.ID.String(), party.TenantID.String(), party.IsActive, party.LeftAt,
				party.LeaveReason, leaseIDPtr(party.UpdatedBy), party.UpdatedAt)
			return err
		})
}

func (r *LeaseRepositoryImpl) Delete(ctx context.Context, id domain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, r.leaseTenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			// Lease has no gorm.DeletedAt → GORM did a hard delete.
			if _, err := tx.Exec(ctx, "DELETE FROM rental.leases WHERE id = $1", id.String()); err != nil {
				return err
			}
			// C3: the lease's L3 override lives in config.entity_configs (entity-generic, no FK to
			// rental.leases), so deleting the lease would otherwise orphan it. Delete it in the same tx
			// (RLS-fenced to this tenant; app_user has DELETE on entity_configs). The append-only
			// entity_config_versions history is left as-is (no app_user DELETE grant, and a lease id is a
			// UUID that is never reused). Mirrors the clear_tenant_data.sh wipe for the single-lease path.
			if _, err := tx.Exec(ctx,
				"DELETE FROM config.entity_configs WHERE entity_type = 'lease' AND entity_id = $1", id.String()); err != nil {
				return err
			}
			return nil
		})
}

func (r *LeaseRepositoryImpl) FindByLeaseNumber(ctx context.Context, leaseNumber string, tenantID domain.ID) (*rentalDomain.Lease, error) {
	return r.oneLeaseBaseWithParties(ctx, tenantID.String(), leaseNumber,
		"UPPER(lease_number) = UPPER($1) AND tenant_id = $2", leaseNumber, tenantID.String())
}

func (r *LeaseRepositoryImpl) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.Lease, error) {
	return r.oneLeaseEnriched(ctx, tenantID.String(), id.String(),
		"rental.leases.id = $1 AND rental.leases.tenant_id = $2", id.String(), tenantID.String())
}

func (r *LeaseRepositoryImpl) FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return r.manyLeasesBase(ctx, tenantID.String(), "property_id = $1 AND tenant_id = $2", "ORDER BY created_at DESC", propertyID.String(), tenantID.String())
}

func (r *LeaseRepositoryImpl) FindByUnit(ctx context.Context, unitID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return r.manyLeasesBase(ctx, tenantID.String(), "unit_id = $1 AND tenant_id = $2", "ORDER BY created_at DESC", unitID.String(), tenantID.String())
}

func (r *LeaseRepositoryImpl) FindByTenant(ctx context.Context, tenantUserID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	// tenantUserID is legacy naming — it is the renter_id.
	return r.manyLeasesBase(ctx, tenantID.String(), "renter_id = $1 AND tenant_id = $2", "ORDER BY created_at DESC", tenantUserID.String(), tenantID.String())
}

func (r *LeaseRepositoryImpl) FindByLandlord(ctx context.Context, landlordID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	// landlord/owner lives on the property, so join property.properties.
	sqlText := "SELECT" + leaseBaseColumns + "," + leaseNullEnrichment +
		" FROM rental.leases JOIN property.properties ON rental.leases.property_id = property.properties.id" +
		" WHERE property.properties.owner_id = $1 AND rental.leases.tenant_id = $2 ORDER BY rental.leases.created_at DESC"
	var out []*rentalDomain.Lease
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, landlordID.String(), tenantID.String())
			if qErr != nil {
				return qErr
			}
			for rows.Next() {
				l, sErr := scanLeaseRow(rows)
				if sErr != nil {
					rows.Close()
					return sErr
				}
				out = append(out, l)
			}
			rows.Close()
			if rErr := rows.Err(); rErr != nil {
				return rErr
			}
			return r.hydrateLeaseOverridesFromStore(ctx, tx, out)
		})
	return out, err
}

func (r *LeaseRepositoryImpl) FindByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return r.manyLeasesBase(ctx, tenantID.String(), "status = $1 AND tenant_id = $2", "ORDER BY created_at DESC", string(status), tenantID.String())
}

func (r *LeaseRepositoryImpl) FindActiveLeases(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return r.manyLeasesBase(ctx, tenantID.String(), "status = $1 AND tenant_id = $2", "ORDER BY start_date DESC", string(rentalDomain.LeaseStatusActive), tenantID.String())
}

// needsAttentionWindowDays is the fixed cadence "needs attention" uses for its
// expiring-soon half of the predicate (status='active' expiring within N days
// OR status='draft'). Also what GET /leases/stats uses for expiring_soon, so
// the KPI, the needs_attention filter, and the expiring_in_days=60 filter are
// all the same predicate.
const needsAttentionWindowDays = 60

// leaseExpiryWindowUTC returns the [today, today+withinDays] bounds used by
// every "expiring soon" query (FindExpiringLeases, the expiring_in_days /
// needs_attention list filters, and GetLeaseStats' expiring_soon count) so
// they can never disagree. "Today" is truncated to UTC midnight so a lease
// ending today still matches regardless of the current time of day (end_date
// is a DATE column with no time component).
func leaseExpiryWindowUTC(withinDays int) (today, expiry time.Time) {
	now := time.Now().UTC()
	today = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	expiry = today.AddDate(0, 0, withinDays)
	return today, expiry
}

// FindExpiringLeases returns active leases whose end_date falls within the
// next withinDays days: end_date >= today AND end_date <= today+withinDays.
// The lower bound matters — without it, ALREADY-EXPIRED leases still marked
// 'active' (status transitions lag reality until something processes them)
// would also match, which is what made GET /leases/expiring occasionally
// return leases hundreds of days past their end_date.
func (r *LeaseRepositoryImpl) FindExpiringLeases(ctx context.Context, withinDays int, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	today, expiryDate := leaseExpiryWindowUTC(withinDays)
	return r.manyLeasesBase(ctx, tenantID.String(),
		"status = $1 AND end_date >= $2 AND end_date <= $3 AND tenant_id = $4",
		"ORDER BY end_date ASC",
		string(rentalDomain.LeaseStatusActive), today, expiryDate, tenantID.String())
}

func (r *LeaseRepositoryImpl) FindRenewableLeases(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	renewalThreshold := time.Now().AddDate(0, 2, 0)
	return r.manyLeasesBase(ctx, tenantID.String(), "status = $1 AND end_date <= $2 AND tenant_id = $3", "ORDER BY end_date ASC", string(rentalDomain.LeaseStatusActive), renewalThreshold, tenantID.String())
}

func (r *LeaseRepositoryImpl) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return r.manyLeasesBase(ctx, tenantID.String(),
		"tenant_id = $1 AND ((start_date BETWEEN $2 AND $3) OR (end_date BETWEEN $2 AND $3) OR (start_date <= $2 AND end_date >= $2))",
		"ORDER BY start_date DESC", tenantID.String(), startDate, endDate)
}

func (r *LeaseRepositoryImpl) FindStartingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return r.manyLeasesBase(ctx, tenantID.String(), "start_date BETWEEN $1 AND $2 AND tenant_id = $3", "ORDER BY start_date ASC", startDate, endDate, tenantID.String())
}

func (r *LeaseRepositoryImpl) FindEndingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return r.manyLeasesBase(ctx, tenantID.String(), "end_date BETWEEN $1 AND $2 AND tenant_id = $3", "ORDER BY end_date ASC", startDate, endDate, tenantID.String())
}

func (r *LeaseRepositoryImpl) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	return r.ListWithFilters(ctx, tenantID, nil, offset, limit)
}

func (r *LeaseRepositoryImpl) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	return r.countLeases(ctx, tenantID, "tenant_id = $1", tenantID.String())
}

func (r *LeaseRepositoryImpl) CountByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) (int64, error) {
	return r.countLeases(ctx, tenantID, "status = $1 AND tenant_id = $2", string(status), tenantID.String())
}

func (r *LeaseRepositoryImpl) countLeases(ctx context.Context, tenantID domain.ID, whereSuffix string, args ...interface{}) (int64, error) {
	var n int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT COUNT(*) FROM rental.leases WHERE "+whereSuffix, args...).Scan(&n)
		})
	return n, err
}

// GetLeaseStats returns tenant-wide lease KPI counts for GET /leases/stats, one
// aggregate query with FILTER clauses so all six counts (and the totals used
// elsewhere) are computed from a single consistent snapshot. expiring_soon uses
// leaseExpiryWindowUTC(needsAttentionWindowDays) — the exact same bounded
// [today, today+60d] window as the needs_attention and expiring_in_days=60 list
// filters, so this count always matches what those filters return.
func (r *LeaseRepositoryImpl) GetLeaseStats(ctx context.Context, tenantID domain.ID) (*rentalDomain.LeaseStats, error) {
	today, expiryDate := leaseExpiryWindowUTC(needsAttentionWindowDays)
	sqlText := `
		SELECT
			COUNT(*)                                                                             AS total,
			COUNT(*) FILTER (WHERE status = 'active')                                            AS active,
			COUNT(*) FILTER (WHERE status = 'draft')                                              AS draft,
			COUNT(*) FILTER (WHERE status = 'active' AND end_date >= $2 AND end_date <= $3)       AS expiring_soon,
			COUNT(*) FILTER (WHERE status = 'expired')                                            AS expired,
			COUNT(*) FILTER (WHERE status = 'terminated')                                         AS terminated,
			COALESCE(SUM((monthly_rent->>'amount')::bigint) FILTER (WHERE status = 'active'), 0)   AS total_monthly_rent
		FROM rental.leases
		WHERE tenant_id = $1
	`
	var stats rentalDomain.LeaseStats
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, sqlText, tenantID.String(), today, expiryDate).Scan(
				&stats.Total, &stats.Active, &stats.Draft, &stats.ExpiringSoon, &stats.Expired, &stats.Terminated, &stats.TotalMonthlyRent,
			)
		})
	if err != nil {
		return nil, fmt.Errorf("get lease stats (pgx): %w", err)
	}
	return &stats, nil
}

func (r *LeaseRepositoryImpl) FindActiveByRenterID(ctx context.Context, renterID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return r.manyLeasesBase(ctx, tenantID.String(),
		"renter_id = $1 AND tenant_id = $2 AND status = 'active' AND deleted_at IS NULL", "",
		renterID.String(), tenantID.String())
}

// sortableLeaseColumns whitelists Search sort columns (the GORM path interpolated
// criteria.SortBy raw); anything else falls back to created_at.
var sortableLeaseColumns = map[string]bool{
	"created_at": true, "updated_at": true, "start_date": true,
	"end_date": true, "status": true, "lease_number": true,
}

func (r *LeaseRepositoryImpl) Search(ctx context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	clauses := []string{"tenant_id = $1"}
	args := []interface{}{criteria.TenantID.String()}
	add := func(cond string, val interface{}) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf(cond, len(args)))
	}
	if criteria.PropertyID != nil {
		add("property_id = $%d", criteria.PropertyID.String())
	}
	if criteria.RenterID != nil {
		add("renter_id = $%d", criteria.RenterID.String())
	}
	if criteria.LandlordID != nil {
		add("landlord_id = $%d", criteria.LandlordID.String())
	}
	if criteria.Status != nil {
		add("status = $%d", string(*criteria.Status))
	}
	if criteria.StartDate != nil {
		add("start_date >= $%d", *criteria.StartDate)
	}
	if criteria.EndDate != nil {
		add("end_date <= $%d", *criteria.EndDate)
	}
	if criteria.MinRent != nil {
		add("CAST(monthly_rent->>'amount' AS BIGINT) >= $%d", *criteria.MinRent)
	}
	if criteria.MaxRent != nil {
		add("CAST(monthly_rent->>'amount' AS BIGINT) <= $%d", *criteria.MaxRent)
	}
	if criteria.Currency != "" {
		add("monthly_rent->>'currency' = $%d", criteria.Currency)
	}
	if criteria.CreatedAfter != nil {
		add("created_at >= $%d", *criteria.CreatedAfter)
	}
	if criteria.CreatedBefore != nil {
		add("created_at <= $%d", *criteria.CreatedBefore)
	}

	orderBy := "ORDER BY created_at DESC"
	if criteria.SortBy != "" && sortableLeaseColumns[criteria.SortBy] {
		dir := "DESC"
		if criteria.SortOrder == "asc" {
			dir = "ASC"
		}
		orderBy = "ORDER BY " + criteria.SortBy + " " + dir
	}

	sqlText := "SELECT" + leaseBaseColumns + "," + leaseNullEnrichment + " FROM rental.leases WHERE " + strings.Join(clauses, " AND ") + " " + orderBy
	if criteria.Limit > 0 {
		args = append(args, criteria.Limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if criteria.Offset > 0 {
		args = append(args, criteria.Offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	var out []*rentalDomain.Lease
	err := database.InTenantTx(ctx, r.pilotPool, criteria.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, args...)
			if qErr != nil {
				return qErr
			}
			for rows.Next() {
				l, sErr := scanLeaseRow(rows)
				if sErr != nil {
					rows.Close()
					return sErr
				}
				out = append(out, l)
			}
			rows.Close()
			if rErr := rows.Err(); rErr != nil {
				return rErr
			}
			return r.hydrateLeaseOverridesFromStore(ctx, tx, out)
		})
	return out, err
}

// CreateLeaseParty inserts a party of a lease: a renter or a named person.
func (r *LeaseRepositoryImpl) CreateLeaseParty(ctx context.Context, p *rentalDomain.LeaseParty) error {
	return database.InTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			params := rentaldb.InsertLeasePartyParams{
				ID: pgconv.IDToPgUUID(p.ID), TenantID: pgconv.IDToPgUUID(p.TenantID), LeaseID: pgconv.IDToPgUUID(p.LeaseID),
				Role: string(p.Role), IsActive: p.IsActive, JoinedAt: pgconv.PgTimestamptz(p.JoinedAt), CreatedBy: pgconv.IDToPgUUID(p.CreatedBy),
				Notes: pgconv.PgText(p.Notes), Salutation: pgconv.PgText(p.Salutation), FullName: pgconv.PgText(p.FullName),
				Phone: pgconv.PgText(p.Phone), Email: pgconv.PgText(p.Email),
			}
			if !p.RenterID.IsEmpty() {
				params.RenterID = pgconv.IDToPgUUID(p.RenterID)
			}
			if p.ResponsibleShare != nil {
				params.ResponsibleShare = pgtype.Int4{Int32: int32(*p.ResponsibleShare), Valid: true}
			}
			return rentalsqlc.NewQuerier(tx).InsertLeaseParty(ctx, params)
		})
}

// UpdateLeasePartyDetails replaces a party's role, share, notes and person fields (found=false when the
// party is not on the lease).
func (r *LeaseRepositoryImpl) UpdateLeasePartyDetails(ctx context.Context, p *rentalDomain.LeaseParty) (bool, error) {
	var found bool
	err := database.InTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			params := rentaldb.UpdateLeasePartyDetailsParams{
				TenantID: pgconv.IDToPgUUID(p.TenantID), LeaseID: pgconv.IDToPgUUID(p.LeaseID), ID: pgconv.IDToPgUUID(p.ID),
				Role: string(p.Role), UpdatedBy: pgconv.IDPtrToPgUUID(p.UpdatedBy), Notes: pgconv.PgText(p.Notes),
				Salutation: pgconv.PgText(p.Salutation), FullName: pgconv.PgText(p.FullName), Phone: pgconv.PgText(p.Phone), Email: pgconv.PgText(p.Email),
				HasSigned: p.HasSigned, SignatureUrl: pgconv.PgText(p.SignatureURL),
			}
			if p.SignedAt != nil {
				params.SignedAt = pgconv.PgTimestamptz(*p.SignedAt)
			}
			if p.ResponsibleShare != nil {
				params.ResponsibleShare = pgtype.Int4{Int32: int32(*p.ResponsibleShare), Valid: true}
			}
			n, err := rentalsqlc.NewQuerier(tx).UpdateLeasePartyDetails(ctx, params)
			found = n > 0
			return err
		})
	return found, err
}
