<template>
  <div class="p-6 space-y-6" data-testid="tax-file-detail">
    <router-link
      :to="{ name: 'property-tax-files', query: file ? { year: String(file.fiscal_year) } : {} }"
      class="inline-flex items-center gap-1 text-sm text-gray-600 hover:text-gray-900"
    >
      <ArrowLeftIcon class="h-4 w-4" />
      {{ t('tax.files.backToList') }}
    </router-link>

    <div v-if="loading && !file" class="flex h-40 items-center justify-center">
      <div class="h-8 w-8 animate-spin rounded-full border-b-2 border-blue-600"></div>
    </div>
    <p v-else-if="loadError" class="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">{{ t('tax.files.loadError') }}</p>

    <template v-else-if="file">
      <!-- Header -->
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p class="text-sm text-gray-500">{{ t('tax.files.fileOfYear', { year: file.fiscal_year }) }}</p>
          <h1 class="text-2xl font-bold text-gray-900" data-testid="tax-file-taxpayer">
            {{ titledName(file.taxpayer.name, file.taxpayer.salutation, t) }}
          </h1>
          <p class="mt-1 text-sm text-gray-600">
            {{ file.taxable_asset.label }}
            <span v-if="file.taxable_asset.authority_reference" class="text-gray-400">· {{ file.taxable_asset.authority_reference }}</span>
          </p>
          <p v-if="file.properties.length" class="mt-1 text-xs text-gray-500">
            {{ t('tax.files.covers') }} {{ file.properties.map((p) => p.title + (p.code ? ` (${p.code})` : '')).join(', ') }}
          </p>
        </div>
        <span class="inline-flex rounded-full px-3 py-1 text-xs font-medium" :class="file.status === 'open' ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-700'">
          {{ t(`tax.files.status.${file.status}`) }}
        </span>
      </div>

      <!-- Totals -->
      <dl class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div class="rounded-lg bg-white p-4 shadow">
          <dt class="text-sm font-medium text-gray-500">{{ t('tax.files.assessed') }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums text-gray-900" data-testid="tax-file-assessed">{{ formatMoney(file.totals.assessed) }}</dd>
        </div>
        <div class="rounded-lg bg-white p-4 shadow">
          <dt class="text-sm font-medium text-gray-500">{{ t('tax.files.paid') }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums text-green-700">{{ formatMoney(file.totals.paid) }}</dd>
        </div>
        <div class="rounded-lg bg-white p-4 shadow">
          <dt class="text-sm font-medium text-gray-500">{{ t('tax.files.carriedForward') }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums text-gray-900">{{ formatMoney(file.totals.carried_forward) }}</dd>
        </div>
        <div v-if="file.totals.credits && file.totals.credits.amount > 0" class="rounded-lg bg-white p-4 shadow" data-testid="tax-file-credits">
          <dt class="text-sm font-medium text-gray-500">{{ t('tax.files.credits') }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums text-green-700">{{ formatMoney(file.totals.credits) }}</dd>
          <p class="mt-1 text-xs text-gray-500">{{ t('tax.files.creditsHelp') }}</p>
        </div>
        <div class="rounded-lg bg-white p-4 shadow">
          <dt class="text-sm font-medium text-gray-500">{{ t('tax.files.outstanding') }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums" :class="file.totals.overdue_count > 0 ? 'text-red-700' : 'text-gray-900'" data-testid="tax-file-outstanding">
            {{ formatMoney(file.totals.outstanding) }}
          </dd>
        </div>
      </dl>

      <!-- DGI notice -->
      <section class="rounded-lg bg-white shadow">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-200 px-6 py-4">
          <div>
            <h2 class="text-lg font-medium text-gray-900">{{ t('tax.files.noticeTitle') }}</h2>
            <p class="text-xs text-gray-500">{{ t('tax.files.noticeHelp') }}</p>
          </div>
          <button
            v-if="canManageTax && !current && file.status === 'open' && !showForm"
            type="button"
            class="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-blue-700"
            data-testid="tax-file-record-notice"
            @click="startForm"
          >
            {{ t('tax.files.recordNotice') }}
          </button>
        </div>

        <!-- Record form -->
        <form v-if="showForm" class="space-y-4 border-b border-gray-200 px-6 py-4" data-testid="tax-file-notice-form" @submit.prevent="submitNotice">
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label for="notice-number" class="block text-sm font-medium text-gray-700">{{ t('tax.files.noticeNumber') }}</label>
              <input id="notice-number" v-model="form.notice_number" required class="mt-1 w-full rounded-md border-gray-300 text-sm" data-testid="notice-number" />
            </div>
            <div>
              <label for="notice-issue-date" class="block text-sm font-medium text-gray-700">{{ t('tax.files.issueDate') }}</label>
              <input id="notice-issue-date" v-model="form.issue_date" type="date" required class="mt-1 w-full rounded-md border-gray-300 text-sm" data-testid="notice-issue-date" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-4 sm:grid-cols-4">
            <div v-for="c in file.components" :key="c.code">
              <label :for="`notice-${c.code}`" class="block text-sm font-medium text-gray-700">{{ componentLabel(c.code) }}</label>
              <div class="mt-1 flex rounded-md shadow-sm">
                <input
                  :id="`notice-${c.code}`"
                  v-model.number="amounts[c.code]"
                  type="number"
                  min="0"
                  step="1"
                  inputmode="numeric"
                  class="w-full rounded-l-md border-gray-300 text-right text-sm tabular-nums"
                  :data-testid="`notice-${c.code}`"
                />
                <span class="inline-flex items-center rounded-r-md border border-l-0 border-gray-300 bg-gray-50 px-2 text-xs text-gray-500">{{ currencySymbol(file.currency) }}</span>
              </div>
            </div>
          </div>
          <div>
            <label for="notice-notes" class="block text-sm font-medium text-gray-700">{{ t('tax.files.notes') }}</label>
            <textarea id="notice-notes" v-model="form.notes" rows="2" class="mt-1 w-full rounded-md border-gray-300 text-sm"></textarea>
          </div>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <p class="text-sm text-gray-700">
              {{ t('tax.files.noticeTotal') }}
              <span class="font-semibold tabular-nums" data-testid="notice-total">{{ formatMoney(formTotal, file.currency) }}</span>
            </p>
            <div class="flex gap-2">
              <button type="button" class="rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50" @click="showForm = false">
                {{ t('common.cancel') }}
              </button>
              <button
                type="submit"
                class="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-blue-700 disabled:opacity-50"
                :disabled="saving || formTotal <= 0 || !form.notice_number.trim() || !form.issue_date"
                data-testid="notice-save"
              >
                {{ saving ? t('tax.files.saving') : t('tax.files.saveNotice') }}
              </button>
            </div>
          </div>
        </form>

        <p v-if="!current && !showForm" class="px-6 py-6 text-sm text-gray-500" data-testid="tax-file-no-notice">{{ t('tax.files.noNoticeYet') }}</p>

        <div v-if="current" class="flex flex-wrap items-start justify-between gap-4 px-6 py-4" data-testid="tax-file-notice">
          <div class="space-y-1 text-sm">
            <p class="font-medium text-gray-900">
              {{ t('tax.files.noticeNumberShort', { number: current.notice_number }) }}
              <span class="ml-2 text-gray-500">{{ formatCalendarDate(current.issue_date) }}</span>
            </p>
            <p class="text-gray-600">
              <span v-for="line in current.lines" :key="line.component" class="mr-4" :data-testid="`notice-line-${line.component}`">
                {{ componentLabel(line.component) }} <span class="tabular-nums">{{ formatMoney(line.amount) }}</span>
              </span>
            </p>
            <p v-if="current.verification === 'imported_unverified'" class="text-xs text-amber-700">{{ t('tax.files.importedUnverified') }}</p>
          </div>
          <div class="flex items-center gap-4">
            <span class="text-lg font-semibold tabular-nums text-gray-900">{{ formatMoney(current.total) }}</span>
            <button
              v-if="canManageTax && file.status === 'open'"
              type="button"
              class="text-sm font-medium text-red-700 hover:text-red-900"
              data-testid="tax-file-cancel-notice"
              @click="cancelNotice"
            >
              {{ t('tax.files.cancelNotice') }}
            </button>
          </div>
        </div>
      </section>

      <!-- Instalments -->
      <section class="rounded-lg bg-white shadow">
        <div class="border-b border-gray-200 px-6 py-4">
          <h2 class="text-lg font-medium text-gray-900">{{ t('tax.files.instalmentsTitle') }}</h2>
          <p class="text-xs text-gray-500">{{ t('tax.files.instalmentsHelp') }}</p>
        </div>
        <p v-if="file.obligations.length === 0" class="px-6 py-6 text-sm text-gray-500">{{ t('tax.files.noInstalments') }}</p>
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200" data-testid="tax-file-instalments">
            <thead>
              <tr class="text-xs font-medium uppercase tracking-wider text-gray-500">
                <th class="px-4 py-3 text-left">{{ t('tax.files.instalment') }}</th>
                <th class="px-4 py-3 text-left">{{ t('tax.files.dueDate') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.files.amount') }}</th>
                <th class="px-4 py-3 text-right">{{ t('tax.files.paid') }}</th>
                <th class="px-4 py-3 text-left">{{ t('tax.files.statusLabel') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
              <tr v-for="i in file.obligations" :key="i.id" :class="{ 'text-gray-400': i.status === 'cancelled' }" :data-status="i.status" data-testid="tax-file-instalment">
                <td class="px-4 py-3 text-sm">{{ t('tax.files.instalmentNumber', { number: i.number }) }}</td>
                <td class="px-4 py-3 text-sm">{{ formatCalendarDate(i.due_date) }}</td>
                <td class="px-4 py-3 text-right text-sm tabular-nums">{{ formatMoney(i.amount) }}</td>
                <td class="px-4 py-3 text-right text-sm tabular-nums">{{ formatMoney(i.paid) }}</td>
                <td class="px-4 py-3 text-sm">
                  <span class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium" :class="toneClass(instalmentTone(i.status))">
                    {{ t(`tax.files.instalmentStatus.${i.status}`) }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import propertyTaxApi from '@/services/propertyTaxApi'
import { useToast } from '@/composables/useToast'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { currencySymbol, formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { activeNotice, instalmentTone, noticeLines, noticeTotal, type TaxFileDetail } from '../utils/taxFiles'
import { taxFileErrorKey } from '../utils/taxFileErrors'
import { packLabel } from '../utils/fiscal'

const { t, te, locale } = useI18n()
const route = useRoute()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const file = ref<TaxFileDetail | null>(null)
const loading = ref(false)
const loadError = ref(false)
const showForm = ref(false)
const saving = ref(false)

const form = reactive({ notice_number: '', issue_date: '', notes: '' })
// One amount per tax of the year (the tax file's components, from the country pack), keyed by its code.
const amounts = reactive<Record<string, number | undefined>>({})
const formTotal = computed(() => noticeTotal(amounts))

/** A tax's label: the country pack's, else a translated one (penalties), else its code. */
function componentLabel(code: string): string {
  // The pack names each tax per language; penalties are named by the screens.
  const c = file.value?.components.find((x) => x.code === code)
  const fromPack = packLabel(c?.labels, locale.value, c?.label ?? '')
  if (fromPack) return fromPack
  return te(`tax.files.amounts.${code}`) ? t(`tax.files.amounts.${code}`) : code.toUpperCase()
}
const current = computed(() => activeNotice(file.value?.notices))

function toneClass(tone: string): string {
  return {
    green: 'bg-green-100 text-green-800',
    amber: 'bg-amber-100 text-amber-800',
    red: 'bg-red-100 text-red-700',
    gray: 'bg-gray-100 text-gray-500',
    blue: 'bg-blue-50 text-blue-700'
  }[tone] ?? 'bg-gray-100 text-gray-700'
}

async function load() {
  loading.value = true
  loadError.value = false
  try {
    file.value = await propertyTaxApi.getTaxFile(String(route.params.id))
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

function startForm() {
  Object.assign(form, { notice_number: '', issue_date: '', notes: '' })
  for (const key of Object.keys(amounts)) delete amounts[key]
  showForm.value = true
}

async function submitNotice() {
  if (!file.value) return
  saving.value = true
  try {
    const res = await propertyTaxApi.recordNotice({
      dossier_id: file.value.id,
      notice_number: form.notice_number.trim(),
      issue_date: `${form.issue_date}T00:00:00Z`,
      lines: noticeLines(file.value.components, amounts),
      notes: form.notes.trim() || undefined
    })
    showForm.value = false
    if (res.warnings.includes('tax.obligations.taxpayer_type_required')) {
      toast.warning(t('tax.files.errors.tax_obligations_taxpayer_type_required'))
    } else {
      toast.success(t('tax.files.noticeSaved', { count: res.obligations.length }))
    }
    await load()
  } catch (err) {
    toast.error(t(taxFileErrorKey(err)))
  } finally {
    saving.value = false
  }
}

async function cancelNotice() {
  if (!current.value) return
  const ok = await confirmDialog({
    title: t('tax.files.cancelNoticeTitle'),
    message: t('tax.files.cancelNoticeConfirm'),
    confirmLabel: t('tax.files.cancelNotice'),
    tone: 'danger'
  })
  if (!ok) return
  try {
    const res = await propertyTaxApi.cancelNotice(current.value.id)
    toast.success(t('tax.files.noticeCancelled', { count: res.cancelled_instalments }))
    await load()
  } catch (err) {
    toast.error(t(taxFileErrorKey(err)))
  }
}

onMounted(load)
</script>
