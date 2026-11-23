package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// renter_pgx_queries.go — completes the GORM-exit for RenterProfileRepositoryImpl.
// Single-row reads, multi-row lists, existence checks, delete, and the public
// invitation lookup, all on the RLS-fenced pilot pool. Reads reuse
// renterSelectColumns + scanRenterRow (which runs the AfterFind hook), and writes
// reuse CreateOnTx/UpdateOnTx (which run BeforeSave). Not-found on a single-row
// read returns a domain NotFoundError, matching the prior GORM First() behavior
// of returning a non-nil error (no rental consumer branches on the concrete
// error type).

// renterTenant resolves the tenant scope for methods that take no explicit
// tenantID — the GORM path relied on the ambient RLS context; the pgx path sets
// the tenant GUC via InTenantTx from the same ctx value.
func (r *RenterProfileRepositoryImpl) renterTenant(ctx context.Context) string {
	return database.TenantFromContext(ctx)
}

// oneRenter runs a single-row read scoped to tenant, returning a NotFoundError
// when no row matches.
func (r *RenterProfileRepositoryImpl) oneRenter(ctx context.Context, tenant, notFoundKey, whereSuffix string, args ...interface{}) (*rentalDomain.RenterProfile, error) {
	sqlText := "SELECT" + renterSelectColumns + " FROM rental.renters WHERE " + whereSuffix + " LIMIT 1"
	var out *rentalDomain.RenterProfile
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, args...)
			if qErr != nil {
				return qErr
			}
			defer rows.Close()
			if !rows.Next() {
				if rErr := rows.Err(); rErr != nil {
					return rErr
				}
				return domain.NewNotFoundError("Renter", notFoundKey)
			}
			rp, sErr := scanRenterRow(rows)
			if sErr != nil {
				return sErr
			}
			out = rp
			return rows.Err()
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// manyRenters runs a multi-row read scoped to tenant.
func (r *RenterProfileRepositoryImpl) manyRenters(ctx context.Context, tenant, whereSuffix string, args ...interface{}) ([]*rentalDomain.RenterProfile, error) {
	sqlText := "SELECT" + renterSelectColumns + " FROM rental.renters WHERE " + whereSuffix + " ORDER BY created_at DESC"
	var out []*rentalDomain.RenterProfile
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, args...)
			if qErr != nil {
				return qErr
			}
			defer rows.Close()
			for rows.Next() {
				rp, sErr := scanRenterRow(rows)
				if sErr != nil {
					return sErr
				}
				out = append(out, rp)
			}
			return rows.Err()
		})
	return out, err
}

// Create inserts a renter after enforcing tenant-scoped email/phone uniqueness,
// matching the GORM path's pre-insert duplicate checks.
func (r *RenterProfileRepositoryImpl) Create(ctx context.Context, profile *rentalDomain.RenterProfile) error {
	return database.InTenantTx(ctx, r.pilotPool, profile.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var n int64
			if err := tx.QueryRow(ctx,
				"SELECT COUNT(*) FROM rental.renters WHERE email = $1 AND tenant_id = $2 AND id != $3",
				profile.Email, profile.TenantID.String(), profile.ID.String()).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				return fmt.Errorf("duplicate email: a renter profile with email '%s' already exists", profile.Email)
			}
			if err := tx.QueryRow(ctx,
				"SELECT COUNT(*) FROM rental.renters WHERE phone = $1 AND tenant_id = $2 AND id != $3",
				profile.Phone, profile.TenantID.String(), profile.ID.String()).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				return fmt.Errorf("duplicate phone: a renter profile with phone '%s' already exists", profile.Phone)
			}
			return r.CreateOnTx(ctx, tx, profile)
		})
}

func (r *RenterProfileRepositoryImpl) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.RenterProfile, error) {
	return r.oneRenter(ctx, r.renterTenant(ctx), id.String(), "id = $1", id.String())
}

func (r *RenterProfileRepositoryImpl) Update(ctx context.Context, profile *rentalDomain.RenterProfile) error {
	return r.UpdateCtx(ctx, profile)
}

func (r *RenterProfileRepositoryImpl) Delete(ctx context.Context, id domain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, r.renterTenant(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "DELETE FROM rental.renters WHERE id = $1", id.String())
			return err
		})
}

func (r *RenterProfileRepositoryImpl) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	return r.oneRenter(ctx, tenantID.String(), id.String(), "id = $1 AND tenant_id = $2", id.String(), tenantID.String())
}

