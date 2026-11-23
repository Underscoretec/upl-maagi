<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import { useToast } from '@/composables/useToast'
import { ArrowLeft, Loader2 } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { documentApi } from '@/services/documentApi'
import { handleDocumentGenerateError, TemplateNotPublishedError } from '@/utils/documentGenerateError'
import { propertyApi } from '@/services/propertyApi'
import { renterApi } from '@/services/renterApi'
import { useFavoriteTemplatesStore } from '@/stores/favoriteTemplates'
import type { Property } from '@/types'
import type { Renter } from '@/types/renter'

const router = useRouter()
const toast = useToast()
const { t } = useTranslation()
const favoriteStore = useFavoriteTemplatesStore()

const breadcrumbItems = computed(() => [
  { label: t('documents.title', 'Documents') },
  { label: t('documents.generate.title', 'Generate Document') },
  { label: t('leases.generate.title', 'Generate Lease Agreement') },
])

const formData = reactive({
  property_id: '',
  renter_id: '',
  start_date: '',
  end_date: '',
  monthly_rent: 0,
  security_deposit: 0,
})

const properties = ref<Property[]>([])
const renters = ref<Renter[]>([])
const selectedProperty = ref<Property | null>(null)
const selectedRenter = ref<Renter | null>(null)
const isLoading = ref(false)
const isSubmitting = ref(false)

// Document templates from API
const availableDocumentTemplates = ref<any[]>([])
const selectedDocumentTemplateId = ref<string>('')
const isLoadingTemplates = ref(false)
const defaultTemplateForType = ref<{ id: string; name: string } | null>(null)

const DOCUMENT_TYPE = 'lease' as const

const loadData = async () => {
  isLoading.value = true
  try {
    const [propertiesRes, rentersRes] = await Promise.all([
      propertyApi.getProperties({ page: 1, page_size: 100 }),
      renterApi.getRenters({ page: 1, page_size: 100 }),
    ])
    properties.value = propertiesRes.data.properties || []
    renters.value = rentersRes.data.renters || []
  } catch (error) {
    console.error('Failed to load data:', error)
  } finally {
    isLoading.value = false
  }
}

// Load document templates (and backend default for this type)
const loadDocumentTemplates = async () => {
  isLoadingTemplates.value = true
  defaultTemplateForType.value = null
  try {
    const [response, defaultFromApi] = await Promise.all([
      documentApi.listTemplates(DOCUMENT_TYPE),
      documentApi.getDefaultTemplate(DOCUMENT_TYPE),
    ])
    const templates = response.templates || response.Templates || []
    availableDocumentTemplates.value = favoriteStore.sortWithFavoritesFirst(templates)

    if (defaultFromApi && templates.some((t: any) => (t.id || t.template_id) === (defaultFromApi.id || defaultFromApi.template_id))) {
      const id = defaultFromApi.id || defaultFromApi.template_id || ''
      const name = defaultFromApi.name || (defaultFromApi as any).Name || ''
      defaultTemplateForType.value = { id, name }
      selectedDocumentTemplateId.value = id
    } else {
      const fallback = templates.find((t: any) => t.is_default || t.IsDefault) || templates[0]
      if (fallback) selectedDocumentTemplateId.value = fallback.id || fallback.template_id || ''
    }
  } catch (error: any) {
    console.error('Failed to load document templates:', error)
  } finally {
    isLoadingTemplates.value = false
  }
}

