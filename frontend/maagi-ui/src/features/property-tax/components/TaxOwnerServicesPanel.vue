<!--
  TaxOwnerServicesPanel — the expanded tax service for one owner (property tax redesign P0.5e), on a taxpayer's
  documents page: the services the owner signed for (with the engagement or an amendment) and their prices, prefilled
  from the agency's prices; the work done this year, charged on the owner statement when signed for; and recording
  work the agent did (a history reconstructed, a representation). Certificates and visits are recorded on their own.
-->
<template>
  <section class="rounded-lg bg-white p-4 shadow sm:p-6" data-testid="owner-services-panel">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h2 class="text-lg font-medium text-ink">{{ t('tax.services.owner.title') }}</h2>
        <p class="mt-0.5 text-sm text-secondary-600">{{ t('tax.services.owner.help') }}</p>
      </div>
      <div v-if="canManageTax" class="flex flex-wrap gap-2">
        <DsButton size="sm" variant="secondary" data-testid="owner-services-edit" @click="openSigned">{{ t('tax.services.owner.editSigned') }}</DsButton>
        <DsButton size="sm" data-testid="owner-services-record" @click="openRecord">{{ t('tax.services.owner.record') }}</DsButton>
      </div>
    </div>

    <p v-if="signedList.length === 0" class="mt-3 text-sm text-secondary-500" data-testid="owner-services-none">{{ t('tax.services.owner.noneSigned') }}</p>
    <p v-else class="mt-3 text-sm text-secondary-700" data-testid="owner-services-signed">
      {{ t('tax.services.owner.signedOn', { date: owner?.signed_on ? formatCalendarDate(owner.signed_on) : '' }) }}
      {{ signedList.map((s) => `${t(`tax.services.service.${s.service}`)} (${money(s.amount)})`).join(', ') }}
    </p>

    <ul v-if="work.length" class="mt-3 divide-y divide-line text-sm">
      <li v-for="w in work" :key="w.id" class="flex flex-wrap items-center justify-between gap-2 py-2" :data-testid="`owner-service-item-${w.id}`">
        <span>
          <span class="font-medium text-ink">{{ t(`tax.services.service.${w.service}`) }}</span>
          <span v-if="w.quantity > 1"> × {{ w.quantity }}</span>
          <span class="text-secondary-600"> · {{ formatCalendarDate(w.performed_on) }}</span>
          <span v-if="w.description" class="block text-xs text-secondary-500">{{ w.description }}</span>
        </span>
        <span class="flex items-center gap-2">
          <span class="tabular-nums">{{ w.amount ? money(w.amount) : t('tax.services.owner.included') }}</span>
          <DsBadge v-if="w.charged" tone="success">{{ t('tax.services.owner.charged') }}</DsBadge>
          <button
            v-else-if="canManageTax"
            type="button"
            class="text-xs text-danger-700 hover:underline"
            :data-testid="`owner-service-item-delete-${w.id}`"
            @click="remove(w.id)"
          >{{ t('tax.services.owner.remove') }}</button>
        </span>
      </li>
    </ul>
    <p v-else class="mt-3 text-sm text-secondary-500">{{ t('tax.services.owner.noWork', { year }) }}</p>

    <DsDialog v-model:open="signedOpen" :title="t('tax.services.owner.editSigned')" :subtitle="t('tax.services.owner.signedHelp')" testid="owner-services-dialog" :close-label="t('common.close')">
      <div class="space-y-3">
        <DsField :label="t('tax.services.owner.signedOnLabel')">
          <DsInput v-model="signedForm.on" type="date" data-testid="owner-services-signed-on" />
        </DsField>
        <div v-for="s in signedForm.rows" :key="s.service" class="flex items-center justify-between gap-3">
          <label class="flex items-center gap-2 text-sm">
            <input v-model="s.on" type="checkbox" :data-testid="`owner-services-on-${s.service}`" />
            {{ t(`tax.services.service.${s.service}`) }} <span class="text-xs text-secondary-500">({{ t(`tax.services.unit.${s.unit}`) }})</span>
          </label>
          <input
            v-model.number="s.amount"
            type="number"
            min="0"
            :disabled="!s.on"
            :aria-label="t(`tax.services.service.${s.service}`)"
            class="w-32 rounded-md border-gray-300 text-right text-sm"
            :data-testid="`owner-services-amount-${s.service}`"
          />
        </div>
      </div>
      <template #footer>
        <DsButton variant="secondary" @click="signedOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton
          :loading="working"
          :disabled="signedForm.rows.some((r) => r.on) && !signedForm.on"
          data-testid="owner-services-save"
          @click="saveSigned"
        >{{ t('common.save') }}</DsButton>
      </template>
    </DsDialog>

    <DsDialog v-model:open="recordOpen" :title="t('tax.services.owner.record')" :subtitle="t('tax.services.owner.recordHelp')" testid="owner-service-record-dialog" :close-label="t('common.close')">
      <div class="space-y-4">
        <DsField :label="t('tax.services.columns.service')" required>
          <select v-model="recordForm.service" class="w-full rounded-lg border-line text-sm" data-testid="owner-service-record-service">
            <option v-for="c in RECORDABLE" :key="c" :value="c">{{ t(`tax.services.service.${c}`) }}</option>
          </select>
        </DsField>
        <div class="grid grid-cols-2 gap-4">
          <DsField :label="t('tax.services.owner.quantity')">
            <DsInput v-model="recordForm.quantity" inputmode="numeric" data-testid="owner-service-record-quantity" />
          </DsField>
          <DsField :label="t('tax.services.owner.performedOn')">
            <DsInput v-model="recordForm.on" type="date" data-testid="owner-service-record-on" />
          </DsField>
        </div>
        <DsField :label="t('tax.services.owner.description')">
          <DsInput v-model="recordForm.description" data-testid="owner-service-record-description" />
        </DsField>
        <p class="text-xs text-secondary-500">{{ recordNotice }}</p>
      </div>
      <template #footer>
        <DsButton variant="secondary" @click="recordOpen = false">{{ t('common.cancel') }}</DsButton>
        <DsButton :loading="working" data-testid="owner-service-record-submit" @click="record">{{ t('tax.services.owner.record') }}</DsButton>
      </template>
    </DsDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsBadge, DsButton, DsDialog, DsField, DsInput } from '@/shared/components/ds'
