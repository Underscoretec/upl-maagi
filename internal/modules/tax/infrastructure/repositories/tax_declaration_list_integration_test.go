//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// declListSeed inserts the rows the Declarations screen query reads, with plain SQL.
type declListSeed struct {
	t      *testing.T
	pool   *pgxpool.Pool
	tenant sharedDomain.ID
	user   sharedDomain.ID
}

func (s declListSeed) exec(sql string, args ...any) {
	s.t.Helper()
	_, err := s.pool.Exec(context.Background(), sql, args...)
	require.NoError(s.t, err, sql)
}

func (s declListSeed) person(code, first, last, salutation string) {
	s.exec(`INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, email, created_by, owner_code, salutation)
		VALUES (gen_random_uuid(), $1::uuid, 'individual', $2, $3, $4, $5::uuid, $6, $7)`,
		s.tenant.String(), first, last, code+"@example.com", s.user.String(), code, salutation)
}

func (s declListSeed) company(code, name, salutation string) {
	s.exec(`INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, email, created_by, owner_code, salutation)
		VALUES (gen_random_uuid(), $1::uuid, 'company', $2, $3, $4::uuid, $5, $6)`,
		s.tenant.String(), name, code+"@example.com", s.user.String(), code, salutation)
}

func (s declListSeed) account(ownerCode string) sharedDomain.ID {
	id := sharedDomain.NewID()
	var code any
	if ownerCode != "" {
		code = ownerCode
	}
	s.exec(`INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id, owner_code) VALUES ($1::uuid, $2::uuid, $3::uuid, $4)`,
		id.String(), s.tenant.String(), sharedDomain.NewID().String(), code)
	return id
}

func (s declListSeed) property(title, code string) sharedDomain.ID {
	id := sharedDomain.NewID()
	s.exec(`INSERT INTO property.properties (id, tenant_id, title, property_type, city, country, owner_id, created_by, property_code)
		VALUES ($1::uuid, $2::uuid, $3, 'apartment', 'Abidjan', 'CI', $4::uuid, $5::uuid, $6)`,
		id.String(), s.tenant.String(), title, sharedDomain.NewID().String(), s.user.String(), code)
	return id
}

func (s declListSeed) declaration(account sharedDomain.ID, property *sharedDomain.ID, propertyCode, number, taxCenter string, year int) sharedDomain.ID {
	id := sharedDomain.NewID()
	var prop, pcode any
	if property != nil {
		prop = property.String()
	}
	if propertyCode != "" {
		pcode = propertyCode
	}
	s.exec(`INSERT INTO tax.tax_declarations (id, tenant_id, tax_account_id, property_id, property_code, declaration_number,
			declaration_type, tax_year, period_start, period_end, filing_date, filing_deadline, tax_center, filing_reference,
			declared_amount, assessed_amount, created_by)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, $6, 'annual', $7::int,
			make_date($7::int, 1, 1), make_date($7::int, 12, 31), make_date($7::int, 1, 10), make_date($7::int, 4, 30), $8, $9,
			'{"amount": 400000, "currency": "XOF"}', '{"amount": 400000, "currency": "XOF"}', $10::uuid)`,
		id.String(), s.tenant.String(), account.String(), prop, pcode, number, year, taxCenter, "FR-"+number, s.user.String())
	return id
}

func (s declListSeed) installment(account sharedDomain.ID, year, quarter int, due time.Time, amount, paid int64) {
	s.exec(`INSERT INTO tax.tax_installments (tenant_id, tax_account_id, installment_number, quarter, tax_year, due_date, amount, paid_amount, created_by)
		VALUES ($1::uuid, $2::uuid, $3::int, $3::int, $4::int, $5, jsonb_build_object('amount', $6::bigint, 'currency', 'XOF'),
			jsonb_build_object('amount', $7::bigint, 'currency', 'XOF'), $8::uuid)`,
		s.tenant.String(), account.String(), quarter, year, due, amount, paid, s.user.String())
}

