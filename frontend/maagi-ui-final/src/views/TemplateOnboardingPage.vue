<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { useDefaultDocumentTemplateStore } from '@/stores/defaultDocumentTemplate'
import { brandService } from '@/services/brandService'
import { Check, Loader2, Eye, X } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import CardHeader from '@/components/ui/card/CardHeader.vue'
import CardTitle from '@/components/ui/card/CardTitle.vue'
import CardContent from '@/components/ui/card/CardContent.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import Icon from '@/components/ui/Icon.vue'
import { documentApi, type DocumentTemplate } from '@/services/documentApi'
import { useRolePermissions } from '@/composables/useRolePermissions'
import LockOverlay from '@/components/ui/LockOverlay.vue'

const router = useRouter()
const { record403Permission } = useRolePermissions()
const { t } = useTranslation()
const toast = useToast()
const defaultTemplateStore = useDefaultDocumentTemplateStore()

// Wizard state
const step = ref(1)
const selectedDocumentType = ref<string | null>(null)
type Method = 'use_default' | 'upload' | 'create_scratch'
const selectedMethod = ref<Method | null>(null)

// Step 3: built-in template choice
const builtInTemplates = ref<DocumentTemplate[]>([])
const isLoadingTemplates = ref(false)
const useTemplateLoadingId = ref<string | null>(null)
const selectedTemplateForReview = ref<DocumentTemplate | null>(null)
const reviewPreviewHtml = ref('')
const isLoadingReviewPreview = ref(false)

// Preview modal (for "Preview" button on each template card)
const previewModalOpen = ref(false)
const previewModalTemplate = ref<DocumentTemplate | null>(null)
const previewModalHtml = ref('')
const isLoadingPreviewModal = ref(false)

// Step 3: upload (upload first, then show preview before setting default)
const uploadFile = ref<File | null>(null)
const uploadName = ref('')
const uploadLoading = ref(false)
const uploadInputRef = ref<HTMLInputElement | null>(null)
const uploadedTemplateId = ref<string | null>(null)
const uploadPreviewHtml = ref('')
const isLoadingUploadPreview = ref(false)

// Success
const completedType = ref<string | null>(null)

const DOCUMENT_TYPES = [
  { id: 'invoice', labelKey: 'documents.types.invoice', icon: 'mdi:file-document-outline', descKey: 'documents.generate.invoiceDescription' },
  { id: 'receipt', labelKey: 'documents.types.receipt', icon: 'mdi:receipt', descKey: 'documents.generate.receiptDescription' },
  { id: 'statement', labelKey: 'documents.types.statement', icon: 'mdi:chart-box-outline', descKey: 'documents.generate.statementDescription' },
  { id: 'lease', labelKey: 'documents.types.lease', icon: 'mdi:file-sign', descKey: 'documents.generate.leaseDescription' },
  { id: 'notice', labelKey: 'documents.types.notice', icon: 'mdi:alert-circle-outline', descKey: 'documents.generate.noticeDescription' },
  { id: 'letter', labelKey: 'documents.types.letter', icon: 'mdi:email-outline', descKey: 'documents.generate.letterDescription' },
]

const stepLabels = computed(() => [
  t('admin.templates.onboarding.stepType', 'Document type'),
  t('admin.templates.onboarding.stepHow', 'How'),
  t('admin.templates.onboarding.stepAction', 'Action'),
  t('admin.templates.onboarding.stepDone', 'Done'),
])

const breadcrumbItems = computed(() => [
  { label: t('features.navigation.categories.administration', 'Administration') },
  { label: t('admin.templates.navLabel', 'Document templates'), to: { name: 'administration-templates' } },
  { label: t('admin.templates.onboarding.title', 'Set up template') },
])

const selectedTypeLabel = computed(() => {
  if (!selectedDocumentType.value) return ''
  const d = DOCUMENT_TYPES.find((x) => x.id === selectedDocumentType.value)
  return d ? t(d.labelKey, d.id) : selectedDocumentType.value
})

