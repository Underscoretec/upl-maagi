/**
 * Company Branding Store
 * Manages global company branding settings
 */

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { CompanyBranding, TemplateBrandingOverride } from '@/types/companyBranding'
import { defaultCompanyBranding, mergeBranding } from '@/types/companyBranding'
import { companyBrandingApi } from '@/services/companyBrandingApi'

export const useCompanyBrandingStore = defineStore('companyBranding', () => {
  // State
  const globalBranding = ref<CompanyBranding | null>(null)
  const isLoading = ref(false)
  const isSaving = ref(false)
  const error = ref<string | null>(null)
  const lastFetched = ref<Date | null>(null)

  // Computed
  const hasBranding = computed(() => {
    return globalBranding.value !== null && globalBranding.value.companyName !== ''
  })

  const branding = computed(() => {
    return globalBranding.value || defaultCompanyBranding
  })

  // Actions
  const fetchBranding = async (force = false) => {
    // Don't refetch if recently fetched (within 5 minutes) unless forced
    if (!force && lastFetched.value && Date.now() - lastFetched.value.getTime() < 5 * 60 * 1000) {
      return globalBranding.value
    }

    isLoading.value = true
    error.value = null

    try {
      const brandingData = await companyBrandingApi.getCompanyBranding()
      globalBranding.value = brandingData
      lastFetched.value = new Date()
      return brandingData
    } catch (err: unknown) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to fetch company branding'
      error.value = errorMessage
      console.error('Failed to fetch company branding:', err)
      // Return default branding on error
      return defaultCompanyBranding
    } finally {
      isLoading.value = false
    }
  }

  const updateBranding = async (newBranding: Partial<CompanyBranding>) => {
    isSaving.value = true
    error.value = null

    try {
      const updated = await companyBrandingApi.updateCompanyBranding(newBranding)
      globalBranding.value = updated
      lastFetched.value = new Date()
      return updated
    } catch (err: unknown) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to update company branding'
      error.value = errorMessage
      console.error('Failed to update company branding:', err)
      throw err
    } finally {
      isSaving.value = false
    }
  }

  const uploadLogo = async (file: File) => {
    isSaving.value = true
    error.value = null

    try {
      const logoUrl = await companyBrandingApi.uploadCompanyLogo(file)
      if (globalBranding.value) {
        globalBranding.value.logoUrl = logoUrl
      } else {
        globalBranding.value = { ...defaultCompanyBranding, logoUrl }
      }
      lastFetched.value = new Date()
      return logoUrl
    } catch (err: unknown) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to upload logo'
      error.value = errorMessage
      console.error('Failed to upload logo:', err)
      throw err
    } finally {
      isSaving.value = false
    }
  }

  /**
   * Get merged branding for a template (global + template overrides)
   */
  const getTemplateBranding = async (templateId: string | undefined): Promise<CompanyBranding> => {
    // Ensure global branding is loaded
    if (!globalBranding.value) {
      await fetchBranding()
    }

    // If no template ID, return global branding
    if (!templateId) {
      return branding.value
    }

    try {
      // Try to get template-specific overrides
      const override = await companyBrandingApi.getTemplateBranding(templateId)
      return mergeBranding(globalBranding.value, override)
    } catch (err) {
      // If template doesn't have overrides, return global branding
      console.warn('Template branding not found, using global:', err)
      return branding.value
    }
  }

  /**
   * Save template-specific branding overrides
   */
  const saveTemplateBranding = async (
    templateId: string,
    override: TemplateBrandingOverride,
  ): Promise<void> => {
    isSaving.value = true
    error.value = null

    try {
      await companyBrandingApi.updateTemplateBranding(templateId, override)
    } catch (err: unknown) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to save template branding'
      error.value = errorMessage
      console.error('Failed to save template branding:', err)
      throw err
    } finally {
      isSaving.value = false
    }
  }

  /**
   * Reset to default branding
   */
  const resetBranding = () => {
    globalBranding.value = null
    lastFetched.value = null
    error.value = null
  }

  return {
    // State
    globalBranding,
    isLoading,
    isSaving,
    error,
    // Computed
    hasBranding,
    branding,
    // Actions
    fetchBranding,
    updateBranding,
    uploadLogo,
    getTemplateBranding,
    saveTemplateBranding,
    resetBranding,
  }
})
