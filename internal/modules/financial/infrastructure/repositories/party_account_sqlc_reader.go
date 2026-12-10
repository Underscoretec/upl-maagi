package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// party_account_sqlc_reader.go holds the sqlc/pgx READ implementations for
// PartyAccountRepository. Each read runs through the generated querier bound
// to database.InTenantTx (SET LOCAL ROLE + tenant GUC), so RLS keeps every
// agency to its own rows; encrypted details are decrypted on the way out.

// getByIDSQLC mirrors FindByID over the pilot pool.
func (r *PartyAccountRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.PartyAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var row financialdb.FinancialPartyAccount
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			row, err = financialsqlc.NewQuerier(tx).GetPartyAccountByID(ctx, idToPgUUID(id))
			return err
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPartyAccountNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find party account: %w", err)
	}
	return r.rowToDomain(row)
}

// findActiveByHolderSQLC mirrors FindActiveByHolder over the pilot pool.
func (r *PartyAccountRepository) findActiveByHolderSQLC(ctx context.Context, holderType domain.HolderType, holderID, tenantID sharedDomain.ID) ([]*domain.PartyAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var rows []financialdb.FinancialPartyAccount
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			rows, err = financialsqlc.NewQuerier(tx).ListActivePartyAccountsByHolder(ctx,
				financialdb.ListActivePartyAccountsByHolderParams{
					HolderType: string(holderType),
					HolderID:   idToPgUUID(holderID),
				})
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find active party accounts for holder: %w", err)
	}
	return r.rowsToDomain(rows)
}

// findActiveByHoldersSQLC mirrors FindActiveByHolders over the pilot pool.
func (r *PartyAccountRepository) findActiveByHoldersSQLC(ctx context.Context, holderType domain.HolderType, holderIDs []sharedDomain.ID, tenantID sharedDomain.ID) ([]*domain.PartyAccount, error) {
	if len(holderIDs) == 0 {
		return nil, nil
	}
	ids := make([]pgtype.UUID, len(holderIDs))
	for i, id := range holderIDs {
		ids[i] = idToPgUUID(id)
	}
	userRole := database.UserRoleFromContext(ctx)

	var rows []financialdb.FinancialPartyAccount
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			rows, err = financialsqlc.NewQuerier(tx).ListActivePartyAccountsByHolders(ctx,
				financialdb.ListActivePartyAccountsByHoldersParams{
					HolderType: string(holderType),
					HolderIds:  ids,
				})
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find active party accounts for holders: %w", err)
	}
	return r.rowsToDomain(rows)
}

// findPrimaryForHolderSQLC mirrors FindPrimaryForHolder over the pilot pool.
func (r *PartyAccountRepository) findPrimaryForHolderSQLC(ctx context.Context, holderType domain.HolderType, holderID sharedDomain.ID, kind domain.DestinationKind, tenantID sharedDomain.ID) (*domain.PartyAccount, error) {
	userRole := database.UserRoleFromContext(ctx)

	var row financialdb.FinancialPartyAccount
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			row, err = financialsqlc.NewQuerier(tx).GetPrimaryPartyAccountForHolder(ctx,
				financialdb.GetPrimaryPartyAccountForHolderParams{
					HolderType: string(holderType),
					HolderID:   idToPgUUID(holderID),
					Kind:       string(kind),
				})
			return err
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPartyAccountNoPrimary
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find primary party account: %w", err)
	}
	return r.rowToDomain(row)
}

func (r *PartyAccountRepository) rowsToDomain(rows []financialdb.FinancialPartyAccount) ([]*domain.PartyAccount, error) {
	result := make([]*domain.PartyAccount, 0, len(rows))
	for i := range rows {
		d, err := r.rowToDomain(rows[i])
		if err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, nil
}

// rowToDomain maps a generated sqlc row onto the domain entity, with the
// encrypted details decrypted back into Details.
func (r *PartyAccountRepository) rowToDomain(row financialdb.FinancialPartyAccount) (*domain.PartyAccount, error) {
	details, err := r.mergeSensitiveDetails([]byte(row.Details), row.SensitiveDetails)
	if err != nil {
		return nil, fmt.Errorf("party account %s: %w", uuid.UUID(row.ID.Bytes), err)
	}
	purposes := make([]domain.AccountPurpose, len(row.Purposes))
	for i, p := range row.Purposes {
		purposes[i] = domain.AccountPurpose(p)
	}
	d := &domain.PartyAccount{
		HolderType:         domain.HolderType(row.HolderType),
		HolderID:           pgUUIDToID(row.HolderID),
		HolderName:         row.HolderName,
		Kind:               domain.DestinationKind(row.Kind),
		Details:            details,
		Purposes:           purposes,
		BankID:             pgUUIDToIDPtr(row.BankID),
		IsPrimary:          row.IsPrimary,
		Label:              row.Label,
		Currency:           row.Currency,
		ShowOnDocuments:    row.ShowOnDocuments,
		SortOrder:          int(row.SortOrder),
		Notes:              row.Notes,
		Active:             row.Active,
		Verified:           row.Verified,
		VerifiedAt:         pgTimestamptzPtr(row.VerifiedAt),
		VerifiedBy:         pgUUIDToIDPtr(row.VerifiedBy),
		VerificationMethod: row.VerificationMethod.String, // NULL ⇒ ""
		DeletedBy:          pgUUIDToIDPtr(row.DeletedBy),
		DeletedAt:          pgTimestamptzPtr(row.DeletedAt),
	}
	d.ID = pgUUIDToID(row.ID)
	d.TenantID = pgUUIDToID(row.TenantID)
	d.CreatedBy = pgUUIDToID(row.CreatedBy)
	d.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		d.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		d.UpdatedAt = row.UpdatedAt.Time
	}
	return d, nil
}

// mergeSensitiveDetails puts the decrypted sensitive details back into the
// clear ones. An encrypted row read without an encryptor is an error: returning
// it without its account number would look like a valid account.
func (r *PartyAccountRepository) mergeSensitiveDetails(details, sensitive []byte) (sharedDomain.JSONRaw, error) {
	if len(sensitive) == 0 {
		if len(details) == 0 {
			return sharedDomain.JSONRaw("{}"), nil
		}
		return sharedDomain.JSONRaw(details), nil
	}
	if r.encryptor == nil {
		return nil, errors.New("details are encrypted but sensitive-data encryption is not configured")
	}
	plain, err := r.encryptor.DecryptFromBytes(sensitive)
	if err != nil {
		return nil, fmt.Errorf("decrypt details: %w", err)
	}
	merged := map[string]interface{}{}
	if len(details) > 0 {
		if err := json.Unmarshal(details, &merged); err != nil {
			return nil, fmt.Errorf("decode details: %w", err)
		}
	}
	secret := map[string]interface{}{}
	if err := json.Unmarshal([]byte(plain), &secret); err != nil {
		return nil, fmt.Errorf("decode decrypted details: %w", err)
	}
	for k, v := range secret {
		merged[k] = v
	}
	b, err := json.Marshal(merged)
	if err != nil {
		return nil, fmt.Errorf("encode details: %w", err)
	}
	return sharedDomain.JSONRaw(b), nil
}

// pgUUIDToIDPtr converts a nullable pgtype.UUID to *sharedDomain.ID (SQL NULL ⇒
// nil), the pointer twin of pgUUIDToID.
func pgUUIDToIDPtr(u pgtype.UUID) *sharedDomain.ID {
	if !u.Valid {
		return nil
	}
	id := sharedDomain.IDFromUUID(uuid.UUID(u.Bytes))
	return &id
}