const generateRouteForType = computed(() => {
  if (!selectedDocumentType.value) return { name: 'generate-document' }
  const map: Record<string, string> = {
    invoice: '/documents/generate/invoice',
    receipt: '/documents/generate/receipt',
    statement: '/documents/generate/statement',
    lease: '/documents/generate/lease',
    notice: '/documents/generate/notice',
    letter: '/documents/generate/letter',
  }
  return { path: map[selectedDocumentType.value] || '/documents/generate' }
})

const canProceed = computed(() => {
  if (step.value === 1) return !!selectedDocumentType.value
  if (step.value === 2) return !!selectedMethod.value
  if (step.value === 3 && selectedMethod.value === 'upload') return !!uploadFile.value && !!uploadName.value?.trim()
  if (step.value === 3 && selectedMethod.value === 'use_default' && selectedTemplateForReview.value) return true
  if (step.value === 3 && selectedMethod.value === 'use_default') return false
  return true
})

const footerRightLabel = computed(() => {
  if (step.value === 4) return ''
  if (step.value === 3 && selectedMethod.value === 'upload' && uploadedTemplateId.value) return t('admin.templates.onboarding.confirmAndSet', 'Confirm & set as default')
  if (step.value === 3 && selectedMethod.value === 'upload') return t('admin.templates.onboarding.uploadAndPreview', 'Upload & preview')
  if (step.value === 3 && selectedMethod.value === 'use_default' && selectedTemplateForReview.value) return t('admin.templates.onboarding.confirmAndSet', 'Confirm & set as default')
  return t('common.buttons.next', 'Next')
})

const footerRightLoading = computed(() => uploadLoading.value || useTemplateLoadingId.value !== null || isLoadingUploadPreview.value)

function getSampleDataForType(documentType: string): Record<string, unknown> {
  const d = new Date().toISOString().split('T')[0]
  const base: Record<string, unknown> = { documentNumber: 'PREVIEW', documentDate: d, total: 0, currency: 'XOF' }
  switch (documentType) {
    case 'lease':
      return { ...base, leaseNumber: 'PREVIEW', startDate: d, endDate: d, monthlyRent: 0, propertyAddress: '—', renterName: '—' }
    case 'invoice':
      return { ...base, invoiceNumber: 'PREVIEW', dueDate: d, items: [], tenant: {}, property: {}, totalRent: 0, totalCharges: 0, totalPenalties: 0, total: 0, totalInWords: '—' }
    case 'receipt':
      return { ...base, receiptNumber: 'PREVIEW', paymentDate: d, paymentAmount: 0, tenantName: '—', propertyLocation: '—', billingPeriod: '—', totalAmount: '—' }
    case 'statement':
      return { ...base, period: '—', statementDate: d, owner: {}, sites: [], recap: [], expenses: [] }
    case 'notice':
    case 'termination':
      return { ...base, terminationNumber: 'PREVIEW', terminationDate: d, effectiveDate: d, propertyAddress: '—', renterName: '—' }
    case 'letter':
      return { ...base, renewalNumber: 'PREVIEW', renewalDate: d, newStartDate: d, newEndDate: d, newMonthlyRent: 0, propertyAddress: '—', renterName: '—' }
    default:
      return base
  }
}

function selectType(id: string) {
  selectedDocumentType.value = id
}

function goNext() {
  if (step.value === 1 && selectedDocumentType.value) {
    step.value = 2
    selectedMethod.value = null
    return
  }
  if (step.value === 2 && selectedMethod.value) {
    step.value = 3
    selectedTemplateForReview.value = null
    reviewPreviewHtml.value = ''
    if (selectedMethod.value === 'use_default') loadBuiltInTemplates()
    if (selectedMethod.value === 'upload') {
      uploadName.value = selectedTypeLabel.value + ' template'
      uploadFile.value = null
    }
    if (selectedMethod.value === 'create_scratch') {
      router.push({ path: '/documents/templates/create', query: { document_type: selectedDocumentType.value || 'invoice' } })
    }
  }
}

