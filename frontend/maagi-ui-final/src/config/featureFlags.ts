/**
 * Feature flags for controlled rollout.
 * Defaults and keys align with docs/deployment/releases/1.0/RELEASE_NOTES.md Section 7 (Feature Flag Candidates).
 * Override via VITE_FEATURE_* env vars (e.g. VITE_FEATURE_TAX_MODULE=true).
 */

function fromEnv(key: string, defaultValue: boolean): boolean {
  const raw = import.meta.env[key]
  if (raw === undefined || raw === '') return defaultValue
  const s = String(raw).trim().toLowerCase()
  return s === 'true' || s === '1'
}

const defaults = {
  modules: {
    sales_module_enabled: false,
    /** When false, Tax Center is hidden from owner + agency nav (and related report shortcuts). Set VITE_FEATURE_TAX_MODULE=true to show. */
    tax_module_enabled: false,
    tax_legal_enabled: false,
    analytics_advanced_enabled: false,
    bulk_import_enabled: true,
    prospect_management_enabled: true,
    scheduling_module_enabled: false,
    communication_center_enabled: false,
    vendor_portal_enabled: false,
  },
  auth: {
    webauthn_enabled: false,
    two_factor_enabled: false,
    oauth_enabled: false,
    magic_link_enabled: false,
  },
}

export const featureFlagsConfig = {
  modules: {
    sales_module_enabled: fromEnv('VITE_FEATURE_SALES_MODULE', defaults.modules.sales_module_enabled),
    tax_module_enabled: fromEnv('VITE_FEATURE_TAX_MODULE', defaults.modules.tax_module_enabled),
    tax_legal_enabled: fromEnv('VITE_FEATURE_TAX_LEGAL', defaults.modules.tax_legal_enabled),
    analytics_advanced_enabled: fromEnv('VITE_FEATURE_ANALYTICS_ADVANCED', defaults.modules.analytics_advanced_enabled),
    bulk_import_enabled: fromEnv('VITE_FEATURE_BULK_IMPORT', defaults.modules.bulk_import_enabled),
    prospect_management_enabled: fromEnv('VITE_FEATURE_PROSPECT_MANAGEMENT', defaults.modules.prospect_management_enabled),
    // Schedules nav + routes. Env: VITE_FEATURE_SCHEDULING_MODULE or VITE_FEATURE_SCHEDULES (alias)
    scheduling_module_enabled: fromEnv('VITE_FEATURE_SCHEDULING_MODULE', defaults.modules.scheduling_module_enabled) || fromEnv('VITE_FEATURE_SCHEDULES', false),
    communication_center_enabled: fromEnv('VITE_FEATURE_COMMUNICATION_CENTER', defaults.modules.communication_center_enabled),
    vendor_portal_enabled: fromEnv('VITE_FEATURE_VENDOR_PORTAL', defaults.modules.vendor_portal_enabled),
  },
  auth: {
    // WebAuthn = Passkey login (Continue with Passkey, Passkeys in Profile). Env: VITE_FEATURE_WEBAUTHN or VITE_FEATURE_PASSKEY
    webauthn_enabled: fromEnv('VITE_FEATURE_WEBAUTHN', defaults.auth.webauthn_enabled) || fromEnv('VITE_FEATURE_PASSKEY', false),
    two_factor_enabled: fromEnv('VITE_FEATURE_TWO_FACTOR', defaults.auth.two_factor_enabled),
    oauth_enabled: fromEnv('VITE_FEATURE_OAUTH', defaults.auth.oauth_enabled),
    magic_link_enabled: fromEnv('VITE_FEATURE_MAGIC_LINK', defaults.auth.magic_link_enabled),
  },
}
