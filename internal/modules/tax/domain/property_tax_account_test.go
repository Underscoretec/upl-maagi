package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

func TestNewPropertyTaxAccount(t *testing.T) {
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createdBy := domain.NewID()

	tests := []struct {
		name             string
		tenantID         domain.ID
		ownerID          domain.ID
		createdBy        domain.ID
		jurisdictionCode string
		ownerCode        *string
		wantErr          bool
		errMsg           string
	}{
		{
			name:             "no jurisdiction: refused, never defaulted to a country",
			tenantID:         tenantID,
			ownerID:          ownerID,
			createdBy:        createdBy,
			jurisdictionCode: "",
			ownerCode:        nil,
			wantErr:          true,
		},
		{
			name:             "valid account with CI jurisdiction",
			tenantID:         tenantID,
			ownerID:          ownerID,
			createdBy:        createdBy,
			jurisdictionCode: "CI",
			ownerCode:        strPtr("P-A3B5C"),
			wantErr:          false,
		},
		{
			name:             "valid account with SN jurisdiction",
			tenantID:         tenantID,
			ownerID:          ownerID,
			createdBy:        createdBy,
			jurisdictionCode: "SN",
			ownerCode:        nil,
			wantErr:          false,
		},
		{
			name:             "missing tenant ID",
			tenantID:         domain.ID{},
			ownerID:          ownerID,
			createdBy:        createdBy,
			jurisdictionCode: "CI",
			ownerCode:        nil,
			wantErr:          true,
			errMsg:           "tenant ID is required",
		},
		{
			name:             "missing owner ID",
			tenantID:         tenantID,
			ownerID:          domain.ID{},
			createdBy:        createdBy,
			jurisdictionCode: "CI",
			ownerCode:        nil,
			wantErr:          true,
			errMsg:           "owner ID is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := NewPropertyTaxAccount(tt.tenantID, tt.ownerID, tt.createdBy, tt.jurisdictionCode, tt.ownerCode)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && err.Error() != tt.errMsg && !contains(err.Error(), tt.errMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if account == nil {
				t.Error("expected account, got nil")
				return
			}

			// Verify default jurisdiction
			expectedJurisdiction := tt.jurisdictionCode
			if expectedJurisdiction == "" {
				expectedJurisdiction = "CI"
			}
			if account.JurisdictionCode != expectedJurisdiction {
				t.Errorf("expected jurisdiction %q, got %q", expectedJurisdiction, account.JurisdictionCode)
			}

			// Verify default status
			if account.Status != PropertyTaxAccountStatusActive {
				t.Errorf("expected status %q, got %q", PropertyTaxAccountStatusActive, account.Status)
			}

			// Verify owner code
			if tt.ownerCode != nil && account.OwnerCode == nil {
				t.Error("expected owner code to be set")
			}
			if tt.ownerCode != nil && account.OwnerCode != nil && *account.OwnerCode != *tt.ownerCode {
				t.Errorf("expected owner code %q, got %q", *tt.ownerCode, *account.OwnerCode)
			}

			// Verify domain event was added
			events := account.GetEvents()
			if len(events) != 1 {
				t.Errorf("expected 1 domain event, got %d", len(events))
			}
		})
	}
}