function goBack() {
  if (step.value === 3 && selectedMethod.value === 'use_default' && selectedTemplateForReview.value) {
    selectedTemplateForReview.value = null
    reviewPreviewHtml.value = ''
    return
  }
  if (step.value === 3 && selectedMethod.value === 'upload' && uploadedTemplateId.value) {
    uploadedTemplateId.value = null
    uploadPreviewHtml.value = ''
    return
  }
  if (step.value > 1) step.value--
  if (step.value === 2) {
    builtInTemplates.value = []
    uploadFile.value = null
    uploadName.value = ''
    selectedTemplateForReview.value = null
    reviewPreviewHtml.value = ''
    uploadedTemplateId.value = null
    uploadPreviewHtml.value = ''
  }
}

function startOver() {
  step.value = 1
  selectedDocumentType.value = null
  selectedMethod.value = null
  builtInTemplates.value = []
  completedType.value = null
  selectedTemplateForReview.value = null
  reviewPreviewHtml.value = ''
  uploadedTemplateId.value = null
  uploadPreviewHtml.value = ''
}

async function loadBuiltInTemplates() {
  if (!selectedDocumentType.value) return
  isLoadingTemplates.value = true
  builtInTemplates.value = []
  try {
    const res = await documentApi.listTemplates(selectedDocumentType.value)
    const raw = res.templates || res.Templates || []
    const list = raw.map((t: unknown) => {
      const x = t as Record<string, unknown>
      return {
        id: (x.id || x.template_id || x.ID) as string,
        template_id: (x.template_id || x.id || x.ID) as string,
        name: (x.name || x.Name || '') as string,
        document_type: (x.document_type || x.DocumentType || '') as string,
        is_system_template: Boolean(x.is_system_template ?? x.IsSystemTemplate ?? false),
      }
    }) as DocumentTemplate[]
    builtInTemplates.value = list.filter((t) => t.is_system_template)
    if (builtInTemplates.value.length === 0) builtInTemplates.value = list
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('documents:read')
    else toast.error({ key: 'admin.templates.onboarding.loadError', fallback: 'Could not load templates' })
  } finally {
    isLoadingTemplates.value = false
  }
}

async function loadPreviewHtml(templateId: string): Promise<string> {
  const data = getSampleDataForType(selectedDocumentType.value || 'invoice')
  const res = await documentApi.previewTemplate(templateId, { data }, 'en')
  return res.html ?? ''
}

async function openPreviewModal(template: DocumentTemplate) {
  const id = template.id || template.template_id || ''
  if (!id) return
  previewModalTemplate.value = template
  previewModalOpen.value = true
  previewModalHtml.value = ''
  isLoadingPreviewModal.value = true
  try {
    previewModalHtml.value = await loadPreviewHtml(id)
  } catch {
    toast.error({ key: 'admin.templates.onboarding.loadError', fallback: 'Could not load preview' })
  } finally {
    isLoadingPreviewModal.value = false
  }
}

function closePreviewModal() {
  previewModalOpen.value = false
  previewModalTemplate.value = null
  previewModalHtml.value = ''
}

function selectTemplateForReview(template: DocumentTemplate) {
  selectedTemplateForReview.value = template
  reviewPreviewHtml.value = ''
  isLoadingReviewPreview.value = true
}

watch(selectedTemplateForReview, async (tmpl) => {
  if (!tmpl || !selectedDocumentType.value) return
  const id = tmpl.id || tmpl.template_id || ''
  if (!id) return
  isLoadingReviewPreview.value = true
  reviewPreviewHtml.value = ''
  try {
    reviewPreviewHtml.value = await loadPreviewHtml(id)
  } catch {
    toast.error({ key: 'admin.templates.onboarding.loadError', fallback: 'Could not load preview' })
  } finally {
    isLoadingReviewPreview.value = false
  }
})