const handleSubmit = async () => {
  if (!formData.property_id || !formData.renter_id || !formData.start_date || !formData.end_date) {
    toast.error({
      key: 'leases.generate.validation',
      fallback: t('leases.generate.validation', 'Please fill in all required fields'),
    })
    return
  }

  isSubmitting.value = true
  // Use selected template ID from UI, or fallback to first available
  let templateId: string | undefined = selectedDocumentTemplateId.value || undefined

  // If no template selected, try to find one
  if (!templateId && availableDocumentTemplates.value.length > 0) {
    const defaultTemplate = availableDocumentTemplates.value.find((t: any) => t.is_default || t.IsDefault) || availableDocumentTemplates.value[0]
    templateId = defaultTemplate?.id || defaultTemplate?.ID || defaultTemplate?.template_id || ''
  }

  // If still no template, show error
  if (!templateId) {
    try {
      const allTemplates = await documentApi.listTemplates()
      const allAvailable = allTemplates.Templates || allTemplates.templates || []
      const templateTypes = [...new Set(allAvailable.map((t: any) => t.document_type || t.DocumentType))]

      toast.error({
        key: 'leases.generate.noTemplateError',
        fallback: t('leases.generate.noTemplateError', 'No lease template available. Please create a template first in Documents > Templates.'),
      }, { timeout: 10000 })
      isSubmitting.value = false
      return
    } catch (listError: any) {
      console.error('Failed to list all templates:', listError)
      toast.error({
        key: 'leases.generate.noTemplateError',
        fallback: t('leases.generate.noTemplateError', 'No lease template available. Please create a template first in Documents > Templates.'),
      }, { timeout: 8000 })
      isSubmitting.value = false
      return
    }
  }

  try {

    // Generate lease document - payload matches template structure from curl test
    // Template expects nested objects: data.tenant.*, data.property.*
    // Template also has syntax error: formatDate called with 1 arg instead of 2 (backend issue)
    const startDate = new Date(formData.start_date)
    const endDate = new Date(formData.end_date)
    const leaseDurationMonths = Math.round((endDate.getTime() - startDate.getTime()) / (1000 * 60 * 60 * 24 * 30))

    const generateRequest: any = {
      document_type: 'lease',
      language: 'en',
      data: {
        // Basic lease info
        leaseNumber: `LEASE-${Date.now()}`,
        leaseId: `LEASE-${Date.now()}`, // Keep for backward compatibility
        leaseStartDate: formData.start_date,
        leaseEndDate: formData.end_date,
        leaseDuration: `${leaseDurationMonths} months`,
        startDate: formData.start_date, // Backward compatibility
        endDate: formData.end_date, // Backward compatibility

        // Tenant info (template expects nested object)
        tenant: {
          name: selectedRenter.value
            ? `${selectedRenter.value.first_name} ${selectedRenter.value.last_name}`
            : '',
          email: selectedRenter.value?.email || '',
          phone: selectedRenter.value?.phone || '',
        },
        renterId: formData.renter_id, // Keep for backward compatibility
        renterName: selectedRenter.value
          ? `${selectedRenter.value.first_name} ${selectedRenter.value.last_name}`
          : '', // Keep for backward compatibility

        // Property info (template expects nested object)
        property: {
          address: selectedProperty.value?.address?.street || selectedProperty.value?.title || '',
          city: selectedProperty.value?.address?.city || selectedProperty.value?.city || '',
          state: selectedProperty.value?.address?.district || selectedProperty.value?.region || '',
          zipCode: '', // PropertyAddress doesn't have postal_code
          unit: '', // PropertyCharacteristics doesn't have unit_number
          type: selectedProperty.value?.property_type || '',
          bedrooms: selectedProperty.value?.characteristics?.bedrooms || 0,
          bathrooms: selectedProperty.value?.characteristics?.bathrooms || 0,
        },
        propertyId: formData.property_id, // Keep for backward compatibility
        propertyTitle: selectedProperty.value?.title || '', // Keep for backward compatibility
        propertyAddress: selectedProperty.value?.address?.street
          ? `${selectedProperty.value.address.street}, ${selectedProperty.value.address.city || ''}`.trim()
          : selectedProperty.value?.title || '', // Keep for backward compatibility

        // Financial info
        monthlyRent: formData.monthly_rent,
        securityDeposit: formData.security_deposit,
        currency: 'XOF',

        // Additional fields template might use
        rentDueDay: 1, // Default to 1st of month
        noticeRequired: '30', // Default 30 days notice
      },
    }
    // Always include template_id if we have one (required by backend)
    if (templateId) {
      generateRequest.template_id = templateId
    }
    await documentApi.generateDocument(generateRequest)

    toast.success({
      key: 'leases.generate.success',
      fallback: t('leases.generate.success', 'Lease agreement generated successfully'),
    })

    setTimeout(() => {
      router.push('/documents')
    }, 1500)
  } catch (error: unknown) {
    if (error instanceof TemplateNotPublishedError) {
      handleDocumentGenerateError(error, { toast, router, t })
      return
    }
    const err = error as { response?: { data?: { message?: string; details?: string } }; message?: string }
    const errorMessage = err?.response?.data?.message || err?.message || 'Failed to generate lease agreement'
    const errorDetails = err?.response?.data?.details || ''
    const fullErrorText = `${errorMessage} ${errorDetails}`.toLowerCase()

    if (errorMessage.includes('template not found') || errorDetails.includes('template not found') || errorDetails.includes('default template not found')) {
      // Try to list available templates to show user what's available
      try {
        const allTemplates = await documentApi.listTemplates()
        const allAvailable = allTemplates.Templates || allTemplates.templates || []
        const templateTypes = [...new Set(allAvailable.map((t: any) => t.document_type || t.DocumentType))]

        toast.error({
          key: 'leases.generate.noTemplateError',
          fallback: t('leases.generate.noTemplateError', 'No lease template available. Please create a template first in Documents > Templates.'),
        }, { timeout: 10000 })
      } catch {
        toast.error({
          key: 'leases.generate.noTemplateError',
          fallback: t('leases.generate.noTemplateError', 'No lease template available. Please create a template first in Documents > Templates.'),
        }, { timeout: 8000 })
      }
    } else if (
      fullErrorText.includes('formatdate') ||
      fullErrorText.includes('helper') ||
      fullErrorText.includes('wrong number of arguments') ||
      fullErrorText.includes('needed 2 but got 1') ||
      errorDetails.includes('formatDate') ||
      errorDetails.includes('Helper')
    ) {
      // Template syntax error - formatDate issue
      toast.error({
        key: 'leases.generate.templateFormatDateError',
        fallback: t('leases.generate.templateFormatDateError', 'Template Error: The lease template has a formatDate syntax error. The template is using formatDate without a format string (e.g., {{formatDate data.leaseStartDate}} should be {{formatDate data.leaseStartDate \'DD MMM YYYY\'}}). Please go to Documents > Templates, find the lease template, and click "Fix formatDate" to automatically fix this issue.'),
      }, { timeout: 15000 })

      // Redirect to templates page after a delay
      setTimeout(() => {
        router.push('/administration/templates')
      }, 3000)
    } else {
      toast.error({
        key: 'leases.generate.error',
        fallback: t('leases.generate.error', 'Failed to generate lease agreement'),
      }, { timeout: 8000 })
    }
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  loadData()
  loadDocumentTemplates()
})
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <div class="max-w-4xl mx-auto">
      <PageHeader
        :title="t('leases.generate.title', 'Generate Lease Agreement')"
        :description="t('leases.generate.subtitle', 'Create a lease agreement document')"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <Button variant="ghost" size="sm" @click="router.push('/documents/generate')">
            <ArrowLeft class="h-4 w-4" />
            {{ t('common.buttons.back', 'Back') }}
          </Button>
        </template>
      </PageHeader>

      <div class="bg-white border border-zinc-200 rounded-lg p-6 space-y-6">
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
            {{ t('leases.generate.property', 'Property') }} <span class="text-red-500">*</span>
          </label>
          <SearchableSelect
            v-model="formData.property_id"
            :options="
              properties.map((p) => ({
                value: p.id,
                label: p.title || p.property_code || p.id,
              }))
            "
            :placeholder="t('leases.generate.selectProperty', 'Select a property')"
            @update:model-value="
              (val) => {
                selectedProperty = properties.find((p) => p.id === val) || null
              }
            "
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
            {{ t('leases.generate.renter', 'Renter') }} <span class="text-red-500">*</span>
          </label>
          <SearchableSelect
            v-model="formData.renter_id"
            :options="
              renters.map((r) => ({
                value: r.id,
                label: `${r.first_name} ${r.last_name}`,
              }))
            "
            :placeholder="t('leases.generate.selectRenter', 'Select a renter')"
            @update:model-value="
              (val) => {
                selectedRenter = renters.find((r) => r.id === val) || null
              }
            "
          />
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
              {{ t('leases.generate.startDate', 'Start Date') }} <span class="text-red-500">*</span>
            </label>
            <DatePicker
              v-model="formData.start_date"
              :disable-past="true"
              :placeholder="t('leases.generate.selectStartDate', 'Select start date')"
              required
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
              {{ t('leases.generate.endDate', 'End Date') }} <span class="text-red-500">*</span>
            </label>
            <DatePicker
              v-model="formData.end_date"
              :disable-past="true"
              :min="formData.start_date || undefined"
              :placeholder="t('leases.generate.selectEndDate', 'Select end date')"
              required
            />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
              {{ t('leases.generate.monthlyRent', 'Monthly Rent (XOF)') }}
            </label>
            <input
              v-model.number="formData.monthly_rent"
              type="number"
              min="0"
              class="w-full px-4 py-3 bg-white border border-zinc-300 text-zinc-900 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-sans"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
              {{ t('leases.generate.securityDeposit', 'Security Deposit (XOF)') }}
            </label>
            <input
              v-model.number="formData.security_deposit"
              type="number"
              min="0"
              class="w-full px-4 py-3 bg-white border border-zinc-300 text-zinc-900 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-sans"
            />
          </div>
        </div>

        <!-- Document Template: show selector only when no backend default is set for this type -->
        <div class="space-y-4 border-t pt-4">
          <div v-if="defaultTemplateForType" class="flex items-center gap-2 text-sm text-muted-foreground">
            {{ t('documents.defaultTemplate.usingForThis', 'Using template') }}: <strong class="text-foreground">{{ defaultTemplateForType.name }}</strong>.
            <router-link to="/administration/templates" class="text-primary hover:underline">{{ t('documents.defaultTemplate.changeInDocuments', 'Change in Documents') }}</router-link>
          </div>
          <template v-else>
            <div>
              <label for="document_template" class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
                {{ t('leases.generate.selectTemplate', 'Select Template') }}
              </label>
              <div v-if="isLoadingTemplates" class="flex items-center space-x-2 text-sm text-zinc-500">
                <Loader2 class="h-4 w-4 animate-spin" />
                <span>{{ t('leases.generate.loadingTemplates', 'Loading templates...') }}</span>
              </div>
              <select
                v-else
                id="document_template"
                v-model="selectedDocumentTemplateId"
                class="w-full px-3 py-2 border border-zinc-300 rounded-md shadow-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary font-sans"
              >
                <option value="">{{ t('leases.generate.noTemplate', 'No template (use default)') }}</option>
                <option
                  v-for="template in availableDocumentTemplates"
                  :key="template.id || template.ID || template.template_id"
                  :value="template.id || template.ID || template.template_id"
                >
                  {{ template.name || template.Name }}
                  <span v-if="template.is_default || template.IsDefault">{{ t('leases.generate.default', '(Default)') }}</span>
                  <span v-if="template.description || template.Description"> - {{ template.description || template.Description }}</span>
                </option>
              </select>
              <p v-if="availableDocumentTemplates.length === 0 && !isLoadingTemplates" class="text-sm text-zinc-500 mt-1">
                {{ t('leases.generate.noTemplatesAvailable', 'No templates available.') }} <router-link to="/administration/templates" class="text-primary hover:underline">{{ t('leases.generate.createOne', 'Create one') }}</router-link>
              </p>
              <p class="text-xs text-muted-foreground mt-1">
                {{ t('documents.defaultTemplate.setOnceHint', 'Set a default template in Documents → Templates to skip this step next time.') }}
              </p>
            </div>
          </template>
        </div>

        <div class="flex items-center justify-end gap-3 pt-4 border-t border-zinc-200">
          <Button variant="outline" @click="router.push('/documents/generate')">
            {{ t('common.buttons.cancel', 'Cancel') }}
          </Button>
          <Button variant="default" @click="handleSubmit" :disabled="isSubmitting">
            <Loader2 v-if="isSubmitting" class="h-4 w-4 animate-spin" />
            <span v-else>{{ t('leases.generate.generateButton', 'Generate Lease Agreement') }}</span>
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
