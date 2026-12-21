//go:build integration

package repositories_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/countrypack"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// Property tax redesign §6.2 part 5 (P1.1 WH-c): withheld rent invoices become proof requests per lease,
// owner and owner instalment date; documents move them to received and the agency verifies them. Against
// real Postgres with FORCE RLS, through the sqlc reader, repository and service.

func seedWithheldLease(t *testing.T, pool *pgxpool.Pool, tenant sharedDomain.ID, ownerType string) sharedDomain.ID {
	t.Helper()
	ctx := context.Background()
	owner, prop, lease := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	_, err := pool.Exec(ctx, `INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, company_name, email, created_by, owner_code)
		VALUES ($1,$2,$3,'Awa','Koné','SCI Palmiers',$4,$2,$5)`, owner.String(), tenant.String(), ownerType, owner.String()+"@x.test", "P-"+owner.String()[:6])
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO property.properties (id, tenant_id, title, property_type, city, country, owner_id, created_by, property_code)
		VALUES ($1,$2,'Offices Plateau','commercial','Abidjan','CI',$3,$2,$4)`, prop.String(), tenant.String(), owner.String(), "PR-"+prop.String()[:6])
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO rental.leases (id, tenant_id, lease_number, property_id, lease_type, start_date, end_date, created_by, monthly_rent, security_deposit, withholding_from)
		VALUES ($1,$2,$3,$4,'commercial','2026-01-01','2027-12-31',$2,'{"amount":500000,"currency":"XOF"}','{"amount":0,"currency":"XOF"}','2026-01-01')`,
		lease.String(), tenant.String(), "L-"+lease.String()[:8], prop.String())
	require.NoError(t, err)
	return lease
}

func seedWithheldInvoice(t *testing.T, pool *pgxpool.Pool, tenant, lease sharedDomain.ID, month time.Month, withheld int64, status string) {
	t.Helper()
	ctx := context.Background()
	inv := sharedDomain.NewID()
	start := time.Date(2026, month, 1, 0, 0, 0, 0, time.UTC)
	_, err := pool.Exec(ctx, `INSERT INTO financial.invoices (id, tenant_id, invoice_number, invoice_type, issue_date, due_date,
			created_by, lease_id, billing_role, period_start, period_end, status, currency)
		VALUES ($1, $2, $3, 'rental', $4::date, $4::date, $2, $5, 'recurring', $4::date, $6::date, $7, 'XOF')`,
		inv.String(), tenant.String(), "INV-"+inv.String()[:8], start, lease.String(), start.AddDate(0, 1, -1), status)
	require.NoError(t, err)
	for _, line := range []struct {
		code, kind string
		amount     int64
	}{{"rent", "rent", 500000}, {"rent_withholding", "rent_withholding", -withheld}} {
		_, err = pool.Exec(ctx, `INSERT INTO financial.invoice_items (id, invoice_id, item_type, description, quantity, unit_price, tax_rate,
				unit_price_json, total_price, tax_amount_json, code, kind, display_order, created_by, updated_by, tenant_id)
			VALUES (gen_random_uuid(), $1, $2, $2, 1, $3::bigint, 0, jsonb_build_object('amount', $3::bigint, 'currency', 'XOF'),
				jsonb_build_object('amount', $3::bigint, 'currency', 'XOF'), '{"amount":0,"currency":"XOF"}', $4, $2, 0, $5, $5, $5)`,
			inv.String(), line.kind, line.amount, line.code, tenant.String())
		require.NoError(t, err)
	}
}

func loadCIRuleSetsForTest(t *testing.T) {
	t.Helper()
	raw, err := os.ReadFile("../../../../../configs/reference/country_profiles.json")
	require.NoError(t, err)
	pack, err := countrypack.Load(raw, "CI")
	require.NoError(t, err)
	taxDomain.SetCountryRuleSets(map[string][]taxDomain.RuleSet{"CI": pack.RuleSets})
}

