package resolvers

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeTenantRenterDocumentCultureReader struct {
	value customizations.RenterDocumentCulture
	err   error
}

func (f fakeTenantRenterDocumentCultureReader) GetRenterDocumentCulture(_ context.Context, _ sharedDomain.ID) (customizations.RenterDocumentCulture, error) {
	return f.value, f.err
}

type fakePackRenterDocumentCultureReader struct {
	value customizations.RenterDocumentCulture
	err   error
}

func (f fakePackRenterDocumentCultureReader) GetRenterDocumentCultureForTenant(_ context.Context, _ sharedDomain.ID) (customizations.RenterDocumentCulture, error) {
	return f.value, f.err
}

func TestNewRenterDocumentCultureResolver_NilPorts_Panics(t *testing.T) {
	assert.Panics(t, func() {
		NewRenterDocumentCultureResolver(nil, fakePackRenterDocumentCultureReader{})
	})
	assert.Panics(t, func() {
		NewRenterDocumentCultureResolver(fakeTenantRenterDocumentCultureReader{}, nil)
	})
}

func TestRenterDocumentCultureResolve_NothingSet_ReturnsL0Default(t *testing.T) {
	r := NewRenterDocumentCultureResolver(
		fakeTenantRenterDocumentCultureReader{value: ""},
		fakePackRenterDocumentCultureReader{value: ""},
	)
	value, source, err := r.ResolveWithSource(context.Background(), sharedDomain.ID{})
	require.NoError(t, err)
	assert.Equal(t, customizations.DefaultRenterDocumentCulture, value)
	assert.Equal(t, customizations.RenterDocumentCultureNoticeFirst, value)
	assert.Equal(t, RenterDocumentCultureSourceDefault, source)
}

func TestRenterDocumentCultureResolve_CountryPackSet_TenantUnset_ReturnsPackValue(t *testing.T) {
	r := NewRenterDocumentCultureResolver(
		fakeTenantRenterDocumentCultureReader{value: ""},
		fakePackRenterDocumentCultureReader{value: customizations.RenterDocumentCultureNoticeFirst},
	)
	value, source, err := r.ResolveWithSource(context.Background(), sharedDomain.ID{})
	require.NoError(t, err)
	assert.Equal(t, customizations.RenterDocumentCultureNoticeFirst, value)
	assert.Equal(t, RenterDocumentCultureSourceCountry, source)
}

func TestRenterDocumentCultureResolve_TenantOverride_WinsOverCountryPack(t *testing.T) {
	r := NewRenterDocumentCultureResolver(
		fakeTenantRenterDocumentCultureReader{value: customizations.RenterDocumentCultureInvoiceFirst},
		fakePackRenterDocumentCultureReader{value: customizations.RenterDocumentCultureNoticeFirst},
	)
	value, source, err := r.ResolveWithSource(context.Background(), sharedDomain.ID{})
	require.NoError(t, err)
	assert.Equal(t, customizations.RenterDocumentCultureInvoiceFirst, value)
	assert.Equal(t, RenterDocumentCultureSourceTenant, source)
}

func TestRenterDocumentCultureResolve_TenantOverride_WinsOverDefault(t *testing.T) {
	r := NewRenterDocumentCultureResolver(
		fakeTenantRenterDocumentCultureReader{value: customizations.RenterDocumentCultureInvoiceFirst},
		fakePackRenterDocumentCultureReader{value: ""},
	)
	value, source, err := r.ResolveWithSource(context.Background(), sharedDomain.ID{})
	require.NoError(t, err)
	assert.Equal(t, customizations.RenterDocumentCultureInvoiceFirst, value)
	assert.Equal(t, RenterDocumentCultureSourceTenant, source)
}

func TestRenterDocumentCultureResolve_InvalidTenantValue_FallsThroughToPack(t *testing.T) {
	r := NewRenterDocumentCultureResolver(
		fakeTenantRenterDocumentCultureReader{value: customizations.RenterDocumentCulture("bogus")},
		fakePackRenterDocumentCultureReader{value: customizations.RenterDocumentCultureInvoiceFirst},
	)
	value, source, err := r.ResolveWithSource(context.Background(), sharedDomain.ID{})
	require.NoError(t, err)
	assert.Equal(t, customizations.RenterDocumentCultureInvoiceFirst, value)
	assert.Equal(t, RenterDocumentCultureSourceCountry, source)
}

func TestRenterDocumentCultureResolve_InvalidPackValue_FallsThroughToDefault(t *testing.T) {
	r := NewRenterDocumentCultureResolver(
		fakeTenantRenterDocumentCultureReader{value: ""},
		fakePackRenterDocumentCultureReader{value: customizations.RenterDocumentCulture("not_a_real_value")},
	)
	value, source, err := r.ResolveWithSource(context.Background(), sharedDomain.ID{})
	require.NoError(t, err)
	assert.Equal(t, customizations.DefaultRenterDocumentCulture, value)
	assert.Equal(t, RenterDocumentCultureSourceDefault, source)
}

func TestRenterDocumentCultureResolve_TenantReaderError_Propagates(t *testing.T) {
	wantErr := errors.New("boom")
	r := NewRenterDocumentCultureResolver(
		fakeTenantRenterDocumentCultureReader{err: wantErr},
		fakePackRenterDocumentCultureReader{value: ""},
	)
	_, _, err := r.ResolveWithSource(context.Background(), sharedDomain.ID{})
	require.Error(t, err)
	assert.ErrorIs(t, err, wantErr)
}

func TestRenterDocumentCultureResolve_PackReaderError_Propagates(t *testing.T) {
	wantErr := errors.New("boom")
	r := NewRenterDocumentCultureResolver(
		fakeTenantRenterDocumentCultureReader{value: ""},
		fakePackRenterDocumentCultureReader{err: wantErr},
	)
	_, _, err := r.ResolveWithSource(context.Background(), sharedDomain.ID{})
	require.Error(t, err)
	assert.ErrorIs(t, err, wantErr)
}

func TestRenterDocumentCultureResolve_PlainResolve_MatchesResolveWithSourceValue(t *testing.T) {
	r := NewRenterDocumentCultureResolver(
		fakeTenantRenterDocumentCultureReader{value: customizations.RenterDocumentCultureInvoiceFirst},
		fakePackRenterDocumentCultureReader{value: ""},
	)
	value, err := r.Resolve(context.Background(), sharedDomain.ID{})
	require.NoError(t, err)
	assert.Equal(t, customizations.RenterDocumentCultureInvoiceFirst, value)
}

func TestRenterDocumentCulture_IsValid(t *testing.T) {
	assert.True(t, customizations.RenterDocumentCultureNoticeFirst.IsValid())
	assert.True(t, customizations.RenterDocumentCultureInvoiceFirst.IsValid())
	assert.False(t, customizations.RenterDocumentCulture("").IsValid())
	assert.False(t, customizations.RenterDocumentCulture("bogus").IsValid())
}
