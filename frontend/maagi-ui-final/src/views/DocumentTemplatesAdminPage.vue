<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { useDefaultDocumentTemplateStore } from '@/stores/defaultDocumentTemplate'
import { useFavoriteTemplatesStore } from '@/stores/favoriteTemplates'
import {
  Check,
  FileCheck,
  FileCode,
  Plus,
  Edit,
  Loader2,
  FileText,
  Star,
  Eye,
  Copy,
  FileSignature,
  Receipt,
  FileBarChart,
  Mail,
  AlertCircle,
  ClipboardList,
  Search,
  Wrench,
  FileX,
  FileSpreadsheet,
  ChevronDown,
  ChevronUp,
  X,
  Pencil,
  Building2,
  ExternalLink,
  Upload,
  Trash2,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import CardHeader from '@/components/ui/card/CardHeader.vue'
import CardTitle from '@/components/ui/card/CardTitle.vue'
import CardContent from '@/components/ui/card/CardContent.vue'
import Badge from '@/components/ui/badge/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import TemplatePreview from '@/components/templates/TemplatePreview.vue'
import { documentApi, type DocumentTemplate } from '@/services/documentApi'
import { brandService } from '@/services/brandService'
import type { MergedBrandSettings } from '@/types/documentBrand'
import { useRolePermissions } from '@/composables/useRolePermissions'
import LockOverlay from '@/components/ui/LockOverlay.vue'

const router = useRouter()
const { record403Permission } = useRolePermissions()
const { t } = useTranslation()
const toast = useToast()
const authStore = useAuthStore()
const defaultTemplateStore = useDefaultDocumentTemplateStore()
const favoriteStore = useFavoriteTemplatesStore()

const templates = ref<DocumentTemplate[]>([])
/** Template id -> true if template has at least one published version; false otherwise. */
const templateHasPublishedVersion = ref<Record<string, boolean>>({})
const isLoading = ref(false)
const activeTab = ref<string>('all')
const settingDefaultForType = ref<string | null>(null)
const publishingTemplateId = ref<string | null>(null)
/** Template ID currently being deleted */
const deletingTemplateId = ref<string | null>(null)
/** Template ID currently being "Use as default" (clone + set default) for system templates */
const useAsDefaultTemplateId = ref<string | null>(null)
const searchQuery = ref('')
const defaultsSectionExpanded = ref(false)
const previewCache = ref<Record<string, { html_template: string; css_content?: string }>>({})
const loadingPreviewIds = ref<Set<string>>(new Set())
const previewModalOpen = ref(false)
const previewModalTemplateId = ref<string | null>(null)
const previewModalHtml = ref('')
const previewModalTemplate = ref<DocumentTemplate | null>(null)
const galleryContainerRef = ref<HTMLElement | null>(null)
const brandForPreview = ref<MergedBrandSettings | null>(null)
let intersectionObserver: IntersectionObserver | null = null

// Setup template from .hbs file (POST /documents/setup)
const setupFromFileModalOpen = ref(false)
const setupFromFileLoading = ref(false)
const setupFromFileForm = ref({
  file: null as File | null,
  document_type: 'receipt',
  name: '',
  description: '',
  category: '',
  supported_languages: 'en,fr',
  set_default: true,
})
const setupFromFileInputRef = ref<HTMLInputElement | null>(null)

const templateActionsOpen = ref(false)
const templateActionsButtonRef = ref<HTMLElement | null>(null)
const templateActionsMenuRef = ref<HTMLElement | null>(null)
const templateActionsMenuPosition = ref({ top: 0, left: 0 })

const templateActionsMenuStyle = computed(() => ({
  top: `${templateActionsMenuPosition.value.top}px`,
  left: `${templateActionsMenuPosition.value.left}px`,
}))

function updateTemplateActionsMenuPosition() {
  const el = templateActionsButtonRef.value
  if (el) {
    const rect = el.getBoundingClientRect()
    templateActionsMenuPosition.value = {
      top: rect.bottom + 4,
      left: rect.left,
    }
  }
}

function closeTemplateActionsMenu() {
  templateActionsOpen.value = false
}

function onTemplateActionClick(fn: () => void) {
  fn()
  closeTemplateActionsMenu()
}

function handleClickOutsideTemplateActions(event: MouseEvent) {
  if (
    templateActionsMenuRef.value &&
    templateActionsButtonRef.value &&
    !templateActionsMenuRef.value.contains(event.target as Node) &&
    !templateActionsButtonRef.value.contains(event.target as Node)
  ) {
    closeTemplateActionsMenu()
  }
}

watch(templateActionsOpen, (open) => {
  if (open) nextTick(updateTemplateActionsMenuPosition)
})

onMounted(() => {
  document.addEventListener('click', handleClickOutsideTemplateActions)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutsideTemplateActions)
})

const DOCUMENT_TYPE_TABS = [
  { value: 'all', labelKey: 'documents.management.allTypes' },
  { value: 'lease', labelKey: 'documents.types.lease' },
  { value: 'invoice', labelKey: 'documents.types.invoice' },
  { value: 'receipt', labelKey: 'documents.types.receipt' },
  { value: 'notice', labelKey: 'documents.types.notice' },
  { value: 'letter', labelKey: 'documents.types.letter' },
  { value: 'statement', labelKey: 'documents.types.statement' },
  { value: 'contract', labelKey: 'documents.types.contract' },
  { value: 'inspection', labelKey: 'documents.types.inspection' },
  { value: 'termination', labelKey: 'documents.types.termination' },
  { value: 'renewal', labelKey: 'documents.types.renewal' },
  { value: 'report', labelKey: 'documents.types.report' },
  { value: 'work_order', labelKey: 'documents.types.work_order' },
  { value: 'proposal_invoice', labelKey: 'documents.types.proposal_invoice' },
]

const DEFAULT_DOCUMENT_TYPES = DOCUMENT_TYPE_TABS.filter((t) => t.value !== 'all')

const translateDocumentType = (type: string): string => {
  const tab = DOCUMENT_TYPE_TABS.find((dt) => dt.value === type)
  return tab ? t(tab.labelKey, type) : type
}

const documentTypeIcon = (type: string) => {
  const map: Record<string, typeof FileText> = {
    invoice: FileText,
    lease: FileSignature,
    receipt: Receipt,
    statement: FileBarChart,
    notice: AlertCircle,
    letter: Mail,
    contract: FileSignature,
    inspection: ClipboardList,
    report: Search,
    work_order: Wrench,
    termination: FileX,
    renewal: FileCheck,
    proposal_invoice: FileSpreadsheet,
  }
  return map[type] || FileCode
}