// legal opens a legal proceeding on a tax account. Proceedings reference tax.tax_accounts, so a
// row with the same id is created there first.
func (s declListSeed) legal(account sharedDomain.ID, caseType, status string) {
	s.exec(`INSERT INTO tax.tax_accounts (id, tenant_id, property_id, owner_id, tax_identifier, country, current_tax_year,
			tax_period_start, tax_period_end, created_by)
		VALUES ($1::uuid, $2::uuid, gen_random_uuid(), gen_random_uuid(), $3, 'CI', 2026, '2026-01-01', '2026-12-31', $4::uuid)
		ON CONFLICT (id) DO NOTHING`,
		account.String(), s.tenant.String(), "TID-"+account.String()[:8], s.user.String())
	s.exec(`INSERT INTO tax.tax_legal_proceedings (tenant_id, tax_account_id, case_number, case_type, initiated_by, tax_authority,
			status, filing_date, created_by)
		VALUES ($1::uuid, $2::uuid, $3, $4, 'DGI', 'DGI', $5, '2026-04-01', $6::uuid)`,
		s.tenant.String(), account.String(), "CASE-"+sharedDomain.NewID().String()[:8], caseType, status, s.user.String())
}

func declIDs(rows []DeclarationListRow) []sharedDomain.ID {
	out := make([]sharedDomain.ID, len(rows))
	for i, r := range rows {
		out[i] = r.ID
	}
	return out
}

