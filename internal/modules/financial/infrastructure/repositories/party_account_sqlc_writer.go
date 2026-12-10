package repositories

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// party_account_sqlc_writer.go holds the sqlc/pgx WRITE implementations for
// PartyAccountRepository. Each method opens its own database.InTenantTx (or
// joins the caller's), so RLS applies to every write; sensitive details are
// encrypted before they reach the database.

// storedDetails is what one account's details become in the table.
type storedDetails struct {
	clear      json.RawMessage
	sensitive  []byte
	keyVersion pgtype.Int4
}

// splitDetails separates the sensitive details (domain.SensitiveDetailKeys)
// and encrypts them when an encryptor is configured. The clear details keep
// the last 4 digits of the account number for lists and masked views.
func (r *PartyAccountRepository) splitDetails(details sharedDomain.JSONRaw) (storedDetails, error) {
	all := map[string]interface{}{}
	if len(details) > 0 {
		if err := json.Unmarshal(details, &all); err != nil {
			return storedDetails{}, fmt.Errorf("decode details: %w", err)
		}
	}
	if n, _ := all["account_number"].(string); len(n) > 0 {
		all["account_number_last4"] = lastN(n, 4)
	}
	if r.encryptor == nil {
		b, err := json.Marshal(all)
		return storedDetails{clear: b}, err
	}
	secret := map[string]interface{}{}
	for _, k := range domain.SensitiveDetailKeys {
		if v, ok := all[k]; ok {
			if s, isStr := v.(string); !isStr || s != "" {
				secret[k] = v
			}
			delete(all, k)
		}
	}
	clear, err := json.Marshal(all)
	if err != nil {
		return storedDetails{}, fmt.Errorf("encode details: %w", err)
	}
	if len(secret) == 0 {
		return storedDetails{clear: clear}, nil
	}
	plain, err := json.Marshal(secret)
	if err != nil {
		return storedDetails{}, fmt.Errorf("encode sensitive details: %w", err)
	}
	enc, err := r.encryptor.EncryptToBytes(string(plain))
	if err != nil {
		return storedDetails{}, fmt.Errorf("encrypt details: %w", err)
	}
	version, err := r.encryptor.GetCurrentKeyVersion()
	if err != nil {
		return storedDetails{}, fmt.Errorf("encryption key version: %w", err)
	}
	return storedDetails{clear: clear, sensitive: enc, keyVersion: pgtype.Int4{Int32: int32(version), Valid: true}}, nil
}

func lastN(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}

// createSQLC inserts a new PartyAccount over the pilot pool.
func (r *PartyAccountRepository) createSQLC(ctx context.Context, d *domain.PartyAccount) error {
	stored, err := r.splitDetails(d.Details)
	if err != nil {
		return err
	}
	userRole := database.UserRoleFromContext(ctx)
	err = database.InTenantTx(ctx, r.pilotPool, d.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreatePartyAccount(ctx, partyAccountToCreateParams(d, stored))
		})
	if err != nil {
		// The database's own text stays in the logs; callers get a code.
		if database.IsUniqueViolation(err, "") {
			return sharedDomain.NewDomainError("payment_destination_duplicate", "a matching payment destination already exists")
		}
		return fmt.Errorf("failed to create party account: %w", err)
	}
	return nil
}

// updateSQLC persists state changes to an existing PartyAccount over the
// pilot pool (WHERE id AND tenant_id, on top of RLS).
func (r *PartyAccountRepository) updateSQLC(ctx context.Context, d *domain.PartyAccount) error {
	stored, err := r.splitDetails(d.Details)
	if err != nil {
		return err
	}
	userRole := database.UserRoleFromContext(ctx)
	var rows int64
	err = database.InTenantTx(ctx, r.pilotPool, d.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := financialsqlc.NewQuerier(tx).UpdatePartyAccount(ctx, partyAccountToUpdateParams(d, stored))
			rows = n
			return err
		})
	if err != nil {
		return fmt.Errorf("failed to update party account: %w", err)
	}
	if rows == 0 {
		return domain.ErrPartyAccountNotFound
	}
	return nil
}