func TestPropertyTaxAccount_Validate(t *testing.T) {
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	tests := []struct {
		name    string
		modify  func(*PropertyTaxAccount)
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid account",
			modify:  func(a *PropertyTaxAccount) {},
			wantErr: false,
		},
		{
			name: "empty tenant ID",
			modify: func(a *PropertyTaxAccount) {
				a.TenantID = domain.ID{}
			},
			wantErr: true,
			errMsg:  "tenant ID is required",
		},
		{
			name: "empty owner ID",
			modify: func(a *PropertyTaxAccount) {
				a.OwnerID = domain.ID{}
			},
			wantErr: true,
			errMsg:  "owner ID is required",
		},
		{
			name: "empty jurisdiction code",
			modify: func(a *PropertyTaxAccount) {
				a.JurisdictionCode = ""
			},
			wantErr: true,
			errMsg:  "jurisdiction code is required",
		},
		{
			name: "jurisdiction code too long",
			modify: func(a *PropertyTaxAccount) {
				a.JurisdictionCode = "VERYLONGCODE"
			},
			wantErr: true,
			errMsg:  "jurisdiction code must be 10 characters or less",
		},
		{
			name: "invalid status",
			modify: func(a *PropertyTaxAccount) {
				a.Status = "invalid"
			},
			wantErr: true,
			errMsg:  "invalid status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := &PropertyTaxAccount{
				AggregateRoot:    domain.NewAggregateRoot(domain.NewID(), tenantID, domain.NewID()),
				OwnerID:          ownerID,
				JurisdictionCode: "CI",
				Status:           PropertyTaxAccountStatusActive,
			}

			tt.modify(account)

			err := account.Validate()

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestPropertyTaxAccount_AccountNumberMasking(t *testing.T) {
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createdBy := domain.NewID()

	account, err := NewPropertyTaxAccount(tenantID, ownerID, createdBy, "CI", nil)
	if err != nil {
		t.Fatalf("failed to create account: %v", err)
	}

	t.Run("no account number set", func(t *testing.T) {
		if account.HasAccountNumber() {
			t.Error("expected HasAccountNumber() to return false")
		}
		if account.GetAccountNumberLast4() != "" {
			t.Error("expected GetAccountNumberLast4() to return empty string")
		}
		if account.GetMaskedAccountNumber() != "" {
			t.Error("expected GetMaskedAccountNumber() to return empty string")
		}
	})

	t.Run("account number set", func(t *testing.T) {
		account.SetAccountNumber("1234567890", createdBy)

		if account.AccountNumber != "1234567890" {
			t.Errorf("expected account number %q, got %q", "1234567890", account.AccountNumber)
		}
		if account.GetAccountNumberLast4() != "7890" {
			t.Errorf("expected last 4 %q, got %q", "7890", account.GetAccountNumberLast4())
		}
		if account.GetMaskedAccountNumber() != "****7890" {
			t.Errorf("expected masked %q, got %q", "****7890", account.GetMaskedAccountNumber())
		}
	})

	t.Run("short account number", func(t *testing.T) {
		account.SetAccountNumber("123", createdBy)

		if account.GetAccountNumberLast4() != "123" {
			t.Errorf("expected last 4 %q, got %q", "123", account.GetAccountNumberLast4())
		}
		if account.GetMaskedAccountNumber() != "****123" {
			t.Errorf("expected masked %q, got %q", "****123", account.GetMaskedAccountNumber())
		}
	})

	t.Run("clear account number", func(t *testing.T) {
		account.SetAccountNumber("1234567890", createdBy)
		account.ClearAccountNumber(createdBy)

		if account.AccountNumber != "" {
			t.Error("expected account number to be empty after clear")
		}
		if account.AccountNumberEncrypted != nil {
			t.Error("expected encrypted account number to be nil after clear")
		}
	})
}

func TestPropertyTaxAccount_StatusTransitions(t *testing.T) {
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("activate already active", func(t *testing.T) {
		account, _ := NewPropertyTaxAccount(tenantID, ownerID, createdBy, "CI", nil)

		err := account.Activate(createdBy)
		if err == nil {
			t.Error("expected error when activating already active account")
		}
	})

	t.Run("suspend active account", func(t *testing.T) {
		account, _ := NewPropertyTaxAccount(tenantID, ownerID, createdBy, "CI", nil)

		err := account.Suspend(createdBy)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if !account.IsSuspended() {
			t.Error("expected account to be suspended")
		}
	})

	t.Run("activate suspended account", func(t *testing.T) {
		account, _ := NewPropertyTaxAccount(tenantID, ownerID, createdBy, "CI", nil)
		_ = account.Suspend(createdBy)

		err := account.Activate(createdBy)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if !account.IsActive() {
			t.Error("expected account to be active")
		}
	})

	t.Run("close active account", func(t *testing.T) {
		account, _ := NewPropertyTaxAccount(tenantID, ownerID, createdBy, "CI", nil)

		err := account.Close(createdBy)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if !account.IsClosed() {
			t.Error("expected account to be closed")
		}
	})

	t.Run("cannot suspend closed account", func(t *testing.T) {
		account, _ := NewPropertyTaxAccount(tenantID, ownerID, createdBy, "CI", nil)
		_ = account.Close(createdBy)

		err := account.Suspend(createdBy)
		if err == nil {
			t.Error("expected error when suspending closed account")
		}
	})

	t.Run("close already closed", func(t *testing.T) {
		account, _ := NewPropertyTaxAccount(tenantID, ownerID, createdBy, "CI", nil)
		_ = account.Close(createdBy)

		err := account.Close(createdBy)
		if err == nil {
			t.Error("expected error when closing already closed account")
		}
	})
}

func TestPropertyTaxAccount_Update(t *testing.T) {
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createdBy := domain.NewID()
	updatedBy := domain.NewID()

	account, err := NewPropertyTaxAccount(tenantID, ownerID, createdBy, "CI", nil)
	if err != nil {
		t.Fatalf("failed to create account: %v", err)
	}

	// Clear initial events
	account.ClearEvents()

	regDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	managementType := ManagementTypeAgency

	err = account.Update("SN", &regDate, &managementType, updatedBy)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if account.JurisdictionCode != "SN" {
		t.Errorf("expected jurisdiction %q, got %q", "SN", account.JurisdictionCode)
	}
	if account.RegistrationDate == nil || !account.RegistrationDate.Equal(regDate) {
		t.Errorf("expected registration date %v, got %v", regDate, account.RegistrationDate)
	}
	if account.CurrentManagementType != managementType {
		t.Errorf("expected management type %q, got %q", managementType, account.CurrentManagementType)
	}

	// Verify domain event was added
	events := account.GetEvents()
	if len(events) != 1 {
		t.Errorf("expected 1 domain event, got %d", len(events))
	}
}

func TestPropertyTaxAccount_GetJurisdictionName(t *testing.T) {
	tests := []struct {
		code     string
		expected string
	}{
		{"CI", "Côte d'Ivoire"},
		{"SN", "Senegal"},
		{"BF", "Burkina Faso"},
		{"ML", "Mali"},
		{"GH", "Ghana"},
		{"NG", "Nigeria"},
		{"TG", "Togo"},
		{"BJ", "Benin"},
		{"XX", "XX"}, // Unknown code returns itself
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			account := &PropertyTaxAccount{JurisdictionCode: tt.code}
			if got := account.GetJurisdictionName(); got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

// Helper functions

func strPtr(s string) *string {
	return &s
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsImpl(s, substr))
}

func containsImpl(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
