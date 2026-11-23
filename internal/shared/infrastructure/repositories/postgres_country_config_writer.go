package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// postgres_country_config_writer.go — the L1 (country) write path over config.country_profiles +
// config.country_profile_versions (CFG.6-country). GLOBAL reference data (no RLS) — binds to RunInSystemTx.
//
// L1 config is a JSONB of top-level sub-trees (defaults/workflows/ui_schemas/tax) read per-composite, not a
// flat canonical-key map, and its version table snapshots the WHOLE profile row (not a single blob) — so
// this store is bespoke (whole-row append/list/rollback, the legacy regulatory template's shape) rather than
// the generic AppendVersion helper (which serves the single-blob L0/L2/L3 tables). Writes target a country's
// OWN row (scope_level='country'); region rows are not edited here.

// PostgresCountryConfigStore is the L1 country-config writer over the pilot pool.
type PostgresCountryConfigStore struct {
	pool *pgxpool.Pool
}

// NewPostgresCountryConfigStore constructs the L1 writer over the pilot pool.
func NewPostgresCountryConfigStore(pool *pgxpool.Pool) *PostgresCountryConfigStore {
	return &PostgresCountryConfigStore{pool: pool}
}

// countryRow is the mutable state of a country's own profile row (for read-modify-write + snapshotting).
type countryRow struct {
	id          [16]byte
	scopeLevel  string
	region      string
	countryCode *string
	countries   []string
	currency    *string
	legalSystem *string
	language    *string
	config      []byte
	version     int
}

// lockCountryRow selects a country's OWN row FOR UPDATE (serializes concurrent writers). ErrNotFound when the
// code has no country-scoped row (region-only coverage is not editable here).
func lockCountryRow(ctx context.Context, tx pgx.Tx, countryCode string) (countryRow, error) {
	var r countryRow
	var id pgtype.UUID
	err := tx.QueryRow(ctx,
		`SELECT id, scope_level, region, country_code, countries, currency, legal_system, language, config, version
		   FROM config.country_profiles
		  WHERE scope_level = 'country' AND country_code = $1
		  FOR UPDATE`, countryCode).
		Scan(&id, &r.scopeLevel, &r.region, &r.countryCode, &r.countries, &r.currency, &r.legalSystem, &r.language, &r.config, &r.version)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, fmt.Errorf("%w: no country-scoped profile row for %s", domain.ErrNotFound, countryCode)
	}
	if err != nil {
		return r, fmt.Errorf("country config: lock row for %s: %w", countryCode, err)
	}
	r.id = id.Bytes
	return r, nil
}

// maxCountryVersion returns the highest recorded version for a profile (0 when none recorded yet).
func maxCountryVersion(ctx context.Context, tx pgx.Tx, profileID [16]byte) (int, error) {
	var maxV int
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE(MAX(version), 0) FROM config.country_profile_versions WHERE profile_id = $1`,
		pgtype.UUID{Bytes: profileID, Valid: true}).Scan(&maxV); err != nil {
		return 0, fmt.Errorf("country config: max version: %w", err)
	}
	return maxV, nil
}

// insertCountryVersion appends an immutable whole-row snapshot version.
func insertCountryVersion(ctx context.Context, tx pgx.Tx, r countryRow, version int, config []byte, changedBy *domain.ID, reason, changeKind string, rolledBackFrom *int) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO config.country_profile_versions
		   (profile_id, scope_level, region, country_code, countries, version,
		    currency, legal_system, language, config, changed_by, reason, change_kind, rolled_back_from)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::jsonb,$11,$12,$13,$14)`,
		pgtype.UUID{Bytes: r.id, Valid: true}, r.scopeLevel, r.region, r.countryCode, r.countries, version,
		r.currency, r.legalSystem, r.language, string(config), idPtrToPgUUID(changedBy), pgTextNullable(reason), changeKind, rolledBackFrom)
	if err != nil {
		return fmt.Errorf("country config: insert version %d: %w", version, err)
	}
	return nil
}

