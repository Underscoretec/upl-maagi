package infrastructure

import (
	"context"
	"database/sql"
	"fmt"
	"sort"

	"github.com/lib/pq"

	"maagi/internal/shared/domain"
)

// repairLocalizationSQL gives each agency with a country the country's
// language, currency and time zone where its own are empty. It also replaces
// Africa/Dakar outside Senegal: every agency used to get that time zone at
// creation, whatever its country. The platform-administrator role lets it past
// the agencies' row security.
const repairLocalizationSQL = `
WITH v AS (
    SELECT * FROM unnest($1::text[], $2::text[], $3::text[], $4::text[]) AS v(code, lang, cur, tz)
), fix AS (
    SELECT o.id,
           coalesce(o.localization->>'primary_language', '') = '' AND v.lang <> '' AS fix_lang,
           coalesce(o.localization->>'currency', '') = '' AND v.cur <> '' AS fix_cur,
           (coalesce(o.localization->>'timezone', '') = ''
             OR (o.localization->>'timezone' = 'Africa/Dakar' AND o.country <> 'SN')) AND v.tz <> '' AS fix_tz,
           v.lang, v.cur, v.tz
    FROM tenant.organizations o
    JOIN v ON v.code = o.country
    WHERE o.deleted_at IS NULL
)
UPDATE tenant.organizations o
SET localization = coalesce(o.localization, '{}'::jsonb) || jsonb_strip_nulls(jsonb_build_object(
        'primary_language', CASE WHEN fix.fix_lang THEN fix.lang END,
        'currency',         CASE WHEN fix.fix_cur  THEN fix.cur  END,
        'timezone',         CASE WHEN fix.fix_tz   THEN fix.tz   END))
FROM fix
WHERE o.id = fix.id AND (fix.fix_lang OR fix.fix_cur OR fix.fix_tz)`

// RepairLocalizationFromCountry fills agencies' missing localization from their
// country (see repairLocalizationSQL) and returns how many it changed. It is
// idempotent and runs at startup, so agencies created before the country filled
// their localization pick it up.
func RepairLocalizationFromCountry(ctx context.Context, db *sql.DB) (int64, error) {
	all := domain.CountryLocalizations()
	codes := make([]string, 0, len(all))
	for c := range all {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	langs, curs, tzs := make([]string, len(codes)), make([]string, len(codes)), make([]string, len(codes))
	for i, c := range codes {
		langs[i], curs[i], tzs[i] = all[c].Language, all[c].Currency, all[c].Timezone
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "SELECT set_config('app.current_user_role', 'Platform Administrator', true)"); err != nil {
		return 0, fmt.Errorf("set role: %w", err)
	}
	res, err := tx.ExecContext(ctx, repairLocalizationSQL, pq.Array(codes), pq.Array(langs), pq.Array(curs), pq.Array(tzs))
	if err != nil {
		return 0, fmt.Errorf("update agencies: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return n, nil
}
