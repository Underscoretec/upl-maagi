package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/query"
)

// lease_pgx_reader.go — pgx read path for the enriched lease list, replacing the
// GORM ListWithFilters/CountWithFilters when the RLS-fenced pilot pool is wired
// (GORM-exit). It reads through database.InTenantTx so it enlists in a caller's
// ambient unit-of-work when present, else opens its own tenant-scoped tx (setting
// the RLS tenant GUC). When pilotPool is nil the GORM path in lease_repository.go
// still runs, so this is additive and safe.
//
// Filter construction is a deliberate hybrid: the generic, single-column
// predicates (status, property_id) and the free-text search are built by the
// shared query framework (query.BuildWhere / query.OrderBySQL); the two
// lease-party-aware predicates (renter_id, renter_code — each an OR over an
// EXISTS on rental.lease_parties) are the resource-specific escape hatch the
// framework intentionally does not model. See
// docs/proposals/api-simplification/generic-query-filtering.md §8.

// leaseSearchExprs are the SQL expressions searched for the free-text `q`. They
// are trusted, developer-authored identifiers/expressions (never user input) and
// are interpolated verbatim by query.BuildWhere. Mirrors the GORM search set.
var leaseSearchExprs = []string{
	"rental.leases.lease_number",
	"p.title",
	"p.property_code",
	"TRIM(BOTH ' ' FROM CASE WHEN r.renter_type NOT IN ('individual', 'individual_enterprise') THEN COALESCE(r.company_name, '') ELSE COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '') END)",
	"r.email",
}

// leaseBaseColumns is the rental.leases-only projection (order matters —
// scanLeaseRow scans positionally). uuid columns are cast to ::text so they scan
// into strings regardless of the pgx uuid codec.
const leaseBaseColumns = `
	rental.leases.id::text, rental.leases.tenant_id::text, rental.leases.lease_number,
	rental.leases.property_id::text, rental.leases.engagement_id::text,
	rental.leases.unit_id::text, rental.leases.renter_id::text,
	rental.leases.monthly_rent, rental.leases.security_deposit,
	rental.leases.start_date, rental.leases.end_date, rental.leases.signed_at,
	rental.leases.move_in_date, rental.leases.move_out_date,
	rental.leases.terms, rental.leases.metadata, rental.leases.credit_balance,
	rental.leases.import_grandfathered_at, rental.leases.lease_type, rental.leases.status::text,
	rental.leases.billing_mode, rental.leases.first_payment_composition_choice, rental.leases.billing_anchor_date,
	rental.leases.contract_url, rental.leases.send_portal_invite, rental.leases.special_conditions, rental.leases.termination_date,
	rental.leases.created_by::text, rental.leases.updated_by::text, rental.leases.created_at, rental.leases.updated_at,
	rental.leases.deposit_custody, rental.leases.withholding_from, rental.leases.withholding_to`

// leaseEnrichedColumns is the property/unit/renter projection appended for the
// join-enriched reads (List, GetByIDWithTenant).
const leaseEnrichedColumns = `
	p.title AS property_name, p.property_code, u.unit_number,
	TRIM(BOTH ' ' FROM CASE WHEN r.renter_type NOT IN ('individual', 'individual_enterprise') THEN COALESCE(r.company_name, '') ELSE COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '') END) AS renter_name,
	r.renter_code, r.email AS renter_email, r.phone AS renter_phone,
	CASE WHEN COALESCE(r.renter_type::text,'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(r.salutation,'') END AS renter_salutation`

// leaseNullEnrichment fills the 8 enrichment slots with NULL for the base-only
// reads (FindByProperty/Status/…) so scanLeaseRow reads them back as nil —
// matching the GORM base queries that never selected the joined columns.
const leaseNullEnrichment = `
	NULL::text, NULL::text, NULL::text, NULL::text, NULL::text, NULL::text, NULL::text, NULL::text`

// leaseSelectColumns is the full enriched projection (base + joins).
const leaseSelectColumns = leaseBaseColumns + "," + leaseEnrichedColumns

// leaseFromClause is shared by the list and count queries so their WHERE (which
// references p./u./r. aliases) resolves identically.
const leaseFromClause = `
	FROM rental.leases
	LEFT JOIN property.properties p ON rental.leases.property_id = p.id
	LEFT JOIN property.units u ON rental.leases.unit_id = u.id
	LEFT JOIN rental.renters r ON rental.leases.renter_id = r.id`

func leasePgUUID(id domain.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}
}