// GetByIDs batches GetByIDWithTenant over a set of renter IDs in one query —
// the N+1 fix for the renter-statements List() seam (RenterStatementSource),
// which otherwise issued one GetByIDWithTenant per active lease's renter.
func (r *RenterProfileRepositoryImpl) GetByIDs(ctx context.Context, tenantID domain.ID, ids []domain.ID) (map[string]*rentalDomain.RenterProfile, error) {
	out := make(map[string]*rentalDomain.RenterProfile, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	idStrs := make([]string, len(ids))
	for i, id := range ids {
		idStrs[i] = id.String()
	}
	renters, err := r.manyRenters(ctx, tenantID.String(), "id = ANY($1::uuid[]) AND tenant_id = $2", idStrs, tenantID.String())
	if err != nil {
		return nil, err
	}
	for _, rp := range renters {
		if rp != nil {
			out[rp.ID.String()] = rp
		}
	}
	return out, nil
}

func (r *RenterProfileRepositoryImpl) GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	return r.oneRenter(ctx, tenantID.String(), userID.String(), "user_id = $1 AND tenant_id = $2", userID.String(), tenantID.String())
}

func (r *RenterProfileRepositoryImpl) GetByRenterCode(ctx context.Context, renterCode string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	return r.oneRenter(ctx, tenantID.String(), renterCode, "UPPER(renter_code) = UPPER($1) AND tenant_id = $2", renterCode, tenantID.String())
}

func (r *RenterProfileRepositoryImpl) GetByEmail(ctx context.Context, email string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	return r.oneRenter(ctx, tenantID.String(), email, "LOWER(email) = LOWER($1) AND tenant_id = $2", email, tenantID.String())
}

func (r *RenterProfileRepositoryImpl) GetByPhone(ctx context.Context, phone string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	return r.oneRenter(ctx, tenantID.String(), phone, "phone = $1 AND tenant_id = $2", phone, tenantID.String())
}

func (r *RenterProfileRepositoryImpl) GetByInvitationToken(ctx context.Context, token string) (*rentalDomain.RenterProfile, error) {
	if token == "" {
		return nil, fmt.Errorf("invitation token is required")
	}
	return r.oneRenter(ctx, r.renterTenant(ctx), token, "invitation_token = $1 AND invitation_status = 'pending'", token)
}

func (r *RenterProfileRepositoryImpl) FindByVerificationStatus(ctx context.Context, status rentalDomain.VerificationStatus, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	return r.manyRenters(ctx, tenantID.String(), "verification_status = $1 AND tenant_id = $2", string(status), tenantID.String())
}

func (r *RenterProfileRepositoryImpl) FindPendingVerification(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	return r.FindByVerificationStatus(ctx, rentalDomain.VerificationStatusPending, tenantID)
}

func (r *RenterProfileRepositoryImpl) FindVerified(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	return r.FindByVerificationStatus(ctx, rentalDomain.VerificationStatusVerified, tenantID)
}

func (r *RenterProfileRepositoryImpl) FindByInvitationStatus(ctx context.Context, status string, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	return r.manyRenters(ctx, tenantID.String(), "invitation_status = $1 AND tenant_id = $2", status, tenantID.String())
}

func (r *RenterProfileRepositoryImpl) RenterCodeExists(ctx context.Context, tenantID domain.ID, renterCode string) (bool, error) {
	var n int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				"SELECT COUNT(*) FROM rental.renters WHERE UPPER(renter_code) = UPPER($1) AND tenant_id = $2",
				renterCode, tenantID.String()).Scan(&n)
		})
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *RenterProfileRepositoryImpl) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	var n int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT COUNT(*) FROM rental.renters WHERE tenant_id = $1", tenantID.String()).Scan(&n)
		})
	return n, err
}

