package processors

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

type ownerSeedCall struct {
	ownerID domain.ID
	amount  int64
	credit  bool
}

type fakeOwnerSeeder struct{ calls []ownerSeedCall }

func (f *fakeOwnerSeeder) SeedOwnerOpeningBalance(_ context.Context, _, _, ownerID domain.ID, amount domain.Money, credit bool, _ time.Time, _ string) error {
	f.calls = append(f.calls, ownerSeedCall{ownerID: ownerID, amount: amount.Amount, credit: credit})
	return nil
}

// TestOwnerOpeningBalanceStrategy routes the sign of the balance to credit/debit and skips zero,
// resolving the owner via the by-code fallback.
func TestOwnerOpeningBalanceStrategy(t *testing.T) {
	ownerID := domain.NewID()
	tenantID := domain.NewID()
	userID := domain.NewID()
	resolveOwner := func(_ context.Context, _ domain.ID, identifier string) (*domain.ID, error) {
		if identifier == "OWN1" {
			return &ownerID, nil
		}
		return nil, assertErr{}
	}

	t.Run("negative balance → agency owes owner → credit", func(t *testing.T) {
		seeder := &fakeOwnerSeeder{}
		p := NewOwnerOpeningBalanceImportProcessor(seeder, resolveOwner)
		res, err := p.ProcessRecord(context.Background(), map[string]string{
			"owner_code": "OWN1", "balance": "-810000", "as_of_date": "2025-12-31", "currency": "XOF",
		}, tenantID, userID, importDomain.ProcessOptions{})
		require.NoError(t, err)
		require.True(t, res.Success)
		require.Len(t, seeder.calls, 1)
		assert.Equal(t, ownerID, seeder.calls[0].ownerID)
		assert.Equal(t, int64(810000), seeder.calls[0].amount)
		assert.True(t, seeder.calls[0].credit, "negative balance → credit (agency owes owner)")
	})

	t.Run("positive balance → owner owes agency → debit", func(t *testing.T) {
		seeder := &fakeOwnerSeeder{}
		p := NewOwnerOpeningBalanceImportProcessor(seeder, resolveOwner)
		res, err := p.ProcessRecord(context.Background(), map[string]string{
			"owner_code": "OWN1", "balance": "500000", "as_of_date": "2025-12-31",
		}, tenantID, userID, importDomain.ProcessOptions{})
		require.NoError(t, err)
		require.True(t, res.Success)
		require.Len(t, seeder.calls, 1)
		assert.Equal(t, int64(500000), seeder.calls[0].amount)
		assert.False(t, seeder.calls[0].credit, "positive balance → debit (owner owes agency)")
	})

	t.Run("zero balance → skipped, no post", func(t *testing.T) {
		seeder := &fakeOwnerSeeder{}
		p := NewOwnerOpeningBalanceImportProcessor(seeder, resolveOwner)
		res, err := p.ProcessRecord(context.Background(), map[string]string{
			"owner_code": "OWN1", "balance": "0", "as_of_date": "2025-12-31",
		}, tenantID, userID, importDomain.ProcessOptions{})
		require.NoError(t, err)
		assert.True(t, res.Success)
		assert.Equal(t, importDomain.ImportActionSkipped, res.Action)
		assert.Empty(t, seeder.calls)
	})

	t.Run("no owner ref → validation error", func(t *testing.T) {
		seeder := &fakeOwnerSeeder{}
		p := NewOwnerOpeningBalanceImportProcessor(seeder, resolveOwner)
		res, err := p.ProcessRecord(context.Background(), map[string]string{
			"balance": "100000", "as_of_date": "2025-12-31",
		}, tenantID, userID, importDomain.ProcessOptions{})
		require.NoError(t, err)
		assert.NotEmpty(t, res.ValidationErrors)
		assert.Empty(t, seeder.calls)
	})
}

type assertErr struct{}

func (assertErr) Error() string { return "owner not found" }
