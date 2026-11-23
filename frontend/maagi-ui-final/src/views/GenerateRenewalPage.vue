<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { ArrowLeft, Loader2 } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { documentApi } from '@/services/documentApi'
import { handleDocumentGenerateError, TemplateNotPublishedError } from '@/utils/documentGenerateError'
import { leaseApi, getLeaseDisplayLabel, type Lease } from '@/services/leaseApi'
import { useFavoriteTemplatesStore } from '@/stores/favoriteTemplates'

const router = useRouter()
const { t } = useTranslation()
const toast = useToast()
const favoriteStore = useFavoriteTemplatesStore()

const breadcrumbItems = [
  { label: t('documents.title', 'Documents') },
  { label: t('documents.generate.title', 'Generate Document') },
  { label: t('leases.renewal.breadcrumb', 'Renewal Offer') },
]

const formData = reactive({
  lease_id: '',
  new_end_date: '',
  new_monthly_rent: 0,
})

const leases = ref<Lease[]>([])
const isLoading = ref(false)
const isSubmitting = ref(false)
const selectedLease = ref<Lease | null>(null)

// Document templates from API
const availableDocumentTemplates = ref<any[]>([])
const selectedDocumentTemplateId = ref<string>('')
const isLoadingTemplates = ref(false)
const defaultTemplateForType = ref<{ id: string; name: string } | null>(null)
const DOCUMENT_TYPE = 'letter' as const // Backend uses letter for renewal

