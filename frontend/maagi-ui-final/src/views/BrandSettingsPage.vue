<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { Palette, Image as ImageIcon, Type, FileText, RotateCcw, Upload, Loader2, Stamp, Building2 } from 'lucide-vue-next'
import PageTitle from '@/components/ui/PageTitle.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import { documentBrandApi } from '@/services/documentBrandApi'
import { companyBrandingApi } from '@/services/companyBrandingApi'
import type { DocumentBrandSettings } from '@/types/documentBrand'
import { customConfirm } from '@/utils/confirm'

const { t } = useTranslation()
const toast = useToast()

const isLoading = ref(false)
const isSaving = ref(false)
const isUploadingLogo = ref(false)
const isUploadingStamp = ref(false)

// Payload aligned with backend PUT /documents/brand-settings (UpdateBrandSettingsRequest)
const settings = ref<DocumentBrandSettings>({
  primary_color: '#1A73E8',
  secondary_color: '#F5F5F5',
  accent_color: '#FF6B35',
  text_color: '#212121',
  background_color: '#FFFFFF',
  logo_url: '',
  logo_width: 200,
  logo_height: 100,
  stamp_url: '',
  stamp_width: 120,
  stamp_height: 120,
  font_family: 'Roboto, sans-serif',
  heading_font: 'Open Sans, sans-serif',
  primary_font: 'Roboto, sans-serif',
  font_size: 11,
  page_size: 'A4',
  footer_text: '',
  company_name: '',
  email: '',
  company_phone: '',
  company_email: '',
  company_website: '',
  company_address: '',
  tax_id: '',
})

interface ThemePreset {
  id: string
  name: string
  colors: { primary: string; secondary: string; accent: string; text: string; background: string }
}

const themePresets: ThemePreset[] = [
  { id: 'maagiDefault', name: 'Maagi Default', colors: { primary: '#60A5FA', secondary: '#f3f4f6', accent: '#f59e0b', text: '#1f2937', background: '#ffffff' } },
  { id: 'oceanBlue', name: 'Ocean Blue', colors: { primary: '#0ea5e9', secondary: '#eff6ff', accent: '#f43f5e', text: '#0f172a', background: '#ffffff' } },
  { id: 'forestGreen', name: 'Forest Green', colors: { primary: '#22c55e', secondary: '#f0fdf4', accent: '#eab308', text: '#14532d', background: '#ffffff' } },
  { id: 'midnight', name: 'Midnight', colors: { primary: '#6366f1', secondary: '#f8fafc', accent: '#8b5cf6', text: '#1e293b', background: '#ffffff' } },
]

const fontOptions = [
  { value: 'Roboto, sans-serif', label: 'Roboto' },
  { value: 'Open Sans, sans-serif', label: 'Open Sans' },
  { value: 'Inter, sans-serif', label: 'Inter' },
  { value: 'Lato, sans-serif', label: 'Lato' },
  { value: 'Montserrat, sans-serif', label: 'Montserrat' },
  { value: 'Arial, sans-serif', label: 'Arial' },
  { value: 'Times New Roman, serif', label: 'Times New Roman' },
]

const breadcrumbItems = computed(() => [{ label: t('common.settings.title', 'Settings'), to: { name: 'settings' } }, { label: t('common.settings.branding.title', 'Branding') }])

async function fetchSettings() {
  isLoading.value = true
  try {
    const data = await documentBrandApi.getDocumentBrandSettings()
    if (data && Object.keys(data).length > 0) {
      settings.value = {
        ...settings.value,
        primary_color: data.primary_color ?? settings.value.primary_color,
        secondary_color: data.secondary_color ?? settings.value.secondary_color,
        accent_color: data.accent_color ?? settings.value.accent_color,
        text_color: data.text_color ?? settings.value.text_color,
        background_color: data.background_color ?? settings.value.background_color,
        logo_url: data.logo_url ?? '',
        logo_width: data.logo_width ?? settings.value.logo_width,
        logo_height: data.logo_height ?? settings.value.logo_height,
        stamp_url: data.stamp_url ?? '',
        stamp_width: data.stamp_width ?? settings.value.stamp_width,
        stamp_height: data.stamp_height ?? settings.value.stamp_height,
        font_family: data.font_family ?? data.primary_font ?? settings.value.font_family,
        heading_font: data.heading_font ?? settings.value.heading_font,
        primary_font: data.primary_font ?? data.font_family ?? settings.value.primary_font,
        font_size: data.font_size ?? settings.value.font_size,
        page_size: data.page_size ?? settings.value.page_size,
        footer_text: data.footer_text ?? '',
        company_name: data.company_name ?? '',
        email: data.email ?? '',
        company_phone: data.company_phone ?? '',
        company_email: data.company_email ?? '',
        company_website: data.company_website ?? '',
        company_address: data.company_address ?? '',
        tax_id: data.tax_id ?? '',
      }
    }
  } catch {
    toast.error({ key: 'common.settings.branding.fetchError', fallback: 'Failed to load brand settings' })
  } finally {
    isLoading.value = false
  }
}

