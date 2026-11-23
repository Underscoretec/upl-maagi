package resolvers

import (
	"context"
	"testing"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakePackTaxLineReader struct {
	policy string
	err    error
}

func (f fakePackTaxLineReader) GetInvoiceTaxLineForTenant(_ context.Context, _ sharedDomain.ID) (string, error) {
	return f.policy, f.err
}

func TestNewTaxLinePolicyResolver_NilReader_Panics(t *testing.T) {
	assert.Panics(t, func() { NewTaxLinePolicyResolver(nil) })
}

func TestTaxLineResolve_PackEmpty_ReturnsPlatformDefaultAuto(t *testing.T) {
	r := NewTaxLinePolicyResolver(fakePackTaxLineReader{policy: ""})
	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	require.NoError(t, err)
	assert.Equal(t, "auto", got)
}

func TestTaxLineResolve_PackHidden_ReturnsHidden(t *testing.T) {
	r := NewTaxLinePolicyResolver(fakePackTaxLineReader{policy: "hidden"})
	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	require.NoError(t, err)
	assert.Equal(t, "hidden", got)
}

func TestTaxLineResolve_PackAlways_ReturnsAlways(t *testing.T) {
	r := NewTaxLinePolicyResolver(fakePackTaxLineReader{policy: "always"})
	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	require.NoError(t, err)
	assert.Equal(t, "always", got)
}
