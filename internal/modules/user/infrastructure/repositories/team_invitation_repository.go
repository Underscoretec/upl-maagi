package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	usersqlc "maagi/internal/modules/user/infrastructure/sqlc"
	userdb "maagi/internal/modules/user/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PostgresTeamInvitationRepository is the sqlc-on-pgx implementation.
// identity.team_invitations is FORCE row-level security; tenant-scoped
// methods run inside runInTenantTx via usersqlc.NewQuerier(tx).
// LookupInvitationTenant uses the identity.lookup_invitation_tenant
// SECURITY DEFINER function (public invitation endpoint — no tenant context yet),
// run in a system tx with raw pgx (sqlc cannot type its RETURNS TABLE(...) shape).
// NOTE the team_invitations time columns are `timestamp WITHOUT time zone`.
type PostgresTeamInvitationRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresTeamInvitationRepository creates a sqlc-on-pgx team invitation repository.
func NewPostgresTeamInvitationRepository(pool *pgxpool.Pool) *PostgresTeamInvitationRepository {
	return &PostgresTeamInvitationRepository{pool: pool}
}

func invitationRowToDomain(row userdb.IdentityTeamInvitation) (*userDomain.TeamInvitation, error) {
	inv := &userDomain.TeamInvitation{
		Email:      row.Email,
		Role:       row.Role,
		InvitedBy:  pgUUIDToID(row.InvitedBy),
		Token:      row.Token,
		Status:     userDomain.InvitationStatus(row.Status),
		ExpiresAt:  timeFromTimestamp(row.ExpiresAt),
		AcceptedAt: timePtrFromTimestamp(row.AcceptedAt),
		RevokedAt:  timePtrFromTimestamp(row.RevokedAt),
		RevokedBy:  pgUUIDToIDPtr(row.RevokedBy),
		Locale:     pgTextVal(row.Locale),
	}
	inv.ID = pgUUIDToID(row.ID)
	inv.TenantID = pgUUIDToID(row.TenantID)
	inv.CreatedAt = timeFromTimestamp(row.CreatedAt)
	inv.UpdatedAt = timeFromTimestamp(row.UpdatedAt)
	inv.CreatedBy = pgUUIDToID(row.CreatedBy)
	inv.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if err := unmarshalJSON(row.Metadata, &inv.Metadata); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	return inv, nil
}

func rowsToInvitations(rows []userdb.IdentityTeamInvitation) ([]*userDomain.TeamInvitation, error) {
	out := make([]*userDomain.TeamInvitation, 0, len(rows))
	for i := range rows {
		inv, err := invitationRowToDomain(rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, nil
}

func (r *PostgresTeamInvitationRepository) Create(ctx context.Context, invitation *userDomain.TeamInvitation) error {
	if invitation.TenantID.IsEmpty() {
		return domain.NewValidationError("tenant_id", "tenant ID is required")
	}
	createdAt := invitation.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := invitation.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	metadata, err := marshalJSON(invitation.Metadata)
	if err != nil {
		return fmt.Errorf("metadata: %w", err)
	}
	locale := invitation.Locale
	if locale == "" {
		locale = "en"
	}
	params := userdb.CreateTeamInvitationParams{
		ID:         idToPgUUID(invitation.ID),
		TenantID:   idToPgUUID(invitation.TenantID),
		Email:      invitation.Email,
		Role:       invitation.Role,
		InvitedBy:  idToPgUUID(invitation.InvitedBy),
		Token:      invitation.Token,
		Status:     string(invitation.Status),
		ExpiresAt:  pgTimestamp(invitation.ExpiresAt),
		AcceptedAt: pgTimestampPtr(invitation.AcceptedAt),
		RevokedAt:  pgTimestampPtr(invitation.RevokedAt),
		RevokedBy:  idPtrToPgUUID(invitation.RevokedBy),
		CreatedAt:  pgTimestamp(createdAt),
		UpdatedAt:  pgTimestamp(updatedAt),
		CreatedBy:  idToPgUUID(invitation.CreatedBy),
		UpdatedBy:  idOrNull(invitation.UpdatedBy),
		Metadata:   metadata,
		Locale:     pgText(locale),
	}
	return runInTenantTx(ctx, r.pool, invitation.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).CreateTeamInvitation(ctx, params)
	})
}

func (r *PostgresTeamInvitationRepository) FindByID(ctx context.Context, id, tenantID domain.ID) (*userDomain.TeamInvitation, error) {
	var out *userDomain.TeamInvitation
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetTeamInvitationByID(ctx, userdb.GetTeamInvitationByIDParams{
			ID:       idToPgUUID(id),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			out, e = invitationRowToDomain(rows[0])
		}
		return e
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, domain.NewNotFoundError("team_invitation", "team invitation not found")
	}
	return out, nil
}

// LookupInvitationTenant uses the lookup_invitation_tenant SECURITY DEFINER
// function (public endpoint, no RLS context) — run in a system tx. sqlc cannot
// type the function's RETURNS TABLE(...) shape, so this reads with raw pgx.
func (r *PostgresTeamInvitationRepository) LookupInvitationTenant(ctx context.Context, token string) (tenantID domain.ID, invitationID domain.ID, err error) {
	if token == "" {
		return domain.ID{}, domain.ID{}, domain.NewValidationError("token", "token is required")
	}
	var tID, iID pgtype.UUID
	found := false
	err = database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		row := tx.QueryRow(ctx, "SELECT tenant_id, invitation_id FROM identity.lookup_invitation_tenant($1)", token)
		e := row.Scan(&tID, &iID)
		if e == pgx.ErrNoRows {
			return nil
		}
		if e != nil {
			return e
		}
		found = true
		return nil
	})
	if err != nil {
		return domain.ID{}, domain.ID{}, err
	}
	if !found || !tID.Valid {
		return domain.ID{}, domain.ID{}, domain.NewNotFoundError("team_invitation", "invitation token not found")
	}
	return pgUUIDToID(tID), pgUUIDToID(iID), nil
}