// buildLeaseWhere assembles the WHERE fragment (without the leading WHERE) and
// its ordered args. tenant scoping is always $1; generic predicates follow via
// query.BuildWhere; the lease-party predicates are appended bespoke.
func buildLeaseWhere(tenantID domain.ID, filters *rentalDomain.LeaseListFilters) (string, []interface{}) {
	clauses := []string{"rental.leases.tenant_id = $1"}
	args := []interface{}{leasePgUUID(tenantID)}

	var lq query.ListQuery
	if filters != nil {
		if filters.Status != nil && *filters.Status != "" {
			// Cast the enum column to text so a plain text param compares safely.
			lq.Filters = append(lq.Filters, query.Filter{Column: "rental.leases.status::text", Op: query.OpEq, Value: *filters.Status})
		}
		if filters.PropertyID != nil {
			lq.Filters = append(lq.Filters, query.Filter{Column: "rental.leases.property_id", Op: query.OpEq, Value: leasePgUUID(*filters.PropertyID)})
		}
		if filters.EngagementID != nil {
			lq.Filters = append(lq.Filters, query.Filter{Column: "rental.leases.engagement_id", Op: query.OpEq, Value: leasePgUUID(*filters.EngagementID)})
		}
		if filters.Search != nil && *filters.Search != "" {
			lq.Search = *filters.Search
			lq.SearchColumns = leaseSearchExprs
		}
	}

	genericWhere, genericArgs, nextArg := lq.BuildWhere(2)
	if genericWhere != "" {
		clauses = append(clauses, genericWhere)
		args = append(args, genericArgs...)
	}

	// Resource-specific: date-bounded "expiring soon" predicates. Not
	// expressible via the generic single-column comparator (each needs two
	// bound params plus, for needs_attention, an OR against a second status),
	// so built by hand — but both reuse leaseExpiryWindowUTC (lease_pgx_queries.go)
	// so this filter, FindExpiringLeases, and GetLeaseStats' expiring_soon count
	// always agree on what "expiring soon" means.
	if filters != nil {
		if filters.ExpiringInDays != nil {
			today, expiry := leaseExpiryWindowUTC(*filters.ExpiringInDays)
			clauses = append(clauses, fmt.Sprintf(
				"(rental.leases.status = 'active' AND rental.leases.end_date >= $%d AND rental.leases.end_date <= $%d)",
				nextArg, nextArg+1))
			args = append(args, today, expiry)
			nextArg += 2
		}
		if filters.NeedsAttention != nil && *filters.NeedsAttention {
			today, expiry := leaseExpiryWindowUTC(needsAttentionWindowDays)
			clauses = append(clauses, fmt.Sprintf(
				`((rental.leases.status = 'active' AND rental.leases.end_date >= $%d AND rental.leases.end_date <= $%d)
				  OR rental.leases.status = 'draft')`,
				nextArg, nextArg+1))
			args = append(args, today, expiry)
			nextArg += 2
		}
	}

	// Resource-specific: renter filters include leases where the renter is a
	// party, not only the primary renter (matches the GORM query exactly). The
	// placeholder is referenced twice but bound once.
	if filters != nil {
		if filters.RenterID != nil {
			clauses = append(clauses, fmt.Sprintf(
				`(rental.leases.renter_id = $%d OR EXISTS (
					SELECT 1 FROM rental.lease_parties lp
					WHERE lp.lease_id = rental.leases.id AND lp.renter_id = $%d AND lp.is_active = true))`,
				nextArg, nextArg))
			args = append(args, leasePgUUID(*filters.RenterID))
			nextArg++
		}
		if filters.RenterCode != nil && *filters.RenterCode != "" {
			clauses = append(clauses, fmt.Sprintf(
				`(UPPER(r.renter_code) = UPPER($%d) OR EXISTS (
					SELECT 1 FROM rental.lease_parties lp
					JOIN rental.renters rp ON lp.renter_id = rp.id
					WHERE lp.lease_id = rental.leases.id AND lp.is_active = true
					  AND UPPER(rp.renter_code) = UPPER($%d)))`,
				nextArg, nextArg))
			args = append(args, *filters.RenterCode)
			nextArg++
		}
	}

	return strings.Join(clauses, " AND "), args
}

