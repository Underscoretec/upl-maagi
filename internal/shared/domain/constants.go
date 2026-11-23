package domain

// SystemTenantID is the well-known tenant ID for system-level entities.
// System templates, roles, and users belong to this tenant.
const SystemTenantID = "00000000-0000-0000-0000-000000000001"

// SystemUserID is the well-known user ID for system-level operations — the actor
// stamped on records created by background/system processes (e.g. the owner-statement
// schedule provisioner, payment/receipt system postings, the import pending-drain loop).
//
// It is INTENTIONALLY DISTINCT from SystemTenantID. Historically both constants held
// the same value (the system tenant's UUID), so SystemUserID pointed at a row that does
// not exist in identity.users — any FK-constrained `created_by = SystemUserID`
// insert then failed 23503 (first seen in messaging.tenant_schedules). A dedicated,
// non-login system user is seeded at this id in the system tenant (see migration
// seed_system_user). The user belongs to SystemTenantID.
const SystemUserID = "00000000-0000-0000-0000-0000000000f1"