// The Declarations screen query filters, searches, counts and pages on the server, works out
// the payment status exactly like domain.DeclarationPaymentStatus, and never reads another
// tenant's rows.
func TestSqlcTaxDeclarationRepository_ListPage_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()

	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err)
	defer pool.Close()

	asOf := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	q := func(m, d int) time.Time { return time.Date(2026, time.Month(m), d, 0, 0, 0, 0, time.UTC) }

	tenantA := sharedDomain.NewID()
	a := declListSeed{t: t, pool: pool, tenant: tenantA, user: sharedDomain.NewID()}
	a.person("OWN-A", "Affoue", "Kouamé", "mrs")
	a.company("OWN-B", "SCI Zébu", "mr") // a company's stored title is its manager's: never shown
	acctA, acctB, acctC := a.account("OWN-A"), a.account("OWN-B"), a.account("")
	villa, immeuble := a.property("Villa Cocody", "PA-1"), a.property("Immeuble Marcory", "PA-2")

	dA1 := a.declaration(acctA, &villa, "", "D-A1", "Plateau", 2026)
	dA2 := a.declaration(acctA, &immeuble, "", "D-A2", "Plateau", 2026)
	dB1 := a.declaration(acctB, nil, "PB-1", "D-B1", "Cocody", 2026)
	dC1 := a.declaration(acctC, nil, "", "D-C1", "Cocody", 2026)
	d2025 := a.declaration(acctA, &villa, "", "D-A1-2025", "Plateau", 2025)

	// acctA: Q1 paid, Q2 due within 30 days, Q3/Q4 future → partial.
	a.installment(acctA, 2026, 1, q(3, 15), 100000, 100000)
	a.installment(acctA, 2026, 2, q(6, 15), 100000, 0)
	a.installment(acctA, 2026, 3, q(9, 15), 100000, 0)
	a.installment(acctA, 2026, 4, q(12, 15), 100000, 0)
	// acctB: Q1 unpaid and past due → overdue.
	a.installment(acctB, 2026, 1, q(3, 15), 100000, 0)
	// acctC: Q1, Q2 paid, Q3 part paid (not yet due), Q4 future → paid.
	a.installment(acctC, 2026, 1, q(3, 15), 100000, 100000)
	a.installment(acctC, 2026, 2, q(6, 15), 100000, 100000)
	a.installment(acctC, 2026, 3, q(9, 15), 100000, 20000)
	a.installment(acctC, 2026, 4, q(12, 15), 100000, 0)
	// A 2025 installment of acctA must not count for 2026.
	a.installment(acctA, 2025, 1, time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC), 100000, 0)

	a.legal(acctB, "collection", "open")
	a.legal(acctC, "audit", "closed") // closed: not an active proceeding

	// Another tenant reusing the same owner code and tax centre.
	tenantB := sharedDomain.NewID()
	b := declListSeed{t: t, pool: pool, tenant: tenantB, user: sharedDomain.NewID()}
	b.person("OWN-A", "Autre", "Kouamé", "mr")
	acctBX := b.account("OWN-A")
	dBX := b.declaration(acctBX, nil, "PX-1", "D-X1", "Plateau", 2026)

	repo := NewSqlcTaxDeclarationRepository(pool)
	instRepo := NewSqlcTaxInstallmentRepository(pool)
	ctxFor := func(tenant sharedDomain.ID) context.Context {
		return sharedb.ContextWithUserRole(sharedb.ContextWithTenant(context.Background(), tenant.String()), "agency_admin")
	}
	ctxA := ctxFor(tenantA)
	list := func(f DeclarationListFilter) *DeclarationListPage {
		t.Helper()
		f.TenantID, f.Year, f.AsOf = tenantA, 2026, asOf
		if f.Limit == 0 {
			f.Limit = 20
		}
		page, err := repo.ListPage(ctxA, f)
		require.NoError(t, err)
		return page
	}
	allCounts := DeclarationStatusCounts{Paid: 1, Partial: 2, Due: 0, Overdue: 1}

	t.Run("paging, order, owner and counts", func(t *testing.T) {
		p1 := list(DeclarationListFilter{Limit: 2})
		assert.EqualValues(t, 4, p1.Total)
		assert.Equal(t, allCounts, p1.Counts)
		require.Len(t, p1.Rows, 2)
		assert.Equal(t, []sharedDomain.ID{dA1, dA2}, declIDs(p1.Rows))
		r := p1.Rows[0]
		assert.Equal(t, "Affoue Kouamé", r.OwnerName)
		assert.Equal(t, "mrs", r.OwnerSalutation)
		assert.Equal(t, "OWN-A", r.OwnerCode)
		assert.Equal(t, "Villa Cocody", r.PropertyName)
		assert.Equal(t, "PA-1", r.PropertyCode)
		assert.Equal(t, "partial", r.PaymentStatus)
		assert.EqualValues(t, 2, r.OwnerDeclarationCount)
		assert.Equal(t, int64(400000), r.DeclaredAmount.Amount)
		assert.Empty(t, r.LegalCaseType)

		p2 := list(DeclarationListFilter{Limit: 2, Offset: 2})
		assert.EqualValues(t, 4, p2.Total)
		require.Len(t, p2.Rows, 2)
		assert.Equal(t, []sharedDomain.ID{dB1, dC1}, declIDs(p2.Rows)) // no owner name sorts last
		assert.Equal(t, "SCI Zébu", p2.Rows[0].OwnerName)
		assert.Equal(t, "", p2.Rows[0].OwnerSalutation, "no title for a company")
		assert.Equal(t, "PB-1", p2.Rows[0].PropertyCode)
		assert.Equal(t, "overdue", p2.Rows[0].PaymentStatus)
		assert.Equal(t, "collection", p2.Rows[0].LegalCaseType)
		assert.Equal(t, "", p2.Rows[1].OwnerName)
		assert.Equal(t, "paid", p2.Rows[1].PaymentStatus)
		assert.Empty(t, p2.Rows[1].LegalCaseType, "a closed proceeding is not active")

		// Past the end: no rows, numbers still there.
		p3 := list(DeclarationListFilter{Limit: 2, Offset: 4})
		assert.Empty(t, p3.Rows)
		assert.EqualValues(t, 4, p3.Total)
		assert.Equal(t, allCounts, p3.Counts)
	})

	t.Run("search is accent and case insensitive", func(t *testing.T) {
		cases := map[string][]sharedDomain.ID{
			"kouame":  {dA1, dA2},
			"ZEBU":    {dB1},
			"own-b":   {dB1},
			"villa":   {dA1},
			"pa-2":    {dA2},
			"d-c1":    {dC1},
			"FR-D-A2": {dA2},
			"plateau": {dA1, dA2},
			"nobody":  {},
			"100%":    {}, // LIKE wildcards are matched literally
			"a_1":     {}, // so is the underscore
		}
		for search, want := range cases {
			page := list(DeclarationListFilter{Search: search})
			assert.ElementsMatch(t, want, declIDs(page.Rows), search)
			assert.EqualValues(t, len(want), page.Total, search)
		}
		// Counts follow the search.
		page := list(DeclarationListFilter{Search: "kouame"})
		assert.Equal(t, DeclarationStatusCounts{Partial: 2}, page.Counts)
	})

	t.Run("status filters rows but not counts", func(t *testing.T) {
		for status, want := range map[string][]sharedDomain.ID{
			"partial": {dA1, dA2}, "overdue": {dB1}, "paid": {dC1}, "due": {},
		} {
			page := list(DeclarationListFilter{Status: status})
			assert.ElementsMatch(t, want, declIDs(page.Rows), status)
			assert.EqualValues(t, len(want), page.Total, status)
			assert.Equal(t, allCounts, page.Counts, status)
		}
		page := list(DeclarationListFilter{Status: "partial"})
		assert.EqualValues(t, 2, page.Rows[0].OwnerDeclarationCount)
	})

	t.Run("quarter, tax centre, legal status, owner code", func(t *testing.T) {
		assert.ElementsMatch(t, []sharedDomain.ID{dA1, dA2, dC1}, declIDs(list(DeclarationListFilter{Quarter: 2}).Rows))
		assert.ElementsMatch(t, []sharedDomain.ID{dA1, dA2, dB1, dC1}, declIDs(list(DeclarationListFilter{Quarter: 1}).Rows))
		assert.Empty(t, list(DeclarationListFilter{Quarter: 4}).Rows)

		cocody := list(DeclarationListFilter{TaxCenter: "Cocody"})
		assert.ElementsMatch(t, []sharedDomain.ID{dB1, dC1}, declIDs(cocody.Rows))
		assert.Equal(t, DeclarationStatusCounts{Paid: 1, Overdue: 1}, cocody.Counts)

		assert.ElementsMatch(t, []sharedDomain.ID{dA1, dA2, dC1}, declIDs(list(DeclarationListFilter{LegalStatus: "none"}).Rows))
		assert.ElementsMatch(t, []sharedDomain.ID{dB1}, declIDs(list(DeclarationListFilter{LegalStatus: "collection"}).Rows))
		assert.Empty(t, list(DeclarationListFilter{LegalStatus: "audit"}).Rows)

		assert.ElementsMatch(t, []sharedDomain.ID{dA1, dA2}, declIDs(list(DeclarationListFilter{OwnerCode: "OWN-A"}).Rows))

		combined := list(DeclarationListFilter{TaxCenter: "Plateau", Quarter: 2, Search: "marcory"})
		assert.Equal(t, []sharedDomain.ID{dA2}, declIDs(combined.Rows))
		assert.EqualValues(t, 1, combined.Rows[0].OwnerDeclarationCount)
	})

	t.Run("year scoping", func(t *testing.T) {
		page, err := repo.ListPage(ctxA, DeclarationListFilter{TenantID: tenantA, Year: 2025, AsOf: asOf, Limit: 20})
		require.NoError(t, err)
		assert.Equal(t, []sharedDomain.ID{d2025}, declIDs(page.Rows))
		assert.Equal(t, "overdue", page.Rows[0].PaymentStatus)
	})

	t.Run("SQL status matches the domain rule", func(t *testing.T) {
		page := list(DeclarationListFilter{})
		accounts := []sharedDomain.ID{acctA, acctB, acctC}
		byAccount, err := instRepo.FindByTaxAccountsAndYear(ctxA, tenantA, 2026, accounts)
		require.NoError(t, err)
		require.Len(t, byAccount[acctA], 4)
		for i, inst := range byAccount[acctA] {
			assert.Equal(t, 2026, inst.TaxYear)
			assert.Equal(t, i+1, inst.InstallmentNumber, "screen order")
		}
		for _, r := range page.Rows {
			assert.Equal(t, taxDomain.DeclarationPaymentStatus(byAccount[r.TaxAccountID], asOf), r.PaymentStatus, r.DeclarationNumber)
		}
	})

	t.Run("tenant isolation", func(t *testing.T) {
		page := list(DeclarationListFilter{Search: "kouame"})
		assert.NotContains(t, declIDs(page.Rows), dBX)
		page = list(DeclarationListFilter{OwnerCode: "OWN-A"})
		for _, r := range page.Rows {
			assert.Equal(t, "Affoue Kouamé", r.OwnerName, "owner resolved within the tenant")
		}

		ctxB := ctxFor(tenantB)
		pageB, err := repo.ListPage(ctxB, DeclarationListFilter{TenantID: tenantB, Year: 2026, AsOf: asOf, Limit: 20})
		require.NoError(t, err)
		assert.Equal(t, []sharedDomain.ID{dBX}, declIDs(pageB.Rows))
		assert.Equal(t, "Autre Kouamé", pageB.Rows[0].OwnerName)
		assert.Equal(t, DeclarationStatusCounts{Due: 1}, pageB.Counts, "no installments: due")
		assert.EqualValues(t, 1, pageB.Total)

		other, err := instRepo.FindByTaxAccountsAndYear(ctxB, tenantB, 2026, []sharedDomain.ID{acctA})
		require.NoError(t, err)
		assert.Empty(t, other[acctA], "another tenant's installments are not returned")

		centersA, err := repo.ListTaxCenters(ctxA, tenantA, 2026)
		require.NoError(t, err)
		assert.Equal(t, []string{"Cocody", "Plateau"}, centersA)
		centersB, err := repo.ListTaxCenters(ctxB, tenantB, 2026)
		require.NoError(t, err)
		assert.Equal(t, []string{"Plateau"}, centersB)
	})
}

