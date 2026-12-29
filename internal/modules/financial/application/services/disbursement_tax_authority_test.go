package services

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeTaxAuthorityPosts struct{ posts map[string]TaxAuthorityPost }

func (f fakeTaxAuthorityPosts) AccountingPost(_ context.Context, _ sharedDomain.ID, code string) (TaxAuthorityPost, bool, error) {
	p, ok := f.posts[code]
	return p, ok, nil
}

func taxAuthorityReq(post string) CreateDisbursementRequest {
	return CreateDisbursementRequest{
		PayeeType:      "tax_authority",
		PayeeID:        sharedDomain.NewID(), // the old form's random id: ignored
		Amount:         sharedDomain.NewMoneyFromMinorUnits(297_000, "XOF"),
		Method:         "bank_transfer",
		AccountingPost: post,
		// On the owners' behalf: the instalments it pays (P0.4b).
		TaxAllocations: []TaxAllocationLine{{ObligationID: sharedDomain.NewID(), FromReserve: 297_000}},
	}
}

// withTaxAllocationFakes wires an allocator and reserves that accept any instalment (the reserve covers it).
func withTaxAllocationFakes(svc *DisbursementService) {
	svc.WithTaxAllocations(newFakeTaxAllocator(), &fakeTaxReserves{reserve: map[sharedDomain.ID]int64{{}: 1 << 40}})
}

func TestDisbursementCreate_TaxAuthority_OnePayeePerAccountingPost(t *testing.T) {
	svc, _, _, resolver, _, _ := newDisbursementSvcFixture(t)
	withTaxAllocationFakes(svc)
	resolver.resolveErr = assert.AnError // the authority has no record: the resolver finds nothing
	svc.SetTaxAuthorityPostResolver(fakeTaxAuthorityPosts{posts: map[string]TaxAuthorityPost{
		"PC-ABJ-NORD": {Code: "PC-ABJ-NORD", Name: "Poste comptable Abidjan Nord", AuthorityName: "DGI"},
	}})
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()

	first, err := svc.Create(context.Background(), taxAuthorityReq("pc-abj-nord"), tenant, user)
	require.NoError(t, err)
	second, err := svc.Create(context.Background(), taxAuthorityReq("PC-ABJ-NORD"), tenant, user)
	require.NoError(t, err)

	want := sharedDomain.TaxAuthorityPayeeID(tenant, "PC-ABJ-NORD")
	assert.Equal(t, want, first.PayeeID, "the payee is the post, not the id the form sent")
	assert.Equal(t, want, second.PayeeID, "every payment to the post shares the payee")

	var snap map[string]any
	require.NoError(t, json.Unmarshal(first.PayeeSnapshot, &snap))
	assert.Equal(t, "PC-ABJ-NORD", snap["accounting_post"])
	assert.Equal(t, "Poste comptable Abidjan Nord", snap["accounting_post_name"])
	assert.Equal(t, "DGI — Poste comptable Abidjan Nord", snap["name"])
	assert.NotContains(t, snap, "default_name")
}

func TestDisbursementCreate_TaxAuthority_WithoutPostIsTheAuthority(t *testing.T) {
	svc, _, _, _, _, _ := newDisbursementSvcFixture(t)
	withTaxAllocationFakes(svc)
	tenant := sharedDomain.NewID()
	d, err := svc.Create(context.Background(), taxAuthorityReq(""), tenant, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, sharedDomain.TaxAuthorityPayeeID(tenant, ""), d.PayeeID, "stable even without a post")
	assert.Equal(t, domain.PayeeTypeTaxAuthority, d.PayeeType)
}

func TestDisbursementCreate_TaxAuthority_PostErrors(t *testing.T) {
	svc, _, _, _, _, _ := newDisbursementSvcFixture(t)
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()

	_, err := svc.Create(context.Background(), taxAuthorityReq("PC-X"), tenant, user)
	assert.ErrorIs(t, err, ErrTaxAuthorityPostsUnavailable, "no pack lookup wired")

	svc.SetTaxAuthorityPostResolver(fakeTaxAuthorityPosts{posts: map[string]TaxAuthorityPost{}})
	_, err = svc.Create(context.Background(), taxAuthorityReq("PC-X"), tenant, user)
	assert.ErrorIs(t, err, ErrTaxAuthorityPostUnknown)

	owner := validCreateReq()
	owner.AccountingPost = "PC-X"
	_, err = svc.Create(context.Background(), owner, tenant, user)
	assert.ErrorIs(t, err, ErrAccountingPostOnlyForTaxAuthority)
}
