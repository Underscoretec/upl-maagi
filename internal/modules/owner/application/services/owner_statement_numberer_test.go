package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeOwnerCodeResolver is a deterministic OwnerCodeResolver for the numberer
// unit tests, mirroring financial's fakeCodeResolver.
type fakeOwnerCodeResolver struct {
	code string
	err  error
}

func (f fakeOwnerCodeResolver) ResolveOwnerCode(context.Context, sharedDomain.ID, sharedDomain.ID) (string, error) {
	return f.code, f.err
}

func ownerIDCodeFallback(id sharedDomain.ID) string {
	return strings.ToUpper(strings.ReplaceAll(id.String(), "-", ""))[:6]
}

// The numberer's gap-free {SEQ} reservation + template formatting (the
// generic TemplateGenerator over a pgx tx) is covered by the numbering
// package tests (TestDefaultScheme_OwnerStatement /
// TestTemplateGenerator_Generate's "owner statement" sub-test). What is
// unit-testable without a DB here is the owner-code resolution — resolver
// precedence + the stable id-derived fallback that feeds the {OWNER_CODE}
// token — and that Next fails loud with no ambient tx.

func TestOwnerStatementNumberer_ResolveOwnerCode_FallbackNoResolver(t *testing.T) {
	n := NewOwnerStatementNumberer()
	ownerID := sharedDomain.NewID()

	got := n.ResolveOwnerCode(context.Background(), sharedDomain.NewID(), ownerID)
	assert.Equal(t, ownerIDCodeFallback(ownerID), got, "no resolver → stable id-derived fallback")
}

func TestOwnerStatementNumberer_ResolveOwnerCode_UsesResolver(t *testing.T) {
	n := NewOwnerStatementNumberer().WithOwnerCodeResolver(fakeOwnerCodeResolver{code: "P-JJ99Z"})

	got := n.ResolveOwnerCode(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	assert.Equal(t, "P-JJ99Z", got, "resolved code wins over the id fallback")
}

func TestOwnerStatementNumberer_ResolveOwnerCode_EmptyResolverFallsBack(t *testing.T) {
	n := NewOwnerStatementNumberer().WithOwnerCodeResolver(fakeOwnerCodeResolver{code: ""})
	ownerID := sharedDomain.NewID()

	got := n.ResolveOwnerCode(context.Background(), sharedDomain.NewID(), ownerID)
	assert.Equal(t, ownerIDCodeFallback(ownerID), got, "empty resolved code → fall back to the id-derived code")
}

func TestOwnerStatementNumberer_ResolveOwnerCode_ResolverErrorFallsBack(t *testing.T) {
	n := NewOwnerStatementNumberer().WithOwnerCodeResolver(fakeOwnerCodeResolver{err: errors.New("boom")})
	ownerID := sharedDomain.NewID()

	got := n.ResolveOwnerCode(context.Background(), sharedDomain.NewID(), ownerID)
	assert.Equal(t, ownerIDCodeFallback(ownerID), got, "resolver error → fall back to the id-derived code")
}

func TestOwnerStatementNumberer_Next_RequiresAmbientTx(t *testing.T) {
	n := NewOwnerStatementNumberer()

	_, err := n.Next(context.Background(), sharedDomain.NewID(), "P-XXXXX")
	require.Error(t, err, "Next must fail loud outside a tenant tx — a gap-free reservation with no transaction to roll back on failure would be unsafe")
	assert.Contains(t, err.Error(), "no transaction in context")
}

// TestOwnerRepoCodeResolver_ResolvesOwnerCode verifies the production resolver
// reads OWNER_CODE straight from the owner aggregate (owner.OwnerCode), the
// same field OwnerCodeService assigns (prefix "P-") — mirroring how the
// renter/invoice side resolves {RENTER_CODE} from the renter profile.
func TestOwnerRepoCodeResolver_ResolvesOwnerCode(t *testing.T) {
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	code := "P-ABC12"
	repo := NewMockOwnerRepository()
	repo.owners[ownerID] = &ownerDomain.Owner{
		ID:        ownerID,
		TenantID:  tenantID,
		OwnerCode: &code,
	}

	r := NewOwnerRepoCodeResolver(repo)
	got, err := r.ResolveOwnerCode(context.Background(), tenantID, ownerID)
	require.NoError(t, err)
	assert.Equal(t, code, got)
}

func TestOwnerRepoCodeResolver_NoOwnerCodeReturnsEmpty(t *testing.T) {
	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	repo := NewMockOwnerRepository()
	repo.owners[ownerID] = &ownerDomain.Owner{
		ID:       ownerID,
		TenantID: tenantID,
	}

	r := NewOwnerRepoCodeResolver(repo)
	got, err := r.ResolveOwnerCode(context.Background(), tenantID, ownerID)
	require.NoError(t, err)
	assert.Equal(t, "", got, "no owner_code set → empty, caller falls back to the id-derived code")
}

func TestOwnerRepoCodeResolver_PropagatesRepoError(t *testing.T) {
	tenantID := sharedDomain.NewID()
	repo := NewMockOwnerRepository()
	repo.shouldFailGet = true

	r := NewOwnerRepoCodeResolver(repo)
	_, err := r.ResolveOwnerCode(context.Background(), tenantID, sharedDomain.NewID())
	require.Error(t, err)
}

// ---------------------------------------------------------------------------
// Creation-path wiring: GenerateStatement/Supersede/createStatementForPeriod
// must go through the numberer once SetNumberer is called, not the legacy
// random generator (ownerDomain.FallbackStatementNumber). Next() requires a
// real pgx transaction in ctx (see TestOwnerStatementNumberer_Next_RequiresAmbientTx
// above), which these unit tests have none of — so once wired, the call fails
// with the numberer's own "no transaction in context" error instead of
// silently succeeding with a FallbackStatementNumber-shaped number. That
// failure is the observable proof the numberer path is the one actually
// exercised.
// ---------------------------------------------------------------------------

func TestOwnerStatementService_GenerateStatement_UsesNumbererNotRandomGenerator(t *testing.T) {
	service, _, ownerRepo, _, _ := setupStatementService()
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	generatedBy := sharedDomain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)

	// Not wired yet: falls back to FallbackStatementNumber, so this succeeds
	// and the number is NOT empty.
	now := time.Now()
	req := GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.StatementTypeMonthly,
		Period: ownerDomain.StatementPeriod{
			StartDate: now.AddDate(0, -1, 0),
			EndDate:   now,
			Month:     int(now.Month()),
			Year:      now.Year(),
		},
		Currency:    "XOF",
		TenantID:    tenantID,
		GeneratedBy: generatedBy,
	}
	resp, err := service.GenerateStatement(ctx, req)
	require.NoError(t, err, "unwired numberer falls back to the legacy generator")
	assert.NotEmpty(t, resp.Statement.StatementNumber)
	assert.False(t, strings.HasPrefix(resp.Statement.StatementNumber, "STMT-P-"),
		"legacy fallback does not use the OWNER_CODE-keyed template")

	// Wire the numberer (no TxManager can supply a real pgx tx in this unit
	// test) — GenerateStatement must now route through numberer.Next, which
	// fails loud with no ambient tx, rather than silently using the fallback.
	service.SetNumberer(NewOwnerStatementNumberer().WithOwnerCodeResolver(NewOwnerRepoCodeResolver(ownerRepo)), noopTxManager{})

	_, err = service.GenerateStatement(ctx, req)
	require.Error(t, err, "wired numberer must be the path exercised — it fails without a real tx, proving the fallback is no longer used")
	assert.Contains(t, err.Error(), "no transaction in context")
}
