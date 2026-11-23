package interfaces

import "context"

// ResetTable identifies a single PostgreSQL table by schema and name for the
// tenant-data purge. It is a driver-agnostic value the application layer builds
// from its ordered wipe-set list and hands to the infrastructure resetter, so
// the service never touches a database driver.
type ResetTable struct {
	Schema string
	Table  string
	// KeepWhere, when set, is a SQL condition on the table's own columns for rows
	// to keep (e.g. "scope = 'tenant'"). A fixed string from the wipe-set list,
	// never user input.
	KeepWhere string
}

// TenantResetter purges all rows belonging to a tenant across the supplied
// tables (children-before-parents order) inside a single tenant-scoped
// transaction, returning the per-"schema.table" deleted row counts. The
// implementation owns the RLS context (SET LOCAL ROLE + tenant GUC) and the
// per-table SAVEPOINT isolation; the application service only supplies the
// ordered table list.
type TenantResetter interface {
	ResetTenantData(ctx context.Context, tenantID string, tables []ResetTable) (map[string]int64, error)

	// DeleteTenantUsers removes the identity.users rows for a tenant so
	// their emails can be reused after a tenant is deactivated. It enlists in the
	// caller's ambient transaction (via ctx) so it commits atomically with the
	// tenant soft-delete and event publish. Returns the number of rows deleted.
	DeleteTenantUsers(ctx context.Context, tenantID string) (int64, error)
}
