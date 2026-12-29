<!--
  TaxArrearsPlansPanel — payment plans agreed with the tax office for a taxpayer's past years' arrears (property tax
  redesign P0.4g), on the taxpayer's documents page. Each plan shows its dates with what is left of each, what is
  overdue and the next date; the arrears it covers leave the catch-up schedule. The agent records a plan (the tax
  office's reference, the date agreed, its dates and amounts, the agreement), attaches the agreement later, or cancels
  it when the tax office ends it.
-->
<template>
  <section class="rounded-lg bg-white p-4 shadow sm:p-6" data-testid="arrears-plans-panel">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h2 class="text-lg font-medium text-ink">{{ t('tax.arrearsPlans.title') }}</h2>
        <p class="mt-0.5 text-sm text-secondary-600">{{ t('tax.arrearsPlans.help') }}</p>
      </div>
      <DsButton v-if="canManageTax" size="sm" data-testid="arrears-plan-new" @click="openNew">{{ t('tax.arrearsPlans.record') }}</DsButton>
    </div>
    <p v-if="data" class="mt-3 text-sm text-secondary-700" data-testid="arrears-plans-owed">
      {{ t('tax.arrearsPlans.owed', { amount: money(data.arrears), year: data.fiscal_year }) }}
    </p>
    <p v-if="data && !data.plans.length" class="mt-2 text-sm text-secondary-500">{{ t('tax.arrearsPlans.none') }}</p>

    <div v-for="p in data?.plans ?? []" :key="p.id" class="mt-4 rounded-md border border-line p-4" :data-testid="`arrears-plan-${p.id}`" :data-status="p.status">
      <div class="flex flex-wrap items-start justify-between gap-2">
        <div>
          <p class="font-medium text-ink">
            {{ t('tax.arrearsPlans.planOf', { date: formatCalendarDate(p.agreed_on), amount: money(p.total) }) }}
            <span v-if="p.reference" class="font-normal text-secondary-500"> · {{ p.reference }}</span>
          </p>
          <p class="text-xs text-secondary-500">
            <template v-if="p.status === 'cancelled'">{{ t('tax.arrearsPlans.cancelled') }}</template>
            <template v-else>
              {{ t('tax.arrearsPlans.progress', { paid: money(p.progress.paid), covered: money(p.progress.covered) }) }}
              <span v-if="p.progress.overdue > 0" class="text-danger-700"> · {{ t('tax.arrearsPlans.overdue', { amount: money(p.progress.overdue) }) }}</span>
            </template>
          </p>
        </div>
        <div v-if="canManageTax && p.status === 'active'" class="flex flex-wrap gap-2">
          <button v-if="p.file_id" type="button" class="text-sm text-primary-700 hover:underline" @click="openFile(p.file_id)">{{ t('tax.arrearsPlans.openFile') }}</button>
          <label v-else class="cursor-pointer text-sm text-primary-700 hover:underline">
            {{ t('tax.arrearsPlans.attach') }}
            <input type="file" class="sr-only" accept=".pdf,image/*" :data-testid="`arrears-plan-attach-${p.id}`" @change="attach(p.id, $event)" />
          </label>
          <button type="button" class="text-sm text-danger-700 hover:underline" :data-testid="`arrears-plan-cancel-${p.id}`" @click="cancelTarget = p.id">
            {{ t('tax.arrearsPlans.cancel') }}
          </button>
        </div>
      </div>
      <table v-if="p.status === 'active'" class="mt-3 min-w-full text-sm">
        <tbody class="divide-y divide-line">
          <tr v-for="d in p.progress.dates" :key="d.date">
            <td class="py-1.5 pr-4">{{ formatCalendarDate(d.date) }}</td>
            <td class="py-1.5 pr-4 text-right tabular-nums">{{ money(d.amount) }}</td>
            <td class="py-1.5 text-right text-xs">
              <span v-if="d.remaining === 0" class="text-success-700">{{ t('tax.arrearsPlans.met') }}</span>
              <span v-else :class="d.overdue ? 'text-danger-700' : 'text-secondary-600'">
                {{ d.overdue ? t('tax.arrearsPlans.dateOverdue', { amount: money(d.remaining) }) : t('tax.arrearsPlans.dateLeft', { amount: money(d.remaining) }) }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <DsDialog v-model:open="newOpen" :title="t('tax.arrearsPlans.record')" :subtitle="t('tax.arrearsPlans.recordHelp')" testid="arrears-plan-dialog" :close-label="t('common.close')">
      <div class="space-y-4">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <DsField :label="t('tax.arrearsPlans.reference')">
            <DsInput v-model="form.reference" data-testid="arrears-plan-reference" />
          </DsField>
          <DsField :label="t('tax.arrearsPlans.agreedOn')" required>
            <DsInput v-model="form.agreedOn" type="date" data-testid="arrears-plan-agreed-on" />
          </DsField>
        </div>
        <fieldset>
          <legend class="text-sm font-medium text-ink">{{ t('tax.arrearsPlans.dates') }}</legend>
          <div v-for="(d, i) in form.dates" :key="i" class="mt-2 flex items-center gap-2">
            <DsInput v-model="d.date" type="date" :aria-label="t('tax.arrearsPlans.date')" :data-testid="`arrears-plan-date-${i}`" />
            <input
              v-model.number="d.amount"
              type="number"
              min="1"
              :aria-label="t('tax.arrearsPlans.amount')"
              class="w-36 rounded-md border-gray-300 text-right text-sm"
              :data-testid="`arrears-plan-amount-${i}`"
            />
            <button v-if="form.dates.length > 1" type="button" class="text-xs text-secondary-500 hover:text-danger-700" @click="form.dates.splice(i, 1)">
              {{ t('tax.arrearsPlans.removeDate') }}
            </button>
          </div>
          <button type="button" class="mt-2 text-sm text-primary-700 hover:underline" data-testid="arrears-plan-add-date" @click="form.dates.push({ date: '', amount: 0 })">
            {{ t('tax.arrearsPlans.addDate') }}
          </button>
          <p class="mt-2 text-sm text-secondary-700">{{ t('tax.arrearsPlans.total', { amount: money(formTotal) }) }}</p>
        </fieldset>
        <DsField :label="t('tax.arrearsPlans.agreement')">
          <FileDropZone compact accept=".pdf,image/*" :max-size-mb="20" :aria-label="t('tax.arrearsPlans.agreement')" :file-name="form.file?.name" input-test-id="arrears-plan-file" @files="(f: File[]) => (form.file = f[0] ?? null)" />
        </DsField>
      </div>
      <template #footer>
        <DsButton variant="secondary" @click="newOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton :loading="working" :disabled="!formValid" data-testid="arrears-plan-save" @click="save">{{ t('common.save') }}</DsButton>
      </template>
    </DsDialog>

    <DsDialog :open="!!cancelTarget" :title="t('tax.arrearsPlans.cancel')" :subtitle="t('tax.arrearsPlans.cancelHelp')" testid="arrears-plan-cancel-dialog" :close-label="t('common.close')" @update:open="(v: boolean) => { if (!v) cancelTarget = '' }">
      <template #footer>
        <DsButton variant="secondary" @click="cancelTarget = ''">{{ t('common.cancel') }}</DsButton>
        <DsButton variant="danger" :loading="working" data-testid="arrears-plan-cancel-submit" @click="cancelPlan">{{ t('tax.arrearsPlans.cancel') }}</DsButton>
      </template>
    </DsDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsButton, DsDialog, DsField, DsInput } from '@/shared/components/ds'
import FileDropZone from '@/shared/components/ui/FileDropZone.vue'
import { uploadFile } from '@/services/fileUploadService'
import propertyTaxApi from '@/services/propertyTaxApi'
import { taxDocumentApi, type ArrearsPlans } from '@/services/taxDocumentApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { taxApiError } from '../utils/taxApiError'

const props = defineProps<{ profileId: string; currency?: string }>()

const { t, te } = useI18n()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const data = ref<ArrearsPlans | null>(null)
const working = ref(false)
const newOpen = ref(false)
const cancelTarget = ref('')
const form = reactive({ reference: '', agreedOn: '', dates: [{ date: '', amount: 0 }] as { date: string; amount: number }[], file: null as File | null })

const cur = computed(() => data.value?.plans[0]?.currency || props.currency || 'XOF')
const money = (minor: number) => formatMoney(fromMinorUnits(minor, cur.value), cur.value)
const formTotal = computed(() => form.dates.reduce((s, d) => s + toMinorUnits(d.amount || 0, cur.value), 0))
const formValid = computed(() => !!form.agreedOn && form.dates.length > 0 && form.dates.every((d) => d.date && d.amount > 0))

function errorMessage(err: unknown): string {
  const { code } = taxApiError(err)
  const key = code ? `tax.arrearsPlans.errors.${code.replace(/\./g, '_')}` : ''
  return key && te(key) ? t(key) : t('tax.files.errors.generic')
}

async function load(): Promise<void> {
  try {
    data.value = await taxDocumentApi.arrearsPlans(props.profileId)
  } catch {
    data.value = null
  }
}

function openNew(): void {
  Object.assign(form, { reference: '', agreedOn: '', dates: [{ date: '', amount: 0 }], file: null })
  newOpen.value = true
}

async function save(): Promise<void> {
  working.value = true
  try {
    const fileId = form.file ? (await uploadFile(form.file, { entityType: 'tax_arrears_plan', category: 'legal_document' })).id : undefined
    await taxDocumentApi.createArrearsPlan({
      taxpayer_profile_id: props.profileId,
      reference: form.reference.trim() || undefined,
      agreed_on: `${form.agreedOn}T00:00:00Z`,
      dates: form.dates.map((d) => ({ due_date: `${d.date}T00:00:00Z`, amount: toMinorUnits(d.amount, cur.value) })),
      file_id: fileId
    })
    newOpen.value = false
    toast.success(t('tax.arrearsPlans.saved'))
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    working.value = false
  }
}

async function attach(id: string, ev: Event): Promise<void> {
  const file = (ev.target as HTMLInputElement).files?.[0]
  if (!file) return
  try {
    const up = await uploadFile(file, { entityType: 'tax_arrears_plan', category: 'legal_document' })
    await taxDocumentApi.updateArrearsPlan(id, { action: 'update', file_id: up.id })
    toast.success(t('tax.arrearsPlans.attached'))
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

async function openFile(fileId: string): Promise<void> {
  try {
    const url = await propertyTaxApi.fileUrl(fileId)
    if (url) window.open(url, '_blank', 'noopener')
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

async function cancelPlan(): Promise<void> {
  working.value = true
  try {
    await taxDocumentApi.updateArrearsPlan(cancelTarget.value, { action: 'cancel' })
    cancelTarget.value = ''
    toast.success(t('tax.arrearsPlans.cancelledToast'))
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    working.value = false
  }
}

onMounted(load)
</script>
