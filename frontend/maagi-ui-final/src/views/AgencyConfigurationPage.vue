<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { Building2, FileText, MapPin, Loader2 } from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import { getCurrentTenant, updateAgencyBasics } from '@/services/tenantApi'
import type { CurrentTenant, AgencyBasicsPayload, AgencyAddress } from '@/services/tenantApi'

const { t } = useTranslation(['settings'])
const toast = useToast()

const isLoading = ref(true)
const isSaving = ref(false)
const tenant = ref<CurrentTenant | null>(null)

const form = ref<AgencyBasicsPayload & { address: AgencyAddress }>({
  agency_name: '',
  legal_name: '',
  business_license: '',
  tax_id: '',
  address: {},
  phone: '',
  email: '',
  website: '',
  agency_type: 'independent_agency',
})

const agencyTypeOptions = [
  { value: 'independent_agency', labelKey: 'settings.agencyConfig.types.independentAgency', fallback: 'Independent agency' },
  { value: 'franchise', labelKey: 'settings.agencyConfig.types.franchise', fallback: 'Franchise' },
  { value: 'network', labelKey: 'settings.agencyConfig.types.network', fallback: 'Network' },
  { value: 'brokerage', labelKey: 'settings.agencyConfig.types.brokerage', fallback: 'Brokerage' },
]

const breadcrumbItems = computed(() => [
  { label: t('settings.title', 'Settings'), to: { name: 'settings' } },
  { label: t('settings.agencyConfig.title', 'Agency configuration') },
])

function mapTenantToForm(t: CurrentTenant) {
  const addr = t.company_info?.address
  form.value = {
    agency_name: t.name ?? '',
    legal_name: t.company_info?.legal_name ?? '',
    business_license: t.company_info?.business_license ?? '',
    tax_id: t.company_info?.tax_id ?? '',
    address: addr
      ? {
          street: addr.street ?? '',
          city: addr.city ?? '',
          district: addr.district ?? '',
          postal_code: addr.postal_code ?? '',
          country: addr.country ?? '',
        }
      : {},
    phone: typeof t.company_info?.phone === 'string' ? t.company_info.phone : (typeof t.company_info?.phone === 'object' && t.company_info?.phone != null ? (t.company_info.phone as { number?: string }).number : undefined) ?? '',
    email: typeof t.company_info?.email === 'string' ? t.company_info.email : (typeof t.company_info?.email === 'object' && t.company_info?.email != null ? (t.company_info.email as { value?: string }).value : undefined) ?? '',
    website: t.company_info?.website ?? '',
    agency_type: t.agency_type || 'independent_agency',
  }
}

async function fetchTenant() {
  isLoading.value = true
  try {
    const data = await getCurrentTenant()
    tenant.value = data
    mapTenantToForm(data)
  } catch {
    toast.error({ key: 'settings.agencyConfig.fetchError', fallback: 'Failed to load agency' })
  } finally {
    isLoading.value = false
  }
}

async function handleSave() {
  if (!form.value.agency_name?.trim()) {
    toast.error({ key: 'settings.agencyConfig.nameRequired', fallback: 'Agency name is required' })
    return
  }
  if (!form.value.legal_name?.trim()) {
    toast.error({ key: 'settings.agencyConfig.legalNameRequired', fallback: 'Legal name is required' })
    return
  }
  if (!form.value.email?.trim()) {
    toast.error({ key: 'settings.agencyConfig.emailRequired', fallback: 'Email is required' })
    return
  }
  isSaving.value = true
  try {
    const payload: AgencyBasicsPayload = {
      agency_name: form.value.agency_name.trim(),
      legal_name: form.value.legal_name.trim() || undefined,
      business_license: form.value.business_license?.trim() || undefined,
      tax_id: form.value.tax_id?.trim() || undefined,
      address: Object.keys(form.value.address || {}).some((k) => (form.value.address as Record<string, string>)[k])
        ? (form.value.address as AgencyAddress)
        : undefined,
      phone: form.value.phone?.trim() || undefined,
      email: form.value.email?.trim() || undefined,
      website: form.value.website?.trim() || undefined,
      agency_type: form.value.agency_type || undefined,
    }
    await updateAgencyBasics(payload)
    toast.success({ key: 'settings.agencyConfig.saveSuccess', fallback: 'Agency settings saved' })
    await fetchTenant()
  } catch (e: any) {
    toast.error({ key: 'settings.agencyConfig.saveError', fallback: e?.message || 'Failed to save' })
  } finally {
    isSaving.value = false
  }
}

