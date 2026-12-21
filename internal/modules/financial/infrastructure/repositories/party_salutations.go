package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/financial/domain"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// fillRenterSalutations puts the renter's title beside the account's
// denormalized renter name. A company renter, or one without a title, gets none.
func fillRenterSalutations(ctx context.Context, q *financialdb.Queries, tenantID sharedDomain.ID, accounts ...*domain.RenterAccount) error {
	ids := make([]pgtype.UUID, 0, len(accounts))
	for _, a := range accounts {
		if a != nil {
			ids = append(ids, idToPgUUID(a.RenterID))
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := q.ListRenterSalutationsByIDs(ctx, financialdb.ListRenterSalutationsByIDsParams{
		TenantID: idToPgUUID(tenantID), Ids: ids,
	})
	if err != nil {
		return fmt.Errorf("list renter salutations: %w", err)
	}
	byID := make(map[sharedDomain.ID]string, len(rows))
	for _, r := range rows {
		byID[pgUUIDToID(r.ID)] = r.Salutation
	}
	for _, a := range accounts {
		if a != nil {
			a.RenterSalutation = byID[a.RenterID]
		}
	}
	return nil
}

// fillOwnerSalutations puts the owner's title beside the account's
// denormalized owner name. A company owner, or one without a title, gets none.
func fillOwnerSalutations(ctx context.Context, q *financialdb.Queries, tenantID sharedDomain.ID, accounts ...*domain.OwnerAccount) error {
	ids := make([]pgtype.UUID, 0, len(accounts))
	for _, a := range accounts {
		if a != nil {
			ids = append(ids, idToPgUUID(a.OwnerID))
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := q.ListOwnerSalutationsByIDs(ctx, financialdb.ListOwnerSalutationsByIDsParams{
		TenantID: idToPgUUID(tenantID), Ids: ids,
	})
	if err != nil {
		return fmt.Errorf("list owner salutations: %w", err)
	}
	byID := make(map[sharedDomain.ID]string, len(rows))
	for _, r := range rows {
		byID[pgUUIDToID(r.ID)] = r.Salutation
	}
	for _, a := range accounts {
		if a != nil {
			a.OwnerSalutation = byID[a.OwnerID]
		}
	}
	return nil
}

// fillInvoiceClientSalutations puts the renter's title beside the invoices'
// denormalized client name. The invoice's client is the renter profile.
func fillInvoiceClientSalutations(ctx context.Context, q *financialdb.Queries, tenantID sharedDomain.ID, invoices ...*domain.Invoice) error {
	ids := make([]pgtype.UUID, 0, len(invoices))
	for _, inv := range invoices {
		if inv != nil && inv.ClientID != (sharedDomain.ID{}) {
			ids = append(ids, idToPgUUID(inv.ClientID))
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := q.ListRenterSalutationsByIDs(ctx, financialdb.ListRenterSalutationsByIDsParams{
		TenantID: idToPgUUID(tenantID), Ids: ids,
	})
	if err != nil {
		return fmt.Errorf("list client salutations: %w", err)
	}
	byID := make(map[sharedDomain.ID]string, len(rows))
	for _, r := range rows {
		byID[pgUUIDToID(r.ID)] = r.Salutation
	}
	for _, inv := range invoices {
		if inv != nil {
			inv.ClientSalutation = byID[inv.ClientID]
		}
	}
	return nil
}

// fillScheduleClientSalutations puts the renter's title beside the schedules'
// denormalized client name.
func fillScheduleClientSalutations(ctx context.Context, q *financialdb.Queries, tenantID sharedDomain.ID, schedules ...*domain.RecurringInvoiceSchedule) error {
	ids := make([]pgtype.UUID, 0, len(schedules))
	for _, sc := range schedules {
		if sc != nil && sc.ClientID != (sharedDomain.ID{}) {
			ids = append(ids, idToPgUUID(sc.ClientID))
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := q.ListRenterSalutationsByIDs(ctx, financialdb.ListRenterSalutationsByIDsParams{
		TenantID: idToPgUUID(tenantID), Ids: ids,
	})
	if err != nil {
		return fmt.Errorf("list schedule client salutations: %w", err)
	}
	byID := make(map[sharedDomain.ID]string, len(rows))
	for _, r := range rows {
		byID[pgUUIDToID(r.ID)] = r.Salutation
	}
	for _, sc := range schedules {
		if sc != nil {
			sc.ClientSalutation = byID[sc.ClientID]
		}
	}
	return nil
}

// fillPayeeSalutations puts the owner's or renter's title beside the name the
// disbursements keep in their payee snapshot. Other payees have none.
func fillPayeeSalutations(ctx context.Context, q *financialdb.Queries, tenantID sharedDomain.ID, items ...*domain.Disbursement) error {
	var owners, renters []pgtype.UUID
	for _, d := range items {
		if d == nil {
			continue
		}
		switch d.PayeeType {
		case domain.PayeeTypeOwner:
			owners = append(owners, idToPgUUID(d.PayeeID))
		case domain.PayeeTypeRenter:
			renters = append(renters, idToPgUUID(d.PayeeID))
		}
	}
	titles := make(map[sharedDomain.ID]string)
	if len(owners) > 0 {
		rows, err := q.ListOwnerSalutationsByIDs(ctx, financialdb.ListOwnerSalutationsByIDsParams{TenantID: idToPgUUID(tenantID), Ids: owners})
		if err != nil {
			return fmt.Errorf("list payee owner salutations: %w", err)
		}
		for _, r := range rows {
			titles[pgUUIDToID(r.ID)] = r.Salutation
		}
	}
	if len(renters) > 0 {
		rows, err := q.ListRenterSalutationsByIDs(ctx, financialdb.ListRenterSalutationsByIDsParams{TenantID: idToPgUUID(tenantID), Ids: renters})
		if err != nil {
			return fmt.Errorf("list payee renter salutations: %w", err)
		}
		for _, r := range rows {
			titles[pgUUIDToID(r.ID)] = r.Salutation
		}
	}
	for _, d := range items {
		if d != nil && (d.PayeeType == domain.PayeeTypeOwner || d.PayeeType == domain.PayeeTypeRenter) {
			d.PayeeSalutation = titles[d.PayeeID]
		}
	}
	return nil
}
