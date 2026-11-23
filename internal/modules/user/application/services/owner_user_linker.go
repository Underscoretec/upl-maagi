package services

import (
	"context"

	"maagi/internal/shared/domain"
)

// OwnerUserLinker backfills the owner.owners.user_id FK when a new tenant
// membership is created for an email that already has an owner record in the
// target tenant. This closes the auto-link gap where the owner record predates
// the user's portal access (typical flow: agency adds owner as a contact,
// later invites them to the portal — the invitation creates a membership but
// doesn't update the existing owner row).
type OwnerUserLinker interface {
	LinkUserByEmail(ctx context.Context, tenantID, userID domain.ID, email string) error
}