func TestWithholdingProofs_Integration(t *testing.T) {
	pool, closeFn := xFiscalPool(t)
	defer closeFn()
	loadCIRuleSetsForTest(t)
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := xTenantCtx(tenant)
	// The seeded invoices use synthetic user ids: drop the invoice tables' foreign keys (the test checks the
	// withholding reads, not referential integrity).
	_, err := pool.Exec(context.Background(), `DO $$ DECLARE r record; BEGIN
	  FOR r IN SELECT conname, conrelid::regclass::text AS tbl FROM pg_constraint
	    WHERE contype = 'f' AND conrelid IN ('financial.invoices'::regclass, 'financial.invoice_items'::regclass)
	  LOOP EXECUTE 'ALTER TABLE ' || r.tbl || ' DROP CONSTRAINT ' || quote_ident(r.conname); END LOOP;
	END $$;`)
	require.NoError(t, err)

	company := seedWithheldLease(t, pool, tenant, "company")
	for _, m := range []time.Month{time.January, time.February, time.March} {
		seedWithheldInvoice(t, pool, tenant, company, m, 75000, "paid")
	}
	seedWithheldInvoice(t, pool, tenant, company, time.April, 75000, "cancelled") // not counted
	person := seedWithheldLease(t, pool, tenant, "individual")
	seedWithheldInvoice(t, pool, tenant, person, time.July, 60000, "sent")

	reader := repositories.NewSqlcRentWithholdingReader(pool)
	rows, err := reader.ListWithheldRent(ctx, tenant)
	require.NoError(t, err)
	require.Len(t, rows, 4, "issued invoices only")
	assert.Equal(t, "SCI Palmiers", rows[0].OwnerName)
	assert.Equal(t, "Offices Plateau", rows[0].PropertyName)

	svc := services.NewWithholdingProofService(repositories.NewSqlcWithholdingProofRepository(pool), reader,
		func(context.Context, sharedDomain.ID) string { return "CI" }).WithCredits(repositories.NewSqlcTaxCreditRepository(pool))
	page, err := svc.List(ctx, tenant, interfaces.WithholdingProofFilter{})
	require.NoError(t, err)
	require.Len(t, page.Items, 3)
	assert.Zero(t, page.Unresolved)

	byLeaseDue := map[string]services.WithholdingProofResponse{}
	for _, p := range page.Items {
		byLeaseDue[p.LeaseID.String()+p.DueDate] = p
	}
	march := byLeaseDue[company.String()+"2026-03-15"]
	assert.Equal(t, int64(150000), march.Amount, "January and February are due by the company owner's 15 March instalment")
	assert.Equal(t, 2, march.InvoiceCount)
	assert.Equal(t, taxDomain.WithholdingProofExpected, march.Status)
	assert.Equal(t, []string{"payment_receipt", "withholding_certificate"}, march.Required)
	assert.Equal(t, int64(75000), byLeaseDue[company.String()+"2026-06-15"].Amount)
	assert.Equal(t, int64(60000), byLeaseDue[person.String()+"2026-09-15"].Amount, "an individual owner's September instalment")

	// Listing again changes nothing (derivation is idempotent).
	again, err := svc.List(ctx, tenant, interfaces.WithholdingProofFilter{})
	require.NoError(t, err)
	assert.Len(t, again.Items, 3)

	// Documents, then verification.
	_, err = svc.Verify(ctx, tenant, march.ID, user)
	assert.Error(t, err, "nothing to verify")
	_, err = svc.AddDocument(ctx, tenant, march.ID, user, services.AddWithholdingProofDocumentInput{ProofCode: "invoice", FileID: sharedDomain.NewID().String()})
	assert.Error(t, err, "unknown proof code")

	amount := int64(150000)
	got, err := svc.AddDocument(ctx, tenant, march.ID, user, services.AddWithholdingProofDocumentInput{
		ProofCode: "payment_receipt", FileID: sharedDomain.NewID().String(), Reference: "QUIT26030912345", Amount: &amount})
	require.NoError(t, err)
	assert.Equal(t, taxDomain.WithholdingProofPartial, got.Status)
	require.Len(t, got.Invoices, 2)

	got, err = svc.AddDocument(ctx, tenant, march.ID, user, services.AddWithholdingProofDocumentInput{
		ProofCode: "withholding_certificate", FileID: sharedDomain.NewID().String()})
	require.NoError(t, err)
	assert.Equal(t, taxDomain.WithholdingProofReceived, got.Status)
	require.Len(t, got.Documents, 2)

	got, err = svc.RemoveDocument(ctx, tenant, march.ID, got.Documents[1].ID)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.WithholdingProofPartial, got.Status)
	got, err = svc.AddDocument(ctx, tenant, march.ID, user, services.AddWithholdingProofDocumentInput{
		ProofCode: "withholding_certificate", FileID: sharedDomain.NewID().String()})
	require.NoError(t, err)

	got, err = svc.Verify(ctx, tenant, march.ID, user)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.WithholdingProofCredited, got.Status, "a verified proof becomes a credit on the owner's tax")
	require.NotNil(t, got.VerifiedBy)
	require.Len(t, got.Credits, 1)
	assert.Equal(t, 2026, got.Credits[0].FiscalYear)
	assert.Equal(t, int64(150000), got.Credits[0].Amount)
	_, err = svc.AddDocument(ctx, tenant, march.ID, user, services.AddWithholdingProofDocumentInput{ProofCode: "payment_receipt", FileID: sharedDomain.NewID().String()})
	assert.Error(t, err, "a verified proof is locked")

	// A re-list keeps the verification.
	again, err = svc.List(ctx, tenant, interfaces.WithholdingProofFilter{Status: string(taxDomain.WithholdingProofCredited)})
	require.NoError(t, err)
	require.Len(t, again.Items, 1)
	assert.Equal(t, march.ID, again.Items[0].ID)

	// Cancelling the June invoice removes the June request (expected, no document); the verified one stays.
	_, err = pool.Exec(context.Background(), `UPDATE financial.invoices SET status = 'cancelled' WHERE lease_id = $1 AND period_start = '2026-03-01'`, company.String())
	require.NoError(t, err)
	again, err = svc.List(ctx, tenant, interfaces.WithholdingProofFilter{})
	require.NoError(t, err)
	assert.Len(t, again.Items, 2, "the June request had no invoice left")

	// Another tenant sees none of it.
	other := sharedDomain.NewID()
	empty, err := svc.List(xTenantCtx(other), other, interfaces.WithholdingProofFilter{})
	require.NoError(t, err)
	assert.Empty(t, empty.Items)
}

