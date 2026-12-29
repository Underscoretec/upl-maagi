package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	salesDomain "maagi/internal/modules/sales/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

func newEventedListing(t *testing.T) *salesDomain.SalesListing {
	t.Helper()
	l, err := salesDomain.NewSalesListing(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	require.NotEmpty(t, l.GetEvents())
	return l
}

// The aggregate's events are written once with its save, then cleared; a failed save
// writes none; without an outbox the save runs alone.
func TestSalesEvents_WrittenWithTheSave(t *testing.T) {
	ctx := context.Background()
	box := outboxtest.NewFake()
	events := salesEvents{outbox: box}

	l := newEventedListing(t)
	require.NoError(t, events.save(ctx, l, func(context.Context) error { return nil }))
	assert.Equal(t, []string{"sales.listing.created"}, box.EventTypes())
	assert.Empty(t, l.GetEvents())

	box.Reset()
	l = newEventedListing(t)
	err := events.save(ctx, l, func(context.Context) error { return errors.New("insert failed") })
	assert.Error(t, err)
	assert.Zero(t, box.Len(), "no event for a failed save")

	l = newEventedListing(t)
	assert.NoError(t, salesEvents{}.save(ctx, l, func(context.Context) error { return nil }))
}
