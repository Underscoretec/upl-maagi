package database

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func baseCfg(t *testing.T) *pgxpool.Config {
	t.Helper()
	// A minimal valid DSN so ParseConfig succeeds; no connection is made.
	cfg, err := pgxpool.ParseConfig("postgres://boot:bootpw@localhost:5432/db?sslmode=disable")
	if err != nil {
		t.Fatalf("parse base dsn: %v", err)
	}
	return cfg
}

// applyDynamicCreds must install a BeforeConnect that overrides user/password with
// the CURRENT values from getCreds, and bound the connection lifetime so
// connections recycle before the Vault lease expires.
func TestApplyDynamicCreds_RefreshesPerConnection(t *testing.T) {
	cfg := baseCfg(t)

	user, pass := "v-approle-1", "pw-1"
	applyDynamicCreds(cfg, func() (string, string) { return user, pass })

	if cfg.MaxConnLifetime != dynamicCredMaxConnLifetime {
		t.Errorf("MaxConnLifetime = %s, want %s", cfg.MaxConnLifetime, dynamicCredMaxConnLifetime)
	}
	if cfg.MaxConnLifetimeJitter != dynamicCredMaxConnLifetimeJitter {
		t.Errorf("MaxConnLifetimeJitter = %s, want %s", cfg.MaxConnLifetimeJitter, dynamicCredMaxConnLifetimeJitter)
	}
	if cfg.BeforeConnect == nil {
		t.Fatal("BeforeConnect was not set")
	}

	cc := cfg.ConnConfig.Copy()
	if err := cfg.BeforeConnect(context.Background(), cc); err != nil {
		t.Fatalf("BeforeConnect: %v", err)
	}
	if cc.User != "v-approle-1" || cc.Password != "pw-1" {
		t.Errorf("first connect used %s/%s, want v-approle-1/pw-1", cc.User, cc.Password)
	}

	// A rotation: the next new connection must pick up the fresh credential.
	user, pass = "v-approle-2", "pw-2"
	cc2 := cfg.ConnConfig.Copy()
	if err := cfg.BeforeConnect(context.Background(), cc2); err != nil {
		t.Fatalf("BeforeConnect after rotation: %v", err)
	}
	if cc2.User != "v-approle-2" || cc2.Password != "pw-2" {
		t.Errorf("after rotation used %s/%s, want v-approle-2/pw-2", cc2.User, cc2.Password)
	}
}

// An existing BeforeConnect must still run (and its error must short-circuit).
func TestApplyDynamicCreds_ChainsPreviousBeforeConnect(t *testing.T) {
	cfg := baseCfg(t)
	prevCalled := false
	cfg.BeforeConnect = func(ctx context.Context, cc *pgx.ConnConfig) error {
		prevCalled = true
		return nil
	}
	applyDynamicCreds(cfg, func() (string, string) { return "u", "p" })

	cc := cfg.ConnConfig.Copy()
	if err := cfg.BeforeConnect(context.Background(), cc); err != nil {
		t.Fatalf("BeforeConnect: %v", err)
	}
	if !prevCalled {
		t.Error("previous BeforeConnect was not chained")
	}
	if cc.User != "u" {
		t.Errorf("credential override did not run after chained hook: user=%s", cc.User)
	}
}

// applyDynamicCreds must not loosen a shorter lifetime a caller already set.
func TestApplyDynamicCreds_DoesNotLoosenShorterLifetime(t *testing.T) {
	cfg := baseCfg(t)
	cfg.MaxConnLifetime = 5 * time.Minute
	applyDynamicCreds(cfg, func() (string, string) { return "u", "p" })
	if cfg.MaxConnLifetime != 5*time.Minute {
		t.Errorf("MaxConnLifetime = %s, want it kept at 5m", cfg.MaxConnLifetime)
	}
}

// ApplyDynamicDBCredentials must be a no-op with a nil provider (static creds/dev):
// no BeforeConnect, no lifetime change.
func TestApplyDynamicDBCredentials_NilProviderIsNoOp(t *testing.T) {
	cfg := baseCfg(t)
	origLifetime := cfg.MaxConnLifetime // pgxpool.ParseConfig sets a default (1h)
	ApplyDynamicDBCredentials(cfg, nil)
	if cfg.BeforeConnect != nil {
		t.Error("BeforeConnect should be nil for a nil provider")
	}
	if cfg.MaxConnLifetime != origLifetime {
		t.Errorf("MaxConnLifetime should be untouched (%s), got %s", origLifetime, cfg.MaxConnLifetime)
	}
}