type fakeRequestContacts struct{ contact *services.WithholdingRequestContact }

func (f fakeRequestContacts) RenterContact(context.Context, sharedDomain.ID, sharedDomain.ID) (*services.WithholdingRequestContact, error) {
	return f.contact, nil
}

type fakeRequestAgency struct{}

func (fakeRequestAgency) AgencyName(context.Context, sharedDomain.ID) (string, error) { return "Agence Plateau", nil }

type fakeRequestRenderer struct{}

func (fakeRequestRenderer) RenderWithholdingRequest(_ context.Context, _ sharedDomain.ID, variant, lang string, data map[string]interface{}) (string, error) {
	req := data["request"].(map[string]interface{})
	return "<title>" + variant + " " + lang + "</title>" + req["amount"].(string) + " " + req["dueDate"].(string), nil
}

type fakeRequestChannel struct {
	name string
	fail bool
	sent []string
}

func (c *fakeRequestChannel) Channel() string { return c.name }

func (c *fakeRequestChannel) SendWithholdingRequest(_ context.Context, _ sharedDomain.ID, _ services.WithholdingRequestContact, subject, body string) error {
	if c.fail {
		return assert.AnError
	}
	c.sent = append(c.sent, subject+"|"+body)
	return nil
}

// The official request: sent once when the owner's instalment date passed with proof missing (email, and
// WhatsApp, else SMS), logged per channel, never twice; a manual request is possible before the date.
func TestWithholdingProofRequests_Integration(t *testing.T) {
	pool, closeFn := xFiscalPool(t)
	defer closeFn()
	loadCIRuleSetsForTest(t)
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := xTenantCtx(tenant)
	_, err := pool.Exec(context.Background(), `DO $$ DECLARE r record; BEGIN
	  FOR r IN SELECT conname, conrelid::regclass::text AS tbl FROM pg_constraint
	    WHERE contype = 'f' AND conrelid IN ('financial.invoices'::regclass, 'financial.invoice_items'::regclass)
	  LOOP EXECUTE 'ALTER TABLE ' || r.tbl || ' DROP CONSTRAINT ' || quote_ident(r.conname); END LOOP;
	END $$;`)
	require.NoError(t, err)
	company := seedWithheldLease(t, pool, tenant, "company")
	seedWithheldInvoice(t, pool, tenant, company, time.January, 75000, "paid")   // due 15 March 2026
	seedWithheldInvoice(t, pool, tenant, company, time.November, 75000, "paid") // due 15 March 2027

	email, whatsapp, sms := &fakeRequestChannel{name: "email"}, &fakeRequestChannel{name: "whatsapp", fail: true}, &fakeRequestChannel{name: "sms"}
	svc := services.NewWithholdingProofService(repositories.NewSqlcWithholdingProofRepository(pool), repositories.NewSqlcRentWithholdingReader(pool),
		func(context.Context, sharedDomain.ID) string { return "CI" }).
		WithRequests(fakeRequestContacts{contact: &services.WithholdingRequestContact{AddressedAs: "M. Kouassi", Email: "acme@example.com", Phone: "+2250700000000", Language: "fr"}},
			fakeRequestAgency{}, fakeRequestRenderer{}, sms, whatsapp, email)

	today := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	sent, failed, err := svc.SendDueRequests(ctx, tenant, today)
	require.NoError(t, err)
	assert.Equal(t, 1, sent, "only the March request is past its date")
	assert.Zero(t, failed)
	require.Len(t, email.sent, 1)
	assert.Equal(t, "email fr|<title>email fr</title>75 000 F CFA 15/03/2026", email.sent[0])
	require.Len(t, sms.sent, 1, "WhatsApp failed, so SMS took over")

	page, err := svc.List(ctx, tenant, interfaces.WithholdingProofFilter{Status: string(taxDomain.WithholdingProofRequested)})
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	march := page.Items[0]
	assert.Equal(t, "2026-03-15", march.DueDate)
	detail, err := svc.Get(ctx, tenant, march.ID)
	require.NoError(t, err)
	require.Len(t, detail.Requests, 3, "email sent, WhatsApp failed, SMS sent")
	statuses := map[string]string{}
	for _, r := range detail.Requests {
		statuses[r.Channel] = r.Status
		assert.False(t, r.Manual)
	}
	assert.Equal(t, map[string]string{"email": "sent", "whatsapp": "failed", "sms": "sent"}, statuses)

	// No reminders: the next day's check sends nothing.
	sent, _, err = svc.SendDueRequests(ctx, tenant, today.AddDate(0, 0, 1))
	require.NoError(t, err)
	assert.Zero(t, sent)
	assert.Len(t, email.sent, 1)

	// The agency can send the next one by hand before its date.
	all, err := svc.List(ctx, tenant, interfaces.WithholdingProofFilter{Status: string(taxDomain.WithholdingProofExpected)})
	require.NoError(t, err)
	require.Len(t, all.Items, 1)
	manual, err := svc.SendRequest(ctx, tenant, all.Items[0].ID, &user)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.WithholdingProofRequested, manual.Status)
	assert.True(t, manual.Requests[0].Manual)

	// Nobody to reach: no address on any channel.
	none := services.NewWithholdingProofService(repositories.NewSqlcWithholdingProofRepository(pool), repositories.NewSqlcRentWithholdingReader(pool),
		func(context.Context, sharedDomain.ID) string { return "CI" }).
		WithRequests(fakeRequestContacts{contact: &services.WithholdingRequestContact{}}, fakeRequestAgency{}, fakeRequestRenderer{}, &fakeRequestChannel{name: "email"})
	_, err = none.SendRequest(ctx, tenant, march.ID, &user)
	assert.Error(t, err)
}