import { taxDocumentApi, type OwnerTaxServices, type TaxServiceCode, type TaxServiceItem } from '@/services/taxDocumentApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { taxApiError } from '../utils/taxApiError'

const props = defineProps<{ ownerId: string; profileId: string }>()

const RECORDABLE: TaxServiceCode[] = ['history_reconstruction', 'history_year', 'representation', 'document_collection']

const { t, te } = useI18n()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const year = new Date().getFullYear()
const owner = ref<OwnerTaxServices | null>(null)
const work = ref<TaxServiceItem[]>([])
const working = ref(false)
const signedOpen = ref(false)
const recordOpen = ref(false)
const signedForm = reactive({ on: '', rows: [] as { service: TaxServiceCode; unit: string; on: boolean; amount: number }[] })
const recordForm = reactive({ service: 'history_reconstruction' as TaxServiceCode, quantity: '1', on: '', description: '' })

const currency = computed(() => owner.value?.services[0]?.currency || 'XOF')
const money = (minor: number) => formatMoney(fromMinorUnits(minor, currency.value), currency.value)
const signedList = computed(() => (owner.value?.services ?? []).filter((s) => s.signed))
const recordNotice = computed(() => {
  const s = owner.value?.services.find((x) => x.service === recordForm.service)
  return s?.signed ? t('tax.services.owner.willCharge', { amount: money(s.amount) }) : t('tax.services.owner.wontCharge')
})

function errorMessage(err: unknown): string {
  const { code } = taxApiError(err)
  const key = code ? `tax.services.errors.${code.replace(/\./g, '_')}` : ''
  return key && te(key) ? t(key) : t('tax.files.errors.generic')
}

async function load(): Promise<void> {
  try {
    const [o, w] = await Promise.all([taxDocumentApi.ownerServices(props.ownerId), taxDocumentApi.serviceItems({ owner_id: props.ownerId, fiscal_year: year })])
    owner.value = o
    work.value = w
  } catch {
    toast.error(t('tax.services.loadError'))
  }
}

function openSigned(): void {
  signedForm.on = owner.value?.signed_on?.slice(0, 10) ?? ''
  signedForm.rows = (owner.value?.services ?? []).map((s) => ({ service: s.service, unit: s.unit, on: !!s.signed, amount: fromMinorUnits(s.amount, s.currency || 'XOF') }))
  signedOpen.value = true
}

async function saveSigned(): Promise<void> {
  working.value = true
  try {
    owner.value = await taxDocumentApi.setOwnerServices({
      owner_id: props.ownerId,
      signed_on: signedForm.on ? `${signedForm.on}T00:00:00Z` : undefined,
      services: signedForm.rows.filter((r) => r.on).map((r) => ({ service: r.service, amount: Math.max(0, toMinorUnits(r.amount || 0, currency.value)) }))
    })
    signedOpen.value = false
    toast.success(t('tax.services.owner.signedSaved'))
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    working.value = false
  }
}

function openRecord(): void {
  Object.assign(recordForm, { service: 'history_reconstruction', quantity: '1', on: '', description: '' })
  recordOpen.value = true
}

async function record(): Promise<void> {
  working.value = true
  try {
    const item = await taxDocumentApi.recordWork({
      owner_id: props.ownerId,
      taxpayer_profile_id: props.profileId,
      service: recordForm.service,
      quantity: Math.max(1, Number(recordForm.quantity) || 1),
      description: recordForm.description.trim() || undefined,
      performed_on: recordForm.on ? `${recordForm.on}T00:00:00Z` : undefined
    })
    recordOpen.value = false
    toast.success(item.charged ? t('tax.services.owner.recordedCharged', { amount: money(item.amount) }) : t('tax.services.owner.recorded'))
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  } finally {
    working.value = false
  }
}

async function remove(id: string): Promise<void> {
  try {
    await taxDocumentApi.deleteWork(id)
    await load()
  } catch (err) {
    toast.error(errorMessage(err))
  }
}

onMounted(load)
</script>