// A taxpayer profile created by the app (not by an import) has the owner's id and no owner code: the
// list still names the owner, takes the code from the owner, finds them by name and filters by code.
func TestSqlcTaxDeclarationList_OwnerFromProfileWithoutCode_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()
	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err)
	defer pool.Close()

	tenant := sharedDomain.NewID()
	s := declListSeed{t: t, pool: pool, tenant: tenant, user: sharedDomain.NewID()}
	owner, account := sharedDomain.NewID(), sharedDomain.NewID()
	s.exec(`INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, email, created_by, owner_code, salutation)
		VALUES ($1::uuid, $2::uuid, 'individual', 'Adjoua', 'N''Guessan', 'adjoua@example.com', $3::uuid, 'OWN-Z', 'mrs')`,
		owner.String(), tenant.String(), s.user.String())
	s.exec(`INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id) VALUES ($1::uuid, $2::uuid, $3::uuid)`,
		account.String(), tenant.String(), owner.String())
	decl := s.declaration(account, nil, "", "D-Z1", "Plateau", 2026)

	repo := NewSqlcTaxDeclarationRepository(pool)
	ctx := sharedb.ContextWithUserRole(sharedb.ContextWithTenant(context.Background(), tenant.String()), "agency_admin")
	list := func(f DeclarationListFilter) *DeclarationListPage {
		t.Helper()
		f.TenantID, f.Year, f.AsOf, f.Limit = tenant, 2026, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), 20
		page, err := repo.ListPage(ctx, f)
		require.NoError(t, err)
		return page
	}

	all := list(DeclarationListFilter{})
	require.Len(t, all.Rows, 1)
	assert.Equal(t, "Adjoua N'Guessan", all.Rows[0].OwnerName)
	assert.Equal(t, "mrs", all.Rows[0].OwnerSalutation)
	assert.Equal(t, "OWN-Z", all.Rows[0].OwnerCode)
	assert.Equal(t, []sharedDomain.ID{decl}, declIDs(list(DeclarationListFilter{Search: "nguessan"}).Rows))
	assert.Equal(t, []sharedDomain.ID{decl}, declIDs(list(DeclarationListFilter{OwnerCode: "OWN-Z"}).Rows))
}
