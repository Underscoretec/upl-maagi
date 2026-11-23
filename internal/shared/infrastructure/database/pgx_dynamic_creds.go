package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/config"
)

// pgx_dynamic_creds.go — Vault dynamic-credential refresh for dedicated pgx pools.
//
// The lib/pq + GORM app pool already refreshes rotated Vault credentials via
// dynamicDSNConnector (see postgres.go): its driver.Connector resolves the current
// username/password from the provider on every new connection. The dedicated pgx
// pools (the sqlc pilot pool and jobs.NewRiverPool) had no equivalent — they parsed
// the startup DSN once and reused that credential forever, so once the Vault lease
// expired every NEW connection failed SASL auth in a tight retry loop (River's
// `producer: Error fetching jobs`) until the process was restarted (prod incident
// 2026-09-27). This helper gives the pgx pools the same per-connection refresh.

// dynamicCredMaxConnLifetime bounds how long a pooled connection lives so it is
// recycled — and re-authenticates with the current credential — well before the
// ~1h Vault dynamic-credential TTL. Mirrors the 30m ConnMaxLifetime the GORM app
// pool uses in NewAppPostgresConnection.
const (
	dynamicCredMaxConnLifetime       = 30 * time.Minute
	dynamicCredMaxConnLifetimeJitter = 5 * time.Minute
)

// ApplyDynamicDBCredentials wires per-connection Vault credential refresh onto a
// pgxpool.Config. When provider is non-nil it:
//   - sets BeforeConnect to resolve the CURRENT Vault username/password for every
//     new physical connection (chaining to any BeforeConnect already set), and
//   - bounds MaxConnLifetime (+ jitter) so live connections cycle and re-auth with
//     fresh credentials before the lease expires.
//
// It is a no-op when cfg or provider is nil (static credentials / dev), so callers
// can pass config.GetDynamicDBProvider() unconditionally.
func ApplyDynamicDBCredentials(cfg *pgxpool.Config, provider *config.DynamicDBCredentialProvider) {
	if cfg == nil || provider == nil {
		return
	}
	applyDynamicCreds(cfg, func() (user, pass string) {
		creds := provider.GetCredentials()
		return creds.Username, creds.Password
	})
}

// applyDynamicCreds is the provider-agnostic core (unit-testable without Vault):
// getCreds returns the CURRENT (username, password) for each new connection.
func applyDynamicCreds(cfg *pgxpool.Config, getCreds func() (user, pass string)) {
	prev := cfg.BeforeConnect
	cfg.BeforeConnect = func(ctx context.Context, cc *pgx.ConnConfig) error {
		if prev != nil {
			if err := prev(ctx, cc); err != nil {
				return err
			}
		}
		user, pass := getCreds()
		if user != "" {
			cc.User = user
		}
		if pass != "" {
			cc.Password = pass
		}
		return nil
	}

	// Only tighten the lifetime; never loosen an already-shorter one a caller set.
	if cfg.MaxConnLifetime == 0 || cfg.MaxConnLifetime > dynamicCredMaxConnLifetime {
		cfg.MaxConnLifetime = dynamicCredMaxConnLifetime
	}
	cfg.MaxConnLifetimeJitter = dynamicCredMaxConnLifetimeJitter
}