// GetCountryProfileRaw returns a country's OWN profile row verbatim (raw config + jurisdictional columns +
// current version) — the editable surface the control-plane country editor binds to. GLOBAL reference data
// (RunInSystemTx). ErrNotFound when the code has no country-scoped row.
func (s *PostgresCountryConfigStore) GetCountryProfileRaw(ctx context.Context, countryCode string) (customizations.RawCountryProfile, error) {
	var out customizations.RawCountryProfile
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		var cc, currency, legal, lang pgtype.Text
		var cfg []byte
		var region string
		var version int
		scanErr := tx.QueryRow(ctx,
			`SELECT region, country_code, currency, legal_system, language, config, version
			   FROM config.country_profiles
			  WHERE scope_level = 'country' AND country_code = $1`, countryCode).
			Scan(&region, &cc, &currency, &legal, &lang, &cfg, &version)
		if errors.Is(scanErr, pgx.ErrNoRows) {
			return fmt.Errorf("%w: no country-scoped profile row for %s", domain.ErrNotFound, countryCode)
		}
		if scanErr != nil {
			return fmt.Errorf("country config: read raw row for %s: %w", countryCode, scanErr)
		}
		out = customizations.RawCountryProfile{
			CountryCode: cc.String, Region: region, Currency: currency.String,
			LegalSystem: legal.String, Language: lang.String, Version: version,
			Config: json.RawMessage(cfg),
		}
		return nil
	})
	if err != nil {
		return customizations.RawCountryProfile{}, err
	}
	return out, nil
}

// UpdateCountrySection sets (or clears, when value is nil or JSON null) one top-level config section for a
// country's own row, bumps the version, and appends a whole-row snapshot. On the first edit (no recorded
// versions yet) it first snapshots the current pre-edit state as a baseline version, so a later rollback can
// return to the seeded original. Returns the new version. Caller must validate `section` is editable.
func (s *PostgresCountryConfigStore) UpdateCountrySection(ctx context.Context, countryCode, section string, value json.RawMessage, actor *domain.ID, reason string) (int, error) {
	if s == nil || s.pool == nil {
		return 0, fmt.Errorf("country config store: nil pool")
	}
	if countryCode == "" {
		return 0, fmt.Errorf("country config: empty country code")
	}
	if !customizations.CountryEditableSection(section) {
		return 0, fmt.Errorf("country config: section %q is not editable", section)
	}

	var newVersion int
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		r, e := lockCountryRow(ctx, tx, countryCode)
		if e != nil {
			return e
		}
		maxV, e := maxCountryVersion(ctx, tx, r.id)
		if e != nil {
			return e
		}
		// Seed the history with the current (pre-edit) state so rollback can return to the seeded original.
		if maxV == 0 {
			if e := insertCountryVersion(ctx, tx, r, 1, r.config, actor, "baseline (first edit)", "set", nil); e != nil {
				return e
			}
			maxV = 1
		}

		cfg := map[string]json.RawMessage{}
		if len(r.config) > 0 {
			if e := json.Unmarshal(r.config, &cfg); e != nil {
				return fmt.Errorf("country config: decode config for %s: %w", countryCode, e)
			}
		}
		if len(value) == 0 || string(value) == "null" {
			delete(cfg, section)
		} else {
			cfg[section] = value
		}
		encoded, me := json.Marshal(cfg)
		if me != nil {
			return fmt.Errorf("country config: encode config: %w", me)
		}

		newVersion = maxV + 1
		if _, e := tx.Exec(ctx,
			`UPDATE config.country_profiles
			    SET config = $2::jsonb, version = $3, updated_by = $4, updated_at = now()
			  WHERE id = $1`,
			pgtype.UUID{Bytes: r.id, Valid: true}, string(encoded), newVersion, idPtrToPgUUID(actor)); e != nil {
			return fmt.Errorf("country config: update row for %s: %w", countryCode, e)
		}
		return insertCountryVersion(ctx, tx, r, newVersion, encoded, actor, reason, "set", nil)
	})
	if err != nil {
		return 0, err
	}
	return newVersion, nil
}