async function useThisTemplate(template: DocumentTemplate) {
  const id = template.id || template.template_id || ''
  if (!id) return
  useTemplateLoadingId.value = id
  try {
    const cloneResult = await documentApi.cloneTemplate(id, template.name || selectedTypeLabel.value + ' template')
    const newId = (cloneResult as { template_id?: string }).template_id ?? (cloneResult as DocumentTemplate).template_id ?? (cloneResult as DocumentTemplate).id
    if (!newId) {
      toast.error({ key: 'admin.templates.onboarding.useError', fallback: 'Template was copied but could not set as default.' })
      return
    }
    await defaultTemplateStore.setDefault(newId)
    defaultTemplateStore.invalidateCache()
    completedType.value = selectedDocumentType.value || null
    step.value = 4
    selectedTemplateForReview.value = null
    reviewPreviewHtml.value = ''
    toast.success({ key: 'admin.templates.onboarding.success', fallback: 'Template is ready.' })
  } catch (e: unknown) {
    const msg = e && typeof e === 'object' && 'message' in e ? String((e as { message: string }).message) : 'Failed to use template'
    toast.error({ key: 'admin.templates.onboarding.useError', fallback: msg })
  } finally {
    useTemplateLoadingId.value = null
  }
}

function onUploadInputChange(e: Event) {
  const input = e.target as HTMLInputElement
  const f = input?.files?.[0]
  if (f) {
    if (!f.name.toLowerCase().endsWith('.hbs')) {
      toast.error({ key: 'admin.templates.setupFileMustBeHbs', fallback: 'Please select an .hbs file' })
      input.value = ''
      return
    }
    uploadFile.value = f
    if (!uploadName.value.trim()) uploadName.value = f.name.replace(/\.hbs$/i, '').replace(/[-_]/g, ' ')
  }
}

async function submitUpload() {
  if (!uploadFile.value || !uploadName.value.trim()) {
    toast.error({ key: 'admin.templates.setupFileRequired', fallback: 'Select a file and enter a name' })
    return
  }
  if (!selectedDocumentType.value) return
  uploadLoading.value = true
  uploadPreviewHtml.value = ''
  uploadedTemplateId.value = null
  try {
    const fd = new FormData()
    fd.append('template', uploadFile.value)
    fd.append('document_type', selectedDocumentType.value)
    fd.append('name', uploadName.value.trim())
    fd.append('set_default', 'false')
    const result = await documentApi.setupTemplate(fd)
    if (!result.template_id) {
      toast.error({ key: 'admin.templates.onboarding.uploadError', fallback: 'Upload succeeded but no template ID returned.' })
      return
    }
    uploadedTemplateId.value = result.template_id
    isLoadingUploadPreview.value = true
    try {
      uploadPreviewHtml.value = await loadPreviewHtml(result.template_id)
    } catch {
      toast.error({ key: 'admin.templates.onboarding.loadError', fallback: 'Could not load preview' })
    } finally {
      isLoadingUploadPreview.value = false
    }
  } catch (e: unknown) {
    const msg = e && typeof e === 'object' && 'message' in e ? String((e as { message: string }).message) : 'Failed to upload template'
    const isDuplicateName = /duplicate key|templates_tenant_id_name_key/i.test(msg)
    toast.error({
      key: isDuplicateName ? 'admin.templates.duplicateName' : 'admin.templates.onboarding.uploadError',
      fallback: isDuplicateName ? 'A template with this name already exists. Please choose a different name.' : msg,
    })
  } finally {
    uploadLoading.value = false
  }
}

async function confirmUploadAndSetDefault() {
  if (!uploadedTemplateId.value) return
  uploadLoading.value = true
  try {
    await defaultTemplateStore.setDefault(uploadedTemplateId.value)
    defaultTemplateStore.invalidateCache()
    completedType.value = selectedDocumentType.value || null
    step.value = 4
    uploadedTemplateId.value = null
    uploadPreviewHtml.value = ''
    toast.success({ key: 'admin.templates.onboarding.success', fallback: 'Template is ready.' })
  } catch (e: unknown) {
    const msg = e && typeof e === 'object' && 'message' in e ? String((e as { message: string }).message) : 'Failed to set default'
    toast.error({ key: 'admin.templates.onboarding.useError', fallback: msg })
  } finally {
    uploadLoading.value = false
  }
}