// leaseSortColumn maps a LeaseListFilters.SortBy token to a DB expression,
// mirroring the GORM ListWithFilters switch (both camelCase and snake_case).
func leaseSortColumn(sortBy string) string {
	switch sortBy {
	case "leaseNumber", "lease_number":
		return "rental.leases.lease_number"
	case "startDate", "start_date":
		return "rental.leases.start_date"
	case "endDate", "end_date":
		return "rental.leases.end_date"
	case "rentAmount", "rent_amount":
		return "CAST(rental.leases.monthly_rent->>'amount' AS BIGINT)"
	case "status":
		return "rental.leases.status"
	case "propertyName", "property_name":
		return "p.title"
	case "renterName", "renter_name":
		return "renter_name"
	default:
		return "rental.leases.created_at"
	}
}

// leaseOrderBy renders the ORDER BY (including the keyword) via query.OrderBySQL,
// defaulting to created_at DESC.
func leaseOrderBy(filters *rentalDomain.LeaseListFilters) string {
	lq := query.ListQuery{DefaultSort: "rental.leases.created_at DESC"}
	if filters != nil && filters.SortBy != "" {
		dir := "DESC"
		if filters.SortOrder == "asc" {
			dir = "ASC"
		}
		lq.Sorts = append(lq.Sorts, query.Sort{Column: leaseSortColumn(filters.SortBy), Dir: dir})
	}
	return lq.OrderBySQL()
}

// listWithFiltersPgx is the pgx implementation of ListWithFilters.
func (r *LeaseRepositoryImpl) listWithFiltersPgx(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	where, args := buildLeaseWhere(tenantID, filters)
	sqlText := "SELECT" + leaseSelectColumns + leaseFromClause + " WHERE " + where + " " + leaseOrderBy(filters)
	if limit > 0 {
		args = append(args, limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if offset > 0 {
		args = append(args, offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	var leases []*rentalDomain.Lease
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, args...)
			if qErr != nil {
				return fmt.Errorf("list leases (pgx): %w", qErr)
			}
			for rows.Next() {
				l, sErr := scanLeaseRow(rows)
				if sErr != nil {
					rows.Close()
					return fmt.Errorf("scan lease (pgx): %w", sErr)
				}
				leases = append(leases, l)
			}
			rows.Close()
			if rErr := rows.Err(); rErr != nil {
				return rErr
			}
			return r.hydrateLeaseOverridesFromStore(ctx, tx, leases)
		})
	if err != nil {
		return nil, err
	}
	return leases, nil
}

// countWithFiltersPgx is the pgx implementation of CountWithFilters.
func (r *LeaseRepositoryImpl) countWithFiltersPgx(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	where, args := buildLeaseWhere(tenantID, filters)
	sqlText := "SELECT COUNT(*)" + leaseFromClause + " WHERE " + where

	var count int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, sqlText, args...).Scan(&count)
		})
	if err != nil {
		return 0, fmt.Errorf("count leases (pgx): %w", err)
	}
	return count, nil
}

