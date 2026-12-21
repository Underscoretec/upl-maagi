//go:build integration

package integration_tests

// The change history of a payout account, on the real schema as app_user (the
// role production uses): every create, update, verify and removal writes a
// history row in the same transaction, account numbers appear only masked,
// the history is append-only, and another agency can neither read nor write it.

import (
	"bytes"
	"context"
	"encoding/base64"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
)

func TestPartyAccountHistory_RecordedMaskedAppendOnlyAndIsolated(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	require.NotNil(t, sharedTestDB, "sharedTestDB must be provisioned by TestMain")

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	defer database.SetExecutionRole(prevRole)

	actor, verifier := uuid.New(), uuid.New()
	agencyA, agencyB := uuid.New(), uuid.New()
	insertPaymentMethodTenant(t, sharedTestDB, agencyA, actor, "history_a_"+agencyA.String()[:8], "west_africa")
	insertPaymentMethodTenant(t, sharedTestDB, agencyB, actor, "history_b_"+agencyB.String()[:8], "west_africa")
	ownerA := uuid.New()
	insertIsolationOwner(t, sharedTestDB, ownerA, agencyA, actor, "Awa", "Koné")

	t.Setenv("PARTY_ACCOUNT_HISTORY_IT_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	keys, err := encryption.NewLocalKeyProvider(&encryption.LocalKeyProviderConfig{
		EnvKeyName: "PARTY_ACCOUNT_HISTORY_IT_KEY", EnvVersionName: "PARTY_ACCOUNT_HISTORY_IT_KEY_VERSION",
	})
	require.NoError(t, err)
	repo := financialRepos.NewPartyAccountRepository(sharedPilotPool, encryption.NewFieldEncryptor(keys))
	svc := financialSvc.NewPartyAccountService(repo, repo, database.NewPgxTxManager(sharedPilotPool), &noopLogger{})

	ctxFor := func(agency uuid.UUID) context.Context {
		return database.ContextWithUserRole(database.ContextWithTenant(context.Background(), agency.String()), "agency_admin")
	}
	tenantA, tenantB := sharedDomain.IDFromUUID(agencyA), sharedDomain.IDFromUUID(agencyB)
	actorID, verifierID := sharedDomain.IDFromUUID(actor), sharedDomain.IDFromUUID(verifier)
	ensureUser(t, tenantA, verifierID) // "Test Actor": the history names who made a change

	acc, err := svc.Create(ctxFor(agencyA), financialSvc.CreatePartyAccountRequest{
		HolderType: "owner", HolderID: sharedDomain.IDFromUUID(ownerA), HolderName: "Awa Koné",
		DestinationKind: "bank_transfer", DisplayLabel: "SGBCI main", IsPrimary: true, Currency: "XOF",
		Details: map[string]interface{}{"bank_name": "SGBCI", "account_number": "003395090008", "account_name": "Awa Koné"},
	}, tenantA, actorID)
	require.NoError(t, err)

	// A second default demotes the first one: both accounts get a history row.
	acc2, err := svc.Create(ctxFor(agencyA), financialSvc.CreatePartyAccountRequest{
		HolderType: "owner", HolderID: sharedDomain.IDFromUUID(ownerA), HolderName: "Awa Koné",
		DestinationKind: "bank_transfer", DisplayLabel: "BICICI", IsPrimary: true, Currency: "XOF",
		Details: map[string]interface{}{"bank_name": "BICICI", "account_number": "777788889999", "account_name": "Awa Koné"},
	}, tenantA, actorID)
	require.NoError(t, err)

	newNumber, newLabel := "003395091234", "SGBCI renamed"
	_, err = svc.Update(ctxFor(agencyA), acc.ID, financialSvc.UpdatePartyAccountRequest{
		DisplayLabel: &newLabel,
		Details:      map[string]interface{}{"bank_name": "SGBCI", "account_number": newNumber, "account_name": "Awa Koné"},
	}, tenantA, verifierID)
	require.NoError(t, err)

	// Nothing changed: no history row.
	_, err = svc.Update(ctxFor(agencyA), acc.ID, financialSvc.UpdatePartyAccountRequest{DisplayLabel: &newLabel}, tenantA, verifierID)
	require.NoError(t, err)

	_, err = svc.Verify(ctxFor(agencyA), acc.ID, "micro_deposit", tenantA, verifierID)
	require.NoError(t, err)
	require.NoError(t, svc.SoftDelete(ctxFor(agencyA), acc.ID, tenantA, verifierID))

	t.Run("every change is recorded, newest first", func(t *testing.T) {
		history, err := svc.ListChanges(ctxFor(agencyA), acc.ID, tenantA)
		require.NoError(t, err)
		var actions []string
		for _, c := range history {
			actions = append(actions, string(c.Action))
		}
		// created, demoted by the second default (updated), updated, verified, removed.
		assert.Equal(t, []string{"removed", "verified", "updated", "updated", "created"}, actions)

		assert.Empty(t, history[0].Changes)
		assert.Equal(t, "micro_deposit", history[1].Changes["verification_method"].To)
		require.NotNil(t, history[1].ChangedBy)
		assert.Equal(t, verifierID, *history[1].ChangedBy)
		assert.Equal(t, "Test Actor", history[1].ChangedByName)
		assert.Equal(t, "", history[4].ChangedByName, "an actor with no user row has no name")

		edit := history[2].Changes
		assert.Equal(t, "••••0008", edit["account_number"].From)
		assert.Equal(t, "••••1234", edit["account_number"].To)
		assert.Equal(t, "SGBCI renamed", edit["label"].To)
		assert.NotContains(t, edit, "bank_name", "unchanged fields are not listed")

		demoted := history[3].Changes
		assert.Equal(t, true, demoted["is_primary"].From)
		assert.Equal(t, false, demoted["is_primary"].To)

		assert.Equal(t, "••••0008", history[4].Changes["account_number"].To)
		assert.Nil(t, history[4].Changes["account_number"].From)
		require.NotNil(t, history[4].ChangedBy)
		assert.Equal(t, actorID, *history[4].ChangedBy)

		second, err := svc.ListChanges(ctxFor(agencyA), acc2.ID, tenantA)
		require.NoError(t, err)
		require.Len(t, second, 1)
		assert.Equal(t, financialDomain.PartyAccountChangeCreated, second[0].Action)
	})

	t.Run("a masked number sent back is not saved; a view is recorded", func(t *testing.T) {
		// An edit form returns the masked number it was shown, with a new label.
		label := "BICICI renamed"
		_, err := svc.Update(ctxFor(agencyA), acc2.ID, financialSvc.UpdatePartyAccountRequest{
			DisplayLabel: &label,
			Details:      map[string]interface{}{"bank_name": "BICICI", "account_number": "••••9999", "account_name": "Awa Koné"},
		}, tenantA, verifierID)
		require.NoError(t, err)
		stored, err := svc.GetByID(ctxFor(agencyA), acc2.ID, tenantA)
		require.NoError(t, err)
		assert.Equal(t, "777788889999", stored.DetailString("account_number"))

		shown, err := svc.RevealDetails(ctxFor(agencyA), acc2.ID, tenantA, verifierID)
		require.NoError(t, err)
		assert.Equal(t, "777788889999", shown.DetailString("account_number"))

		history, err := svc.ListChanges(ctxFor(agencyA), acc2.ID, tenantA)
		require.NoError(t, err)
		require.Len(t, history, 3) // viewed, updated (label only), created
		assert.Equal(t, financialDomain.PartyAccountChangeViewed, history[0].Action)
		assert.Empty(t, history[0].Changes)
		require.NotNil(t, history[0].ChangedBy)
		assert.Equal(t, verifierID, *history[0].ChangedBy)
		assert.Equal(t, financialDomain.PartyAccountChangeUpdated, history[1].Action)
		assert.NotContains(t, history[1].Changes, "account_number")

		// Another agency cannot view it, and nothing is recorded for it.
		_, err = svc.RevealDetails(ctxFor(agencyB), acc2.ID, tenantB, actorID)
		assert.ErrorIs(t, err, financialDomain.ErrPartyAccountNotFound)
	})

	t.Run("number_changed_at: only number edits after creation", func(t *testing.T) {
		changed, err := repo.LatestNumberChanges(ctxFor(agencyA), tenantA, []sharedDomain.ID{acc.ID, acc2.ID})
		require.NoError(t, err)
		assert.Contains(t, changed, acc.ID, "acc's number was edited")
		assert.NotContains(t, changed, acc2.ID, "acc2 was created, renamed and viewed: its number never changed")

		none, err := repo.LatestNumberChanges(ctxFor(agencyB), tenantB, []sharedDomain.ID{acc.ID})
		require.NoError(t, err)
		assert.Empty(t, none, "RLS hides another agency's history")
	})

	t.Run("no account number is stored in clear in the history", func(t *testing.T) {
		var all string
		require.NoError(t, sharedTestDB.QueryRow(
			`SELECT COALESCE(string_agg(changes::text, ' '), '') FROM financial.party_account_changes WHERE tenant_id = $1`, agencyA).Scan(&all))
		for _, secret := range []string{"003395090008", "003395091234", "777788889999"} {
			assert.NotContains(t, all, secret)
		}
		assert.Contains(t, all, "••••1234")
	})

	t.Run("the history is append-only for the application role", func(t *testing.T) {
		assertDenied := func(stmt string, args ...interface{}) {
			t.Helper()
			err := database.RunInTenantTx(ctxFor(agencyA), sharedPilotPool, agencyA.String(), "app_user",
				func(ctx context.Context, tx pgx.Tx) error {
					_, err := tx.Exec(ctx, stmt, args...)
					return err
				})
			require.Error(t, err, stmt)
			assert.Contains(t, err.Error(), "permission denied")
		}
		assertDenied(`UPDATE financial.party_account_changes SET action = 'created' WHERE party_account_id = $1`, acc.ID.String())
		assertDenied(`DELETE FROM financial.party_account_changes WHERE party_account_id = $1`, acc.ID.String())
	})

	t.Run("another agency neither reads nor writes it", func(t *testing.T) {
		_, err := svc.ListChanges(ctxFor(agencyB), acc.ID, tenantB)
		assert.ErrorIs(t, err, financialDomain.ErrPartyAccountNotFound)

		// Straight at the repository, past the service's account check: RLS alone hides the rows.
		rows, err := repo.ListChanges(ctxFor(agencyB), acc.ID, tenantB)
		require.NoError(t, err)
		assert.Empty(t, rows)

		// A row of agency A cannot be written under agency B's tenant context.
		forged := financialDomain.NewPartyAccountChange(&financialDomain.PartyAccount{
			AggregateRoot: sharedDomain.NewAggregateRoot(acc.ID, tenantA, actorID),
		}, financialDomain.PartyAccountChangeUpdated, actorID, nil)
		err = database.RunInTenantTx(ctxFor(agencyB), sharedPilotPool, agencyB.String(), "app_user",
			func(ctx context.Context, _ pgx.Tx) error { return repo.RecordChange(ctx, forged) })
		assert.Error(t, err, "RLS WITH CHECK refuses another tenant's row")
	})
}