function applyPreset(preset: ThemePreset) {
  settings.value.primary_color = preset.colors.primary
  settings.value.secondary_color = preset.colors.secondary
  settings.value.accent_color = preset.colors.accent
  settings.value.text_color = preset.colors.text
  settings.value.background_color = preset.colors.background
  toast.success({ key: 'common.settings.branding.presetApplied', fallback: `Theme "${preset.name}" applied` })
}

async function handleLogoUpload(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (!file.type.startsWith('image/')) {
    toast.error({ key: 'common.settings.branding.logoInvalidType', fallback: 'Please select an image file' })
    return
  }
  isUploadingLogo.value = true
  try {
    const logoUrl = await companyBrandingApi.uploadCompanyLogo(file)
    settings.value.logo_url = logoUrl
    const img = new Image()
    img.src = logoUrl
    img.onload = () => {
      const aspectRatio = img.width / img.height
      settings.value.logo_width = Math.min(200, img.width)
      settings.value.logo_height = Math.round((settings.value.logo_width ?? 200) / aspectRatio)
    }
    toast.success({ key: 'common.settings.branding.logoUploaded', fallback: 'Logo uploaded' })
  } catch {
    toast.error({ key: 'common.settings.branding.logoUploadError', fallback: 'Failed to upload logo' })
  } finally {
    isUploadingLogo.value = false
  }
}

async function handleStampUpload(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (!file.type.startsWith('image/')) {
    toast.error({ key: 'common.settings.branding.stampInvalidType', fallback: 'Please select an image file' })
    return
  }
  isUploadingStamp.value = true
  try {
    const reader = new FileReader()
    reader.onload = () => {
      const dataUrl = reader.result as string
      if (dataUrl?.startsWith('data:')) {
        settings.value.stamp_base64 = dataUrl
        settings.value.stamp_url = ''
      }
    }
    reader.readAsDataURL(file)
    const img = new Image()
    img.src = URL.createObjectURL(file)
    img.onload = () => {
      settings.value.stamp_width = Math.min(200, img.width)
      settings.value.stamp_height = Math.round((settings.value.stamp_width ?? 120) * (img.height / img.width))
      URL.revokeObjectURL(img.src)
    }
    toast.success({ key: 'common.settings.branding.stampUploaded', fallback: 'Stamp image added' })
  } catch {
    toast.error({ key: 'common.settings.branding.stampUploadError', fallback: 'Failed to add stamp' })
  } finally {
    isUploadingStamp.value = false
  }
}

async function handleSave() {
  isSaving.value = true
  try {
    await documentBrandApi.updateDocumentBrandSettings(settings.value)
    toast.success({ key: 'common.settings.branding.saveSuccess', fallback: 'Brand settings saved' })
  } catch {
    toast.error({ key: 'common.settings.branding.saveError', fallback: 'Failed to save' })
  } finally {
    isSaving.value = false
  }
}

async function handleReset() {
  const confirmed = await customConfirm(
    t('common.settings.branding.resetConfirm', 'Reset all brand settings to defaults?'),
    { title: t('common.settings.branding.resetTitle', 'Reset'), type: 'warning', confirmText: t('common.buttons.reset', 'Reset'), cancelText: t('common.buttons.cancel', 'Cancel') },
  )
  if (!confirmed) return
  isLoading.value = true
  try {
    await documentBrandApi.resetDocumentBrandSettings()
    await fetchSettings()
    toast.success({ key: 'common.settings.branding.resetSuccess', fallback: 'Settings reset to defaults' })
  } catch {
    toast.error({ key: 'common.settings.branding.resetError', fallback: 'Failed to reset' })
  } finally {
    isLoading.value = false
  }
}