// softDeleteSQLC loads the existing PartyAccount, applies its in-memory
// SoftDelete() transition, and persists the result with the same query
// updateSQLC uses.
func (r *PartyAccountRepository) softDeleteSQLC(ctx context.Context, id, tenantID, by sharedDomain.ID) error {
	existing, err := r.getByIDSQLC(ctx, id, tenantID)
	if err != nil {
		return err // already typed (ErrPartyAccountNotFound or wrapped)
	}
	existing.SoftDelete(by)
	return r.updateSQLC(ctx, existing)
}

func purposeStrings(p []domain.AccountPurpose) []string {
	if len(p) == 0 {
		return []string{string(domain.AccountPurposePayout)}
	}
	out := make([]string, len(p))
	for i := range p {
		out[i] = string(p[i])
	}
	return out
}

// partyAccountToCreateParams maps a domain.PartyAccount onto
// CreatePartyAccount's params.
func partyAccountToCreateParams(d *domain.PartyAccount, stored storedDetails) financialdb.CreatePartyAccountParams {
	return financialdb.CreatePartyAccountParams{
		ID:        idToPgUUID(d.ID),
		TenantID:  idToPgUUID(d.TenantID),
		CreatedAt: pgTimestamptzFromTime(d.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(d.UpdatedAt),
		CreatedBy: idToPgUUID(d.CreatedBy),
		UpdatedBy: idToPgUUID(d.UpdatedBy),

		HolderType: string(d.HolderType),
		HolderID:   idToPgUUID(d.HolderID),
		HolderName: d.HolderName,

		Kind:                 string(d.Kind),
		Details:              stored.clear,
		SensitiveDetails:     stored.sensitive,
		EncryptionKeyVersion: stored.keyVersion,

		Purposes: purposeStrings(d.Purposes),
		BankID:   optionalPgUUID(d.BankID),

		IsPrimary:       d.IsPrimary,
		Label:           d.Label,
		Currency:        d.Currency,
		ShowOnDocuments: d.ShowOnDocuments,
		SortOrder:       int32(d.SortOrder),
		Notes:           d.Notes,

		Active: d.Active,

		Verified:           d.Verified,
		VerifiedAt:         pgTimestamptzFromPtr(d.VerifiedAt),
		VerifiedBy:         optionalPgUUID(d.VerifiedBy),
		VerificationMethod: pgText(d.VerificationMethod),

		DeletedBy: optionalPgUUID(d.DeletedBy),
		DeletedAt: pgTimestamptzFromPtr(d.DeletedAt),
	}
}

// partyAccountToUpdateParams maps a domain.PartyAccount onto
// UpdatePartyAccount's params — the Create set minus the immutable
// id/tenant_id/created_at/created_by (id/tenant_id are the WHERE).
func partyAccountToUpdateParams(d *domain.PartyAccount, stored storedDetails) financialdb.UpdatePartyAccountParams {
	return financialdb.UpdatePartyAccountParams{
		ID:        idToPgUUID(d.ID),
		TenantID:  idToPgUUID(d.TenantID),
		UpdatedAt: pgTimestamptzFromTime(d.UpdatedAt),
		UpdatedBy: idToPgUUID(d.UpdatedBy),

		HolderType: string(d.HolderType),
		HolderID:   idToPgUUID(d.HolderID),
		HolderName: d.HolderName,

		Kind:                 string(d.Kind),
		Details:              stored.clear,
		SensitiveDetails:     stored.sensitive,
		EncryptionKeyVersion: stored.keyVersion,

		Purposes: purposeStrings(d.Purposes),
		BankID:   optionalPgUUID(d.BankID),

		IsPrimary:       d.IsPrimary,
		Label:           d.Label,
		Currency:        d.Currency,
		ShowOnDocuments: d.ShowOnDocuments,
		SortOrder:       int32(d.SortOrder),
		Notes:           d.Notes,

		Active: d.Active,

		Verified:           d.Verified,
		VerifiedAt:         pgTimestamptzFromPtr(d.VerifiedAt),
		VerifiedBy:         optionalPgUUID(d.VerifiedBy),
		VerificationMethod: pgText(d.VerificationMethod),

		DeletedBy: optionalPgUUID(d.DeletedBy),
		DeletedAt: pgTimestamptzFromPtr(d.DeletedAt),
	}
}