onMounted(() => fetchTenant())
</script>

<template>
  <div class="">
    <PageHeader
      :title="t('settings.agencyConfig.title', 'Agency configuration')"
      :description="t('settings.agencyConfig.subtitle', 'Agency name, legal details, contact and address.')"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <button
          type="button"
          :disabled="isSaving || isLoading"
          @click="handleSave"
          class="inline-flex items-center gap-2 h-10 px-4 rounded-md bg-primary text-white text-sm font-medium hover:bg-zinc-900 disabled:opacity-50"
        >
          <Loader2 v-if="isSaving" class="h-4 w-4 animate-spin" />
          {{ isSaving ? t('common.saving', 'Saving...') : t('common.buttons.save', 'Save') }}
        </button>
      </template>
    </PageHeader>

    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <Loader2 class="w-8 h-8 animate-spin text-zinc-500" />
    </div>

    <div v-else class="max-w-2xl space-y-6">
      <!-- Basics -->
      <section class="bg-white border border-zinc-100 rounded-xl shadow-sm p-6">
        <h2 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <Building2 class="h-4 w-4 text-zinc-500" />
          {{ t('settings.agencyConfig.basics', 'Agency basics') }}
        </h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div class="sm:col-span-2">
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.agencyName', 'Agency name') }} *</label>
            <input
              v-model="form.agency_name"
              type="text"
              :placeholder="t('settings.agencyConfig.placeholders.agencyName', 'Your agency name')"
              class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md"
            />
          </div>
          <div class="sm:col-span-2">
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.legalName', 'Legal name') }} *</label>
            <input
              v-model="form.legal_name"
              type="text"
              :placeholder="t('settings.agencyConfig.placeholders.legalName', 'Legal entity name')"
              class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md"
            />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.businessLicense', 'Business license') }}</label>
            <input v-model="form.business_license" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.taxId', 'Tax ID') }}</label>
            <input v-model="form.tax_id" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div class="sm:col-span-2">
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.agencyType', 'Agency type') }}</label>
            <select v-model="form.agency_type" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md bg-white">
              <option v-for="opt in agencyTypeOptions" :key="opt.value" :value="opt.value">{{ t(opt.labelKey, opt.fallback) }}</option>
            </select>
          </div>
        </div>
      </section>

      <!-- Contact -->
      <section class="bg-white border border-zinc-100 rounded-xl shadow-sm p-6">
        <h2 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <FileText class="h-4 w-4 text-zinc-500" />
          {{ t('settings.agencyConfig.contact', 'Contact') }}
        </h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div class="sm:col-span-2">
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.email', 'Email') }} *</label>
            <input
              v-model="form.email"
              type="email"
              placeholder="contact@agency.com"
              class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md"
            />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.phone', 'Phone') }}</label>
            <input v-model="form.phone" type="text" placeholder="+1 234 567 8900" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.website', 'Website') }}</label>
            <input v-model="form.website" type="url" placeholder="https://..." class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
        </div>
      </section>

      <!-- Address -->
      <section class="bg-white border border-zinc-100 rounded-xl shadow-sm p-6">
        <h2 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
          <MapPin class="h-4 w-4 text-zinc-500" />
          {{ t('settings.agencyConfig.address', 'Address') }}
        </h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div class="sm:col-span-2">
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.street', 'Street') }}</label>
            <input v-model="form.address.street" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.city', 'City') }}</label>
            <input v-model="form.address.city" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.district', 'District') }}</label>
            <input v-model="form.address.district" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.postalCode', 'Postal code') }}</label>
            <input v-model="form.address.postal_code" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
          <div>
            <label class="block text-xs font-medium text-zinc-500 mb-1">{{ t('settings.agencyConfig.country', 'Country') }}</label>
            <input v-model="form.address.country" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md" />
          </div>
        </div>
      </section>
    </div>
  </div>
</template>
