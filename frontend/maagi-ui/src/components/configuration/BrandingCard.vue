<template>
  <div v-if="!headless" class="bg-white shadow rounded-lg">
    <div class="px-6 py-5">
      <!-- Header -->
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-teal-50 rounded-lg">
            <svg class="w-6 h-6 text-teal-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21a4 4 0 01-4-4V5a2 2 0 012-2h4a2 2 0 012 2v12a4 4 0 01-4 4zm0 0h12a2 2 0 002-2v-4a2 2 0 00-2-2h-2.343M11 7.343l1.657-1.657a2 2 0 012.828 0l2.829 2.829a2 2 0 010 2.828l-8.486 8.485M7 17h.01" />
            </svg>
          </div>
          <h3 class="text-lg font-semibold text-gray-900">{{ t('configuration.branding.title') }}</h3>
        </div>
        <span
          :class="isConfigured
            ? 'bg-green-100 text-green-800'
            : 'bg-gray-100 text-gray-600'"
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
        >
          {{ isConfigured ? t('configuration.branding.configured') : t('configuration.branding.default') }}
        </span>
      </div>

      <!-- Content -->
      <div class="space-y-3">
        <div v-if="isLoading" class="text-sm text-gray-600">{{ t('configuration.branding.loading') }}</div>
        <template v-else>
          <!-- Logo preview -->
          <div class="flex items-center gap-3">
            <div v-if="displaySettings.logo_url" class="flex-shrink-0 h-10 w-auto rounded border border-gray-200 overflow-hidden bg-gray-50 flex items-center justify-center p-1">
              <img :src="displaySettings.logo_url" alt="Logo" class="max-h-full max-w-[80px] object-contain" />
            </div>
            <div v-else class="flex-shrink-0 h-10 w-10 rounded border border-dashed border-gray-300 bg-gray-50 flex items-center justify-center">
              <svg class="w-5 h-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
              </svg>
            </div>
            <div class="min-w-0">
              <p class="text-sm font-medium text-gray-900 truncate">{{ displaySettings.company_name || tenantName || t('configuration.branding.noCompanyName') }}</p>
              <p v-if="displaySettings.company_tagline" class="text-xs text-gray-500 truncate">{{ displaySettings.company_tagline }}</p>
            </div>
          </div>

          <!-- Color swatch -->
          <div class="flex items-center gap-2">
            <div
              class="w-5 h-5 rounded-full border border-gray-200 flex-shrink-0"
              :style="{ backgroundColor: displaySettings.primary_color }"
              :title="displaySettings.primary_color"
            ></div>
            <span class="text-sm text-gray-600">{{ t('configuration.branding.primaryColor') }}: {{ displaySettings.primary_color }}</span>
          </div>

          <!-- Stamp indicator -->
          <div v-if="displaySettings.stamp_url" class="flex items-center gap-2">
            <svg class="w-4 h-4 text-green-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <span class="text-sm text-gray-600">{{ t('configuration.branding.stampConfigured') }}</span>
          </div>
        </template>
      </div>

      <!-- Actions -->
      <div class="mt-5 pt-5 border-t border-gray-200 space-y-2">
        <button
          @click="showEditor = true"
          class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 transition-colors"
        >
          {{ t('configuration.branding.customize') }}
        </button>
        <button
          @click="showEditor = true"
          class="w-full text-sm font-medium text-blue-600 hover:text-blue-700 flex items-center justify-center gap-1"
        >
          {{ t('configuration.branding.manage') }}
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>
    </div>
  </div>

  <!-- Editor Modal (sibling root so it renders even in headless mode) -->
  <Teleport to="body">
      <div v-if="showEditor" class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <!-- Backdrop -->
          <div class="fixed inset-0 bg-black/50 transition-opacity" @click="closeEditor"></div>

          <!-- Modal -->
          <div class="relative bg-white rounded-xl shadow-2xl w-full max-w-2xl max-h-[90vh] overflow-hidden">
            <!-- Modal header -->
            <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
              <h2 class="text-lg font-semibold text-gray-900">{{ t('configuration.branding.editorTitle') }}</h2>
              <button @click="closeEditor" class="text-gray-400 hover:text-gray-600 transition-colors">
                <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>

            <!-- Tabs -->
            <div class="border-b border-gray-200">
              <nav class="flex px-6 -mb-px">
                <button
                  v-for="tab in tabs"
                  :key="tab.id"
                  :data-testid="`branding-tab-${tab.id}`"
                  @click="activeTab = tab.id"
                  :class="[
                    'py-3 px-4 text-sm font-medium border-b-2 transition-colors',
                    activeTab === tab.id
                      ? 'border-blue-500 text-blue-600'
                      : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                  ]"
                >
                  {{ tab.label }}
                </button>
              </nav>
            </div>

            <!-- Tab content -->
            <div class="px-6 py-5 overflow-y-auto" style="max-height: calc(90vh - 200px)">
              <!-- Company Info Tab -->
              <div v-if="activeTab === 'company'" class="space-y-4">
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('configuration.branding.fields.companyName') }}</label>
                    <input v-model="form.company_name" type="text" class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm" />
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('configuration.branding.fields.tagline') }}</label>
                    <input v-model="form.company_tagline" type="text" class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm" />
                  </div>
                </div>
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('configuration.branding.fields.email') }}</label>
                    <input v-model="form.company_email" type="email" class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm" />
                  </div>
                  <div>
                    <label for="branding-company-phone" class="block text-sm font-medium text-gray-700 mb-1">{{ t('configuration.branding.fields.phone') }}</label>
                    <PhoneInput id="branding-company-phone" v-model="form.company_phone" @update:valid="phoneValid = $event" />
                  </div>
                </div>
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('configuration.branding.fields.website') }}</label>
                    <input v-model="form.company_website" type="url" class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm" />
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('configuration.branding.fields.taxId') }}</label>
                    <input v-model="form.tax_id" type="text" class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm" />
                  </div>
                </div>
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('configuration.branding.fields.address') }}</label>
                  <textarea v-model="form.company_address" rows="2" class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-sm"></textarea>
                </div>
              </div>

              <!-- Legal details tab: the country's business_registration form -->
              <div v-if="activeTab === 'legal'" class="space-y-4" data-testid="branding-legal-tab">
                <p class="text-sm text-gray-600">{{ t('configuration.legalDetails.intro') }}</p>
                <p v-if="!canEditLegal" class="rounded-md bg-amber-50 px-3 py-2 text-sm text-amber-800">
                  {{ t('configuration.legalDetails.adminOnly') }}
                </p>
                <CountryFormFields
                  v-model="legalValues"
                  :schema="legalSchema"
                  :errors="legalErrors"
                  :disabled="!canEditLegal"
                  id-prefix="legal"
                />
              </div>

              <!-- Visual Identity Tab -->
              <div v-if="activeTab === 'visual'" class="space-y-6">
                <!-- Logo upload -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-2">{{ t('configuration.branding.fields.logo') }}</label>
                  <div class="flex items-start gap-4">
                    <div class="flex-shrink-0 w-32 h-20 rounded-lg border border-dashed border-gray-300 bg-gray-50 flex items-center justify-center overflow-hidden">
                      <img v-if="logoPreview || displaySettings.logo_url" :src="logoPreview || displaySettings.logo_url" alt="Logo preview" class="max-w-full max-h-full object-contain" />
                      <svg v-else class="w-8 h-8 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
                      </svg>
                    </div>
                    <div>
                      <label class="inline-flex items-center px-3 py-1.5 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 cursor-pointer transition-colors">
                        <svg class="w-4 h-4 mr-1.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12" />
                        </svg>
                        {{ t('configuration.branding.uploadLogo') }}
                        <input type="file" accept="image/*" class="hidden" @change="handleLogoUpload" />
                      </label>
                      <p class="mt-1 text-xs text-gray-500">PNG, JPG, SVG. 200x100px</p>
                    </div>
                  </div>
                </div>

                <!-- Stamp upload -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-2">{{ t('configuration.branding.fields.stamp') }}</label>
                  <div class="flex items-start gap-4">
                    <div class="flex-shrink-0 w-32 h-20 rounded-lg border border-dashed border-gray-300 bg-gray-50 flex items-center justify-center overflow-hidden">
                      <img v-if="stampPreview || displaySettings.stamp_url" :src="stampPreview || displaySettings.stamp_url" alt="Stamp preview" class="max-w-full max-h-full object-contain" />
                      <svg v-else class="w-8 h-8 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
                      </svg>
                    </div>
                    <div>
                      <label class="inline-flex items-center px-3 py-1.5 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 cursor-pointer transition-colors">
                        <svg class="w-4 h-4 mr-1.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12" />
                        </svg>
                        {{ t('configuration.branding.uploadStamp') }}
                        <input type="file" accept="image/*" class="hidden" @change="handleStampUpload" />
                      </label>
                      <p class="mt-1 text-xs text-gray-500">PNG, JPG. 120x120px</p>
                    </div>
                  </div>
                </div>

                <!-- Colors -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-3">{{ t('configuration.branding.fields.colors') }}</label>
                  <div class="grid grid-cols-2 sm:grid-cols-3 gap-4">
                    <div v-for="color in colorFields" :key="color.key">
                      <label class="block text-xs text-gray-500 mb-1">{{ color.label }}</label>
                      <div class="flex items-center gap-2">
                        <input
                          type="color"
                          :value="(form as any)[color.key] || color.default"
                          @input="(e: Event) => (form as any)[color.key] = (e.target as HTMLInputElement).value"
                          class="w-8 h-8 rounded cursor-pointer border border-gray-300"
                        />
                        <input
                          type="text"
                          :value="(form as any)[color.key] || color.default"
                          @input="(e: Event) => (form as any)[color.key] = (e.target as HTMLInputElement).value"
                          class="flex-1 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 text-xs font-mono"
                          maxlength="7"
                          placeholder="#000000"
                        />
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <p v-if="saveError" class="px-6 pt-3 text-sm text-red-600" role="alert">{{ saveError }}</p>

            <!-- Modal footer -->
            <div class="flex items-center justify-between px-6 py-4 border-t border-gray-200 bg-gray-50">
              <button
                @click="handleReset"
                :disabled="isSaving"
                class="text-sm font-medium text-red-600 hover:text-red-700 disabled:opacity-50 transition-colors"
              >
                {{ t('configuration.branding.resetDefaults') }}
              </button>
              <div class="flex items-center gap-3">
                <button
                  @click="closeEditor"
                  class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 transition-colors"
                >
                  {{ t('configuration.branding.cancel') }}
                </button>
                <button
                  data-testid="branding-save"
                  @click="handleSave"
                  :disabled="isSaving || !phoneValid"
                  class="px-4 py-2 text-sm font-medium text-white bg-blue-600 border border-transparent rounded-md hover:bg-blue-700 disabled:opacity-50 transition-colors"
                >
                  {{ isSaving ? t('configuration.branding.saving') : t('configuration.branding.save') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import { ref, computed, onMounted, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { brandSettingsApi, type BrandSettings, type UpdateBrandSettingsPayload } from '@/services/brandSettingsApi'
import { tenantApi } from '@/services/tenantApi'
import { customizationsApi, type UISchema } from '@/services/customizationsApi'
import CountryFormFields from '@/shared/components/CountryFormFields.vue'
import {
  countryFormPayload, serverFieldErrors, validateCountryForm,
  type CountryFormErrors, type CountryFormValues,
} from '@/utils/countryForm'
import { useAuthStore } from '@/stores/auth'
import { hasAgencyAdminRole } from '@/utils/agencyAdmin'

const { t } = useI18n()

// When `headless`, the summary card is not rendered — only the editor modal,
// opened by the host via the exposed openEditor() (see defineExpose below). Lets
// the Agency Configuration rail's "Edit profile" button drive the branding
// editor without rendering the card chrome.
defineProps<{ headless?: boolean }>()

// Default brand settings (used when API is unreachable)
const defaultSettings: BrandSettings = {
  tenant_id: '',
  primary_color: '#1A73E8',
  secondary_color: '#F5F5F5',
  accent_color: '#FF6B35',
  text_color: '#212121',
  background_color: '#FFFFFF',
  primary_font: 'Roboto',
  secondary_font: 'Open Sans',
  font_size: 11,
  logo_width: 200,
  logo_height: 100,
  stamp_width: 120,
  stamp_height: 120,
  page_size: 'A4',
  page_orientation: 'portrait',
  margin_top: 20,
  margin_bottom: 20,
  margin_left: 15,
  margin_right: 15,
  watermark_enabled: false,
  watermark_opacity: 0.1,
  footer_font_size: 9,
  updated_at: ''
}

// State
const isLoading = ref(true)
const isSaving = ref(false)
const settings = ref<BrandSettings | null>(null)
const tenantName = ref<string>('')
const showEditor = ref(false)
const activeTab = ref('company')
const logoPreview = ref<string | null>(null)
const stampPreview = ref<string | null>(null)

// Display settings: use API data if available, otherwise defaults
const displaySettings = computed(() => settings.value || defaultSettings)

const tabs = computed(() => [
  { id: 'company', label: t('configuration.branding.tabs.company') },
  ...(legalSchema.value && !legalSchema.value.empty
    ? [{ id: 'legal', label: t('configuration.branding.tabs.legal') }]
    : []),
  { id: 'visual', label: t('configuration.branding.tabs.visual') }
])

// Legal details (company_info.legal), defined by the country's form.
const authStore = useAuthStore()
const canEditLegal = computed(() => hasAgencyAdminRole(authStore.user?.roles))
const legalSchema = ref<UISchema | null>(null)
const storedLegal = ref<CountryFormValues>({})
const legalValues = ref<CountryFormValues>({})
const legalErrors = ref<CountryFormErrors>({})
const saveError = ref('')
const legalChanged = computed(() =>
  JSON.stringify(countryFormPayload(legalSchema.value, legalValues.value)) !==
  JSON.stringify(countryFormPayload(legalSchema.value, storedLegal.value)))

const colorFields = computed(() => [
  { key: 'primary_color', label: t('configuration.branding.colors.primary'), default: '#1A73E8' },
  { key: 'secondary_color', label: t('configuration.branding.colors.secondary'), default: '#F5F5F5' },
  { key: 'accent_color', label: t('configuration.branding.colors.accent'), default: '#FF6B35' }
])

// Form state
const form = reactive<UpdateBrandSettingsPayload>({})
// Track original values to detect what the user actually changed
const originalValues = ref<Record<string, any>>({})

// Computed
const isConfigured = computed(() => {
  if (!settings.value) return false
  return !!(settings.value.logo_url || settings.value.company_name || settings.value.stamp_url)
})

// Load settings
const loadSettings = async () => {
  try {
    const [brandSettings, tenant] = await Promise.allSettled([
      brandSettingsApi.getBrandSettings(),
      tenantApi.getCurrentTenant()
    ])
    if (brandSettings.status === 'fulfilled') {
      settings.value = brandSettings.value
    }
    if (tenant.status === 'fulfilled') {
      tenantName.value = tenant.value.company_info?.legal_name || tenant.value.name || ''
      storedLegal.value = { ...(tenant.value.company_info?.legal ?? {}) }
    }
    try {
      legalSchema.value = await customizationsApi.getUISchema('business_registration')
    } catch {
      legalSchema.value = null // no form for this country: no Legal details tab
    }
  } catch (error) {
    console.error('Failed to load brand settings:', error)
  } finally {
    isLoading.value = false
  }
}

// Populate form from current settings (uses actual API data, not defaults)
const populateForm = () => {
  const src = settings.value
  form.company_name = src?.company_name || tenantName.value || ''
  form.company_tagline = src?.company_tagline || ''
  form.company_email = src?.company_email || ''
  form.company_phone = src?.company_phone || ''
  form.company_website = src?.company_website || ''
  form.company_address = src?.company_address || ''
  form.tax_id = src?.tax_id || ''
  form.primary_color = src?.primary_color || defaultSettings.primary_color
  form.secondary_color = src?.secondary_color || defaultSettings.secondary_color
  form.accent_color = src?.accent_color || defaultSettings.accent_color
  legalValues.value = { ...storedLegal.value }
  legalErrors.value = {}
  saveError.value = ''
  // Reset file upload fields — only set when user uploads a new file
  delete form.logo_base64
  delete form.stamp_base64
  // Snapshot original values for change detection
  originalValues.value = {
    company_name: form.company_name,
    company_tagline: form.company_tagline,
    company_email: form.company_email,
    company_phone: form.company_phone,
    company_website: form.company_website,
    company_address: form.company_address,
    tax_id: form.tax_id,
    primary_color: form.primary_color,
    secondary_color: form.secondary_color,
    accent_color: form.accent_color,
  }
}

// File upload handlers
const fileToBase64 = (file: File): Promise<string> => {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result as string)
    reader.onerror = reject
    reader.readAsDataURL(file)
  })
}

