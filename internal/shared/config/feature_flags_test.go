package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultFeatureFlags_SelfSignupDisabled(t *testing.T) {
	flags := DefaultFeatureFlags()
	assert.False(t, flags.IsSelfSignupEnabled(), "self-signup should be disabled by default")
}

func TestFeatureFlags_IsSelfSignupEnabled(t *testing.T) {
	flags := DefaultFeatureFlags()
	assert.False(t, flags.IsSelfSignupEnabled())

	flags.mu.Lock()
	flags.SelfSignupEnabled = true
	flags.mu.Unlock()

	assert.True(t, flags.IsSelfSignupEnabled())
}

func TestFeatureFlags_LoadFromEnv_SelfSignup(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		expected bool
	}{
		{"true enables", "true", true},
		{"1 enables", "1", true},
		{"yes enables", "yes", true},
		{"on enables", "on", true},
		{"false disables", "false", false},
		{"0 disables", "0", false},
		{"empty string keeps default", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			flags := DefaultFeatureFlags()

			if tc.envValue != "" {
				t.Setenv("SELF_SIGNUP_ENABLED", tc.envValue)
			} else {
				os.Unsetenv("SELF_SIGNUP_ENABLED")
			}

			flags.LoadFromEnv()
			assert.Equal(t, tc.expected, flags.IsSelfSignupEnabled())
		})
	}
}

func TestFeatureFlags_LoadFromEnv_InvoiceGeneration(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		expected bool
	}{
		{"true enables", "true", true},
		{"1 enables", "1", true},
		{"false disables", "false", false},
		{"empty string keeps default (on)", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			flags := DefaultFeatureFlags()
			// Invoice-first generation is now ON by default; an env value can
			// still force it OFF per-env.
			assert.True(t, flags.IsInvoiceGenerationEnabled(), "must default ON")

			if tc.envValue != "" {
				t.Setenv("INVOICE_GENERATION_ENABLED", tc.envValue)
			} else {
				os.Unsetenv("INVOICE_GENERATION_ENABLED")
			}

			flags.LoadFromEnv()
			assert.Equal(t, tc.expected, flags.IsInvoiceGenerationEnabled())
		})
	}
}

// TestInitializeFlags_EnvOverridesFile locks the precedence defaults < file < env:
// a flag set false in the JSON file must be overridden to true by the env var.
// Regression for the load-order bug where the file clobbered env (IF-6).
func TestInitializeFlags_EnvOverridesFile(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "flags.json")
	data, err := json.Marshal(map[string]interface{}{
		"financial.invoice_generation_enabled": false, // committed default OFF
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(configFile, data, 0o600))

	t.Setenv("INVOICE_GENERATION_ENABLED", "true") // per-env override ON

	globalFlags = DefaultFeatureFlags() // reset the singleton for a clean load
	require.NoError(t, InitializeFlags(configFile))

	assert.True(t, GetGlobalFlags().IsInvoiceGenerationEnabled(),
		"env var must override the file's false (env is highest precedence)")
}

func TestFeatureFlags_LoadFromFile_SelfSignup(t *testing.T) {
	// Create a temp JSON file with self_signup_enabled: true
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "flags.json")

	data, err := json.Marshal(map[string]interface{}{
		"self_signup_enabled": true,
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(configFile, data, 0644))

	flags := DefaultFeatureFlags()
	assert.False(t, flags.IsSelfSignupEnabled())

	err = flags.LoadFromFile(configFile)
	require.NoError(t, err)
	assert.True(t, flags.IsSelfSignupEnabled())
}

func TestFeatureFlags_LoadFromFile_NotFound(t *testing.T) {
	flags := DefaultFeatureFlags()
	err := flags.LoadFromFile("/nonexistent/path.json")
	assert.Error(t, err)
}

// TestFeatureFlags_LoadFromFile_DurationStrings guards against regression of the
// 2026-05-19 outage where the production file used "fallback_timeout": "5s" and
// the default json decoder rejected it, causing the entire file to fail to load
// and every Alt-B flag to silently fall back to its zero value.
func TestFeatureFlags_LoadFromFile_DurationStrings(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "flags.json")
	require.NoError(t, os.WriteFile(configFile, []byte(`{
		"fallback_timeout": "5s",
		"keepalive_time": "30s",
		"keepalive_timeout": "10s",
		"ocr_enabled": true
	}`), 0644))

	flags := DefaultFeatureFlags()
	require.NoError(t, flags.LoadFromFile(configFile))

	assert.Equal(t, 5*time.Second, flags.FallbackTimeout)
	assert.Equal(t, 30*time.Second, flags.KeepaliveTime)
	assert.Equal(t, 10*time.Second, flags.KeepaliveTimeout)
	assert.True(t, flags.OCREnabled,
		"non-duration flags must still be loaded when duration fields exist")
}

func TestFeatureFlags_LoadFromFile_DurationAsNanoseconds(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "flags.json")
	require.NoError(t, os.WriteFile(configFile, []byte(`{
		"fallback_timeout": 5000000000
	}`), 0644))

	flags := DefaultFeatureFlags()
	require.NoError(t, flags.LoadFromFile(configFile))
	assert.Equal(t, 5*time.Second, flags.FallbackTimeout)
}

func TestFeatureFlags_LoadFromFile_InvalidDuration(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "flags.json")
	require.NoError(t, os.WriteFile(configFile, []byte(`{
		"fallback_timeout": "not-a-duration"
	}`), 0644))

	flags := DefaultFeatureFlags()
	err := flags.LoadFromFile(configFile)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "fallback_timeout")
}

func TestFeatureFlags_Update_SelfSignup(t *testing.T) {
	flags := DefaultFeatureFlags()
	assert.False(t, flags.IsSelfSignupEnabled())

	flags.Update(map[string]interface{}{
		"self_signup_enabled": true,
	})
	assert.True(t, flags.IsSelfSignupEnabled())

	flags.Update(map[string]interface{}{
		"self_signup_enabled": false,
	})
	assert.False(t, flags.IsSelfSignupEnabled())
}

func TestFeatureFlags_GetSnapshot_IncludesSelfSignup(t *testing.T) {
	flags := DefaultFeatureFlags()
	flags.mu.Lock()
	flags.SelfSignupEnabled = true
	flags.mu.Unlock()

	snapshot := flags.GetSnapshot()
	assert.True(t, snapshot.SelfSignupEnabled)
}

func TestFeatureFlags_SaveToFile_RoundTrip(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "flags.json")

	// Save with self_signup enabled
	flags := DefaultFeatureFlags()
	flags.mu.Lock()
	flags.SelfSignupEnabled = true
	flags.mu.Unlock()

	err := flags.SaveToFile(configFile)
	require.NoError(t, err)

	// Load into new instance
	flags2 := DefaultFeatureFlags()
	err = flags2.LoadFromFile(configFile)
	require.NoError(t, err)
	assert.True(t, flags2.IsSelfSignupEnabled())
}
