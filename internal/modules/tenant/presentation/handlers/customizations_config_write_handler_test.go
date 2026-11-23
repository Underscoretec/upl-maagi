package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/mock"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

// ApplyConfigKnobs makes the mock satisfy configMutationPort; it captures the
// forwarded items so tests can assert what the handler validated + passed on.
func (m *mockTenantSettingsRepo) ApplyConfigKnobs(ctx context.Context, tenantID domain.ID, label string, items []tenantDomain.ConfigKnobWrite) error {
	args := m.Called(ctx, tenantID, label, items)
	if args.Error(0) == nil {
		m.appliedItems = items
	}
	return args.Error(0)
}

func doPatchConfig(t *testing.T, repo *mockTenantSettingsRepo, body string) (int, map[string]any) {
	t.Helper()
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	c, w := settingsVersionsTestContext(http.MethodPatch, "/api/v1/config", body)
	h.PatchConfig(c)
	var env map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	return w.Code, env
}

func itemValue(items []tenantDomain.ConfigKnobWrite, key string) (string, bool) {
	for _, it := range items {
		if it.Key == key {
			return string(it.Value), true
		}
	}
	return "", false
}

func TestPatchConfig_UnknownKey(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	code, _ := doPatchConfig(t, repo, `{"key":"does_not_exist","value":"x"}`)
	if code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400", code)
	}
	repo.AssertNotCalled(t, "ApplyConfigKnobs", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

// C2.5: the L2 write path rejects a key that isn't tenant-overridable in the scope model
// (limits.users.max_count is L0-only / plan-derived — gap #12).
func TestPatchConfig_LayerNotAllowed(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	code, env := doPatchConfig(t, repo, `{"key":"limits.users.max_count","value":5}`)
	if code != http.StatusForbidden {
		t.Fatalf("status=%d, want 403 (scope gate)", code)
	}
	if env != nil {
		if errObj, ok := env["error"].(map[string]any); ok && errObj["code"] != "CONFIG_LAYER_NOT_ALLOWED" {
			t.Errorf("error code = %v, want CONFIG_LAYER_NOT_ALLOWED", errObj["code"])
		}
	}
	repo.AssertNotCalled(t, "ApplyConfigKnobs", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestPatchConfig_InvalidEnumValue(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	code, _ := doPatchConfig(t, repo, `{"key":"owner_statement_attribution_mode","value":"bogus"}`)
	if code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400 (enum reject)", code)
	}
	repo.AssertNotCalled(t, "ApplyConfigKnobs", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestPatchConfig_OutOfRangeRejected(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	code, _ := doPatchConfig(t, repo, `{"key":"payment_profile.due_day","value":99}`)
	if code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400 (range)", code)
	}
	repo.AssertNotCalled(t, "ApplyConfigKnobs", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestPatchConfig_InvalidGenerationSchedule(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	// Structurally valid JSON, but mode is not a recognised value → .Valid() fails.
	code, _ := doPatchConfig(t, repo, `{"key":"renter_generation_schedule","value":{"mode":"bogus"}}`)
	if code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400 (schedule.Valid)", code)
	}
	repo.AssertNotCalled(t, "ApplyConfigKnobs", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestPatchConfig_ValidScalarWrite(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	repo.On("ApplyConfigKnobs", mock.Anything, mock.Anything, "owner_statement_attribution_mode", mock.Anything).Return(nil)
	code, _ := doPatchConfig(t, repo, `{"key":"owner_statement_attribution_mode","value":"deposit","reason":"policy change"}`)
	if code != http.StatusOK {
		t.Fatalf("status=%d, want 200", code)
	}
	if v, ok := itemValue(repo.appliedItems, "owner_statement_attribution_mode"); !ok || v != `"deposit"` {
		t.Fatalf("forwarded value = %q (ok=%v), want \"deposit\"", v, ok)
	}
	repo.AssertExpectations(t)
}

func TestPatchConfig_PaymentProfileLeafForwarded(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	repo.On("ApplyConfigKnobs", mock.Anything, mock.Anything, "payment_profile.due_day", mock.Anything).Return(nil)
	code, _ := doPatchConfig(t, repo, `{"key":"payment_profile.due_day","value":5}`)
	if code != http.StatusOK {
		t.Fatalf("status=%d, want 200", code)
	}
	if v, ok := itemValue(repo.appliedItems, "payment_profile.due_day"); !ok || v != `5` {
		t.Fatalf("forwarded value = %q (ok=%v), want 5", v, ok)
	}
	repo.AssertExpectations(t)
}

func TestPatchConfig_Batch_OneCallAllItems(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	// A single ApplyConfigKnobs call = one tx, one version for the whole batch.
	repo.On("ApplyConfigKnobs", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()
	body := `{"reason":"section save","items":[
		{"key":"owner_statement_attribution_mode","value":"deposit"},
		{"key":"payment_profile.due_day","value":9}
	]}`
	code, _ := doPatchConfig(t, repo, body)
	if code != http.StatusOK {
		t.Fatalf("status=%d, want 200", code)
	}
	if len(repo.appliedItems) != 2 {
		t.Fatalf("forwarded %d items, want 2", len(repo.appliedItems))
	}
	repo.AssertExpectations(t) // exactly one ApplyConfigKnobs call
}

func TestPatchConfig_Batch_RejectsDuplicateKey(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	body := `{"items":[
		{"key":"payment_profile.due_day","value":5},
		{"key":"payment_profile.due_day","value":6}
	]}`
	code, _ := doPatchConfig(t, repo, body)
	if code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400 (duplicate key)", code)
	}
	repo.AssertNotCalled(t, "ApplyConfigKnobs", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestPatchConfig_Batch_AtomicOnInvalidItem(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	body := `{"items":[
		{"key":"payment_profile.due_day","value":5},
		{"key":"owner_statement_attribution_mode","value":"bogus"}
	]}`
	code, _ := doPatchConfig(t, repo, body)
	if code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400 (atomic reject)", code)
	}
	repo.AssertNotCalled(t, "ApplyConfigKnobs", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}