// A vendor's bank details are its payout account: the vendor API shows them
// masked, a masked number sent back on update keeps the stored one, a new
// number replaces it, and each change leaves a history row.
func TestVendorBankDetails_MaskedRoundTripAndHistory(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	require.NotNil(t, sharedTestDB, "sharedTestDB must be provisioned by TestMain")

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	defer database.SetExecutionRole(prevRole)

	actor, agency := uuid.New(), uuid.New()
	insertPaymentMethodTenant(t, sharedTestDB, agency, actor, "vendor_bank_"+agency.String()[:8], "west_africa")
	tenantID, actorID := sharedDomain.IDFromUUID(agency), sharedDomain.IDFromUUID(actor)
	ctx := database.ContextWithUserRole(database.ContextWithTenant(context.Background(), agency.String()), "agency_admin")

	accounts := financialRepos.NewPartyAccountRepository(sharedPilotPool, nil)
	vendors := financialRepos.NewVendorRepository(sharedPilotPool, accounts)

	v, err := financialDomain.NewVendor(tenantID, actorID, financialDomain.VendorKindOther, "Ets Koné Plomberie")
	require.NoError(t, err)
	v.BankDetails = &financialDomain.VendorBankDetails{BankName: "SGBCI", AccountNumber: "003300014417", IBAN: "CI93CI0080111300014417"}
	require.NoError(t, vendors.Create(ctx, v))

	read := func() *financialDomain.Vendor {
		got, err := vendors.GetByID(ctx, v.ID, tenantID)
		require.NoError(t, err)
		require.NotNil(t, got.BankDetails)
		return got
	}

	// The API view is masked.
	resp := dto.VendorToResponse(read())
	require.NotNil(t, resp.BankDetails)
	assert.Equal(t, "••••4417", resp.BankDetails.AccountNumber)
	assert.Equal(t, "••••4417", resp.BankDetails.IBAN)
	assert.Equal(t, "SGBCI", resp.BankDetails.BankName)

	// An edit form sends the masked values back with another change: the numbers stay.
	got := read()
	got.BankDetails = &financialDomain.VendorBankDetails{BankName: "SGBCI", AccountNumber: resp.BankDetails.AccountNumber,
		IBAN: resp.BankDetails.IBAN, AccountHolder: "Ets Koné"}
	got.UpdatedBy = actorID
	require.NoError(t, vendors.Update(ctx, got))
	after := read()
	assert.Equal(t, "003300014417", after.BankDetails.AccountNumber)
	assert.Equal(t, "CI93CI0080111300014417", after.BankDetails.IBAN)
	assert.Equal(t, "Ets Koné", after.BankDetails.AccountHolder)

	// A newly typed number replaces the stored one.
	after.BankDetails.AccountNumber = "003300019999"
	after.BankDetails.IBAN = "••••4417"
	require.NoError(t, vendors.Update(ctx, after))
	final := read()
	assert.Equal(t, "003300019999", final.BankDetails.AccountNumber)
	assert.Equal(t, "CI93CI0080111300014417", final.BankDetails.IBAN)

	// Each change is in the account's history: created, then the two edits.
	list, err := accounts.FindActiveByHolder(ctx, financialDomain.HolderTypeVendor, v.ID, tenantID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	history, err := accounts.ListChanges(ctx, list[0].ID, tenantID)
	require.NoError(t, err)
	var actions []string
	for _, c := range history {
		actions = append(actions, string(c.Action))
	}
	assert.Equal(t, []string{"updated", "updated", "created"}, actions)
	assert.NotContains(t, history[1].Changes, "account_number", "the masked round-trip changed no number")
	assert.Equal(t, financialDomain.FieldChange{From: "••••4417", To: "••••9999"}, history[0].Changes["account_number"])
	changed, err := accounts.LatestNumberChanges(ctx, tenantID, []sharedDomain.ID{list[0].ID})
	require.NoError(t, err)
	assert.Contains(t, changed, list[0].ID)
}