onMounted(() => fetchSettings())
</script>

<template>
  <div class="">
    <Breadcrumb :items="breadcrumbItems" />
    <div class="flex flex-wrap items-center justify-between gap-4 mt-2 mb-6">
      <PageTitle
        :title="t('common.settings.branding.title', 'Branding')"
        :subtitle="t('common.settings.branding.description', 'Logo, colors, fonts and footer used in generated documents.')"
      />
      <div class="flex items-center gap-2">
        <button
          type="button"
          :disabled="isLoading"
          @click="handleReset"
          class="inline-flex items-center gap-2 h-10 px-4 rounded-md border border-zinc-200 bg-white text-sm font-medium text-zinc-600 hover:bg-zinc-50 disabled:opacity-50"
        >
          <RotateCcw class="h-4 w-4" />
          {{ t('common.buttons.reset', 'Reset') }}
        </button>
        <button
          type="button"
          :disabled="isSaving || isLoading"
          @click="handleSave"
          class="inline-flex items-center gap-2 h-10 px-4 rounded-md bg-primary text-white text-sm font-medium hover:bg-zinc-900 disabled:opacity-50"
        >
          <Loader2 v-if="isSaving" class="h-4 w-4 animate-spin" />
          {{ isSaving ? t('common.saving', 'Saving...') : t('common.buttons.save', 'Save') }}
        </button>
      </div>
    </div>

    <div class="max-w-2xl space-y-6">
      <!-- Theme presets -->
      <section class="bg-white border border-zinc-100 rounded-xl shadow-sm p-6">
        <h2 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <Palette class="h-4 w-4 text-zinc-500" />
          {{ t('common.settings.branding.themePresets', 'Theme presets') }}
        </h2>
        <div class="flex flex-wrap gap-2">
          <button
            v-for="preset in themePresets"
            :key="preset.id"
            type="button"
            @click="applyPreset(preset)"
            class="flex items-center gap-2 px-3 py-2 rounded-lg border border-zinc-200 hover:bg-zinc-50 text-left text-sm"
          >
            <span class="flex gap-1">
              <span class="w-3 h-3 rounded-full border border-black/10" :style="{ backgroundColor: preset.colors.primary }" />
              <span class="w-3 h-3 rounded-full border border-black/10" :style="{ backgroundColor: preset.colors.accent }" />
            </span>
            {{ preset.name }}
          </button>
        </div>
      </section>

      <!-- Colors -->
      <section class="bg-white border border-zinc-100 rounded-xl shadow-sm p-6">
        <h2 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <Palette class="h-4 w-4 text-zinc-500" />
          {{ t('common.settings.branding.colors', 'Colors') }}
        </h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.primaryColor', 'Primary') }}</label>
            <div class="flex items-center gap-2">
              <input type="color" v-model="settings.primary_color" class="w-10 h-10 rounded border border-zinc-200 cursor-pointer p-0" />
              <input type="text" v-model="settings.primary_color" class="flex-1 px-3 py-2 text-sm border border-zinc-200 rounded-md font-mono uppercase" />
            </div>
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.secondaryColor', 'Secondary') }}</label>
            <div class="flex items-center gap-2">
              <input type="color" v-model="settings.secondary_color" class="w-10 h-10 rounded border border-zinc-200 cursor-pointer p-0" />
              <input type="text" v-model="settings.secondary_color" class="flex-1 px-3 py-2 text-sm border border-zinc-200 rounded-md font-mono uppercase" />
            </div>
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.accentColor', 'Accent') }}</label>
            <div class="flex items-center gap-2">
              <input type="color" v-model="settings.accent_color" class="w-10 h-10 rounded border border-zinc-200 cursor-pointer p-0" />
              <input type="text" v-model="settings.accent_color" class="flex-1 px-3 py-2 text-sm border border-zinc-200 rounded-md font-mono uppercase" />
            </div>
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.textColor', 'Text') }}</label>
            <div class="flex items-center gap-2">
              <input type="color" v-model="settings.text_color" class="w-10 h-10 rounded border border-zinc-200 cursor-pointer p-0" />
              <input type="text" v-model="settings.text_color" class="flex-1 px-3 py-2 text-sm border border-zinc-200 rounded-md font-mono uppercase" />
            </div>
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.backgroundColor', 'Background') }}</label>
            <div class="flex items-center gap-2">
              <input type="color" v-model="settings.background_color" class="w-10 h-10 rounded border border-zinc-200 cursor-pointer p-0" />
              <input type="text" v-model="settings.background_color" class="flex-1 px-3 py-2 text-sm border border-zinc-200 rounded-md font-mono uppercase" />
            </div>
          </div>
        </div>
      </section>

      <!-- Logo -->
      <section class="bg-white border border-zinc-100 rounded-xl shadow-sm p-6">
        <h2 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <ImageIcon class="h-4 w-4 text-zinc-500" />
          {{ t('common.settings.documentBranding.logo', 'Logo') }}
        </h2>
        <div class="space-y-4">
          <div class="relative border-2 border-dashed border-zinc-200 rounded-lg p-6 text-center" :class="{ 'opacity-50 pointer-events-none': isUploadingLogo }">
            <input type="file" accept="image/*" class="absolute inset-0 w-full h-full opacity-0 cursor-pointer z-10" @change="handleLogoUpload" />
            <div v-if="settings.logo_url" class="relative z-0">
              <img :src="settings.logo_url" class="max-h-20 mx-auto mb-2 object-contain" alt="Logo" />
              <p class="text-xs text-zinc-500">{{ t('common.settings.branding.logoUploadHint', 'Click to replace') }}</p>
            </div>
            <div v-else class="py-2">
              <Upload class="w-8 h-8 mx-auto text-zinc-400 mb-2" />
              <p class="text-sm font-medium text-zinc-900">{{ t('common.settings.branding.logoUploadTitle', 'Upload logo') }}</p>
              <p class="text-xs text-zinc-500">{{ t('common.settings.branding.logoUploadFormat', 'PNG, JPG (max 5MB)') }}</p>
            </div>
            <Loader2 v-if="isUploadingLogo" class="absolute inset-0 m-auto w-6 h-6 animate-spin text-primary z-20" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.documentBranding.logoUrl', 'Or logo URL') }}</label>
            <input v-model="settings.logo_url" type="url" :placeholder="t('common.settings.documentBranding.logoUrlPlaceholder', 'https://...')" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.documentBranding.logoWidth', 'Width (px)') }}</label>
              <input type="number" v-model.number="settings.logo_width" min="1" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
            </div>
            <div>
              <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.documentBranding.logoHeight', 'Height (px)') }}</label>
              <input type="number" v-model.number="settings.logo_height" min="1" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
            </div>
          </div>
        </div>
      </section>

      <!-- Stamp (company seal for receipts/statements) -->
      <section class="bg-white border border-zinc-100 rounded-xl shadow-sm p-6">
        <h2 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <Stamp class="h-4 w-4 text-zinc-500" />
          {{ t('common.settings.branding.stamp', 'Stamp / seal') }}
        </h2>
        <p class="text-xs text-zinc-500 mb-3">{{ t('common.settings.branding.stampDescription', 'Optional image used on stamped receipts and statements.') }}</p>
        <div class="space-y-4">
          <div class="relative border-2 border-dashed border-zinc-200 rounded-lg p-6 text-center" :class="{ 'opacity-50 pointer-events-none': isUploadingStamp }">
            <input type="file" accept="image/*" class="absolute inset-0 w-full h-full opacity-0 cursor-pointer z-10" @change="handleStampUpload" />
            <div v-if="settings.stamp_url || settings.stamp_base64" class="relative z-0">
              <img :src="settings.stamp_base64 || settings.stamp_url" class="max-h-20 mx-auto mb-2 object-contain" alt="Stamp" />
              <p class="text-xs text-zinc-500">{{ t('common.settings.branding.stampUploadHint', 'Click to replace') }}</p>
            </div>
            <div v-else class="py-2">
              <Stamp class="w-8 h-8 mx-auto text-zinc-400 mb-2" />
              <p class="text-sm font-medium text-zinc-900">{{ t('common.settings.branding.stampUploadTitle', 'Upload stamp image') }}</p>
              <p class="text-xs text-zinc-500">{{ t('common.settings.branding.logoUploadFormat', 'PNG, JPG (max 5MB)') }}</p>
            </div>
            <Loader2 v-if="isUploadingStamp" class="absolute inset-0 m-auto w-6 h-6 animate-spin text-primary z-20" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.stampUrl', 'Or stamp URL') }}</label>
            <input v-model="settings.stamp_url" type="url" placeholder="https://..." class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
            <p v-if="settings.stamp_base64" class="text-xs text-zinc-500 mt-1">{{ t('common.settings.branding.usingUploadedStamp', 'Using uploaded image above. Clear URL to keep it.') }}</p>
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.stampWidth', 'Width (px)') }}</label>
              <input type="number" v-model.number="settings.stamp_width" min="1" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
            </div>
            <div>
              <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.stampHeight', 'Height (px)') }}</label>
              <input type="number" v-model.number="settings.stamp_height" min="1" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
            </div>
          </div>
        </div>
      </section>

      <!-- Company info -->
      <section class="bg-white border border-zinc-100 rounded-xl shadow-sm p-6">
        <h2 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <Building2 class="h-4 w-4 text-zinc-500" />
          {{ t('common.settings.branding.companyInfo', 'Company information') }}
        </h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div class="sm:col-span-2">
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.companyName', 'Company name') }}</label>
            <input v-model="settings.company_name" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.email', 'Email') }}</label>
            <input v-model="settings.email" type="email" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.companyPhone', 'Phone') }}</label>
            <input v-model="settings.company_phone" type="tel" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div class="sm:col-span-2">
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.companyWebsite', 'Website') }}</label>
            <input v-model="settings.company_website" type="url" placeholder="https://..." class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div class="sm:col-span-2">
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.companyAddress', 'Address') }}</label>
            <input v-model="settings.company_address" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.taxId', 'Tax ID / SIRET') }}</label>
            <input v-model="settings.tax_id" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
        </div>
      </section>

      <!-- Typography -->
      <section class="bg-white border border-zinc-100 rounded-xl shadow-sm p-6">
        <h2 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <Type class="h-4 w-4 text-zinc-500" />
          {{ t('common.settings.branding.typography', 'Typography') }}
        </h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.documentBranding.bodyFont', 'Body font') }}</label>
            <select v-model="settings.font_family" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md bg-white">
              <option v-for="f in fontOptions" :key="f.value" :value="f.value">{{ f.label }}</option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.documentBranding.headingFont', 'Heading font') }}</label>
            <select v-model="settings.heading_font" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md bg-white">
              <option v-for="f in fontOptions" :key="f.value" :value="f.value">{{ f.label }}</option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.primaryFont', 'Primary font (PDF)') }}</label>
            <select v-model="settings.primary_font" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md bg-white">
              <option v-for="f in fontOptions" :key="f.value" :value="f.value">{{ f.label }}</option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.fontSize', 'Font size (pt)') }}</label>
            <input type="number" v-model.number="settings.font_size" min="8" max="14" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('common.settings.branding.pageSize', 'Page size') }}</label>
            <select v-model="settings.page_size" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md bg-white">
              <option value="A4">A4</option>
              <option value="Letter">{{ t('common.settings.branding.pageSizeLetter', 'Letter') }}</option>
              <option value="A3">A3</option>
            </select>
          </div>
        </div>
      </section>

      <!-- Footer text (document footer) -->
      <section class="bg-white border border-zinc-100 rounded-xl shadow-sm p-6">
        <h2 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <FileText class="h-4 w-4 text-zinc-500" />
          {{ t('common.settings.branding.documentFooter', 'Document footer') }}
        </h2>
        <p class="text-xs text-zinc-500 mb-2">{{ t('common.settings.branding.documentFooterDescription', 'Shown at the bottom of generated documents (invoices, receipts, statements).') }}</p>
        <textarea
          v-model="settings.footer_text"
          rows="3"
          :placeholder="t('common.settings.documentBranding.footerTextPlaceholder', 'Company name | contact@example.com | +123 456 789')"
          class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md resize-y"
        />
      </section>
    </div>
  </div>
</template>
