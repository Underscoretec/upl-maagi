package handlers

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	sharedDomain "maagi/internal/shared/domain"
)

type fakeOwnerNames struct {
	names map[sharedDomain.ID]string
	err   error
	calls int
}

func (f *fakeOwnerNames) OwnerNames(context.Context, sharedDomain.ID, []sharedDomain.ID) (map[sharedDomain.ID]string, error) {
	f.calls++
	return f.names, f.err
}

func TestOwnerNamesFor(t *testing.T) {
	owner := sharedDomain.NewID()
	tenant := sharedDomain.NewID()

	t.Run("returns the names", func(t *testing.T) {
		got := ownerNamesFor(context.Background(), &fakeOwnerNames{names: map[sharedDomain.ID]string{owner: "SCI Les Palmiers"}}, tenant, []sharedDomain.ID{owner})
		assert.Equal(t, "SCI Les Palmiers", got[owner])
	})
	t.Run("a failed lookup only costs the names", func(t *testing.T) {
		got := ownerNamesFor(context.Background(), &fakeOwnerNames{err: errors.New("db down")}, tenant, []sharedDomain.ID{owner})
		assert.Empty(t, got)
	})
	t.Run("no lookup or no owners skips the call", func(t *testing.T) {
		f := &fakeOwnerNames{}
		assert.Empty(t, ownerNamesFor(context.Background(), nil, tenant, []sharedDomain.ID{owner}))
		assert.Empty(t, ownerNamesFor(context.Background(), f, tenant, nil))
		assert.Equal(t, 0, f.calls)
	})
}
