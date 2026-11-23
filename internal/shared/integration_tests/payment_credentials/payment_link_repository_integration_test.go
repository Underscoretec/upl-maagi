//go:build integration

package payment_credentials

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

// A public token resolves through the SECURITY DEFINER lookup with NO tenant
// context, and the link is then read under the owning tenant's RLS scope.
func TestPaymentLinkRepository_ResolveWithoutTenantContextIntegration(t *testing.T) {
	f := newFixture(t)
	repo := repositories.NewPaymentLinkRepository(f.pool)
	link, token, err := domain.NewPaymentLink(f.tenA, shared.NewID(), shared.NewID(), shared.NewID(), "email", time.Hour, time.Now())
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctxFor(f.tenA), link))

	got, err := repo.FindByTokenHash(context.Background(), domain.HashPaymentLinkToken(token))
	require.NoError(t, err)
	assert.Equal(t, link.ID, got.ID)
	assert.Equal(t, f.tenA, got.TenantID)
	assert.Equal(t, domain.PaymentLinkActive, got.Status)
	assert.Equal(t, "email", got.Channel)
	assert.WithinDuration(t, link.ExpiresAt, got.ExpiresAt, time.Second)

	_, err = repo.FindByTokenHash(context.Background(), domain.HashPaymentLinkToken("unknown-token"))
	assert.ErrorIs(t, err, domain.ErrPaymentLinkNotFound)
}

// Issuing a new link for the same lease revokes the previous active one, and
// payment / used state round-trips.
func TestPaymentLinkRepository_NewLinkRevokesPreviousIntegration(t *testing.T) {
	f := newFixture(t)
	repo := repositories.NewPaymentLinkRepository(f.pool)
	lease, renter := shared.NewID(), shared.NewID()

	first, firstToken, _ := domain.NewPaymentLink(f.tenA, lease, renter, shared.NewID(), "none", time.Hour, time.Now())
	require.NoError(t, repo.Create(ctxFor(f.tenA), first))
	second, secondToken, _ := domain.NewPaymentLink(f.tenA, lease, renter, shared.NewID(), "none", time.Hour, time.Now())
	require.NoError(t, repo.Create(ctxFor(f.tenA), second))

	old, err := repo.FindByTokenHash(context.Background(), domain.HashPaymentLinkToken(firstToken))
	require.NoError(t, err)
	assert.Equal(t, domain.PaymentLinkRevoked, old.Status)

	current, err := repo.FindByTokenHash(context.Background(), domain.HashPaymentLinkToken(secondToken))
	require.NoError(t, err)
	paymentID := shared.NewID()
	current.AttachPayment(paymentID, time.Now())
	current.MarkUsed(time.Now())
	require.NoError(t, repo.Update(ctxFor(f.tenA), current))

	reread, err := repo.FindByTokenHash(context.Background(), domain.HashPaymentLinkToken(secondToken))
	require.NoError(t, err)
	assert.Equal(t, domain.PaymentLinkUsed, reread.Status)

	byPayment, err := repo.FindByPayment(ctxFor(f.tenA), f.tenA, paymentID)
	require.NoError(t, err)
	assert.Equal(t, current.ID, byPayment.ID)
	_, err = repo.FindByPayment(ctxFor(f.tenA), f.tenA, shared.NewID())
	assert.ErrorIs(t, err, domain.ErrPaymentLinkNotFound)
	require.NotNil(t, reread.PaymentID)
	assert.Equal(t, paymentID, *reread.PaymentID)
	assert.NotNil(t, reread.UsedAt)
}

// Tenant isolation: another tenant cannot see the link rows under RLS.
func TestPaymentLinks_TenantIsolationIntegration(t *testing.T) {
	f := newFixture(t)
	repo := repositories.NewPaymentLinkRepository(f.pool)
	link, _, _ := domain.NewPaymentLink(f.tenA, shared.NewID(), shared.NewID(), shared.NewID(), "none", time.Hour, time.Now())
	require.NoError(t, repo.Create(ctxFor(f.tenA), link))

	own, _, _ := domain.NewPaymentLink(f.tenB, shared.NewID(), shared.NewID(), shared.NewID(), "none", time.Hour, time.Now())
	require.NoError(t, repo.Create(ctxFor(f.tenB), own))

	var visible int
	require.NoError(t, countLinksAsTenant(f, f.tenB, &visible))
	assert.Equal(t, 1, visible, "tenant B sees only its own link")
}

