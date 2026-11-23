package domain

import (
	"errors"
	"testing"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestVendor(t *testing.T) *Vendor {
	t.Helper()
	vendor, err := NewVendor(
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		VendorKindContractor,
		"ACME Plumbing Ltd",
	)
	require.NoError(t, err)
	require.NotNil(t, vendor)
	return vendor
}

// --- Constructor ---

func TestNewVendor_Success(t *testing.T) {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	vendor, err := NewVendor(tenantID, createdBy, VendorKindUtility, "City Water Co")

	require.NoError(t, err)
	require.NotNil(t, vendor)
	assert.Equal(t, VendorKindUtility, vendor.VendorKind)
	assert.Equal(t, "City Water Co", vendor.DisplayName)
	assert.Equal(t, VendorStatusActive, vendor.Status)
	assert.Equal(t, tenantID, vendor.TenantID)
	assert.False(t, vendor.ID.IsEmpty())

	events := vendor.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "vendor.created", events[0].GetEventType())
}

func TestNewVendor_ValidationCases(t *testing.T) {
	tests := []struct {
		name        string
		kind        VendorKind
		displayName string
		errType     string
	}{
		{
			name:        "empty display name",
			kind:        VendorKindContractor,
			displayName: "",
			errType:     "invalid_display_name",
		},
		{
			name:        "invalid kind",
			kind:        VendorKind("bogus"),
			displayName: "Acme",
			errType:     "invalid_vendor_kind",
		},
		{
			name:        "valid",
			kind:        VendorKindInsurer,
			displayName: "Assur SA",
			errType:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vendor, err := NewVendor(sharedDomain.NewID(), sharedDomain.NewID(), tt.kind, tt.displayName)
			if tt.errType != "" {
				require.Error(t, err)
				assert.Nil(t, vendor)
				var de *sharedDomain.DomainError
				require.True(t, errors.As(err, &de))
				assert.Equal(t, tt.errType, de.Type)
			} else {
				require.NoError(t, err)
				require.NotNil(t, vendor)
			}
		})
	}
}

// --- UpdateIdentity ---

func TestVendor_UpdateIdentity_HappyPath(t *testing.T) {
	v := newTestVendor(t)
	v.ClearEvents()

	err := v.UpdateIdentity("New Name", "Legal Corp", "SARL", "TXN123", "email@ex.com", "+225001234", "Net30")

	require.NoError(t, err)
	assert.Equal(t, "New Name", v.DisplayName)
	assert.Equal(t, "Legal Corp", v.LegalName)
	assert.Equal(t, "SARL", v.BusinessType)
	assert.Equal(t, "TXN123", v.TaxID)
	assert.Equal(t, "email@ex.com", v.Email)
	assert.Equal(t, "+225001234", v.Phone)
	assert.Equal(t, "Net30", v.PaymentTerms)

	events := v.GetEvents()
	require.Len(t, events, 1)
	assert.Equal(t, "vendor.updated", events[0].GetEventType())
}

func TestVendor_UpdateIdentity_EmptyName(t *testing.T) {
	v := newTestVendor(t)

	err := v.UpdateIdentity("", "", "", "", "", "", "")

	require.Error(t, err)
	var de *sharedDomain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "invalid_display_name", de.Type)
}

// --- Status transitions ---

func TestVendor_StatusTransitions(t *testing.T) {
	tests := []struct {
		name      string
		from      VendorStatus
		action    func(*Vendor) error
		to        VendorStatus
		expectErr bool
		errType   string
	}{
		{
			name:   "active -> suspended",
			from:   VendorStatusActive,
			action: func(v *Vendor) error { return v.Suspend("late payments") },
			to:     VendorStatusSuspended,
		},
		{
			name:   "active -> closed",
			from:   VendorStatusActive,
			action: func(v *Vendor) error { return v.Close() },
			to:     VendorStatusClosed,
		},
		{
			name:   "suspended -> active",
			from:   VendorStatusSuspended,
			action: func(v *Vendor) error { return v.Reactivate() },
			to:     VendorStatusActive,
		},
		{
			name:   "suspended -> closed",
			from:   VendorStatusSuspended,
			action: func(v *Vendor) error { return v.Close() },
			to:     VendorStatusClosed,
		},
		// Invalid
		{
			name:      "closed -> active (terminal)",
			from:      VendorStatusClosed,
			action:    func(v *Vendor) error { return v.Reactivate() },
			to:        VendorStatusClosed,
			expectErr: true,
			errType:   "invalid_status_transition",
		},
		{
			name:      "closed -> suspended (terminal)",
			from:      VendorStatusClosed,
			action:    func(v *Vendor) error { return v.Suspend("test") },
			to:        VendorStatusClosed,
			expectErr: true,
			errType:   "invalid_status_transition",
		},
		{
			name:      "suspend requires reason",
			from:      VendorStatusActive,
			action:    func(v *Vendor) error { return v.Suspend("") },
			to:        VendorStatusActive,
			expectErr: true,
			errType:   "missing_suspension_reason",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := newTestVendor(t)
			v.Status = tt.from
			v.ClearEvents()

			err := tt.action(v)

			if tt.expectErr {
				require.Error(t, err)
				assert.Equal(t, tt.from, v.Status) // unchanged
				var de *sharedDomain.DomainError
				require.True(t, errors.As(err, &de))
				assert.Equal(t, tt.errType, de.Type)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.to, v.Status)
				events := v.GetEvents()
				require.Len(t, events, 1)
				assert.Equal(t, "vendor.status_changed", events[0].GetEventType())
			}
		})
	}
}

// --- VendorKind validity ---

func TestVendorKind_IsValid(t *testing.T) {
	valid := []VendorKind{
		VendorKindContractor, VendorKindUtility, VendorKindInsurer, VendorKindTaxAuthority,
		VendorKindSoftware, VendorKindProfessionalServices, VendorKindLandlord, VendorKindHOA, VendorKindOther,
	}
	for _, k := range valid {
		assert.True(t, k.IsValid(), "expected %s to be valid", k)
	}
	assert.False(t, VendorKind("").IsValid())
	assert.False(t, VendorKind("bogus").IsValid())
}

func TestVendorStatus_IsValid(t *testing.T) {
	valid := []VendorStatus{VendorStatusActive, VendorStatusSuspended, VendorStatusClosed}
	for _, s := range valid {
		assert.True(t, s.IsValid(), "expected %s to be valid", s)
	}
	assert.False(t, VendorStatus("").IsValid())
	assert.False(t, VendorStatus("bogus").IsValid())
}

func TestVendor_TableName(t *testing.T) {
	assert.Equal(t, "financial.vendors", Vendor{}.TableName())
}