func (r *RenterProfileRepositoryImpl) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RenterProfile, error) {
	sqlText := "SELECT" + renterSelectColumns + " FROM rental.renters WHERE tenant_id = $1 ORDER BY created_at DESC"
	args := []interface{}{tenantID.String()}
	if limit > 0 {
		args = append(args, limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if offset > 0 {
		args = append(args, offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	var out []*rentalDomain.RenterProfile
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, args...)
			if qErr != nil {
				return qErr
			}
			defer rows.Close()
			for rows.Next() {
				rp, sErr := scanRenterRow(rows)
				if sErr != nil {
					return sErr
				}
				out = append(out, rp)
			}
			return rows.Err()
		})
	return out, err
}

// sortableRenterColumns whitelists the columns the API may sort by; anything else
// falls back to created_at. The GORM path interpolated criteria.SortBy raw — this
// preserves the sortable set while removing the injection surface.
var sortableRenterColumns = map[string]bool{
	"created_at": true, "updated_at": true, "last_name": true,
	"first_name": true, "verification_status": true, "status": true, "renter_code": true,
}

// Search runs the dynamic renter search. Predicates mirror the GORM builder
// exactly (equality, LIKE, income/date ranges, free-text over name+email).
func (r *RenterProfileRepositoryImpl) Search(ctx context.Context, criteria rentalDomain.RenterSearchCriteria) ([]*rentalDomain.RenterProfile, error) {
	clauses := []string{"tenant_id = $1"}
	args := []interface{}{criteria.TenantID.String()}
	add := func(cond string, val interface{}) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf(cond, len(args)))
	}

	if criteria.VerificationStatus != nil {
		add("verification_status = $%d", string(*criteria.VerificationStatus))
	}
	if criteria.Email != nil {
		add("LOWER(email) LIKE LOWER($%d)", "%"+*criteria.Email+"%")
	}
	if criteria.Phone != nil {
		add("phone LIKE $%d", "%"+*criteria.Phone+"%")
	}
	if criteria.FirstName != nil {
		add("LOWER(first_name) LIKE LOWER($%d)", "%"+*criteria.FirstName+"%")
	}
	if criteria.LastName != nil {
		add("LOWER(last_name) LIKE LOWER($%d)", "%"+*criteria.LastName+"%")
	}
	if criteria.MinIncome != nil {
		add("monthly_income >= $%d", *criteria.MinIncome)
	}
	if criteria.MaxIncome != nil {
		add("monthly_income <= $%d", *criteria.MaxIncome)
	}
	if criteria.Currency != "" {
		add("monthly_income_currency = $%d", criteria.Currency)
	}
	if criteria.BackgroundCheckStatus != nil {
		add("background_check_status = $%d", *criteria.BackgroundCheckStatus)
	}
	if criteria.CreatedAfter != nil {
		add("created_at >= $%d", *criteria.CreatedAfter)
	}
	if criteria.CreatedBefore != nil {
		add("created_at <= $%d", *criteria.CreatedBefore)
	}
	if criteria.VerifiedAfter != nil {
		add("verified_at >= $%d", *criteria.VerifiedAfter)
	}
	if criteria.VerifiedBefore != nil {
		add("verified_at <= $%d", *criteria.VerifiedBefore)
	}
	if criteria.SearchText != nil && *criteria.SearchText != "" {
		term := "%" + strings.ToLower(*criteria.SearchText) + "%"
		args = append(args, term)
		i := len(args)
		clauses = append(clauses, fmt.Sprintf("(LOWER(first_name) LIKE $%d OR LOWER(last_name) LIKE $%d OR LOWER(email) LIKE $%d)", i, i, i))
	}

	orderBy := "created_at DESC"
	if criteria.SortBy != "" && sortableRenterColumns[criteria.SortBy] {
		if criteria.SortOrder == "asc" {
			orderBy = criteria.SortBy + " ASC"
		} else {
			orderBy = criteria.SortBy + " DESC"
		}
	}

	sqlText := "SELECT" + renterSelectColumns + " FROM rental.renters WHERE " + strings.Join(clauses, " AND ") + " ORDER BY " + orderBy
	if criteria.Limit > 0 {
		args = append(args, criteria.Limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if criteria.Offset > 0 {
		args = append(args, criteria.Offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	var out []*rentalDomain.RenterProfile
	err := database.InTenantTx(ctx, r.pilotPool, criteria.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, args...)
			if qErr != nil {
				return qErr
			}
			defer rows.Close()
			for rows.Next() {
				rp, sErr := scanRenterRow(rows)
				if sErr != nil {
					return sErr
				}
				out = append(out, rp)
			}
			return rows.Err()
		})
	return out, err
}

// LookupInvitationTenant uses a SECURITY DEFINER DB function to find the
// tenant_id for an invitation token without RLS context. Public invitation
// endpoints use the returned tenant_id to set RLS context before full queries,
// so this runs on the pool without a tenant scope (the function is the fence).
func (r *RenterProfileRepositoryImpl) LookupInvitationTenant(ctx context.Context, token string) (tenantID domain.ID, renterID domain.ID, err error) {
	if token == "" {
		return domain.ID{}, domain.ID{}, fmt.Errorf("invitation token is required")
	}
	var tenantStr, renterStr string
	conn, acqErr := r.pilotPool.Acquire(ctx)
	if acqErr != nil {
		return domain.ID{}, domain.ID{}, fmt.Errorf("invitation token lookup failed: %w", acqErr)
	}
	defer conn.Release()
	row := conn.QueryRow(ctx,
		"SELECT tenant_id::text, renter_id::text FROM rental.lookup_invitation_tenant($1)", token)
	if scanErr := row.Scan(&tenantStr, &renterStr); scanErr != nil {
		if scanErr == pgx.ErrNoRows {
			return domain.ID{}, domain.ID{}, fmt.Errorf("invalid invitation token")
		}
		return domain.ID{}, domain.ID{}, fmt.Errorf("invitation token lookup failed: %w", scanErr)
	}
	if tenantStr == "" {
		return domain.ID{}, domain.ID{}, fmt.Errorf("invalid invitation token")
	}
	if tenantID, err = domain.ParseID(tenantStr); err != nil {
		return domain.ID{}, domain.ID{}, fmt.Errorf("invalid tenant ID: %w", err)
	}
	if renterID, err = domain.ParseID(renterStr); err != nil {
		return domain.ID{}, domain.ID{}, fmt.Errorf("invalid renter ID: %w", err)
	}
	return tenantID, renterID, nil
}