// scanLeaseRow scans one enriched lease row into a domain aggregate. Column order
// must match leaseSelectColumns exactly.
func scanLeaseRow(rows pgx.Rows) (*rentalDomain.Lease, error) {
	var (
		idStr, tenantIDStr, propertyIDStr       string
		createdByStr, updatedByStr              string
		leaseNumber                             string
		engagementIDStr, unitIDStr, renterIDStr sql.NullString
		monthlyRent, securityDeposit            []byte
		termsRaw, metadataRaw, creditBalanceRaw []byte
		leaseType, status                       string
		billingMode, firstPaymentChoice         string
		signedAt, moveIn, moveOut               sql.NullTime
		grandfatheredAt, billingAnchor          sql.NullTime
		terminationDate                         sql.NullTime
		contractURL, specialConditions          sql.NullString
		depositCustody                          sql.NullString
		withholdingFrom, withholdingTo          sql.NullTime
		sendPortalInvite                        bool
		propertyName, propertyCode, unitNum     sql.NullString
		renterName, renterCode                  sql.NullString
		renterEmail, renterPhone                sql.NullString
		renterSalutation                        sql.NullString
	)

	l := &rentalDomain.Lease{}
	if err := rows.Scan(
		&idStr, &tenantIDStr, &leaseNumber,
		&propertyIDStr, &engagementIDStr, &unitIDStr, &renterIDStr,
		&monthlyRent, &securityDeposit,
		&l.StartDate, &l.EndDate, &signedAt,
		&moveIn, &moveOut,
		&termsRaw, &metadataRaw, &creditBalanceRaw,
		&grandfatheredAt, &leaseType, &status,
		&billingMode, &firstPaymentChoice, &billingAnchor,
		&contractURL, &sendPortalInvite, &specialConditions, &terminationDate,
		&createdByStr, &updatedByStr, &l.CreatedAt, &l.UpdatedAt,
		&depositCustody, &withholdingFrom, &withholdingTo,
		&propertyName, &propertyCode, &unitNum,
		&renterName, &renterCode, &renterEmail, &renterPhone, &renterSalutation,
	); err != nil {
		return nil, err
	}

	var err error
	if l.ID, err = domain.ParseID(idStr); err != nil {
		return nil, err
	}
	if l.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return nil, err
	}
	if l.PropertyID, err = domain.ParseID(propertyIDStr); err != nil {
		return nil, err
	}
	if l.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return nil, err
	}
	if l.UpdatedBy, err = domain.ParseID(updatedByStr); err != nil {
		return nil, err
	}
	if l.EngagementID, err = nullIDPtr(engagementIDStr); err != nil {
		return nil, err
	}
	if l.UnitID, err = nullIDPtr(unitIDStr); err != nil {
		return nil, err
	}
	if l.RenterID, err = nullIDPtr(renterIDStr); err != nil {
		return nil, err
	}

	l.LeaseNumber = leaseNumber
	l.LeaseType = leaseType
	l.Status = rentalDomain.LeaseStatus(status)
	l.BillingMode = rentalDomain.BillingMode(billingMode)
	l.FirstPaymentCompositionChoice = firstPaymentChoice
	l.SendPortalInvite = sendPortalInvite
	if withholdingFrom.Valid {
		l.RentWithholding = &rentalDomain.RentWithholding{From: withholdingFrom.Time}
		if withholdingTo.Valid {
			to := withholdingTo.Time
			l.RentWithholding.To = &to
		}
	}
	if depositCustody.Valid && depositCustody.String != "" {
		l.DepositCustody = rentalDomain.DepositCustody(depositCustody.String)
	} else {
		l.DepositCustody = rentalDomain.DepositHeldByAgency
	}

	if err = json.Unmarshal(monthlyRent, &l.MonthlyRent); err != nil {
		return nil, fmt.Errorf("unmarshal monthly_rent: %w", err)
	}
	if err = json.Unmarshal(securityDeposit, &l.SecurityDeposit); err != nil {
		return nil, fmt.Errorf("unmarshal security_deposit: %w", err)
	}
	if err = json.Unmarshal(termsRaw, &l.LeaseTerms); err != nil {
		return nil, fmt.Errorf("unmarshal terms: %w", err)
	}
	if len(metadataRaw) > 0 {
		if err = json.Unmarshal(metadataRaw, &l.RentalConditions); err != nil {
			return nil, fmt.Errorf("unmarshal metadata: %w", err)
		}
	}
	// CFG.C3.5: rental.leases.settings is dropped — a lease's L3 override now comes solely from the
	// config.entity_configs store, hydrated by hydrateLeaseOverridesFromStore. l.Settings starts nil here.
	if len(creditBalanceRaw) > 0 {
		var cb rentalDomain.LeaseCredit
		if err = json.Unmarshal(creditBalanceRaw, &cb); err != nil {
			return nil, fmt.Errorf("unmarshal credit_balance: %w", err)
		}
		l.CreditBalance = &cb
	}

	l.SignedDate = nullTimePtr(signedAt)
	l.MoveInDate = nullTimePtr(moveIn)
	l.MoveOutDate = nullTimePtr(moveOut)
	l.ImportGrandfatheredAt = nullTimePtr(grandfatheredAt)
	l.BillingAnchorDate = nullTimePtr(billingAnchor)
	l.TerminationDate = nullTimePtr(terminationDate)
	l.ContractURL = nullStrPtr(contractURL)
	l.TerminationReason = nullStrPtr(specialConditions)

	l.PropertyName = nullStrPtr(propertyName)
	l.PropertyCode = nullStrPtr(propertyCode)
	l.UnitNumber = nullStrPtr(unitNum)
	l.RenterName = nullStrPtr(renterName)
	l.RenterCode = nullStrPtr(renterCode)
	l.RenterEmail = nullStrPtr(renterEmail)
	l.RenterPhone = nullStrPtr(renterPhone)
	l.RenterSalutation = nullStrPtr(renterSalutation)

	// Replicate the GORM AfterFind hook (computes TotalMonthlyCharges).
	total := l.CalculateTotalMonthlyCharges()
	l.TotalMonthlyCharges = &total

	return l, nil
}

func nullIDPtr(ns sql.NullString) (*domain.ID, error) {
	if !ns.Valid || ns.String == "" {
		return nil, nil
	}
	id, err := domain.ParseID(ns.String)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func nullTimePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time
	return &t
}

func nullStrPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	s := ns.String
	return &s
}