// Preferences: the latest provider wins; an empty phone or alias keeps the stored one.
func TestRenterPaymentPreferenceRepositoryIntegration(t *testing.T) {
	f := newFixture(t)
	repo := repositories.NewRenterPaymentPreferenceRepository(f.pool)
	renter := shared.NewID()

	got, err := repo.Get(ctxFor(f.tenA), f.tenA, renter)
	require.NoError(t, err)
	assert.Nil(t, got)

	require.NoError(t, repo.Upsert(ctxFor(f.tenA), &domain.RenterPaymentPreference{TenantID: f.tenA, RenterID: renter, Provider: "wave", Phone: "+2250707123456"}))
	require.NoError(t, repo.Upsert(ctxFor(f.tenA), &domain.RenterPaymentPreference{TenantID: f.tenA, RenterID: renter, Provider: "pispi", PISPIAlias: "3fa85f64-5717-4562-b3fc-2c963f66afa6"}))

	got, err = repo.Get(ctxFor(f.tenA), f.tenA, renter)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "pispi", got.Provider)
	assert.Equal(t, "+2250707123456", got.Phone, "the phone is kept when a PI-SPI payment sends none")
	assert.Equal(t, "3fa85f64-5717-4562-b3fc-2c963f66afa6", got.PISPIAlias)

	other, err := repo.Get(ctxFor(f.tenB), f.tenB, renter)
	require.NoError(t, err)
	assert.Nil(t, other, "another tenant cannot read the preference")
}

// A link sent with a rent notice records the notice: it is found by notice,
// round-trips, is invisible to another tenant, and a notice holds one link.
func TestPaymentLinkRepository_RentNoticeLinkIntegration(t *testing.T) {
	f := newFixture(t)
	repo := repositories.NewPaymentLinkRepository(f.pool)
	lease, renter, statement := shared.NewID(), shared.NewID(), shared.NewID()

	exists, err := repo.ExistsForStatement(ctxFor(f.tenA), f.tenA, statement)
	require.NoError(t, err)
	assert.False(t, exists)

	link, token, _ := domain.NewPaymentLink(f.tenA, lease, renter, shared.NewID(), "whatsapp", time.Hour, time.Now())
	link.StatementID = &statement
	require.NoError(t, repo.Create(ctxFor(f.tenA), link))

	exists, err = repo.ExistsForStatement(ctxFor(f.tenA), f.tenA, statement)
	require.NoError(t, err)
	assert.True(t, exists)
	exists, err = repo.ExistsForStatement(ctxFor(f.tenB), f.tenB, statement)
	require.NoError(t, err)
	assert.False(t, exists, "another tenant does not see the link")

	got, err := repo.FindByTokenHash(context.Background(), domain.HashPaymentLinkToken(token))
	require.NoError(t, err)
	require.NotNil(t, got.StatementID)
	assert.Equal(t, statement, *got.StatementID)

	again, _, _ := domain.NewPaymentLink(f.tenA, lease, renter, shared.NewID(), "sms", time.Hour, time.Now())
	again.StatementID = &statement
	assert.Error(t, repo.Create(ctxFor(f.tenA), again), "one link per rent notice")

	manual, _, _ := domain.NewPaymentLink(f.tenA, lease, renter, shared.NewID(), "none", time.Hour, time.Now())
	require.NoError(t, repo.Create(ctxFor(f.tenA), manual), "links sent by hand carry no notice")
	listed, err := repo.ListForLease(ctxFor(f.tenA), f.tenA, lease, 10)
	require.NoError(t, err)
	require.Len(t, listed, 2)
	assert.Nil(t, listed[0].StatementID)
	require.NotNil(t, listed[1].StatementID)
}
