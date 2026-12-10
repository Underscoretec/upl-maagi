package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/encryption"
)

// detailsEncryptor is what PartyAccountRepository needs from
// encryption.FieldEncryptor (an interface so tests can supply their own).
type detailsEncryptor interface {
	EncryptToBytes(plaintext string) ([]byte, error)
	DecryptFromBytes(data []byte) (string, error)
	GetCurrentKeyVersion() (int, error)
}

// PartyAccountRepository implements domain.PartyAccountRepository on
// sqlc/pgx over financial.party_accounts. Every query runs through
// database.InTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS keeps
// each agency to its own accounts. The read bodies live in
// party_account_sqlc_reader.go and the write bodies in
// party_account_sqlc_writer.go.
//
// Account numbers, IBANs, SWIFT codes, routing numbers and RIB keys
// (domain.SensitiveDetailKeys) are stored encrypted in sensitive_details when
// an encryptor is configured; the domain always sees them in Details.
type PartyAccountRepository struct {
	pilotPool *pgxpool.Pool
	encryptor detailsEncryptor // nil: sensitive details stay in details
}

// NewPartyAccountRepository creates a PartyAccountRepository bound to the
// sqlc pilot pgx pool. enc may be nil when sensitive-data encryption is
// disabled (SENSITIVE_DATA_ENCRYPTION_ENABLED=false); rows written encrypted
// then fail to read instead of being returned without their numbers.
func NewPartyAccountRepository(pool *pgxpool.Pool, enc *encryption.FieldEncryptor) domain.PartyAccountRepository {
	r := &PartyAccountRepository{pilotPool: pool}
	if enc != nil {
		r.encryptor = enc
	}
	return r
}

// Create persists a new PartyAccount.
// The aggregate's TenantID must be set by the caller (from JWT context) before
// calling Create.
func (r *PartyAccountRepository) Create(ctx context.Context, d *domain.PartyAccount) error {
	return r.createSQLC(ctx, d)
}

// FindByID retrieves a PartyAccount scoped to the given tenantID.
// Returns ErrPartyAccountNotFound when the row does not exist or belongs
// to a different tenant.
func (r *PartyAccountRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PartyAccount, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

// Update persists state changes to an existing PartyAccount, scoped by
// id AND tenant_id. Returns ErrPartyAccountNotFound when no row is
// matched (not found or RLS-filtered).
func (r *PartyAccountRepository) Update(ctx context.Context, d *domain.PartyAccount) error {
	return r.updateSQLC(ctx, d)
}

// FindActiveByHolder returns all active accounts of the holder within the
// tenant, in display order.
func (r *PartyAccountRepository) FindActiveByHolder(
	ctx context.Context,
	holderType domain.HolderType,
	holderID, tenantID sharedDomain.ID,
) ([]*domain.PartyAccount, error) {
	return r.findActiveByHolderSQLC(ctx, holderType, holderID, tenantID)
}

// FindActiveByHolders returns all active accounts of several holders of one
// type within the tenant.
func (r *PartyAccountRepository) FindActiveByHolders(
	ctx context.Context,
	holderType domain.HolderType,
	holderIDs []sharedDomain.ID,
	tenantID sharedDomain.ID,
) ([]*domain.PartyAccount, error) {
	return r.findActiveByHoldersSQLC(ctx, holderType, holderIDs, tenantID)
}

// FindPrimaryForHolder returns the holder's active default account of one
// kind. Returns ErrPartyAccountNoPrimary when none exists.
func (r *PartyAccountRepository) FindPrimaryForHolder(
	ctx context.Context,
	holderType domain.HolderType,
	holderID sharedDomain.ID,
	kind domain.DestinationKind,
	tenantID sharedDomain.ID,
) (*domain.PartyAccount, error) {
	return r.findPrimaryForHolderSQLC(ctx, holderType, holderID, kind, tenantID)
}

// SoftDelete deactivates the PartyAccount identified by id within the
// given tenant. It loads the aggregate, calls SoftDelete on it (which sets
// active=false and records deleted_by/deleted_at audit fields), then persists
// the result. Returns ErrPartyAccountNotFound when the row cannot be
// located.
func (r *PartyAccountRepository) SoftDelete(
	ctx context.Context,
	id, tenantID sharedDomain.ID,
	by sharedDomain.ID,
) error {
	return r.softDeleteSQLC(ctx, id, tenantID, by)
}
