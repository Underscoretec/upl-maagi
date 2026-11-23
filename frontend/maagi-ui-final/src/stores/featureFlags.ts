import { defineStore } from 'pinia'
import { computed } from 'vue'
import { featureFlagsConfig } from '@/config/featureFlags'

export const useFeatureFlagsStore = defineStore('featureFlags', () => {
  const config = featureFlagsConfig

  const taxModuleEnabled = computed(() => config.modules.tax_module_enabled)
  const taxLegalEnabled = computed(() => config.modules.tax_legal_enabled)
  const salesModuleEnabled = computed(() => config.modules.sales_module_enabled)
  const analyticsAdvancedEnabled = computed(() => config.modules.analytics_advanced_enabled)
  const bulkImportEnabled = computed(() => config.modules.bulk_import_enabled)
  const prospectManagementEnabled = computed(() => config.modules.prospect_management_enabled)
  const schedulingModuleEnabled = computed(() => config.modules.scheduling_module_enabled)
  const communicationCenterEnabled = computed(() => config.modules.communication_center_enabled)
  const vendorPortalEnabled = computed(() => config.modules.vendor_portal_enabled)

  const webauthnEnabled = computed(() => config.auth.webauthn_enabled)
  const twoFactorEnabled = computed(() => config.auth.two_factor_enabled)
  const oauthEnabled = computed(() => config.auth.oauth_enabled)
  const magicLinkEnabled = computed(() => config.auth.magic_link_enabled)

  return {
    config,
    taxModuleEnabled,
    taxLegalEnabled,
    salesModuleEnabled,
    analyticsAdvancedEnabled,
    bulkImportEnabled,
    prospectManagementEnabled,
    schedulingModuleEnabled,
    communicationCenterEnabled,
    vendorPortalEnabled,
    webauthnEnabled,
    twoFactorEnabled,
    oauthEnabled,
    magicLinkEnabled,
  }
})
