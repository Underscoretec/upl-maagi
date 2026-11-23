package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// RenterLanguageReader resolves the preferred_language of the user linked to a
// renter, tenant-scoped via RLS. It lets the (driver-free) RenterAccountService
// pick an i18n language for settlement/refund descriptions without a GORM handle
// — replacing the raw `s.db.Raw(...)` cross-schema reads that previously coupled
// the service to *gorm.DB. It reads through database.InTenantTx (mirroring
// PropertyOwnerReader), and returns "" whenever the lookup can't resolve a
// language so callers fall back via i18n.ResolveLanguage — exactly as the prior
// GORM reads did (they Scanned into a string that stayed "" on any miss/error).
type RenterLanguageReader struct {
	pilotPool *pgxpool.Pool
}

// NewRenterLanguageReader builds a RenterLanguageReader over the RLS-fenced pool.
func NewRenterLanguageReader(pool *pgxpool.Pool) *RenterLanguageReader {
	return &RenterLanguageReader{pilotPool: pool}
}

// LanguageForRenter looks up the preferred_language of the user linked to a
// renter profile (rental.renters → identity.users). Returns "" if the
// lookup finds no linked user; a genuine query error is returned to the caller
// (which treats it as "no language" and falls back).
func (r *RenterLanguageReader) LanguageForRenter(ctx context.Context, renterID, tenantID sharedDomain.ID) (string, error) {
	var lang string
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx, `
				SELECT COALESCE(u.preferred_language, '')
				FROM rental.renters r
				JOIN identity.users u ON u.id = r.user_id
				WHERE r.id = $1
				  AND r.user_id IS NOT NULL
				LIMIT 1`, idToPgUUID(renterID))
			if scanErr := row.Scan(&lang); scanErr != nil {
				if errors.Is(scanErr, pgx.ErrNoRows) {
					return nil
				}
				return scanErr
			}
			return nil
		})
	return lang, err
}

// LanguageForAccount looks up the preferred_language via a renter account ID
// (financial.renter_accounts → rental.renters → identity.users). Returns
// "" if the lookup finds no linked user; a genuine query error is returned.
func (r *RenterLanguageReader) LanguageForAccount(ctx context.Context, accountID, tenantID sharedDomain.ID) (string, error) {
	var lang string
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx, `
				SELECT COALESCE(u.preferred_language, '')
				FROM financial.renter_accounts ra
				JOIN rental.renters r ON r.id = ra.renter_id
				JOIN identity.users u ON u.id = r.user_id
				WHERE ra.id = $1
				  AND r.user_id IS NOT NULL
				LIMIT 1`, idToPgUUID(accountID))
			if scanErr := row.Scan(&lang); scanErr != nil {
				if errors.Is(scanErr, pgx.ErrNoRows) {
					return nil
				}
				return scanErr
			}
			return nil
		})
	return lang, err
}