const breadcrumbItems = computed(() => [
  { label: t('features.navigation.categories.administration', 'Administration') },
  { label: t('admin.templates.navLabel', 'Document templates') },
])

const normalizeTemplate = (template: Record<string, unknown>): DocumentTemplate => ({
  id: (template.id || template.ID || template.template_id) as string,
  template_id: (template.template_id || template.ID || template.id) as string,
  name: (template.name || template.Name || '') as string,
  document_type: (template.document_type || template.DocumentType || '') as string,
  description: (template.description || template.Description || '') as string,
  html_template: (template.html_template ?? template.HTMLTemplate ?? '') as string,
  is_default: Boolean(template.is_default ?? template.IsDefault ?? false),
  is_system_template: Boolean(template.is_system_template ?? template.IsSystemTemplate ?? false),
  updated_at: (template.updated_at ?? template.UpdatedAt ?? '') as string,
  version_number: (template.version_number ?? template.VersionNumber ?? 1) as number,
})

const fetchTemplates = async () => {
  if (!authStore.isAuthenticated) return
  isLoading.value = true
  templateHasPublishedVersion.value = {}
  try {
    const response = await documentApi.listTemplates()
    const raw = response.templates || response.Templates || []
    templates.value = raw.map((t) => normalizeTemplate(t as unknown as Record<string, unknown>))
    const ids = templates.value.map((t) => t.id || t.template_id).filter(Boolean) as string[]
    const results = await Promise.all(
      ids.map(async (id) => {
        try {
          const versions = await documentApi.listTemplateVersions(id)
          return [id, (versions || []).some((v: { is_published?: boolean }) => v.is_published === true)] as const
        } catch {
          return [id, false] as const
        }
      }),
    )
    const next: Record<string, boolean> = {}
    for (const [id, pub] of results) next[id] = pub
    templateHasPublishedVersion.value = next
  } catch (err: unknown) {
    const e = err as { response?: { status?: number } }
    if (e?.response?.status === 403) record403Permission('documents:read')
    else {
      console.error('Failed to fetch templates:', err)
      toast.error({ key: 'documents.templates.fetchError', fallback: 'Failed to load templates' })
    }
  } finally {
    isLoading.value = false
  }
}

/** True when this template has at least one published version (template cannot be used until published). */
const hasPublishedVersion = (template: DocumentTemplate) => {
  const id = template.id || template.template_id || ''
  // Check local cache first, then fall back to is_active/current_version_id from API response
  if (templateHasPublishedVersion.value[id] === true) return true
  if (template.is_active === true) return true
  if (template.current_version_id) return true
  return false
}

const templatesByType = computed(() => {
  const map: Record<string, DocumentTemplate[]> = {}
  for (const type of DEFAULT_DOCUMENT_TYPES) {
    map[type.value] = templates.value.filter((t) => t.document_type === type.value)
  }
  return map
})

const defaultTemplateIdForType = (documentType: string) => {
  const list = templates.value.filter((t) => t.document_type === documentType)
  // Prefer tenant-owned default over system default (system templates have is_default for their own tenant)
  const tenantDefault = list.find((t) => t.is_default && !t.is_system_template)
  if (tenantDefault) return tenantDefault.id || tenantDefault.template_id || ''
  const systemDefault = list.find((t) => t.is_default)
  return systemDefault ? (systemDefault.id || systemDefault.template_id) : ''
}

/** True only when this template is the single default for its document type (one default per type). */
const isDefaultForType = (template: DocumentTemplate) => {
  const id = template.id || template.template_id || ''
  return id && defaultTemplateIdForType(template.document_type) === id
}

/** True when this template is a built-in system template (tenant cannot set it as default directly; use "Use as default" to clone first). */
const isSystemTemplate = (template: DocumentTemplate) => Boolean(template.is_system_template)

/** One-click: clone a system template into the tenant and set it as default. No file upload. */
const handleUseAsDefault = async (template: DocumentTemplate) => {
  const id = template.id || template.template_id || ''
  if (!id) return
  useAsDefaultTemplateId.value = id
  try {
    const cloneResult = await documentApi.cloneTemplate(id, template.name || `${template.document_type} template`)
    const newTemplateId = (cloneResult as { template_id?: string }).template_id ?? (cloneResult as DocumentTemplate).template_id ?? (cloneResult as DocumentTemplate).id
    if (!newTemplateId) {
      toast.error({ key: 'admin.templates.useAsDefaultNoId', fallback: 'Template was cloned but could not set as default. Please set it manually.' })
      await fetchTemplates()
      return
    }
    await defaultTemplateStore.setDefault(newTemplateId)
    defaultTemplateStore.invalidateCache()
    await fetchTemplates()
    toast.success({
      key: 'admin.templates.useAsDefaultSuccess',
      fallback: 'Template is now your default for this document type. You can edit it anytime.',
    })
  } catch (err: unknown) {
    const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Failed to use template as default'
    toast.error({ key: 'admin.templates.useAsDefaultError', fallback: msg })
  } finally {
    useAsDefaultTemplateId.value = null
  }
}

const setDefaultForType = async (documentType: string, templateId: string) => {
  if (!templateId) return
  settingDefaultForType.value = documentType
  try {
    await defaultTemplateStore.setDefault(templateId)
    defaultTemplateStore.invalidateCache()
    // Optimistically update local is_default flags so UI reacts instantly
    for (const t of templates.value) {
      if (t.document_type === documentType) {
        t.is_default = (t.id || t.template_id) === templateId
      }
    }
    toast.success({
      key: 'documents.defaultTemplate.setSuccess',
      fallback: t('admin.templates.defaultSet', 'Default template updated for this document type.'),
    })
  } catch (err: unknown) {
    const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Failed to set default template'
    toast.error({ key: 'documents.defaultTemplate.setError', fallback: msg })
  } finally {
    settingDefaultForType.value = null
  }
}

const filteredTemplates = computed(() => {
  let list: DocumentTemplate[]
  if (activeTab.value === 'all') {
    list = defaultsOnlyTemplates.value
  } else {
    list = templates.value.filter((t) => t.document_type === activeTab.value)
  }
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.trim().toLowerCase()
    list = list.filter(
      (t) =>
        (t.name || '').toLowerCase().includes(q) ||
        (t.document_type || '').toLowerCase().includes(q) ||
        (t.description || '').toLowerCase().includes(q),
    )
  }
  return activeTab.value === 'all' ? list : favoriteStore.sortWithFavoritesFirst(list)
})

