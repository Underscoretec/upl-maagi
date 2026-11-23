package domain

// agencyAdminRoles are the roles with full agency administration, by slug and by
// display name (callers see either, depending on the auth chain). The agency
// owner is the agency's gatekeeper and holds every right the agency
// administrator has.
//
// This is the single definition: the AgencyAdminOnly middleware, the
// authorization service and the frontend (src/utils/agencyAdmin.ts) all use the
// same set.
var agencyAdminRoles = map[string]struct{}{
	"agency_admin":         {},
	"Agency Administrator": {},
	"Agency Admin":         {},
	"agency_owner":         {},
	"Agency Owner":         {},
}

// IsAgencyAdminRole reports whether a role (slug or display name) carries full
// agency administration rights.
func IsAgencyAdminRole(role string) bool {
	_, ok := agencyAdminRoles[role]
	return ok
}