// ListCountryConfigVersions returns a country's whole-row version history, newest first. Empty when the
// country has a row but no edits yet. ErrNotFound when no country-scoped row exists.
func (s *PostgresCountryConfigStore) ListCountryConfigVersions(ctx context.Context, countryCode string) ([]customizations.CountryConfigVersion, error) {
	if s == nil || s.pool == nil {
		return nil, fmt.Errorf("country config store: nil pool")
	}
	if countryCode == "" {
		return nil, fmt.Errorf("country config: empty country code")
	}
	var out []customizations.CountryConfigVersion
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		var id pgtype.UUID
		switch e := tx.QueryRow(ctx,
			`SELECT id FROM config.country_profiles WHERE scope_level = 'country' AND country_code = $1`, countryCode).Scan(&id); {
		case errors.Is(e, pgx.ErrNoRows):
			return fmt.Errorf("%w: no country-scoped profile row for %s", domain.ErrNotFound, countryCode)
		case e != nil:
			return fmt.Errorf("country config: lookup %s: %w", countryCode, e)
		}
		rows, e := tx.Query(ctx,
			`SELECT version, config, currency, legal_system, language, countries, changed_by, reason, change_kind, rolled_back_from, created_at
			   FROM config.country_profile_versions
			  WHERE profile_id = $1
			  ORDER BY version DESC`, id)
		if e != nil {
			return fmt.Errorf("country config: list versions for %s: %w", countryCode, e)
		}
		defer rows.Close()
		for rows.Next() {
			var (
				v         customizations.CountryConfigVersion
				config    []byte
				changedBy pgtype.UUID
				reason    *string
			)
			if se := rows.Scan(&v.Version, &config, &v.Currency, &v.LegalSystem, &v.Language, &v.Countries,
				&changedBy, &reason, &v.ChangeKind, &v.RolledBackFrom, &v.CreatedAt); se != nil {
				return fmt.Errorf("country config: scan version for %s: %w", countryCode, se)
			}
			v.Config = config
			v.ChangedBy = pgUUIDToIDPtr(changedBy)
			if reason != nil {
				v.Reason = *reason
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// RollbackCountryConfig restores a country's profile to the whole-row snapshot stored at toVersion: it
// overwrites the live row (config + jurisdictional columns) and appends a NEW 'rollback' version with
// rolled_back_from set (history is never mutated). Returns the new version; ErrConfigVersionNotFound when
// toVersion doesn't exist; ErrNotFound when no country-scoped row exists.
func (s *PostgresCountryConfigStore) RollbackCountryConfig(ctx context.Context, countryCode string, toVersion int, actor *domain.ID, reason string) (int, error) {
	if s == nil || s.pool == nil {
		return 0, fmt.Errorf("country config store: nil pool")
	}
	if countryCode == "" {
		return 0, fmt.Errorf("country config: empty country code")
	}
	var newVersion int
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		r, e := lockCountryRow(ctx, tx, countryCode)
		if e != nil {
			return e
		}
		// Read the target version's whole-row snapshot.
		target := countryRow{id: r.id, scopeLevel: r.scopeLevel, region: r.region}
		switch se := tx.QueryRow(ctx,
			`SELECT scope_level, region, country_code, countries, currency, legal_system, language, config
			   FROM config.country_profile_versions
			  WHERE profile_id = $1 AND version = $2`,
			pgtype.UUID{Bytes: r.id, Valid: true}, toVersion).
			Scan(&target.scopeLevel, &target.region, &target.countryCode, &target.countries,
				&target.currency, &target.legalSystem, &target.language, &target.config); {
		case errors.Is(se, pgx.ErrNoRows):
			return ErrConfigVersionNotFound
		case se != nil:
			return fmt.Errorf("country config: read version %d for %s: %w", toVersion, countryCode, se)
		}

		maxV, e := maxCountryVersion(ctx, tx, r.id)
		if e != nil {
			return e
		}
		newVersion = maxV + 1
		if _, e := tx.Exec(ctx,
			`UPDATE config.country_profiles
			    SET config = $2::jsonb, currency = $3, legal_system = $4, language = $5, countries = $6,
			        version = $7, updated_by = $8, updated_at = now()
			  WHERE id = $1`,
			pgtype.UUID{Bytes: r.id, Valid: true}, string(target.config), target.currency, target.legalSystem,
			target.language, target.countries, newVersion, idPtrToPgUUID(actor)); e != nil {
			return fmt.Errorf("country config: rollback update for %s: %w", countryCode, e)
		}
		rb := toVersion
		return insertCountryVersion(ctx, tx, target, newVersion, target.config, actor, reason, "rollback", &rb)
	})
	if err != nil {
		return 0, err
	}
	return newVersion, nil
}