const isEmptyState = computed(() => filteredTemplates.value.length === 0 && !isLoading.value)

const activeTabLabel = computed(() => {
  if (activeTab.value === 'all') return t('admin.templates.allDefaults', 'All Defaults')
  const tab = DOCUMENT_TYPE_TABS.find((x) => x.value === activeTab.value)
  return tab ? t(tab.labelKey, activeTab.value) : activeTab.value
})

const handleEditTemplate = (template: DocumentTemplate) => {
  const id = template.id || template.template_id
  if (id) router.push(`/documents/templates/${id}/edit`)
}

const handlePublishTemplate = async (template: DocumentTemplate) => {
  const templateId = template.id || template.template_id || ''
  if (!templateId) return
  publishingTemplateId.value = templateId
  try {
    const versions = await documentApi.listTemplateVersions(templateId)
    const unpublished = (versions || []).filter((v: { is_published?: boolean }) => v.is_published !== true)
    const latest = [...unpublished].sort((a: { version_number?: number }, b: { version_number?: number }) => (b.version_number ?? 0) - (a.version_number ?? 0))[0]
      ?? (versions || []).sort((a: { version_number?: number }, b: { version_number?: number }) => (b.version_number ?? 0) - (a.version_number ?? 0))[0]
    const versionId = latest?.id ?? (latest as { version_id?: string })?.version_id
    if (!versionId) {
      toast.error({ key: 'admin.templates.noVersionToPublish', fallback: 'No version to publish. Create a version first in the template editor.' })
      return
    }
    await documentApi.publishTemplateVersion(templateId, versionId)
    // Immediately update local state so UI reacts without waiting for refetch
    templateHasPublishedVersion.value = { ...templateHasPublishedVersion.value, [templateId]: true }
    const tmpl = templates.value.find((t) => (t.id || t.template_id) === templateId)
    if (tmpl) {
      tmpl.is_active = true
      tmpl.current_version_id = versionId
    }
    toast.success({ key: 'admin.templates.publishSuccess', fallback: 'Template published successfully.' })
  } catch (err: unknown) {
    const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Failed to publish template'
    toast.error({ key: 'admin.templates.publishError', fallback: msg })
  } finally {
    publishingTemplateId.value = null
  }
}

const handleCloneTemplate = async (template: DocumentTemplate) => {
  const id = template.id || template.template_id
  if (!id) return
  const newName = prompt(t('admin.templates.clonePrompt', 'Enter a name for the cloned template:'), `${template.name} (Copy)`)
  if (!newName) return
  try {
    const cloned = await documentApi.cloneTemplate(id, newName)
    toast.success({ key: 'documents.templates.cloneSuccess', fallback: 'Template cloned successfully' })
    await fetchTemplates()
    const clonedId = cloned.id || cloned.template_id
    if (clonedId) router.push(`/documents/templates/${clonedId}/edit`)
  } catch (err: unknown) {
    const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Failed to clone template'
    toast.error({ key: 'documents.templates.cloneError', fallback: msg })
  }
}

const handleDeleteTemplate = async (template: DocumentTemplate) => {
  const id = template.id || template.template_id || ''
  if (!id || template.is_system_template) return
  const message = t('admin.templates.deleteConfirmMessage', 'Template "{{name}}" and its versions will be deleted. Already generated documents are unaffected. This cannot be undone.', { name: template.name || id })
  if (!window.confirm(`${t('admin.templates.deleteConfirmTitle', 'Delete template?')}\n\n${message}`)) return
  deletingTemplateId.value = id
  try {
    await documentApi.deleteTemplate(id)
    toast.success({ key: 'admin.templates.deleteSuccess', fallback: 'Template deleted successfully.' })
    await fetchTemplates()
  } catch (err: unknown) {
    const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Failed to delete template'
    toast.error({ key: 'admin.templates.deleteError', fallback: msg })
  } finally {
    deletingTemplateId.value = null
  }
}

const formatLastEdited = (updatedAt: string | undefined) => {
  if (!updatedAt) return t('admin.templates.neverEdited', 'Never edited')
  try {
    const d = new Date(updatedAt)
    if (isNaN(d.getTime())) return updatedAt
    return d.toLocaleDateString(undefined, { day: '2-digit', month: '2-digit', year: 'numeric' })
  } catch {
    return updatedAt || '—'
  }
}

function getSampleDataForType(documentType: string): Record<string, unknown> {
  const d = new Date().toISOString().split('T')[0]
  const base: Record<string, unknown> = {
    documentNumber: 'PREVIEW',
    documentDate: d,
    total: 0,
    currency: 'XOF',
  }
  switch (documentType) {
    case 'lease':
      return { ...base, leaseNumber: 'PREVIEW', startDate: d, endDate: d, monthlyRent: 0, propertyAddress: '—', renterName: '—' }
    case 'invoice':
      return { ...base, invoiceNumber: 'PREVIEW', dueDate: d, items: [], company: {}, renter: {}, property: {}, lease: {} }
    case 'receipt':
      return { ...base, receiptNumber: 'PREVIEW', paymentDate: d, paymentAmount: 0, renter: {}, property: {}, period: {}, rent: {} }
    case 'statement':
      return { ...base, owner: {}, property: {}, period: {} }
    case 'notice':
    case 'termination':
      return { ...base, terminationNumber: 'PREVIEW', terminationDate: d, effectiveDate: d, propertyAddress: '—', renterName: '—' }
    case 'letter':
    case 'renewal':
      return { ...base, renewalNumber: 'PREVIEW', renewalDate: d, newStartDate: d, newEndDate: d, newMonthlyRent: 0, propertyAddress: '—', renterName: '—' }
    default:
      return base
  }
}

function brandToPreviewData(brand: MergedBrandSettings | null): Record<string, unknown> {
  if (!brand) return {}
  return {
    logoUrl: brand.logoUrl,
    logoWidth: brand.logoWidth,
    logoHeight: brand.logoHeight,
    companyName: brand.companyName,
    email: brand.email,
    primaryColor: brand.primaryColor,
    secondaryColor: brand.secondaryColor,
    accentColor: brand.accentColor,
    textColor: brand.textColor,
    backgroundColor: brand.backgroundColor,
    fontFamily: brand.fontFamily,
    headingFont: brand.headingFont,
    footerText: brand.footerText,
  }
}

