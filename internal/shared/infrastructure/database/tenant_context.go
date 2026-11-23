package database

import (
	"context"
	"database/sql"
)

// tenantContextKey is the context key for the tenant ID used by RLS policies.
type tenantContextKey struct{}

// userRoleContextKey is the context key for the user role used by RLS policies.
type userRoleContextKey struct{}

// userIDContextKey is the context key for the acting user's id. Optional — set by
// write handlers that want the repo layer to attribute a change (e.g. the
// settings-versioning changed_by). Not used for RLS.
type userIDContextKey struct{}

// ContextWithUserID returns a new context carrying the acting user's id (string
// form of domain.ID / uuid). Empty id is a no-op-friendly value — readers treat
// "" as "no attribution".
func ContextWithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDContextKey{}, userID)
}

// UserIDFromContext retrieves the acting user's id, or "" when none was set.
func UserIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(userIDContextKey{}).(string)
	return v
}

// changeReasonContextKey is the context key for a human-facing change reason,
// recorded on the settings version. Optional — set by write handlers (e.g. the
// generic PATCH /config write carries the caller's {reason}).
type changeReasonContextKey struct{}

// ContextWithChangeReason returns a new context carrying a change reason.
func ContextWithChangeReason(ctx context.Context, reason string) context.Context {
	return context.WithValue(ctx, changeReasonContextKey{}, reason)
}

// ChangeReasonFromContext retrieves the change reason, or "" when none was set.
func ChangeReasonFromContext(ctx context.Context) string {
	v, _ := ctx.Value(changeReasonContextKey{}).(string)
	return v
}

// rlsConnKey is the context key for the per-request transaction connection.
// This is the raw *sql.Tx that has SET LOCAL for tenant context.
type rlsConnKey struct{}

// ContextWithTenant returns a new context with the tenant ID set.
func ContextWithTenant(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantContextKey{}, tenantID)
}

// ContextWithUserRole returns a new context with the user role set.
func ContextWithUserRole(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, userRoleContextKey{}, role)
}

// TenantFromContext retrieves the tenant ID from the context.
func TenantFromContext(ctx context.Context) string {
	v, _ := ctx.Value(tenantContextKey{}).(string)
	return v
}

// UserRoleFromContext retrieves the user role from the context.
func UserRoleFromContext(ctx context.Context) string {
	v, _ := ctx.Value(userRoleContextKey{}).(string)
	return v
}

// ContextWithRLSConn stores a raw RLS transaction (*sql.Tx) in the context.
// The SQLRLSAggregationRunner opens such a tx (SET LOCAL ROLE + tenant GUCs) and
// stores it here so the reporting aggregators can run raw database/sql queries
// inside the tenant-scoped transaction.
func ContextWithRLSConn(ctx context.Context, conn *sql.Tx) context.Context {
	return context.WithValue(ctx, rlsConnKey{}, conn)
}

// RLSConnFromContext retrieves the per-request transaction connection.
func RLSConnFromContext(ctx context.Context) *sql.Tx {
	v, _ := ctx.Value(rlsConnKey{}).(*sql.Tx)
	return v
}

// executionRole is the PostgreSQL NOLOGIN role assumed via SET LOCAL ROLE in the
// pgx RLS contexts (RunInTenantTx / RunInSystemTx) and the reporting RLS runner.
// Set via SetExecutionRole().
var executionRole string

// SetExecutionRole configures the PostgreSQL execution role for the RLS contexts.
// If empty, SET LOCAL ROLE is skipped (backward compatible).
func SetExecutionRole(role string) {
	executionRole = role
}

// GetExecutionRole returns the currently configured PostgreSQL execution role.
// An empty string means SET LOCAL ROLE is skipped (backward compatible).
func GetExecutionRole() string {
	return executionRole
}