func (r *PostgresTeamInvitationRepository) FindByToken(ctx context.Context, token string) (*userDomain.TeamInvitation, error) {
	var out *userDomain.TeamInvitation
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).FindTeamInvitationByToken(ctx, token)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			out, e = invitationRowToDomain(rows[0])
		}
		return e
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, domain.NewNotFoundError("team_invitation", "team invitation not found")
	}
	return out, nil
}

func (r *PostgresTeamInvitationRepository) FindByEmailAndTenant(ctx context.Context, email domain.Email, tenantID domain.ID) ([]*userDomain.TeamInvitation, error) {
	var out []*userDomain.TeamInvitation
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).FindTeamInvitationsByEmailAndTenant(ctx, userdb.FindTeamInvitationsByEmailAndTenantParams{
			Email:    email,
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToInvitations(rows)
		return e
	})
	return out, err
}

func (r *PostgresTeamInvitationRepository) List(ctx context.Context, tenantID domain.ID, filters services.InvitationFilters) ([]*userDomain.TeamInvitation, error) {
	params := userdb.ListTeamInvitationsParams{TenantID: idToPgUUID(tenantID)}
	if filters.Status != nil {
		params.Status = pgText(string(*filters.Status))
	}
	if filters.Email != nil {
		params.Email = pgText(filters.Email.String())
	}
	if filters.InvitedBy != nil {
		params.InvitedBy = idToPgUUID(*filters.InvitedBy)
	}
	if filters.Role != nil {
		params.Role = pgText(*filters.Role)
	}
	if filters.Limit > 0 {
		params.Lim = pgInt4(filters.Limit)
	}
	if filters.Offset > 0 {
		params.Off = pgInt4(filters.Offset)
	}
	var out []*userDomain.TeamInvitation
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).ListTeamInvitations(ctx, params)
		if e != nil {
			return e
		}
		out, e = rowsToInvitations(rows)
		return e
	})
	return out, err
}

func (r *PostgresTeamInvitationRepository) Update(ctx context.Context, invitation *userDomain.TeamInvitation) error {
	if invitation.TenantID.IsEmpty() {
		return domain.NewValidationError("tenant_id", "tenant ID is required")
	}
	metadata, err := marshalJSON(invitation.Metadata)
	if err != nil {
		return fmt.Errorf("metadata: %w", err)
	}
	locale := invitation.Locale
	if locale == "" {
		locale = "en"
	}
	params := userdb.UpdateTeamInvitationParams{
		ID:         idToPgUUID(invitation.ID),
		TenantID:   idToPgUUID(invitation.TenantID),
		Email:      invitation.Email,
		Role:       invitation.Role,
		InvitedBy:  idToPgUUID(invitation.InvitedBy),
		Token:      invitation.Token,
		Status:     string(invitation.Status),
		ExpiresAt:  pgTimestamp(invitation.ExpiresAt),
		AcceptedAt: pgTimestampPtr(invitation.AcceptedAt),
		RevokedAt:  pgTimestampPtr(invitation.RevokedAt),
		RevokedBy:  idPtrToPgUUID(invitation.RevokedBy),
		UpdatedAt:  pgTimestamp(time.Now().UTC()),
		UpdatedBy:  idOrNull(invitation.UpdatedBy),
		Metadata:   metadata,
		Locale:     pgText(locale),
	}
	return runInTenantTx(ctx, r.pool, invitation.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).UpdateTeamInvitation(ctx, params)
	})
}

func (r *PostgresTeamInvitationRepository) Delete(ctx context.Context, id, tenantID domain.ID) error {
	var affected int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).DeleteTeamInvitation(ctx, userdb.DeleteTeamInvitationParams{
			ID:       idToPgUUID(id),
			TenantID: idToPgUUID(tenantID),
		})
		affected = n
		return e
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.NewNotFoundError("team_invitation", "team invitation not found")
	}
	return nil
}

func (r *PostgresTeamInvitationRepository) DeleteExpired(ctx context.Context) error {
	now := time.Now().UTC()
	return runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).DeleteExpiredTeamInvitations(ctx, userdb.DeleteExpiredTeamInvitationsParams{
			ExpiresAt: pgTimestamp(now),
			CreatedAt: pgTimestamp(now.Add(-30 * 24 * time.Hour)),
		})
	})
}

func (r *PostgresTeamInvitationRepository) CountPendingByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (int64, error) {
	var count int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		c, e := usersqlc.NewQuerier(tx).CountPendingTeamInvitationsByEmail(ctx, userdb.CountPendingTeamInvitationsByEmailParams{
			Email:     email,
			TenantID:  idToPgUUID(tenantID),
			Status:    string(userDomain.InvitationStatusPending),
			ExpiresAt: pgTimestamp(time.Now().UTC()),
		})
		count = c
		return e
	})
	return count, err
}

func (r *PostgresTeamInvitationRepository) FindPendingByTenant(ctx context.Context, tenantID domain.ID) ([]*userDomain.TeamInvitation, error) {
	var out []*userDomain.TeamInvitation
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).FindPendingTeamInvitationsByTenant(ctx, userdb.FindPendingTeamInvitationsByTenantParams{
			TenantID:  idToPgUUID(tenantID),
			Status:    string(userDomain.InvitationStatusPending),
			ExpiresAt: pgTimestamp(time.Now().UTC()),
		})
		if e != nil {
			return e
		}
		out, e = rowsToInvitations(rows)
		return e
	})
	return out, err
}