const handleLogoUpload = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  const dataUrl = await fileToBase64(file)
  logoPreview.value = dataUrl
  form.logo_base64 = dataUrl.split(',')[1]
}

const handleStampUpload = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  const dataUrl = await fileToBase64(file)
  stampPreview.value = dataUrl
  form.stamp_base64 = dataUrl.split(',')[1]
}

// Save — only send fields that the user actually changed
const phoneValid = ref(true)

const handleSave = async () => {
  if (!phoneValid.value) return
  saveError.value = ''

  // Legal details first: a rejected value keeps the editor open on that tab.
  if (canEditLegal.value && legalChanged.value) {
    legalErrors.value = validateCountryForm(legalSchema.value, legalValues.value)
    if (Object.keys(legalErrors.value).length > 0) {
      activeTab.value = 'legal'
      return
    }
    isSaving.value = true
    try {
      const updated = await tenantApi.updateLegalDetails(countryFormPayload(legalSchema.value, legalValues.value))
      storedLegal.value = { ...(updated.company_info?.legal ?? {}) }
    } catch (error: any) {
      if (error?.code === 'legal_details_invalid') {
        legalErrors.value = serverFieldErrors(error.details)
        activeTab.value = 'legal'
      } else {
        saveError.value = t('configuration.legalDetails.saveFailed')
      }
      isSaving.value = false
      return
    }
  }

  isSaving.value = true
  try {
    const payload: UpdateBrandSettingsPayload = {}
    const orig = originalValues.value

    // Company fields: only include if the user changed the value
    if (form.company_name !== orig.company_name) payload.company_name = form.company_name
    if (form.company_tagline !== orig.company_tagline) payload.company_tagline = form.company_tagline
    if (form.company_email !== orig.company_email) payload.company_email = form.company_email
    if (form.company_phone !== orig.company_phone) payload.company_phone = form.company_phone
    if (form.company_website !== orig.company_website) payload.company_website = form.company_website
    if (form.company_address !== orig.company_address) payload.company_address = form.company_address
    if (form.tax_id !== orig.tax_id) payload.tax_id = form.tax_id

    // Colors: only include if changed
    if (form.primary_color !== orig.primary_color) payload.primary_color = form.primary_color
    if (form.secondary_color !== orig.secondary_color) payload.secondary_color = form.secondary_color
    if (form.accent_color !== orig.accent_color) payload.accent_color = form.accent_color

    // File uploads: only present when user uploaded a new file via the file input
    if (form.logo_base64) payload.logo_base64 = form.logo_base64
    if (form.stamp_base64) payload.stamp_base64 = form.stamp_base64

    await brandSettingsApi.updateBrandSettings(payload)
    await loadSettings()
    logoPreview.value = null
    stampPreview.value = null
    showEditor.value = false
  } catch (error) {
    console.error('Failed to save brand settings:', error)
    saveError.value = t('configuration.branding.saveFailed')
  } finally {
    isSaving.value = false
  }
}

// Reset
const handleReset = async () => {
  if (!(await confirmDialog({ message: t('configuration.branding.resetConfirm'), tone: 'danger', confirmLabel: t('common.confirmDialog.reset') }))) return
  isSaving.value = true
  try {
    await brandSettingsApi.resetBrandSettings()
    await loadSettings()
    populateForm()
    logoPreview.value = null
    stampPreview.value = null
    showEditor.value = false
  } catch (error) {
    console.error('Failed to reset brand settings:', error)
  } finally {
    isSaving.value = false
  }
}

// Close editor
const closeEditor = () => {
  showEditor.value = false
  logoPreview.value = null
  stampPreview.value = null
}

// Init
onMounted(async () => {
  await loadSettings()
})

// Re-populate form when editor is shown.
watch(showEditor, (val) => {
  if (val) populateForm()
})

// Let a host (e.g. the Agency Configuration "Edit profile" button) open the
// editor modal directly, even in headless mode.
function openEditor() {
  showEditor.value = true
}
defineExpose({ openEditor })
</script>
