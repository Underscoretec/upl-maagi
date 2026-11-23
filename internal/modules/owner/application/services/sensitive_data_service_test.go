package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// TestMaskLast4 tests the maskLast4 helper function
func TestMaskLast4(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "short string (3 chars)",
			input:    "ABC",
			expected: "****",
		},
		{
			name:     "exactly 4 chars",
			input:    "ABCD",
			expected: "****",
		},
		{
			name:     "5 chars",
			input:    "12345",
			expected: "*2345",
		},
		{
			name:     "typical tax ID",
			input:    "123456789",
			expected: "*****6789",
		},
		{
			name:     "account number",
			input:    "1234567890123456",
			expected: "************3456",
		},
		{
			name:     "IBAN",
			input:    "FR7630006000011234567890189",
			expected: "***********************0189",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maskLast4(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestSensitiveDataService_MaskOwnerResponse tests the MaskOwnerResponse method
func TestSensitiveDataService_MaskOwnerResponse(t *testing.T) {
	// Create a service without dependencies for unit testing
	service := &SensitiveDataService{}

	t.Run("nil owner returns nil", func(t *testing.T) {
		result := service.MaskOwnerResponse(nil)
		assert.Nil(t, result)
	})

	t.Run("owner without tax info", func(t *testing.T) {
		owner := &OwnerResponse{
			ID:        domain.NewID(),
			FirstName: "John",
			LastName:  "Doe",
			Email:     "john.doe@example.com",
			Phone:     "+1234567890",
			OwnerType: "individual",
			Status:    "active",
			TaxInfo:   nil,
		}

		result := service.MaskOwnerResponse(owner)
		require.NotNil(t, result)
		assert.Equal(t, owner.ID, result.ID)
		assert.Equal(t, "John", result.FirstName)
		assert.Equal(t, "Doe", result.LastName)
		assert.Equal(t, "john.doe@example.com", result.Email)
		assert.Nil(t, result.TaxInfo)
	})

	t.Run("owner with tax info gets masked", func(t *testing.T) {
		taxRate := 0.15
		owner := &OwnerResponse{
			ID:        domain.NewID(),
			FirstName: "Jane",
			LastName:  "Smith",
			Email:     "jane.smith@example.com",
			Phone:     "+9876543210",
			OwnerType: "individual",
			Status:    "active",
			TaxInfo: &TaxInfoResponse{
				TaxID:   "123456789",
				TaxType: "VAT",
				TaxRate: &taxRate,
			},
		}

		result := service.MaskOwnerResponse(owner)
		require.NotNil(t, result)
		assert.Equal(t, owner.ID, result.ID)
		assert.Equal(t, "Jane", result.FirstName)
		assert.Equal(t, "Jane Smith", result.FirstName+" "+result.LastName)

		// Check masked tax info
		require.NotNil(t, result.TaxInfo)
		assert.True(t, result.TaxInfo.HasTaxID)
		assert.Equal(t, "*****6789", result.TaxInfo.TaxIDLast4)
		assert.Equal(t, "VAT", result.TaxInfo.TaxType)
		assert.Equal(t, &taxRate, result.TaxInfo.TaxRate)
	})

	t.Run("owner with empty tax ID", func(t *testing.T) {
		owner := &OwnerResponse{
			ID:        domain.NewID(),
			FirstName: "Bob",
			LastName:  "Wilson",
			TaxInfo: &TaxInfoResponse{
				TaxID:   "",
				TaxType: "None",
			},
		}

		result := service.MaskOwnerResponse(owner)
		require.NotNil(t, result)
		require.NotNil(t, result.TaxInfo)
		assert.False(t, result.TaxInfo.HasTaxID)
		assert.Equal(t, "", result.TaxInfo.TaxIDLast4)
	})

	t.Run("preserves all non-sensitive fields", func(t *testing.T) {
		tenantID := domain.NewID()
		createdBy := domain.NewID()
		updatedBy := domain.NewID()

		owner := &OwnerResponse{
			ID:                 domain.NewID(),
			TenantID:           tenantID,
			CreatedBy:          createdBy,
			UpdatedBy:          updatedBy,
			Version:            5,
			FirstName:          "Alice",
			LastName:           "Johnson",
			CompanyName:        "ACME Corp",
			ManagerName:        "Manager Name",
			Email:              "alice@acme.com",
			Phone:              "+1111111111",
			SecondaryPhone:     "+2222222222",
			OwnerType:          "company",
			Status:             "active",
			VerificationStatus: "verified",
			InvitationStatus:   "accepted",
			HasLinkedUser:      true,
			PropertiesCount:    10,
			Address: &AddressResponse{
				Street:     "123 Main St",
				City:       "New York",
				Region:     "NY",
				PostalCode: "10001",
				Country:    "USA",
			},
			Metadata: map[string]interface{}{"key": "value"},
		}

		result := service.MaskOwnerResponse(owner)
		require.NotNil(t, result)

		// Verify all non-sensitive fields are preserved
		assert.Equal(t, owner.ID, result.ID)
		assert.Equal(t, tenantID, result.TenantID)
		assert.Equal(t, createdBy, result.CreatedBy)
		assert.Equal(t, updatedBy, result.UpdatedBy)
		assert.Equal(t, 5, result.Version)
		assert.Equal(t, "Alice", result.FirstName)
		assert.Equal(t, "Johnson", result.LastName)
		assert.Equal(t, "ACME Corp", result.CompanyName)
		assert.Equal(t, "Manager Name", result.ManagerName)
		assert.Equal(t, "alice@acme.com", result.Email)
		assert.Equal(t, "+1111111111", result.Phone)
		assert.Equal(t, "+2222222222", result.SecondaryPhone)
		assert.Equal(t, "company", result.OwnerType)
		assert.Equal(t, "active", result.Status)
		assert.Equal(t, "verified", result.VerificationStatus)
		assert.Equal(t, "accepted", result.InvitationStatus)
		assert.True(t, result.HasLinkedUser)
		assert.Equal(t, int64(10), result.PropertiesCount)

		// Verify address is preserved
		require.NotNil(t, result.Address)
		assert.Equal(t, "123 Main St", result.Address.Street)
		assert.Equal(t, "New York", result.Address.City)
		assert.Equal(t, "NY", result.Address.Region)
		assert.Equal(t, "10001", result.Address.PostalCode)
		assert.Equal(t, "USA", result.Address.Country)

		// Verify metadata is preserved
		assert.Equal(t, "value", result.Metadata["key"])
	})
}

// TestSensitiveDataService_HasFullAccessPermission tests role-based access control
func TestSensitiveDataService_HasFullAccessPermission(t *testing.T) {
	service := &SensitiveDataService{}
	ctx := context.Background()

	tests := []struct {
		name     string
		roles    []string
		expected bool
	}{
		{
			name:     "platform_admin does not have access (excluded by tenant isolation design)",
			roles:    []string{"platform_admin"},
			expected: false,
		},
		{
			name:     "agency_admin has access",
			roles:    []string{"agency_admin"},
			expected: true,
		},
		{
			name:     "finance_manager has access",
			roles:    []string{"finance_manager"},
			expected: true,
		},
		{
			name:     "agency_manager has access",
			roles:    []string{"agency_manager"},
			expected: true,
		},
		{
			name:     "property_manager does not have access",
			roles:    []string{"property_manager"},
			expected: false,
		},
		{
			name:     "renter does not have access",
			roles:    []string{"renter"},
			expected: false,
		},
		{
			name:     "owner does not have access",
			roles:    []string{"owner"},
			expected: false,
		},
		{
			name:     "no roles does not have access",
			roles:    []string{},
			expected: false,
		},
		{
			name:     "nil roles does not have access",
			roles:    nil,
			expected: false,
		},
		{
			name:     "multiple roles with one allowed",
			roles:    []string{"renter", "property_manager", "finance_manager"},
			expected: true,
		},
		{
			name:     "multiple roles all disallowed",
			roles:    []string{"renter", "property_manager", "viewer"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accessCtx := SensitiveDataAccessContext{
				TenantID:  domain.NewID(),
				UserID:    domain.NewID(),
				UserRoles: tt.roles,
			}

			result := service.HasFullAccessPermission(ctx, accessCtx)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestSensitiveDataService_GetOwnerMasked tests the GetOwnerMasked method
func TestSensitiveDataService_GetOwnerMasked(t *testing.T) {
	service := &SensitiveDataService{}
	ctx := context.Background()

	taxRate := 0.20
	owner := &OwnerResponse{
		ID:        domain.NewID(),
		FirstName: "Test",
		LastName:  "User",
		TaxInfo: &TaxInfoResponse{
			TaxID:   "TAX123456",
			TaxType: "Income",
			TaxRate: &taxRate,
		},
	}

	accessCtx := SensitiveDataAccessContext{
		TenantID:  domain.NewID(),
		UserID:    domain.NewID(),
		UserRoles: []string{"renter"},
	}

	result := service.GetOwnerMasked(ctx, accessCtx, owner)
	require.NotNil(t, result)
	assert.Equal(t, owner.ID, result.ID)
	assert.Equal(t, "Test", result.FirstName)
	require.NotNil(t, result.TaxInfo)
	// TAX123456 = 9 chars, so mask = 5 asterisks + "3456"
	assert.Equal(t, "*****3456", result.TaxInfo.TaxIDLast4)
	assert.True(t, result.TaxInfo.HasTaxID)
}

// TestSensitiveDataService_GetOwnerFull tests the GetOwnerFull method
func TestSensitiveDataService_GetOwnerFull(t *testing.T) {
	// Note: This test doesn't use the auditor, so we can test the permission logic
	service := &SensitiveDataService{}
	ctx := context.Background()

	taxRate := 0.20
	owner := &OwnerResponse{
		ID:        domain.NewID(),
		FirstName: "Test",
		LastName:  "User",
		TaxInfo: &TaxInfoResponse{
			TaxID:   "TAX123456",
			TaxType: "Income",
			TaxRate: &taxRate,
		},
	}

	t.Run("nil owner returns nil", func(t *testing.T) {
		accessCtx := SensitiveDataAccessContext{
			TenantID:  domain.NewID(),
			UserID:    domain.NewID(),
			UserRoles: []string{"platform_admin"},
		}

		result, err := service.GetOwnerFull(ctx, accessCtx, nil)
		require.NoError(t, err)
		assert.Nil(t, result)
	})

	t.Run("user with permission gets full data", func(t *testing.T) {
		accessCtx := SensitiveDataAccessContext{
			TenantID:  domain.NewID(),
			UserID:    domain.NewID(),
			UserRoles: []string{"finance_manager"},
		}

		result, err := service.GetOwnerFull(ctx, accessCtx, owner)
		require.NoError(t, err)
		require.NotNil(t, result)

		// Full data should be returned
		assert.Equal(t, owner.ID, result.ID)
		assert.Equal(t, "TAX123456", result.TaxInfo.TaxID)
	})

	t.Run("user without permission gets access denied", func(t *testing.T) {
		accessCtx := SensitiveDataAccessContext{
			TenantID:  domain.NewID(),
			UserID:    domain.NewID(),
			UserRoles: []string{"renter"},
		}

		result, err := service.GetOwnerFull(ctx, accessCtx, owner)
		require.Error(t, err)
		assert.Nil(t, result)

		// Check error type
		domainErr, ok := err.(*domain.DomainError)
		require.True(t, ok, "error should be a DomainError")
		assert.Equal(t, "ACCESS_DENIED", domainErr.Type)
	})
}

// TestRedactedTaxInfoResponse tests the structure of RedactedTaxInfoResponse
func TestRedactedTaxInfoResponse(t *testing.T) {
	t.Run("full tax info", func(t *testing.T) {
		taxRate := 0.15
		response := RedactedTaxInfoResponse{
			TaxIDLast4: "****5678",
			HasTaxID:   true,
			TaxType:    "VAT",
			TaxRate:    &taxRate,
		}

		assert.Equal(t, "****5678", response.TaxIDLast4)
		assert.True(t, response.HasTaxID)
		assert.Equal(t, "VAT", response.TaxType)
		assert.Equal(t, 0.15, *response.TaxRate)
	})

	t.Run("no tax info", func(t *testing.T) {
		response := RedactedTaxInfoResponse{
			TaxIDLast4: "",
			HasTaxID:   false,
			TaxType:    "",
			TaxRate:    nil,
		}

		assert.Equal(t, "", response.TaxIDLast4)
		assert.False(t, response.HasTaxID)
	})
}

// TestDefaultMaskingConfigs tests the default masking configuration
func TestDefaultMaskingConfigs(t *testing.T) {
	t.Run("CRITICAL config", func(t *testing.T) {
		config := DefaultMaskingConfigs["CRITICAL"]
		assert.Equal(t, MaskingLevelPartial, config.Level)
		assert.Equal(t, 4, config.VisibleChars)
		assert.True(t, config.RequiresAudit)
		assert.Contains(t, config.AllowedRoles, "platform_admin")
		assert.Contains(t, config.AllowedRoles, "agency_admin")
		assert.Contains(t, config.AllowedRoles, "finance_manager")
	})

	t.Run("HIGH config", func(t *testing.T) {
		config := DefaultMaskingConfigs["HIGH"]
		assert.Equal(t, MaskingLevelPartial, config.Level)
		assert.True(t, config.RequiresAudit)
		assert.Contains(t, config.AllowedRoles, "agency_manager")
	})

	t.Run("MEDIUM config", func(t *testing.T) {
		config := DefaultMaskingConfigs["MEDIUM"]
		assert.Equal(t, MaskingLevelFull, config.Level)
		assert.False(t, config.RequiresAudit)
	})

	t.Run("LOW config", func(t *testing.T) {
		config := DefaultMaskingConfigs["LOW"]
		assert.Equal(t, MaskingLevelFull, config.Level)
		assert.False(t, config.RequiresAudit)
	})
}
