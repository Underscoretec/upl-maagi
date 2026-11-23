<script setup lang="ts">
/**
 * Generate Proforma (Proposal Invoice) — manual generation page.
 *
 * Backend assembles the proforma data via ProformaAssembler from the prospect
 * entity_ref. We just need to pick the prospect and (optionally) a template.
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { documentApi, TemplateNotPublishedError } from '@/services/documentApi'
import { prospectApi } from '@/services/prospectApi'
import { useAuthStore } from '@/stores/auth'
import { buildProformaData } from '@/utils/proformaData'
import { toast } from '@/utils/toast'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()

interface ProspectOpt {
  id: string
  first_name?: string
  last_name?: string
  email?: string
  status?: string
  // Prospect must have an interested property and a budget for the
  // ProformaAssembler to produce a non-empty document. Surface these
  // up-front so the user doesn't generate a blank proforma.
  interested_properties?: string[]
  // Backend shape: min/max are Money objects ({amount, currency}), not raw numbers.
  budget_range?: {
    min?: { amount?: number; currency?: string }
    max?: { amount?: number; currency?: string }
    currency?: string
  } | null
  desired_move_date?: string | null
}
interface TemplateOpt { id: string; name: string }

const prospects = ref<ProspectOpt[]>([])
const templates = ref<TemplateOpt[]>([])
const isLoading = ref(true)
const isSubmitting = ref(false)

const selectedProspectId = ref<string>((route.query.prospect_id as string) || '')
const selectedTemplateId = ref<string>('')

const breadcrumbs = computed(() => [
  { label: t('documents.title', 'Documents'), path: '/documents' },
  { label: t('documents.generateProforma.title', 'Generate proforma') },
])

const prospectOptions = computed(() =>
  prospects.value.map((p) => ({
    value: p.id,
    label: `${p.first_name || ''} ${p.last_name || ''}`.trim() || p.email || p.id,
    description: p.email || '',
  })),
)

const templateOptions = computed(() => [
  { value: '', label: t('documents.generateProforma.autoSelect', 'Auto-select') },
  ...templates.value.map((tpl) => ({ value: tpl.id, label: tpl.name })),
])

const selectedProspect = computed(() =>
  prospects.value.find((p) => p.id === selectedProspectId.value) || null,
)

/** Readiness gaps that would cause the assembler to emit an empty proforma. */
const readinessGaps = computed<string[]>(() => {
  const p = selectedProspect.value
  if (!p) return []
  const gaps: string[] = []
  if (!p.interested_properties || p.interested_properties.length === 0) {
    gaps.push(t('documents.generateProforma.gapNoProperty', 'No interested property assigned'))
  }
  const budget = p.budget_range
  const minAmt = budget?.min?.amount ?? 0
  const maxAmt = budget?.max?.amount ?? 0
  const hasBudget = !!budget && (minAmt > 0 || maxAmt > 0)
  if (!hasBudget) {
    gaps.push(t('documents.generateProforma.gapNoBudget', 'No budget set'))
  }
  return gaps
})

onMounted(async () => {
  isLoading.value = true
  try {
    const [pRes, tRes] = await Promise.all([
      prospectApi.getProspects({ page_size: 200 }),
      documentApi.listTemplates('proposal_invoice'),
    ])
    prospects.value = (pRes.data?.prospects || []) as ProspectOpt[]
    templates.value = (tRes.templates || [])
      .filter((tpl) => tpl.is_active !== false)
      .map((tpl) => ({ id: (tpl.id || tpl.template_id) as string, name: tpl.name }))
      .filter((tpl) => tpl.id)
  } catch (err) {
    console.error('Failed to load proforma generate data', err)
    toast.error(t('documents.generateProforma.loadError', 'Failed to load prospects.'))
  } finally {
    isLoading.value = false
  }
})

async function handleSubmit() {
  if (!selectedProspectId.value) {
    toast.error(t('documents.generateProforma.pickProspect', 'Pick a prospect first.'))
    return
  }
  isSubmitting.value = true
  try {
    const prospect = prospects.value.find((p) => p.id === selectedProspectId.value)
    const name = `${prospect?.first_name || ''} ${prospect?.last_name || ''}`.trim() || prospect?.email || prospect?.id
    const auth = useAuthStore()
    const data = await buildProformaData(
      selectedProspectId.value,
      (k, opts) => t(k, opts as { defaultValue?: string }),
      auth.user as { firstName?: string; lastName?: string; primaryRole?: { name?: string } } | null,
    )
    const payload: Parameters<typeof documentApi.generateDocument>[0] = {
      document_type: 'proposal_invoice',
      language: 'fr',
      title: t('documents.generateProforma.titleFor', { name, defaultValue: 'Proforma — {{name}}' }),
      related_entity: `prospect:${selectedProspectId.value}`,
      // Send the assembled data so the template's {{data.*}} placeholders
      // resolve to populated values rather than empty strings.
      data: data as unknown as Record<string, unknown>,
    }
    if (selectedTemplateId.value) payload.template_id = selectedTemplateId.value

    const doc = await documentApi.generateDocument(payload)
    toast.success(t('documents.generateProforma.success', 'Proforma generated.'))
    if (doc?.id) {
      router.push({ name: 'document-detail', params: { id: doc.id } })
    } else {
      router.push('/documents')
    }
  } catch (err: unknown) {
    if (err instanceof TemplateNotPublishedError) {
      toast.error(t('documents.generateProforma.templateNotPublished', 'The selected template has no published version.'))
    } else {
      const msg = err instanceof Error ? err.message : String(err)
      toast.error(msg || t('documents.generateProforma.failed', 'Failed to generate proforma.'))
    }
  } finally {
    isSubmitting.value = false
  }
}
</script>