function getPreviewDataForType(documentType: string): Record<string, unknown> {
  const sample = getSampleDataForType(documentType)
  const brand = brandToPreviewData(brandForPreview.value)
  return { ...sample, brand }
}

async function loadPreviewForTemplate(templateId: string) {
  if (previewCache.value[templateId] || loadingPreviewIds.value.has(templateId)) return
  loadingPreviewIds.value.add(templateId)
  loadingPreviewIds.value = new Set(loadingPreviewIds.value)
  try {
    const full = await documentApi.getTemplate(templateId)
    const html = (full.html_template ?? (full as unknown as Record<string, unknown>).html_template ?? '') as string
    if (html) {
      previewCache.value = { ...previewCache.value, [templateId]: { html_template: html, css_content: full.css_content } }
    }
  } catch {
    // keep cache empty for this id so we show fallback
  } finally {
    loadingPreviewIds.value.delete(templateId)
    loadingPreviewIds.value = new Set(loadingPreviewIds.value)
  }
}

function previewHtmlFor(templateId: string): string {
  return previewCache.value[templateId]?.html_template ?? ''
}

function isPreviewLoading(templateId: string): boolean {
  return loadingPreviewIds.value.has(templateId)
}

async function openPreviewModal(template: DocumentTemplate) {
  const id = template.id || template.template_id || ''
  if (!id) return
  previewModalTemplate.value = template
  previewModalTemplateId.value = id
  previewModalOpen.value = true
  if (!previewCache.value[id]) await loadPreviewForTemplate(id)
  previewModalHtml.value = previewCache.value[id]?.html_template ?? ''
}

function closePreviewModal() {
  previewModalOpen.value = false
  previewModalTemplateId.value = null
  previewModalTemplate.value = null
  previewModalHtml.value = ''
}

const defaultsSetCount = computed(() => {
  let n = 0
  for (const row of DEFAULT_DOCUMENT_TYPES) {
    if (defaultTemplateIdForType(row.value)) n++
  }
  return n
})

/** Only types that have a default set; each with template name for display. */
const defaultsList = computed(() => {
  const list: { documentType: string; labelKey: string; templateId: string; templateName: string }[] = []
  for (const row of DEFAULT_DOCUMENT_TYPES) {
    const templateId = defaultTemplateIdForType(row.value)
    if (!templateId) continue
    const tpl = templates.value.find((t) => (t.id || t.template_id) === templateId)
    list.push({
      documentType: row.value,
      labelKey: row.labelKey,
      templateId,
      templateName: tpl?.name ?? templateId,
    })
  }
  return list
})

/** When on "All Defaults" tab: only the default template per type (one per type). */
const defaultsOnlyTemplates = computed(() => {
  return defaultsList.value
    .map((item) => templates.value.find((t) => (t.id || t.template_id) === item.templateId))
    .filter((t): t is DocumentTemplate => t != null)
})

const gallerySectionRef = ref<HTMLElement | null>(null)

const hasBrandingSet = computed(() => {
  const b = brandForPreview.value
  if (!b) return false
  return !!(b.logoUrl?.trim() || b.companyName?.trim() || (b.footerText && b.footerText.trim()))
})

function goToTabToChangeDefault(documentType: string) {
  activeTab.value = documentType
  defaultsSectionExpanded.value = false
  nextTick(() => {
    gallerySectionRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  })
}

function openSetupFromFileModal() {
  setupFromFileForm.value = {
    file: null,
    document_type: 'receipt',
    name: '',
    description: '',
    category: '',
    supported_languages: 'en,fr',
    set_default: true,
  }
  setupFromFileModalOpen.value = true
  nextTick(() => setupFromFileInputRef.value?.focus())
}

function onSetupFromFileInputChange(event: Event) {
  const input = event.target as HTMLInputElement
  const f = input?.files?.[0]
  if (f) {
    if (!f.name.toLowerCase().endsWith('.hbs')) {
      toast.error({ key: 'admin.templates.setupFileMustBeHbs', fallback: 'Please select an .hbs file' })
      input.value = ''
      return
    }
    setupFromFileForm.value.file = f
    if (!setupFromFileForm.value.name) setupFromFileForm.value.name = f.name.replace(/\.hbs$/i, '').replace(/[-_]/g, ' ')
  }
}

async function submitSetupFromFile() {
  const form = setupFromFileForm.value
  if (!form.file) {
    toast.error({ key: 'admin.templates.setupFileRequired', fallback: 'Please select an .hbs file' })
    return
  }
  if (!form.name?.trim()) {
    toast.error({ key: 'admin.templates.setupNameRequired', fallback: 'Template name is required' })
    return
  }
  setupFromFileLoading.value = true
  try {
    const fd = new FormData()
    fd.append('template', form.file)
    fd.append('document_type', form.document_type)
    fd.append('name', form.name.trim())
    if (form.description?.trim()) fd.append('description', form.description.trim())
    if (form.category?.trim()) fd.append('category', form.category.trim())
    if (form.supported_languages?.trim()) fd.append('supported_languages', form.supported_languages.trim())
    fd.append('set_default', form.set_default ? 'true' : 'false')
    const result = await documentApi.setupTemplate(fd)
    setupFromFileModalOpen.value = false
    await fetchTemplates()
    if (form.set_default && result.template_id) {
      try {
        await defaultTemplateStore.setDefault(result.template_id)
        defaultTemplateStore.invalidateCache()
      } catch {
        // non-blocking
      }
    }
    toast.success({
      key: 'admin.templates.setupFromFileSuccess',
      fallback: 'Template set up and published. Set as default for this type.',
    })
  } catch (err: unknown) {
    const msg = err && typeof err === 'object' && 'message' in err ? String((err as { message: string }).message) : 'Failed to setup template'
    const isDuplicateName = /duplicate key|templates_tenant_id_name_key/i.test(msg)
    toast.error({
      key: isDuplicateName ? 'admin.templates.duplicateName' : 'admin.templates.setupFromFileError',
      fallback: isDuplicateName ? 'A template with this name already exists. Please choose a different name.' : msg,
    })
  } finally {
    setupFromFileLoading.value = false
  }
}