function handleFooterRight() {
  if (step.value === 1 || step.value === 2) goNext()
  else if (step.value === 3 && selectedMethod.value === 'upload' && uploadedTemplateId.value) confirmUploadAndSetDefault()
  else if (step.value === 3 && selectedMethod.value === 'upload') submitUpload()
  else if (step.value === 3 && selectedMethod.value === 'use_default' && selectedTemplateForReview.value) useThisTemplate(selectedTemplateForReview.value)
}

function goToGenerate() {
  router.push(generateRouteForType.value)
}

function goToManageTemplates() {
  router.push({ name: 'administration-templates' })
}
</script>

<template>
  <div class="bg-zinc-50 dark:bg-zinc-50/80">
    <input ref="uploadInputRef" type="file" accept=".hbs" class="hidden" @change="onUploadInputChange" />
    <LockOverlay permission="documents:read" />

    <!-- Header -->
    <div class="sticky top-0 z-10 bg-white dark:bg-card border-b border-zinc-200 dark:border-border -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 py-4 flex items-center justify-between">
      <PageTitle
        :title="step === 1
          ? t('admin.templates.onboarding.welcomeTitle', 'Set up your first document template')
          : step === 2
            ? t('admin.templates.onboarding.howTitle', 'How do you want to set it up?')
            : step === 3 && selectedMethod === 'upload' && uploadedTemplateId
              ? t('admin.templates.onboarding.reviewTitle', 'Review & confirm')
              : step === 3 && selectedMethod === 'upload'
                ? t('admin.templates.onboarding.uploadStepTitle', 'Upload your template')
                : step === 3 && selectedTemplateForReview
                  ? t('admin.templates.onboarding.reviewTitle', 'Review & confirm')
                  : step === 3
                    ? t('admin.templates.onboarding.chooseTitle', 'Choose your template')
                    : t('admin.templates.onboarding.doneTitle', 'You\'re all set')"
        :description="step === 1
          ? t('admin.templates.onboarding.welcomeDesc', 'Pick a document type, then we\'ll get your template ready in a few steps.')
          : step === 2
            ? t('admin.templates.onboarding.howDescShort', 'Use our default template (recommended) or upload your own.')
            : step === 3 && (selectedTemplateForReview || (selectedMethod === 'upload' && uploadedTemplateId))
              ? t('admin.templates.onboarding.reviewDesc', 'Preview your template below, then confirm to set it as default.')
              : step === 3 && selectedMethod === 'use_default'
                ? t('admin.templates.onboarding.chooseDesc', 'This template will be copied to your account and set as default.')
                : step === 3 && selectedMethod === 'upload'
                  ? t('admin.templates.onboarding.uploadStepDesc', 'Upload your .hbs file, then preview it before setting as default.')
                  : step === 4
                    ? t('admin.templates.onboarding.doneDesc', 'Your template is ready. Generate documents from the Documents area.')
                    : ''"
        size="md"
      >
        <template #breadcrumb>
          <Breadcrumb :items="breadcrumbItems" />
        </template>
      </PageTitle>
    </div>

    <!-- Main content: centered -->
    <div class="max-w-4xl mx-auto px-6 py-8 pb-32">
      <!-- Step 1: Choose document type -->
      <section v-if="step === 1" class="bg-white dark:bg-card border border-zinc-200 dark:border-border rounded-xl shadow-sm overflow-hidden">
        <div class="p-6">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Card
              v-for="doc in DOCUMENT_TYPES"
              :key="doc.id"
              :class="[
                'cursor-pointer transition-all duration-200',
                selectedDocumentType === doc.id ? 'ring-2 ring-primary border-primary bg-primary/5' : 'hover:border-primary/50 hover:bg-muted/30 border-border',
              ]"
              @click="selectType(doc.id)"
            >
              <CardHeader class="pb-2">
                <div class="flex items-center gap-3">
                  <Icon :icon="doc.icon" :size="28" class="shrink-0 text-primary" />
                  <CardTitle class="text-base">{{ t(doc.labelKey, doc.id) }}</CardTitle>
                </div>
              </CardHeader>
              <CardContent class="pt-0">
                <p class="text-sm text-muted-foreground line-clamp-2">{{ t(doc.descKey, '') }}</p>
              </CardContent>
            </Card>
          </div>
        </div>
      </section>

      <!-- Step 2: How to set up -->
      <section v-if="step === 2" class="bg-white dark:bg-card border border-zinc-200 dark:border-border rounded-xl shadow-sm overflow-hidden">
        <div class="p-6">
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <Card
              :class="['cursor-pointer transition-all duration-200', selectedMethod === 'use_default' ? 'ring-2 ring-primary border-primary bg-primary/5' : 'hover:border-primary/50 border-border']"
              @click="selectedMethod = 'use_default'"
            >
              <CardHeader class="pb-2">
                <Icon icon="mdi:star-outline" :size="28" class="text-primary mb-2" />
                <CardTitle class="text-base">{{ t('admin.templates.onboarding.useDefault', 'Use default template') }}</CardTitle>
              </CardHeader>
              <CardContent class="pt-0">
                <p class="text-sm text-muted-foreground">{{ t('admin.templates.onboarding.useDefaultDesc', 'Recommended. One click, no upload.') }}</p>
              </CardContent>
            </Card>
            <Card
              :class="['cursor-pointer transition-all duration-200', selectedMethod === 'create_scratch' ? 'ring-2 ring-primary border-primary bg-primary/5' : 'hover:border-primary/50 border-border']"
              @click="selectedMethod = 'create_scratch'"
            >
              <CardHeader class="pb-2">
                <Icon icon="mdi:palette-outline" :size="28" class="text-primary mb-2" />
                <CardTitle class="text-base">{{ t('admin.templates.onboarding.createScratch', 'Browse gallery & customize') }}</CardTitle>
              </CardHeader>
              <CardContent class="pt-0">
                <p class="text-sm text-muted-foreground">{{ t('admin.templates.onboarding.createScratchDesc', 'Pick from pre-designed templates and customize colors, branding & layout.') }}</p>
              </CardContent>
            </Card>
            <Card
              :class="['cursor-pointer transition-all duration-200', selectedMethod === 'upload' ? 'ring-2 ring-primary border-primary bg-primary/5' : 'hover:border-primary/50 border-border']"
              @click="selectedMethod = 'upload'"
            >
              <CardHeader class="pb-2">
                <Icon icon="mdi:upload-outline" :size="28" class="text-primary mb-2" />
                <CardTitle class="text-base">{{ t('admin.templates.onboarding.upload', 'Upload my template') }}</CardTitle>
              </CardHeader>
              <CardContent class="pt-0">
                <p class="text-sm text-muted-foreground">{{ t('admin.templates.onboarding.uploadDesc', 'I have a .hbs file ready.') }}</p>
              </CardContent>
            </Card>
          </div>
        </div>
      </section>

      <!-- Step 3a: Use default – list templates (no review selected yet) -->
      <section v-if="step === 3 && selectedMethod === 'use_default' && !selectedTemplateForReview" class="bg-white dark:bg-card border border-zinc-200 dark:border-border rounded-xl shadow-sm overflow-hidden">
        <div class="p-6">
          <div v-if="isLoadingTemplates" class="flex items-center justify-center py-12 text-muted-foreground">
            <Loader2 class="h-8 w-8 animate-spin" />
          </div>
          <div v-else-if="builtInTemplates.length === 0" class="rounded-xl border-2 border-dashed border-border bg-muted/20 p-8 text-center">
            <p class="text-muted-foreground">{{ t('admin.templates.onboarding.noBuiltIn', 'No default template found for this type.') }}</p>
            <Button variant="outline" class="mt-4" @click="selectedMethod = 'upload'; uploadInputRef?.click?.()">
              {{ t('admin.templates.onboarding.tryUpload', 'Upload a template instead') }}
            </Button>
          </div>
          <div v-else class="space-y-3">
            <Card v-for="tmpl in builtInTemplates" :key="tmpl.id || tmpl.template_id" class="border-border hover:border-primary/50 transition-colors">
              <CardHeader class="pb-2">
                <div class="flex items-center justify-between gap-4 flex-wrap">
                  <CardTitle class="text-base">{{ tmpl.name }}</CardTitle>
                  <div class="flex items-center gap-2">
                    <Button variant="outline" size="sm" :disabled="isLoadingPreviewModal" @click="openPreviewModal(tmpl)">
                      <Eye class="h-4 w-4" />
                      {{ t('admin.templates.onboarding.preview', 'Preview') }}
                    </Button>
                    <Button
                      size="sm"
                      :disabled="useTemplateLoadingId === (tmpl.id || tmpl.template_id)"
                      @click="selectTemplateForReview(tmpl)"
                    >
                      {{ useTemplateLoadingId === (tmpl.id || tmpl.template_id) ? t('common.saving', '...') : t('admin.templates.onboarding.useThis', 'Use this template') }}
                    </Button>
                  </div>
                </div>
              </CardHeader>
            </Card>
          </div>
        </div>
      </section>

      <!-- Step 3a (continued): Review & confirm – preview + confirm button -->
      <section v-if="step === 3 && selectedMethod === 'use_default' && selectedTemplateForReview" class="bg-white dark:bg-card border border-zinc-200 dark:border-border rounded-xl shadow-sm overflow-hidden">
        <div class="p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="font-semibold text-foreground">{{ selectedTemplateForReview.name }}</h3>
            <Button variant="ghost" size="sm" @click="selectedTemplateForReview = null; reviewPreviewHtml = ''">
              {{ t('admin.templates.onboarding.changeTemplate', 'Change template') }}
            </Button>
          </div>
          <div v-if="isLoadingReviewPreview" class="flex items-center justify-center py-16 text-muted-foreground">
            <Loader2 class="h-8 w-8 animate-spin" />
          </div>
          <div v-else-if="reviewPreviewHtml" class="border border-border rounded-lg overflow-hidden bg-white">
            <iframe :srcdoc="reviewPreviewHtml" class="w-full h-[520px] border-0" title="Template preview" />
          </div>
        </div>
      </section>

      <!-- Step 3b: Upload – form (before preview) -->
      <section v-if="step === 3 && selectedMethod === 'upload' && !uploadedTemplateId" class="bg-white dark:bg-card border border-zinc-200 dark:border-border rounded-xl shadow-sm overflow-hidden">
        <div class="p-6 space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-1">{{ t('admin.templates.setupFileLabel', 'Template file (.hbs)') }}</label>
            <Button variant="outline" class="w-full justify-center" @click="uploadInputRef?.click?.()">
              <Icon icon="mdi:upload-outline" :size="20" class="mr-2" />
              {{ uploadFile ? uploadFile.name : t('admin.templates.onboarding.selectFile', 'Select file') }}
            </Button>
          </div>
          <div>
            <label class="block text-sm font-medium text-foreground mb-1">{{ t('admin.templates.setupNameLabel', 'Template name') }} *</label>
            <input
              v-model="uploadName"
              type="text"
              :placeholder="t('admin.templates.setupNamePlaceholder', 'e.g. Rent receipt')"
              class="w-full px-3 py-2 text-sm border border-border rounded-md bg-background text-foreground"
            />
          </div>
        </div>
      </section>

      <!-- Step 3b (continued): Upload – review & preview before confirming -->
      <section v-if="step === 3 && selectedMethod === 'upload' && uploadedTemplateId" class="bg-white dark:bg-card border border-zinc-200 dark:border-border rounded-xl shadow-sm overflow-hidden">
        <div class="p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="font-semibold text-foreground">{{ uploadName }}</h3>
            <Button variant="ghost" size="sm" @click="uploadedTemplateId = null; uploadPreviewHtml = ''">
              {{ t('admin.templates.onboarding.changeTemplate', 'Change template') }}
            </Button>
          </div>
          <div v-if="isLoadingUploadPreview" class="flex items-center justify-center py-16 text-muted-foreground">
            <Loader2 class="h-8 w-8 animate-spin" />
          </div>
          <div v-else-if="uploadPreviewHtml" class="border border-border rounded-lg overflow-hidden bg-white">
            <iframe :srcdoc="uploadPreviewHtml" class="w-full h-[520px] border-0" title="Template preview" />
          </div>
          <div v-else class="rounded-lg border border-dashed border-border bg-muted/20 p-8 text-center text-sm text-muted-foreground">
            {{ t('admin.templates.onboarding.previewUnavailable', 'Preview could not be loaded. You can still set this template as default or go back to choose another file.') }}
          </div>
        </div>
      </section>

      <!-- Step 4: Success -->
      <section v-if="step === 4" class="bg-white dark:bg-card border border-zinc-200 dark:border-border rounded-xl shadow-sm overflow-hidden">
        <div class="p-8 text-center">
          <div class="inline-flex items-center justify-center w-14 h-14 rounded-full bg-primary/20 text-primary mb-4">
            <Check class="h-7 w-7" />
          </div>
          <h2 class="text-xl font-semibold text-foreground mb-2">
            {{ t('admin.templates.onboarding.successTitle', 'Your template is ready') }}
          </h2>
          <p class="text-muted-foreground mb-6">
            {{ t('admin.templates.onboarding.successSubtitle', 'You can now generate {type} documents from the Documents area.', { type: selectedTypeLabel }) }}
          </p>
          <div class="flex flex-col sm:flex-row items-center justify-center gap-3">
            <Button @click="goToGenerate">
              <Icon icon="mdi:file-document-outline" :size="20" class="mr-2" />
              {{ t('admin.templates.onboarding.generateFirst', 'Generate a document') }}
            </Button>
            <Button variant="outline" @click="startOver">
              {{ t('admin.templates.onboarding.addAnother', 'Add another template') }}
            </Button>
          </div>
          <p class="mt-6 text-sm text-muted-foreground">
            <button type="button" class="underline hover:text-foreground" @click="goToManageTemplates">
              {{ t('admin.templates.onboarding.manageExisting', 'Manage existing templates') }}
            </button>
          </p>
        </div>
      </section>
    </div>

    <!-- Fixed footer (hide on success step) -->
    <FormFixedFooter
      v-if="step < 4"
      :left-label="t('common.buttons.back', 'Back')"
      :show-left="Boolean(step > 1 || (step === 3 && selectedTemplateForReview) || (step === 3 && selectedMethod === 'upload' && uploadedTemplateId))"
      :right-label="footerRightLabel"
      :right-loading="footerRightLoading"
      :right-disabled="(step <= 2 && !canProceed) || (step === 3 && selectedMethod === 'use_default' && !selectedTemplateForReview) || (step === 3 && selectedMethod === 'upload' && !uploadedTemplateId && (!uploadFile || !uploadName?.trim()))"
      :progress="{ totalSteps: 4, currentStep: step, stepLabels }"
      progress-variant="center"
      content-class="max-w-4xl mx-auto"
      @left-click="goBack"
      @right-click="handleFooterRight"
    />

    <!-- Preview modal -->
    <div
      v-if="previewModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-4"
      @click.self="closePreviewModal"
    >
      <div class="bg-white dark:bg-card border border-border rounded-xl shadow-xl w-full max-w-4xl max-h-[90vh] overflow-hidden flex flex-col">
        <div class="flex items-center justify-between p-4 border-b border-border shrink-0">
          <h3 class="text-lg font-semibold text-foreground">{{ previewModalTemplate?.name }}</h3>
          <button type="button" class="p-2 rounded-md hover:bg-muted transition-colors" @click="closePreviewModal">
            <X class="h-5 w-5 text-muted-foreground" />
          </button>
        </div>
        <div class="flex-1 overflow-auto p-4 min-h-0 bg-zinc-100 dark:bg-muted/30">
          <div v-if="isLoadingPreviewModal" class="flex items-center justify-center py-16">
            <Loader2 class="h-8 w-8 animate-spin text-muted-foreground" />
          </div>
          <div v-else-if="previewModalHtml" class="bg-white rounded-lg border border-border overflow-hidden">
            <iframe :srcdoc="previewModalHtml" class="w-full h-[70vh] border-0" title="Template preview" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
