package services

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// titledOwner names an owner as documents and messages do: a person with their title ("Mme Affoué Kouamé") when the
// agency shows titles, a company by its name alone (the queries send no title for a company).
func titledOwner(ctx context.Context, tenantID sharedDomain.ID, name, salutation, lang string) string {
	return sharedDomain.PartyDisplayName(name, sharedDomain.TitleIfShown(ctx, tenantID, salutation), "", lang, false)
}
