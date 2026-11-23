package repositories

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// These are pure unit tests of the JSONB <-> domain wire-format conversion —
// no Postgres required. (PgxPeriodCloseStore itself is a thin InTenantTx
// wrapper over two SQL statements, mirroring PgxKPISnapshotStore, which has
// no dedicated integration test in this codebase either; its SQL correctness
// is exercised indirectly whenever the Control Center's period_close row is
// touched in the running system.)

func TestDecodeTaskStates_Empty(t *testing.T) {
	states, err := decodeTaskStates(nil)
	require.NoError(t, err)
	assert.Empty(t, states)

	states, err = decodeTaskStates([]byte(`{}`))
	require.NoError(t, err)
	assert.Empty(t, states)
}

func TestDecodeTaskStates_DoneTaskWithDoneByAndDoneAt(t *testing.T) {
	userID := domain.NewID()
	raw := []byte(`{"statements_sent":{"done":true,"done_by":"` + userID.String() + `","done_at":"2026-10-18T09:00:00Z"}}`)

	states, err := decodeTaskStates(raw)
	require.NoError(t, err)
	require.Contains(t, states, "statements_sent")

	state := states["statements_sent"]
	assert.True(t, state.Done)
	require.NotNil(t, state.DoneBy)
	assert.Equal(t, userID, *state.DoneBy)
	require.NotNil(t, state.DoneAt)
	assert.Equal(t, 2026, state.DoneAt.Year())
}

func TestDecodeTaskStates_UndoneTaskHasNoDoneByOrDoneAt(t *testing.T) {
	raw := []byte(`{"statements_sent":{"done":false}}`)

	states, err := decodeTaskStates(raw)
	require.NoError(t, err)
	state := states["statements_sent"]
	assert.False(t, state.Done)
	assert.Nil(t, state.DoneBy)
	assert.Nil(t, state.DoneAt)
}

func TestDecodeTaskStates_MalformedDoneByIgnoredNotFatal(t *testing.T) {
	// An unparseable done_by (shouldn't happen in practice — always written by
	// ToggleTask with a real domain.ID — but the decoder must not blow up on
	// bad data) degrades to a nil DoneBy rather than failing the whole decode.
	raw := []byte(`{"statements_sent":{"done":true,"done_by":"not-a-uuid"}}`)

	states, err := decodeTaskStates(raw)
	require.NoError(t, err)
	state := states["statements_sent"]
	assert.True(t, state.Done)
	assert.Nil(t, state.DoneBy)
}

func TestDecodeTaskStates_MultipleTasks(t *testing.T) {
	raw := []byte(`{"a":{"done":true},"b":{"done":false}}`)

	states, err := decodeTaskStates(raw)
	require.NoError(t, err)
	assert.Len(t, states, 2)
	assert.True(t, states["a"].Done)
	assert.False(t, states["b"].Done)
}
