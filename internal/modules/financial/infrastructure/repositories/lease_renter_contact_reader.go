package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// LeaseRenterContactReader resolves a lease's renter for payment links
// (services.LeaseRenterContactReader): rental.leases → rental.renters →
// identity.users (language), plus the property and unit for the message.
// Read under the tenant's RLS scope.
type LeaseRenterContactReader struct {
	pool *pgxpool.Pool
}

// NewLeaseRenterContactReader binds the reader to the pilot pool.
func NewLeaseRenterContactReader(pool *pgxpool.Pool) *LeaseRenterContactReader {
	return &LeaseRenterContactReader{pool: pool}
}

// LeaseRenterContact returns nil (no error) when the lease or its renter is unknown.
func (r *LeaseRenterContactReader) LeaseRenterContact(ctx context.Context, tenantID, leaseID sharedDomain.ID) (*services.LeaseRenterContact, error) {
	var out *services.LeaseRenterContact
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var c services.LeaseRenterContact
			var renterID pgtype.UUID
			var property, unit string
			var propertyID pgtype.UUID
			err := tx.QueryRow(ctx, `
				SELECT r.id, COALESCE(r.first_name, ''), COALESCE(r.last_name, ''),
				       COALESCE(r.salutation, ''),
				       CASE WHEN COALESCE(r.renter_type, 'individual') IN ('individual', 'individual_enterprise') THEN '' ELSE COALESCE(r.company_name, '') END,
				       COALESCE(r.contact_person_name, ''), COALESCE(r.email, ''),
				       COALESCE(r.phone, ''), COALESCE(NULLIF(u.preferred_language, ''), 'fr'),
				       COALESCE(p.title, ''), COALESCE(un.unit_number, ''),
				       l.property_id, COALESCE(NULLIF(l.currency, ''), 'XOF')
				FROM rental.leases l
				JOIN rental.renters r ON r.id = l.renter_id
				LEFT JOIN identity.users u ON u.id = r.user_id
				LEFT JOIN property.properties p ON p.id = l.property_id
				LEFT JOIN property.units un ON un.id = l.unit_id
				WHERE l.id = $1`, idToPgUUID(leaseID)).
				Scan(&renterID, &c.FirstName, &c.LastName, &c.Salutation, &c.CompanyName, &c.ContactPerson, &c.Email, &c.Phone, &c.Language, &property, &unit, &propertyID, &c.Currency)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			c.LeaseID = leaseID
			c.RenterID = pgUUIDToID(renterID)
			c.PropertyID = pgUUIDToIDPtr(propertyID)
			c.PropertyLabel = strings.TrimSpace(strings.Join(nonEmpty(property, unit), " · "))
			out = &c
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("lease renter contact (pgx): %w", err)
	}
	return out, nil
}

func nonEmpty(vals ...string) []string {
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			out = append(out, strings.TrimSpace(v))
		}
	}
	return out
}