const loadData = async () => {
  isLoading.value = true
  try {
    const response = await leaseApi.listLeases({ page: 1, page_size: 100 })
    leases.value = response.leases || []
  } catch (error) {
    console.error('Failed to load leases:', error)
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
      defaultTemplateForType.value = { id, name: defaultFromApi.name || (defaultFromApi as any).Name || '' }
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
  if (!formData.lease_id || !formData.new_end_date) {
    toast.error({
      key: 'renewal.generate.validation',
      fallback: 'Please fill in all required fields',
    })
    return
  }

  isSubmitting.value = true
  try {
    // Use selected template ID from UI, or fallback to first available
    let templateId: string | undefined = selectedDocumentTemplateId.value || undefined

    // If no template selected, try to find one
    if (!templateId && availableDocumentTemplates.value.length > 0) {
      const defaultTemplate = availableDocumentTemplates.value.find((t: any) => t.is_default || t.IsDefault) || availableDocumentTemplates.value[0]
      templateId = defaultTemplate?.id || defaultTemplate?.ID || defaultTemplate?.template_id || ''
    }

    // If still no template, show error
    if (!templateId) {
      toast.error({
        key: 'renewal.generate.noTemplate',
        fallback: 'No renewal template available. Please create a template first in Documents > Templates.',
      }, { timeout: 8000 })
      isSubmitting.value = false
      return
    }

    // Document title using POC naming convention: "{Type} - {Entity} - {Period}"
    // e.g. "Lease Renewal - John Doe - 2027-01"
    const renewalEntityLabel = selectedLease.value?.renter_name || selectedLease.value?.lease_number || ''
    const renewalPeriodLabel = formData.new_end_date ? String(formData.new_end_date).slice(0, 7) : ''
    const renewalTitle = renewalEntityLabel && renewalPeriodLabel
      ? `Lease Renewal - ${renewalEntityLabel} - ${renewalPeriodLabel}`
      : `Lease Renewal${renewalPeriodLabel ? ` - ${renewalPeriodLabel}` : ''}`

    // Generate document - payload matches Postman collection format
    const generateRequest: any = {
      document_type: 'letter', // Backend uses "letter" for renewal
      language: 'en',
      // Persist POC-formatted title on the document entity itself.
      title: renewalTitle,
      data: {
        title: renewalTitle,
        leaseId: formData.lease_id,
        newEndDate: formData.new_end_date,
        newMonthlyRent: formData.new_monthly_rent || selectedLease.value?.monthly_rent?.amount || 0,
        currentEndDate: selectedLease.value?.end_date || '',
        currency: selectedLease.value?.monthly_rent?.currency || 'XOF',
      },
    }
    // Only include template_id if we have one (optional per Postman collection)
    if (templateId) {
      generateRequest.template_id = templateId
    }
    await documentApi.generateDocument(generateRequest)

    toast.success({
      key: 'renewal.generate.success',
      fallback: 'Renewal offer generated successfully',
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
    const errorMessage = err?.response?.data?.message || err?.message || 'Failed to generate renewal offer'
    const errorDetails = err?.response?.data?.details || ''

    if (errorMessage.includes('template not found') || errorDetails.includes('template not found') || errorDetails.includes('default template not found')) {
      // Try to list available templates to show user what's available
      try {
        const allTemplates = await documentApi.listTemplates()
        const allAvailable = allTemplates.Templates || allTemplates.templates || []
        const templateTypes = [...new Set(allAvailable.map((t: any) => t.document_type || t.DocumentType))]

        toast.error({
          key: 'renewal.generate.noTemplate',
          fallback: `No renewal template found. Available template types: ${templateTypes.length > 0 ? templateTypes.join(', ') : 'none'}. Please create a renewal template in Documents > Templates.`,
        }, { timeout: 10000 })
      } catch (listError: any) {
        toast.error({
          key: 'renewal.generate.noTemplate',
          fallback: 'No renewal template available. Please create a template first in Documents > Templates.',
        }, { timeout: 8000 })
      }
    } else {
      toast.error({
        key: 'renewal.generate.error',
        fallback: `${errorMessage}${errorDetails ? `: ${errorDetails}` : ''}`,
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
        :title="$t('common.generateRenewalOffer')"
        :description="$t('leases.renewal.subtitle')"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <Button variant="ghost" size="sm" @click="router.push('/documents/generate')">
            <ArrowLeft class="h-4 w-4" />
            {{ $t('common.buttons.back') }}
          </Button>
        </template>
      </PageHeader>

      <div class="bg-white border border-zinc-200 rounded-lg p-6 space-y-6">
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
            {{ $t('leases.lease') }} <span class="text-red-500">*</span>
          </label>
          <SearchableSelect
            v-model="formData.lease_id"
            :options="
              leases.map((l) => ({
                value: l.id,
                label: getLeaseDisplayLabel(l),
              }))
            "
            :placeholder="$t('common.selectLease')"
            @update:model-value="
              (val) => {
                selectedLease = leases.find((l) => l.id === val) || null
                if (selectedLease) {
                  formData.new_monthly_rent = selectedLease.monthly_rent?.amount || 0
                }
              }
            "
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
            {{ $t('leases.renewal.newEndDate') }} <span class="text-red-500">*</span>
          </label>
          <DatePicker
            v-model="formData.new_end_date"
            :disable-past="true"
            :placeholder="$t('common.selectNewEndDate')"
            required
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
            {{ $t('leases.renewal.newMonthlyRent') }}
          </label>
          <input
            v-model.number="formData.new_monthly_rent"
            type="number"
            min="0"
            class="w-full px-4 py-3 bg-white border border-zinc-300 text-zinc-900 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-sans"
          />
        </div>

        <!-- Document Template: show selector only when no app default is set -->
        <div class="space-y-4 border-t pt-4">
          <div v-if="defaultTemplateForType" class="flex items-center gap-2 text-sm text-muted-foreground">
            {{ $t('documents.usingTemplate') }} <strong class="text-foreground">{{ defaultTemplateForType.name }}</strong>.
            <router-link to="/administration/templates" class="text-primary hover:underline">{{ $t('documents.changeInDocuments') }}</router-link>
          </div>
          <template v-else>
            <div>
              <label for="document_template" class="block text-sm font-medium text-zinc-700 mb-2 font-sans">
                {{ $t('documents.selectTemplate') }}
              </label>
              <div v-if="isLoadingTemplates" class="flex items-center space-x-2 text-sm text-zinc-500">
                <Loader2 class="h-4 w-4 animate-spin" />
                <span>{{ $t('documents.loadingTemplates') }}</span>
              </div>
              <select
                v-else
                id="document_template"
                v-model="selectedDocumentTemplateId"
                class="w-full px-4 py-3 bg-white border border-zinc-300 text-zinc-900 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-sans"
              >
                <option value="">{{ $t('documents.noTemplateDefault') }}</option>
                <option
                  v-for="template in availableDocumentTemplates"
                  :key="template.id || template.ID || template.template_id"
                  :value="template.id || template.ID || template.template_id"
                >
                  {{ template.name || template.Name }}
                  <span v-if="template.is_default || template.IsDefault">({{ $t('common.default') }})</span>
                  <span v-if="template.description || template.Description"> - {{ template.description || template.Description }}</span>
                </option>
              </select>
              <p v-if="availableDocumentTemplates.length === 0 && !isLoadingTemplates" class="text-sm text-zinc-500 mt-1">
                {{ $t('documents.noTemplatesAvailable') }} <router-link to="/administration/templates" class="text-primary-600 hover:underline">{{ $t('documents.createOne') }}</router-link>
              </p>
              <p class="text-xs text-muted-foreground mt-1">
                {{ $t('documents.setDefaultTemplateHint') }}
              </p>
            </div>
          </template>
        </div>

        <div class="flex items-center justify-end gap-3 pt-4 border-t border-zinc-200">
          <Button variant="outline" @click="router.push('/documents/generate')">
            {{ $t('common.buttons.cancel') }}
          </Button>
          <Button variant="default" @click="handleSubmit" :disabled="isSubmitting">
            <Loader2 v-if="isSubmitting" class="h-4 w-4 animate-spin" />
            <span v-else>{{ $t('leases.renewal.generate') }}</span>
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
