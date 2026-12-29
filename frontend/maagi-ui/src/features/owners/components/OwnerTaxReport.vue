<script setup lang="ts">
/**
 * The owner's property tax report in the owner portal (property tax redesign P0.5c), kept up to date: for a year, the
 * totals, each property with what remains and why a payment waits, the money set aside and the next due dates. The
 * last report the agency printed opens as a PDF, and the owner downloads their documents in one file.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsButton } from '@/shared/components/ds'
import { taxDocumentApi, type OwnerTaxReportView } from '@/services/taxDocumentApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

const { t, te, locale } = useI18n()
const toast = useToast()

// 0 until the first answer: the API opens on the latest year with tax files (January still shows the closing year).
const year = ref(0)
const view = ref<OwnerTaxReportView | null>(null)
const profiles = ref<string[]>([])
const downloading = ref(false)

const years = computed(() => {
  const to = new Date().getFullYear()
  return [to, to - 1, to - 2, to - 3]
})
const hasFiles = computed(() => (view.value?.report.files.length ?? 0) > 0)
const money = (minor: number) => {
  const c = view.value?.report.currency || 'XOF'
  return formatMoney(fromMinorUnits(minor, c), c)
}
const reason = (code: string) => (te(`owner.taxCenter.report.reasons.${code}`) ? t(`owner.taxCenter.report.reasons.${code}`) : '')

async function load(): Promise<void> {
  try {
    view.value = await taxDocumentApi.myReport(year.value || undefined)
    if (!year.value) year.value = view.value.report.fiscal_year
  } catch {
    view.value = null
  }
}

async function loadProfiles(): Promise<void> {
  try {
    profiles.value = (await taxDocumentApi.myDocuments()).taxpayers.map((tp) => tp.taxpayer_profile_id)
  } catch {
    profiles.value = []
  }
}

async function downloadPack(): Promise<void> {
  downloading.value = true
  try {
    for (const id of profiles.value) {
      await taxDocumentApi.downloadMyDocumentPack(id, { lang: String(locale.value).slice(0, 2) })
    }
  } catch {
    toast.error(t('owner.taxCenter.report.packError'))
  } finally {
    downloading.value = false
  }
}

watch(year, (_, old) => {
  if (old) load()
})
onMounted(() => {
  load()
  loadProfiles()
})
</script>

<template>
  <section class="rounded-lg border border-gray-200 bg-white p-4 shadow-sm sm:p-6" data-testid="owner-tax-report">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h2 class="text-lg font-semibold text-gray-900">{{ t('owner.taxCenter.report.title') }}</h2>
        <p class="mt-1 text-sm text-gray-500">{{ t('owner.taxCenter.report.subtitle') }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <label for="owner-tax-report-year" class="sr-only">{{ t('owner.taxCenter.report.year') }}</label>
        <select id="owner-tax-report-year" v-model.number="year" class="rounded-md border-gray-300 text-sm" data-testid="owner-tax-report-year">
          <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
        </select>
        <a
          v-if="view?.pdf_url"
          :href="view.pdf_url"
          target="_blank"
          rel="noopener"
          class="text-sm font-medium text-blue-700 hover:underline"
          data-testid="owner-tax-report-pdf"
        >{{ t('owner.taxCenter.report.pdf') }}</a>
        <DsButton v-if="profiles.length" size="sm" variant="secondary" :loading="downloading" data-testid="owner-tax-report-pack" @click="downloadPack">
          {{ t('owner.taxCenter.report.pack') }}
        </DsButton>
      </div>
    </div>

    <p v-if="view && !hasFiles" class="mt-3 text-sm text-gray-500">{{ t('owner.taxCenter.report.noFiles', { year }) }}</p>
    <template v-else-if="view">
      <dl class="mt-4 grid grid-cols-2 gap-3 text-sm sm:grid-cols-4">
        <div v-for="k in ['assessed', 'paid', 'credits', 'remaining'] as const" :key="k" class="rounded-md bg-gray-50 p-3">
          <dt class="text-xs text-gray-500">{{ t(`owner.taxCenter.report.totals.${k}`) }}</dt>
          <dd class="mt-1 font-semibold tabular-nums text-gray-900">{{ money(view.report.totals[k]) }}</dd>
        </div>
      </dl>
      <p class="mt-2 text-sm text-gray-700">{{ t('owner.taxCenter.report.reserve', { amount: money(view.report.reserve_available) }) }}</p>
      <ul class="mt-3 divide-y divide-gray-100 text-sm">
        <li v-for="f in view.report.files" :key="f.dossier_id" class="py-2">
          <div class="flex flex-wrap items-baseline justify-between gap-2">
            <span class="font-medium text-gray-900">{{ f.asset_label }}</span>
            <span class="tabular-nums text-gray-700">{{ t('owner.taxCenter.report.remaining', { amount: money(f.remaining) }) }}</span>
          </div>
          <p v-if="f.next_due_date" class="text-xs text-gray-500">
            {{ t('owner.taxCenter.report.nextDue', { date: formatCalendarDate(f.next_due_date), amount: money(f.next_due_amount) }) }}
          </p>
          <p v-if="f.catch_up_amount > 0" class="mt-1 text-xs font-medium text-amber-800">
            {{ t('owner.taxCenter.report.catchUp', { amount: money(f.catch_up_amount), date: f.catch_up_date ? formatCalendarDate(f.catch_up_date) : '' }) }}
          </p>
          <ul v-if="f.reasons.length" class="mt-1 list-disc pl-5 text-xs text-amber-800">
            <li v-for="r in f.reasons" :key="r">{{ reason(r) }}</li>
          </ul>
          <p v-if="f.owner_note" class="mt-1 text-xs text-gray-600">{{ t('owner.taxCenter.report.note', { note: f.owner_note }) }}</p>
        </li>
      </ul>
      <div v-if="view.report.services.length" class="mt-4" data-testid="owner-tax-report-services">
        <h3 class="text-sm font-semibold text-gray-900">{{ t('owner.taxCenter.report.services') }}</h3>
        <ul class="mt-1 divide-y divide-gray-100 text-sm">
          <li v-for="(s, i) in view.report.services" :key="i" class="flex flex-wrap justify-between gap-2 py-1.5">
            <span>{{ s.description || t(`owner.taxCenter.report.service.${s.service}`) }} · {{ formatCalendarDate(s.performed_on) }}</span>
            <span class="tabular-nums">{{ s.amount ? money(s.amount) : t('owner.taxCenter.report.included') }}</span>
          </li>
        </ul>
      </div>
    </template>
  </section>
</template>
