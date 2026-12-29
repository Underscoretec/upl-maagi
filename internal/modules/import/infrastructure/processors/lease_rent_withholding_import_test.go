package processors

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

func TestImportedRentWithholding(t *testing.T) {
	start := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)

	w, err := importedRentWithholding(map[string]string{}, start)
	require.NoError(t, err)
	assert.Nil(t, w, "no column, no withholding")

	w, err = importedRentWithholding(map[string]string{"withholds_tax": "non"}, start)
	require.NoError(t, err)
	assert.Nil(t, w)

	w, err = importedRentWithholding(map[string]string{"withholds_tax": "Oui"}, start)
	require.NoError(t, err)
	require.NotNil(t, w)
	assert.Equal(t, start, *w.From, "defaults to the lease start")

	w, err = importedRentWithholding(map[string]string{"lease_withholds_tax": "yes", "lease_withholding_from": "2026-01-01"}, start)
	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), *w.From, "the combined import's lease_ columns")

	// true/false is the file's format; spreadsheets write it in capitals, and French Excel as VRAI/FAUX.
	for _, v := range []string{"true", "TRUE", "True", "VRAI"} {
		w, err := importedRentWithholding(map[string]string{"lease_withholds_tax": v}, start)
		require.NoError(t, err, v)
		require.NotNil(t, w, v)
	}
	for _, v := range []string{"false", "FALSE", "FAUX"} {
		w, err := importedRentWithholding(map[string]string{"lease_withholds_tax": v}, start)
		require.NoError(t, err, v)
		assert.Nil(t, w, v)
	}

	for name, rec := range map[string]map[string]string{
		"not true or false":     {"withholds_tax": "maybe"},
		"bad date":              {"withholds_tax": "yes", "withholding_from": "01/01/2026"},
		"date without the flag": {"withholding_from": "2026-01-01"},
	} {
		_, err := importedRentWithholding(rec, start)
		assert.Error(t, err, name)
	}
}

type fakeLeaseCreator struct {
	calls []rentalServices.CreateLeaseRequest
	err   error
}

func (f *fakeLeaseCreator) CreateLease(_ context.Context, req rentalServices.CreateLeaseRequest, _, _ domain.ID) (*rentalServices.LeaseResponse, error) {
	f.calls = append(f.calls, req)
	if req.RentWithholding != nil && f.err != nil {
		return nil, f.err
	}
	return &rentalServices.LeaseResponse{Lease: &rentalDomain.Lease{}}, nil
}

func TestCreateLeaseWithWithholding_RefusedWithholdingStillCreatesTheLease(t *testing.T) {
	from := time.Now()
	f := &fakeLeaseCreator{err: domain.NewDomainError(rentalDomain.ErrCodeRentWithholdingNotAllowed, "this renter cannot withhold on this lease")}
	resp, warning, err := createLeaseWithWithholding(context.Background(), f, rentalServices.CreateLeaseRequest{RentWithholding: &rentalDomain.RentWithholdingInput{From: &from}}, domain.NewID(), domain.NewID())
	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Contains(t, warning, "without renter withholding")
	require.Len(t, f.calls, 2)
	assert.Nil(t, f.calls[1].RentWithholding)
}

func TestCreateLeaseWithWithholding_OtherErrorsAreNotRetried(t *testing.T) {
	from := time.Now()
	f := &fakeLeaseCreator{err: assert.AnError}
	_, warning, err := createLeaseWithWithholding(context.Background(), f, rentalServices.CreateLeaseRequest{RentWithholding: &rentalDomain.RentWithholdingInput{From: &from}}, domain.NewID(), domain.NewID())
	assert.ErrorIs(t, err, assert.AnError)
	assert.Empty(t, warning)
	assert.Len(t, f.calls, 1)
}
