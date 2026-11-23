package handlers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// PATCH /api/v1/rental/leases/:id used to silently succeed when the caller
// sent an unknown JSON key (e.g. {"rent": 12345} instead of the correct
// "monthly_rent" object). Gin's default ShouldBindJSON tolerates unknown
// fields, so the handler saw an empty patch, the service applied no changes,
// and the API still returned 200 "Lease updated successfully". Confirmed in
// dev with a real PATCH that touched only updated_at.
//
// decodePatchLeaseRequest now wraps json.Decoder with DisallowUnknownFields()
// and surfaces a useful error message listing the valid keys. These tests
// lock that behaviour in.

func TestDecodePatchLeaseRequest_UnknownFieldReturnsError(t *testing.T) {
	body := strings.NewReader(`{"rent": 12345}`)
	_, err := decodePatchLeaseRequest(body)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown field")
	assert.Contains(t, err.Error(), `"rent"`)
	// Points at the OpenAPI spec rather than enumerating every key inline.
	assert.Contains(t, err.Error(), "OpenAPI docs")
}

func TestDecodePatchLeaseRequest_WrongTypeForMoneyFieldHidesGoInternals(t *testing.T) {
	body := strings.NewReader(`{"monthly_rent": 12345}`)
	_, err := decodePatchLeaseRequest(body)
	require.Error(t, err)
	// Message must NAME the field, NAME the expected shape, NAME the actual
	// type — and must NOT leak Go-internal type strings or stack-traceable
	// reflection output.
	assert.Contains(t, err.Error(), `"monthly_rent"`)
	assert.Contains(t, err.Error(), "Money object")
	assert.Contains(t, err.Error(), "amount")
	assert.Contains(t, err.Error(), "currency")
	assert.NotContains(t, err.Error(), "struct {")
	assert.NotContains(t, err.Error(), "interface {}")
	assert.NotContains(t, err.Error(), "PatchLeaseRequest.")
}

func TestDecodePatchLeaseRequest_WrongTypeForTimeField(t *testing.T) {
	body := strings.NewReader(`{"start_date": 12345}`)
	_, err := decodePatchLeaseRequest(body)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "RFC3339 timestamp")
	// time.Time's UnmarshalJSON doesn't tell us which field tripped, so the
	// message names the type rather than the field. Still much better than
	// the raw "Time.UnmarshalJSON: input is not a JSON string" Go leak.
	assert.NotContains(t, err.Error(), "Time.UnmarshalJSON")
}

func TestDecodePatchLeaseRequest_ValidSparseUpdateParses(t *testing.T) {
	body := strings.NewReader(`{"monthly_rent":{"amount":12345,"currency":"XOF"}}`)
	req, err := decodePatchLeaseRequest(body)
	require.NoError(t, err)
	require.NotNil(t, req.MonthlyRent)
	assert.Equal(t, int64(12345), req.MonthlyRent.Amount)
	assert.Equal(t, "XOF", req.MonthlyRent.Currency)
	// Nothing else set.
	assert.Nil(t, req.Action)
	assert.Nil(t, req.PropertyID)
}

func TestDecodePatchLeaseRequest_ValidActionParses(t *testing.T) {
	body := strings.NewReader(`{"action":"sign","signed_contract_url":"s3://bucket/key.pdf"}`)
	req, err := decodePatchLeaseRequest(body)
	require.NoError(t, err)
	require.NotNil(t, req.Action)
	assert.Equal(t, "sign", *req.Action)
	require.NotNil(t, req.SignedContractURL)
	assert.Equal(t, "s3://bucket/key.pdf", *req.SignedContractURL)
	assert.False(t, req.HasFieldEdits())
}

func TestDecodePatchLeaseRequest_MalformedJSONReturnsRawError(t *testing.T) {
	body := strings.NewReader(`{"monthly_rent": not-json}`)
	_, err := decodePatchLeaseRequest(body)
	require.Error(t, err)
	// Not a known-field error — just JSON syntax. Should NOT have the friendly
	// "valid keys" suffix.
	assert.NotContains(t, err.Error(), "valid keys")
}