function setupPreviewObserver() {
  intersectionObserver?.disconnect()
  intersectionObserver = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (!entry.isIntersecting) continue
        const id = (entry.target as HTMLElement).dataset.templateId
        if (id) loadPreviewForTemplate(id)
      }
    },
    { rootMargin: '100px', threshold: 0.1 },
  )
  nextTick(() => {
    const nodes = galleryContainerRef.value?.querySelectorAll?.('[data-template-id]') ?? []
    nodes.forEach((el) => intersectionObserver?.observe(el))
  })
}

watch(
  () => [filteredTemplates.value.length, isLoading.value] as const,
  () => {
    if (isLoading.value || isEmptyState.value) return
    nextTick(setupPreviewObserver)
  },
  { flush: 'post' },
)

onMounted(async () => {
  fetchTemplates()
  try {
    brandForPreview.value = await brandService.getMergedBrandSettings()
  } catch {
    // use empty brand for preview
  }
})

onUnmounted(() => {
  intersectionObserver?.disconnect()
})
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="documents:read" />
    <PageHeader
      :title="t('admin.templates.manageTitle', 'Manage templates')"
      :description="t('admin.templates.manageDescription', 'View defaults, use built-in templates, or upload custom .hbs files.')"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <div class="relative inline-block" ref="templateActionsButtonRef">
          <Button
            variant="default"
            size="sm"
            class="gap-2"
            :aria-expanded="templateActionsOpen"
            aria-haspopup="true"
            @click.stop="templateActionsOpen = !templateActionsOpen"
          >
            {{ t('admin.templates.templateActions', 'Template actions') }}
            <ChevronDown
              class="h-4 w-4 transition-transform"
              :class="{ 'rotate-180': templateActionsOpen }"
            />
          </Button>
          <Teleport to="body">
            <Transition
              enter-active-class="transition duration-150 ease-out"
              enter-from-class="opacity-0 scale-95"
              enter-to-class="opacity-100 scale-100"
              leave-active-class="transition duration-100 ease-in"
              leave-from-class="opacity-100 scale-100"
              leave-to-class="opacity-0 scale-95"
            >
              <div
                v-if="templateActionsOpen"
                ref="templateActionsMenuRef"
                class="fixed z-[9999] min-w-[220px] rounded-lg border border-zinc-200 bg-white shadow-lg py-1"
                :style="templateActionsMenuStyle"
                @click.stop
              >
                <button
                  type="button"
                  class="w-full flex items-center gap-2.5 px-3 py-2.5 text-sm font-medium text-zinc-900 hover:bg-zinc-100 transition-colors text-left"
                  @click="onTemplateActionClick(() => router.push({ name: 'template-gallery' }))"
                >
                  <Plus class="h-4 w-4 shrink-0" />
                  {{ t('admin.templates.setupCta', 'Set up a template') }}
                </button>
                <button
                  type="button"
                  class="w-full flex items-center gap-2.5 px-3 py-2.5 text-sm font-medium text-zinc-900 hover:bg-zinc-100 transition-colors text-left"
                  @click="onTemplateActionClick(() => router.push('/documents/generate'))"
                >
                  <FileText class="h-4 w-4 shrink-0" />
                  {{ t('documents.management.generateDocument', 'Generate document') }}
                </button>
                <button
                  type="button"
                  class="w-full flex items-center gap-2.5 px-3 py-2.5 text-sm font-medium text-zinc-900 hover:bg-zinc-100 transition-colors text-left"
                  @click="onTemplateActionClick(openSetupFromFileModal)"
                >
                  <Upload class="h-4 w-4 shrink-0" />
                  {{ t('admin.templates.uploadCustomHbs', 'Upload custom (.hbs)') }}
                </button>
                <!-- Create template from scratch hidden for now – use setup flow (Set up a template / Choose type) instead -->
              </div>
            </Transition>
          </Teleport>
        </div>
      </template>
    </PageHeader>

    <!-- Company branding: show summary when set, else CTA to set it -->
    <section
      v-if="hasBrandingSet"
      class="mb-6 rounded-xl border border-zinc-200 dark:border-zinc-200 bg-white dark:bg-white shadow-sm overflow-hidden"
    >
      <div class="px-4 py-4 sm:px-5 sm:py-4 flex items-center justify-between gap-4 flex-wrap">
        <div class="flex items-center gap-4 min-w-0">
          <div class="shrink-0 w-14 h-14 rounded-lg border border-zinc-200 dark:border-zinc-200 bg-zinc-50 dark:bg-zinc-100/50 flex items-center justify-center overflow-hidden">
            <img
              v-if="brandForPreview?.logoUrl"
              :src="brandForPreview.logoUrl"
              :alt="brandForPreview.companyName || 'Logo'"
              class="w-full h-full object-contain"
            />
            <Building2 v-else class="h-7 w-7 text-primary" />
          </div>
          <div class="min-w-0">
            <p class="text-sm font-semibold text-zinc-900 truncate">
              {{ brandForPreview?.companyName || t('admin.templates.companyBranding', 'Company Branding') }}
            </p>
            <p v-if="brandForPreview?.email" class="text-xs text-zinc-500 truncate mt-0.5">
              {{ brandForPreview.email }}
            </p>
            <p class="text-xs text-zinc-500 mt-1">
              {{ t('admin.templates.brandingAppliedHint', 'Your logo and name appear on all generated documents (statements, leases, invoices, etc.).') }}
            </p>
          </div>
        </div>
        <Button
          variant="outline"
          size="sm"
          class="shrink-0"
          @click="router.push({ name: 'branding' })"
        >
          <Pencil class="h-3.5 w-3.5 mr-2" />
          {{ t('admin.templates.editBranding', 'Edit branding') }}
        </Button>
      </div>
    </section>
    <section
      v-else
      class="mb-6 rounded-lg border border-zinc-200 bg-primary/5 px-4 py-3 flex items-center justify-between gap-4 flex-wrap"
    >
      <div class="flex items-center gap-3 min-w-0">
        <div class="shrink-0 w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center">
          <Building2 class="h-5 w-5 text-primary" />
        </div>
        <p class="text-sm text-zinc-900">
          {{ t('admin.templates.brandingHint', 'Templates use your company logo and name. Set them once in Company Branding so all generated documents (statements, leases, invoices, etc.) show your branding.') }}
        </p>
      </div>
      <Button
        variant="outline"
        size="sm"
        class="shrink-0"
        @click="router.push({ name: 'branding' })"
      >
        <Building2 class="h-4 w-4 mr-2" />
        {{ t('admin.templates.companyBranding', 'Company Branding') }}
        <ExternalLink class="h-3.5 w-3 ml-2 opacity-70" />
      </Button>
    </section>

    <!-- Single flow: collapsible "Default templates" then gallery -->
    <section class="mb-6">
      <button
        type="button"
        class="w-full flex items-center justify-between gap-4 rounded-lg border border-zinc-200 bg-zinc-100/30 px-4 py-3 text-left hover:bg-zinc-100/50 transition-colors"
        @click="defaultsSectionExpanded = !defaultsSectionExpanded"
      >
        <span class="flex items-center gap-2 text-sm font-medium text-zinc-900">
          <FileCheck class="h-4 w-4 text-primary" />
          {{ t('admin.templates.defaultsByType', 'Default template per document type') }}
          <span class="text-zinc-500 font-normal">({{ defaultsSetCount }} {{ t('admin.templates.defaultsSet', 'set') }})</span>
        </span>
        <component :is="defaultsSectionExpanded ? ChevronUp : ChevronDown" class="h-4 w-4 text-zinc-500 shrink-0" />
      </button>
      <div v-show="defaultsSectionExpanded" class="mt-3 rounded-lg border border-zinc-200 bg-white p-4">
        <p class="text-sm text-zinc-500 mb-4">
          {{ t('admin.templates.defaultsListHint', 'Click Change to switch to that type’s tab and pick a new default template.') }}
        </p>
        <div v-if="isLoading" class="flex items-center gap-2 text-sm text-zinc-500 py-4">
          <Loader2 class="h-4 w-4 animate-spin" />
          {{ t('documents.management.loadingTemplates', 'Loading templates...') }}
        </div>
        <div v-else-if="defaultsList.length === 0" class="py-4 text-sm text-zinc-500">
          {{ t('admin.templates.noDefaultsYet', 'No defaults set yet. Use the tabs below to pick a template and click “Set as default”.') }}
        </div>
        <ul v-else class="space-y-2">
          <li
            v-for="item in defaultsList"
            :key="item.documentType"
            class="flex items-center justify-between gap-3 rounded-lg border border-zinc-200 bg-zinc-100/20 px-4 py-3"
          >
            <div class="flex items-center gap-3 min-w-0">
              <div
                class="shrink-0 w-10 h-10 rounded-lg bg-white border border-zinc-200 flex items-center justify-center"
                :aria-label="t(item.labelKey, item.documentType)"
              >
                <component :is="documentTypeIcon(item.documentType)" class="h-5 w-5 text-zinc-500" />
              </div>
              <div class="min-w-0">
                <p class="text-sm font-medium text-zinc-900">{{ t(item.labelKey, item.documentType) }}</p>
                <p class="text-xs text-zinc-500 truncate">{{ item.templateName }}</p>
              </div>
            </div>
            <Button
              variant="outline"
              size="sm"
              :title="t('admin.templates.changeDefault', 'Change default')"
              @click="goToTabToChangeDefault(item.documentType)"
            >
              <Pencil class="h-4 w-4" />
              {{ t('admin.templates.change', 'Change') }}
            </Button>
          </li>
        </ul>
      </div>
    </section>

    <!-- Template gallery: one main flow -->
    <section ref="gallerySectionRef">
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-4">
        <h2 class="text-lg font-semibold text-zinc-900">
          {{ t('documents.management.documentTemplates', 'Document Templates') }}
          <span class="text-zinc-500 font-normal">({{ filteredTemplates.length }})</span>
        </h2>
        <div class="flex items-center gap-2 flex-wrap">
          <input
            v-model="searchQuery"
            type="search"
            :placeholder="t('documents.management.searchTemplates', 'Search templates...')"
            class="px-3 py-2 text-sm border border-zinc-200 rounded-md bg-white text-zinc-900 focus:ring-2 focus:ring-primary/20 focus:border-primary w-48 sm:w-56"
          />
        </div>
      </div>

      <!-- Tabbed navigation -->
      <div class="border-b border-zinc-200 mb-6 overflow-x-auto">
        <nav class="flex gap-0 min-w-max" role="tablist">
          <button
            v-for="tab in DOCUMENT_TYPE_TABS"
            :key="tab.value"
            type="button"
            role="tab"
            :aria-selected="activeTab === tab.value"
            :class="[
              'px-4 py-3 text-sm font-medium border-b-2 transition-colors whitespace-nowrap',
              activeTab === tab.value
                ? 'border-primary text-primary'
                : 'border-transparent text-zinc-500 hover:text-zinc-900 hover:border-zinc-200',
            ]"
            @click="activeTab = tab.value"
          >
            {{ tab.value === 'all' ? t('admin.templates.allDefaults', 'All Defaults') : t(tab.labelKey, tab.value) }}
          </button>
        </nav>
      </div>

      <!-- Loading -->
      <div v-if="isLoading" class="flex items-center justify-center py-16 text-zinc-500">
        <Loader2 class="h-8 w-8 animate-spin" />
      </div>

      <!-- Empty state: ghost card with CTA -->
      <div
        v-else-if="isEmptyState"
        class="rounded-xl border-2 border-dashed border-zinc-200 bg-zinc-100/20 p-8 sm:p-12 text-center"
      >
        <FileCode class="h-14 w-14 mx-auto text-zinc-500/60 mb-4" />
        <p class="text-zinc-500 font-medium mb-1">
          {{ activeTab === 'all'
            ? t('admin.templates.noDefaultsYet', 'No defaults set yet.')
            : t('admin.templates.noTypeTemplates', 'No {type} templates found', { type: activeTabLabel }) }}
        </p>
        <p class="text-sm text-zinc-500 mb-4">
          {{ activeTab === 'all'
            ? t('admin.templates.noDefaultsYetHint', 'Use the tabs (Leases, Invoices, etc.) to pick a built-in template and click “Use as default”, or create your own.')
            : t('admin.templates.emptyTypeHint', 'Click “Use as default” on a built-in template above, or create your first {type} template.', { type: activeTabLabel }) }}
        </p>
        <Button
          v-if="activeTab !== 'all'"
          class="bg-primary-700 hover:bg-primary-700 text-white border-0"
          @click="router.push({ name: 'template-gallery' })"
        >
          <Plus class="h-4 w-4" />
          {{ t('admin.templates.setupFirstType', 'Set up {type} template', { type: activeTabLabel }) }}
        </Button>
      </div>

      <!-- Card-first gallery with real TemplatePreview in hero -->
      <div ref="galleryContainerRef" v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <Card
          v-for="template in filteredTemplates"
          :key="template.id || template.template_id"
          :class="[
            'overflow-hidden hover:shadow-lg transition-all duration-200 flex flex-col relative',
            isDefaultForType(template)
              ? 'ring-2 ring-primary border-primary bg-primary/5 shadow-md'
              : 'border-zinc-200',
          ]"
        >
          <!-- Default template: top accent bar (only when published) -->
          <div
            v-if="isDefaultForType(template) && hasPublishedVersion(template)"
            class="absolute top-0 left-0 right-0 h-1 bg-primary z-10"
            :aria-hidden="true"
          />
          <!-- Preview hero: real template preview when loaded, else icon -->
          <div
            :data-template-id="template.id || template.template_id"
            :class="[
              'h-40 flex items-center justify-center shrink-0 overflow-hidden relative',
              isDefaultForType(template) && hasPublishedVersion(template) ? 'bg-primary/10 border-b border-primary/30' : 'bg-zinc-100/50 border-b border-zinc-200',
            ]"
            :aria-hidden="true"
          >
            <div v-if="isPreviewLoading(template.id || template.template_id || '')" class="absolute inset-0 flex items-center justify-center">
              <Loader2 class="h-8 w-8 animate-spin text-zinc-500" />
            </div>
            <div
              v-else-if="previewHtmlFor(template.id || template.template_id || '')"
              class="template-card-preview-wrapper absolute inset-0 overflow-auto p-2 bg-white"
              style="transform: scale(0.25); transform-origin: top left; width: 400%; height: 400%;"
            >
              <TemplatePreview
                :template-html="previewHtmlFor(template.id || template.template_id || '')"
                :template-data="getPreviewDataForType(template.document_type)"
                :is-rendered="false"
                :show-refresh="false"
                :use-shadow-dom="true"
                class="min-w-full min-h-full"
              />
            </div>
            <component
              v-else
              :is="documentTypeIcon(template.document_type)"
              class="h-14 w-14 text-zinc-500/70"
            />
          </div>
          <CardHeader class="pb-2 pt-4">
            <div class="flex items-start justify-between gap-2">
              <CardTitle class="text-base leading-tight line-clamp-2">
                {{ template.name }}
              </CardTitle>
              <button
                type="button"
                class="shrink-0 p-1 rounded-md hover:bg-zinc-100 transition-colors"
                :class="favoriteStore.isFavorite(template.id || template.template_id || '') ? 'text-amber-500' : 'text-zinc-500'"
                :title="favoriteStore.isFavorite(template.id || template.template_id || '') ? t('admin.templates.unfavorite', 'Remove from favorites') : t('admin.templates.favorite', 'Add to favorites')"
                @click="favoriteStore.toggleFavorite(template.id || template.template_id || '')"
              >
                <Star
                  :class="favoriteStore.isFavorite(template.id || template.template_id || '') ? 'fill-current' : ''"
                  class="h-4 w-4"
                />
              </button>
            </div>
            <div class="flex items-center gap-2 mt-1 flex-wrap">
              <Badge variant="secondary" class="text-xs font-normal">
                {{ translateDocumentType(template.document_type) }}
              </Badge>
              <span v-if="isDefaultForType(template) && hasPublishedVersion(template)" class="text-xs font-medium px-2 py-0.5 rounded bg-primary/15 text-primary">
                {{ t('documents.defaultTemplate.isDefault', 'Default') }} ({{ translateDocumentType(template.document_type) }})
              </span>
              <span v-else-if="!hasPublishedVersion(template)" class="text-xs font-medium px-2 py-0.5 rounded bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-200">
                {{ t('admin.templates.notPublished', 'Not published') }}
              </span>
            </div>
            <p class="text-xs text-zinc-500 mt-2">
              {{ t('admin.templates.lastEdited', 'Last edited') }}: {{ formatLastEdited(template.updated_at) }}
              <span v-if="template.version_number"> · v{{ template.version_number }}</span>
            </p>
          </CardHeader>
          <CardContent class="pt-0 pb-4 flex flex-wrap gap-2 mt-auto">
            <!-- PRIMARY ACTIONS FIRST -->

            <!-- All Defaults tab: Change button -->
            <Button
              v-if="activeTab === 'all'"
              variant="default"
              size="sm"
              @click="goToTabToChangeDefault(template.document_type)"
            >
              <Pencil class="h-3.5 w-3.5" />
              {{ t('admin.templates.change', 'Change') }}
            </Button>

            <!-- Draft: Publish first -->
            <Button
              v-if="activeTab !== 'all' && !hasPublishedVersion(template)"
              variant="default"
              size="sm"
              :disabled="publishingTemplateId === (template.id || template.template_id)"
              @click="handlePublishTemplate(template)"
            >
              <Loader2 v-if="publishingTemplateId === (template.id || template.template_id)" class="h-3.5 w-3.5 animate-spin" />
              <Upload v-else class="h-3.5 w-3.5" />
              {{ publishingTemplateId === (template.id || template.template_id) ? t('admin.templates.publishing', 'Publishing…') : t('admin.templates.publish', 'Publish') }}
            </Button>

            <!-- System template (published): Use as default -->
            <Button
              v-else-if="activeTab !== 'all' && isSystemTemplate(template) && hasPublishedVersion(template)"
              variant="default"
              size="sm"
              :disabled="isDefaultForType(template) || useAsDefaultTemplateId === (template.id || template.template_id)"
              @click="handleUseAsDefault(template)"
            >
              <Loader2 v-if="useAsDefaultTemplateId === (template.id || template.template_id)" class="h-3.5 w-3.5 animate-spin" />
              <Check v-else class="h-3.5 w-3.5" />
              {{ isDefaultForType(template) ? t('documents.defaultTemplate.isDefault', 'Default') : t('admin.templates.useAsDefault', 'Use as default') }}
            </Button>

            <!-- Tenant template (published): Set as default -->
            <Button
              v-else-if="activeTab !== 'all' && !isSystemTemplate(template) && hasPublishedVersion(template)"
              :variant="isDefaultForType(template) ? 'default' : 'outline'"
              size="sm"
              :disabled="isDefaultForType(template) || settingDefaultForType === template.document_type"
              @click="setDefaultForType(template.document_type, template.id || template.template_id || '')"
            >
              <FileCheck class="h-3.5 w-3.5" />
              {{ isDefaultForType(template) ? t('documents.defaultTemplate.isDefault', 'Default') : t('documents.defaultTemplate.setDefaultShort', 'Set as default') }}
            </Button>

            <!-- SECONDARY ACTIONS -->
            <Button variant="outline" size="sm" @click="openPreviewModal(template)">
              <Eye class="h-3.5 w-3.5" />
              {{ t('admin.templates.preview', 'Preview') }}
            </Button>
            <Button variant="outline" size="sm" @click="handleEditTemplate(template)">
              <Edit class="h-3.5 w-3.5" />
              {{ t('common.buttons.edit', 'Edit') }}
            </Button>
            <Button variant="outline" size="sm" @click="handleCloneTemplate(template)">
              <Copy class="h-3.5 w-3.5" />
              {{ t('admin.templates.duplicate', 'Duplicate') }}
            </Button>
            <!-- Delete: tenant-owned only, always last -->
            <Button
              v-if="!isSystemTemplate(template)"
              variant="outline"
              size="sm"
              :disabled="deletingTemplateId === (template.id || template.template_id)"
              class="text-destructive hover:text-destructive hover:border-destructive"
              @click="handleDeleteTemplate(template)"
            >
              <Loader2 v-if="deletingTemplateId === (template.id || template.template_id)" class="h-3.5 w-3.5 animate-spin" />
              <Trash2 v-else class="h-3.5 w-3.5" />
              {{ deletingTemplateId === (template.id || template.template_id) ? t('common.saving', '...') : t('admin.templates.delete', 'Delete') }}
            </Button>
          </CardContent>
        </Card>
      </div>
    </section>

    <!-- Preview modal: full-size TemplatePreview -->
    <div
      v-if="previewModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-4"
      @click.self="closePreviewModal"
    >
      <div class="bg-white border border-zinc-200 rounded-lg shadow-xl w-full max-w-4xl max-h-[90vh] overflow-hidden flex flex-col">
        <div class="flex items-center justify-between p-4 border-b border-zinc-200 shrink-0">
          <h3 class="text-lg font-semibold text-zinc-900">
            {{ previewModalTemplate?.name }} ({{ translateDocumentType(previewModalTemplate?.document_type || '') }})
          </h3>
          <button type="button" class="p-2 rounded-md hover:bg-zinc-100 transition-colors" @click="closePreviewModal">
            <X class="h-5 w-5 text-zinc-500" />
          </button>
        </div>
        <div class="flex-1 overflow-auto p-4 min-h-0">
          <div v-if="previewModalHtml" class="template-preview-modal-content bg-white rounded border border-zinc-200 p-6">
            <TemplatePreview
              :template-html="previewModalHtml"
              :template-data="previewModalTemplate ? getPreviewDataForType(previewModalTemplate.document_type) : {}"
              :is-rendered="false"
              :show-refresh="false"
              :use-shadow-dom="true"
              class="min-h-[400px]"
            />
          </div>
          <div v-else class="flex items-center justify-center py-16 text-zinc-500">
            <Loader2 class="h-8 w-8 animate-spin" />
          </div>
        </div>
      </div>
    </div>

    <!-- Setup from .hbs file modal -->
    <div
      v-if="setupFromFileModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-4"
      @click.self="setupFromFileModalOpen = false"
    >
      <div class="bg-white border border-zinc-200 rounded-lg shadow-xl w-full max-w-md overflow-hidden">
        <div class="p-4 border-b border-zinc-200">
          <div class="flex items-center justify-between gap-2">
            <h3 class="text-lg font-semibold text-zinc-900">
              {{ t('admin.templates.uploadCustomTemplateTitle', 'Upload custom template') }}
            </h3>
            <button type="button" class="p-2 rounded-md hover:bg-zinc-100 transition-colors shrink-0" @click="setupFromFileModalOpen = false">
              <X class="h-5 w-5 text-zinc-500" />
            </button>
          </div>
          <p class="text-sm text-zinc-500 mt-1">
            {{ t('admin.templates.uploadCustomTemplateHint', 'Optional. Most users use built-in templates with “Use as default” on the previous screen.') }}
          </p>
        </div>
        <form class="p-4 space-y-4" @submit.prevent="submitSetupFromFile">
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('admin.templates.setupFileLabel', 'Template file (.hbs)') }}</label>
            <input
              ref="setupFromFileInputRef"
              type="file"
              accept=".hbs"
              class="w-full text-sm border border-zinc-200 rounded-md px-3 py-2 bg-white"
              @change="onSetupFromFileInputChange"
            />
            <p v-if="setupFromFileForm.file" class="text-xs text-zinc-500 mt-1">{{ setupFromFileForm.file.name }}</p>
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('admin.templates.setupNameLabel', 'Template name') }} *</label>
            <input
              v-model="setupFromFileForm.name"
              type="text"
              :placeholder="t('admin.templates.setupNamePlaceholder', 'e.g. Rent receipt')"
              class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md bg-white"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('admin.templates.setupDocumentTypeLabel', 'Document type') }}</label>
            <select v-model="setupFromFileForm.document_type" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md bg-white">
              <option v-for="row in DEFAULT_DOCUMENT_TYPES" :key="row.value" :value="row.value">{{ t(row.labelKey, row.value) }}</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('admin.templates.setupDescriptionLabel', 'Description') }}</label>
            <input v-model="setupFromFileForm.description" type="text" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md bg-white" />
          </div>
          <div>
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('admin.templates.setupLanguagesLabel', 'Supported languages') }}</label>
            <input v-model="setupFromFileForm.supported_languages" type="text" placeholder="en,fr" class="w-full px-3 py-2 text-sm border border-zinc-200 rounded-md bg-white" />
          </div>
          <label class="flex items-center gap-2 cursor-pointer">
            <input v-model="setupFromFileForm.set_default" type="checkbox" class="rounded border-zinc-200" />
            <span class="text-sm text-zinc-900">{{ t('admin.templates.setupSetDefaultLabel', 'Set as default for this document type') }}</span>
          </label>
          <div class="flex justify-end gap-2 pt-2">
            <Button type="button" variant="outline" @click="setupFromFileModalOpen = false">
              {{ t('common.buttons.cancel', 'Cancel') }}
            </Button>
            <Button type="submit" :disabled="setupFromFileLoading || !setupFromFileForm.file || !setupFromFileForm.name?.trim()">
              <Loader2 v-if="setupFromFileLoading" class="h-4 w-4 animate-spin" />
              {{ setupFromFileLoading ? t('common.saving', 'Saving...') : t('admin.templates.setupSubmit', 'Setup template') }}
            </Button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