<template>
  <div class="max-w-3xl mx-auto space-y-6">
    <PageHeader
      :title="t('documents.generateProforma.title', 'Generate proforma')"
      :description="t('documents.generateProforma.subtitle', 'Create a proforma invoice for a prospect. The backend assembles the line items from the prospect, property, and rent terms.')"
      :breadcrumbs="breadcrumbs"
    />

    <div v-if="isLoading" class="flex items-center justify-center py-16 rounded-xl border border-border bg-card">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
    </div>

    <form
      v-else
      class="rounded-xl border border-border bg-card p-6 space-y-5 shadow-sm"
      @submit.prevent="handleSubmit"
    >
      <!-- Prospect picker -->
      <div>
        <label class="block text-sm font-medium text-foreground mb-1.5">
          {{ t('documents.generateProforma.prospect', 'Prospect') }} <span class="text-destructive">*</span>
        </label>
        <SearchableSelect
          :model-value="selectedProspectId"
          @update:model-value="(v: string) => selectedProspectId = v"
          :options="prospectOptions"
          :placeholder="t('common.placeholders.select', 'Select a prospect…')"
          :search-placeholder="t('common.search', 'Search…')"
          :required="true"
          class="w-full"
        />
        <p v-if="prospects.length === 0" class="mt-2 p-3 rounded-lg bg-amber-50 border border-amber-200 text-xs text-amber-900">
          {{ t('documents.generateProforma.noProspects', 'No prospects yet. Create one from Prospects → New prospect.') }}
        </p>

        <!-- Readiness check: if the prospect lacks interested property or
             budget, the assembler will emit an empty proforma. Tell the user
             before they hit Generate. -->
        <div
          v-if="selectedProspect && readinessGaps.length > 0"
          class="mt-3 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm"
        >
          <p class="font-medium text-amber-900 mb-1">
            {{ t('documents.generateProforma.notReadyTitle', 'This proforma will be mostly empty') }}
          </p>
          <p class="text-amber-900/80 mb-2">
            {{ t('documents.generateProforma.notReadyBody', 'The proforma is built from the prospect\'s interested property and rent terms. Add the missing details on the prospect first:') }}
          </p>
          <ul class="list-disc list-inside text-amber-900/90 space-y-0.5 mb-3">
            <li v-for="(gap, i) in readinessGaps" :key="i">{{ gap }}</li>
          </ul>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-amber-600 text-white text-xs font-semibold hover:bg-amber-700 transition-colors"
            @click="router.push({ name: 'prospect-detail', params: { id: selectedProspect.id } })"
          >
            {{ t('documents.generateProforma.openProspect', 'Open prospect') }}
          </button>
        </div>
      </div>

      <!-- Template picker (optional) -->
      <div>
        <label class="block text-sm font-medium text-foreground mb-1.5">
          {{ t('documents.generateProforma.template', 'Template') }}
        </label>
        <select
          v-model="selectedTemplateId"
          class="w-full rounded-lg border border-border bg-card px-3 py-2.5 text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary"
        >
          <option v-for="opt in templateOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
        </select>
        <p class="mt-1.5 text-xs text-muted-foreground">
          {{ t('documents.generateProforma.templateHint', 'Leave on Auto-select to use your tenant default; pick a specific template to override.') }}
        </p>
      </div>

      <!-- Submit -->
      <div class="flex items-center justify-end gap-2 pt-2 border-t border-border">
        <Button type="button" variant="outline" @click="router.push('/documents')">
          {{ t('common.buttons.cancel', 'Cancel') }}
        </Button>
        <Button type="submit" :disabled="isSubmitting || !selectedProspectId">
          <span v-if="isSubmitting">{{ t('common.labels.generating', 'Generating…') }}</span>
          <span v-else>{{ t('documents.generateProforma.submit', 'Generate proforma') }}</span>
        </Button>
      </div>
    </form>
  </div>
</template>
