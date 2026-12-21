package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// party_account_change_sqlc.go is the append-only change history of an
// account (financial.party_account_changes). RecordChange joins the caller's
// transaction (database.InTenantTx enlists the one carried by ctx), so the
// account write and its history row commit or roll back together.

var _ domain.PartyAccountChangeRepository = (*PartyAccountRepository)(nil)

// RecordChange appends one history row.
func (r *PartyAccountRepository) RecordChange(ctx context.Context, c *domain.PartyAccountChange) error {
	changes := sharedDomain.JSONMap{}
	for field, fc := range c.Changes {
		changes[field] = map[string]interface{}{"from": fc.From, "to": fc.To}
	}
	params := financialdb.CreatePartyAccountChangeParams{
		ID:             idToPgUUID(c.ID),
		TenantID:       idToPgUUID(c.TenantID),
		PartyAccountID: idToPgUUID(c.PartyAccountID),
		Action:         string(c.Action),
		ChangedBy:      optionalPgUUID(c.ChangedBy),
		ChangedAt:      pgTimestamptzFromTime(c.ChangedAt),
		Changes:        changes,
	}
	err := database.InTenantTx(ctx, r.pilotPool, c.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreatePartyAccountChange(ctx, params)
		})
	if err != nil {
		return fmt.Errorf("failed to record party account change: %w", err)
	}
	return nil
}

// ListChanges returns an account's history, newest first.
func (r *PartyAccountRepository) ListChanges(ctx context.Context, accountID, tenantID sharedDomain.ID) ([]*domain.PartyAccountChange, error) {
	var rows []financialdb.ListPartyAccountChangesRow
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			rows, err = financialsqlc.NewQuerier(tx).ListPartyAccountChanges(ctx, idToPgUUID(accountID))
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list party account changes: %w", err)
	}
	out := make([]*domain.PartyAccountChange, 0, len(rows))
	for _, row := range rows {
		c := &domain.PartyAccountChange{
			ID:             pgUUIDToID(row.ID),
			TenantID:       pgUUIDToID(row.TenantID),
			PartyAccountID: pgUUIDToID(row.PartyAccountID),
			Action:         domain.PartyAccountChangeAction(row.Action),
			ChangedBy:      pgUUIDToIDPtr(row.ChangedBy),
			ChangedByName:  row.ChangedByName,
			ChangedAt:      row.ChangedAt.Time,
			Changes:        map[string]domain.FieldChange{},
		}
		for field, raw := range row.Changes {
			b, err := json.Marshal(raw)
			if err != nil {
				return nil, fmt.Errorf("decode change %q: %w", field, err)
			}
			var fc domain.FieldChange
			if err := json.Unmarshal(b, &fc); err != nil {
				return nil, fmt.Errorf("decode change %q: %w", field, err)
			}
			c.Changes[field] = fc
		}
		out = append(out, c)
	}
	return out, nil
}

// LatestNumberChanges returns when each account's number last changed after
// its creation, in one query for all the accounts.
func (r *PartyAccountRepository) LatestNumberChanges(ctx context.Context, tenantID sharedDomain.ID, accountIDs []sharedDomain.ID) (map[sharedDomain.ID]time.Time, error) {
	out := map[sharedDomain.ID]time.Time{}
	if len(accountIDs) == 0 {
		return out, nil
	}
	ids := make([]pgtype.UUID, 0, len(accountIDs))
	for _, id := range accountIDs {
		ids = append(ids, idToPgUUID(id))
	}
	var rows []financialdb.ListPartyAccountNumberChangesRow
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			rows, err = financialsqlc.NewQuerier(tx).ListPartyAccountNumberChanges(ctx, financialdb.ListPartyAccountNumberChangesParams{
				AccountIds: ids,
				NumberKeys: domain.NumberDetailKeys,
			})
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list party account number changes: %w", err)
	}
	for _, row := range rows {
		if row.NumberChangedAt.Valid {
			out[pgUUIDToID(row.PartyAccountID)] = row.NumberChangedAt.Time
		}
	}
	return out, nil
}
