<template>
  <div v-if="visible" class="space-y-3" data-testid="owner-succession">
    <!-- Payouts held -->
    <div
      v-if="succession?.payout_held"
      class="rounded-lg border border-amber-200 bg-amber-50 p-4"
      role="alert"
      data-testid="succession-payout-held"
    >
      <p class="text-sm font-semibold text-amber-900">{{ $t('owner.succession.held.title') }}</p>
      <p class="mt-1 text-sm text-amber-800" data-testid="succession-payout-held-reason">{{ holdReason }}</p>
      <button
        v-if="succession.payout_hold_reason === 'representative_not_verified'"
        type="button"
        class="mt-2 text-sm font-medium text-amber-900 underline"
        data-testid="succession-go-representatives"
        @click="scrollToRepresentatives"
      >
        {{ $t('owner.succession.held.goToRepresentatives') }}
      </button>
    </div>

    <!-- The case -->
    <div v-if="succession?.case || isSuccessionOwner" class="card p-6" data-testid="succession-card">
      <div class="flex items-start justify-between gap-4 mb-4">
        <div>
          <h3 class="text-lg font-medium text-gray-900">{{ $t('owner.succession.title') }}</h3>
          <p class="text-sm text-gray-500">{{ $t('owner.succession.subtitle') }}</p>
        </div>
        <span
          v-if="succession?.case"
          class="inline-flex shrink-0 rounded-full px-2.5 py-0.5 text-xs font-medium"
          :class="statusClass(succession.case.status)"
          data-testid="succession-status"
        >{{ $t(`owner.succession.status.${succession.case.status}`) }}</span>
      </div>

      <p v-if="loading" class="text-sm text-gray-500">{{ $t('common.loading') }}</p>
      <p v-else-if="loadFailed" class="text-sm text-red-600" role="alert">{{ $t('owner.succession.loadError') }}</p>

      <template v-else-if="succession?.case && !showForm">
        <dl class="grid grid-cols-1 gap-3 sm:grid-cols-2" data-testid="succession-details">
          <div>
            <dt class="text-sm font-medium text-gray-500">{{ $t('owner.succession.deceased') }}</dt>
            <dd class="text-sm text-gray-900" data-testid="succession-deceased">{{ deceasedLabel }}</dd>
          </div>
          <div>
            <dt class="text-sm font-medium text-gray-500">{{ $t('owner.succession.deathDate') }}</dt>
            <dd class="text-sm text-gray-900">{{ dateOrDash(succession.case.death_date) }}</dd>
          </div>
          <div>
            <dt class="text-sm font-medium text-gray-500">{{ $t('owner.succession.reportedOn') }}</dt>
            <dd class="text-sm text-gray-900">{{ dateOrDash(succession.case.reported_on) }}</dd>
          </div>
          <div>
            <dt class="text-sm font-medium text-gray-500">{{ $t('owner.succession.heirCount') }}</dt>
            <dd class="text-sm text-gray-900">{{ succession.case.heir_count || $t('owner.succession.notRecorded') }}</dd>
          </div>
          <div v-if="succession.case.notes" class="sm:col-span-2">
            <dt class="text-sm font-medium text-gray-500">{{ $t('owner.succession.notes') }}</dt>
            <dd class="text-sm text-gray-900 whitespace-pre-line">{{ succession.case.notes }}</dd>
          </div>
        </dl>
        <div class="mt-4 flex flex-wrap gap-3 text-sm">
          <button type="button" class="text-primary-600 hover:text-primary-500" data-testid="succession-edit" @click="openEdit">
            {{ $t('owner.succession.edit') }}
          </button>
          <button
            v-if="succession.case.status !== 'verified'"
            type="button"
            class="text-primary-600 hover:text-primary-500"
            data-testid="succession-verify"
            @click="act('verify')"
          >{{ $t('owner.succession.verify') }}</button>
          <button
            v-if="succession.case.status !== 'disputed'"
            type="button"
            class="text-primary-600 hover:text-primary-500"
            data-testid="succession-dispute"
            @click="act('dispute')"
          >{{ $t('owner.succession.dispute') }}</button>
          <button
            v-if="succession.case.status !== 'pending'"
            type="button"
            class="text-primary-600 hover:text-primary-500"
            data-testid="succession-reopen"
            @click="act('reopen')"
          >{{ $t('owner.succession.reopen') }}</button>
        </div>
      </template>

      <button
        v-else-if="!succession?.case && !showForm && !loading && !loadFailed"
        type="button"
        class="btn-secondary"
        data-testid="succession-record"
        @click="openEdit"
      >{{ $t('owner.succession.edit') }}</button>

      <form v-if="showForm && !reporting" class="mt-4 space-y-4" data-testid="succession-form" @submit.prevent="save">
        <h4 class="text-sm font-semibold text-gray-900">{{ $t('owner.succession.form.title') }}</h4>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div class="flex gap-4">
            <div class="w-1/4 min-w-[5rem]">
              <label for="succSalutation" class="label">{{ $t('owner.succession.form.salutation') }}</label>
              <SalutationSelect id="succSalutation" v-model="form.salutation" class="input" />
            </div>
            <div class="flex-1">
              <label for="succName" class="label">{{ $t('owner.succession.form.deceasedName') }}</label>
              <input id="succName" v-model="form.name" type="text" class="input" data-testid="succession-name" />
            </div>
          </div>
          <div>
            <label for="succDeath" class="label">{{ $t('owner.succession.form.deathDate') }}</label>
            <input id="succDeath" v-model="form.death_date" type="date" class="input" data-testid="succession-death-date" />
          </div>
          <div>
            <label for="succReported" class="label">{{ $t('owner.succession.form.reportedOn') }}</label>
            <input id="succReported" v-model="form.reported_on" type="date" class="input" data-testid="succession-reported-on" />
          </div>
          <div>
            <label for="succHeirs" class="label">{{ $t('owner.succession.form.heirCount') }}</label>
            <input id="succHeirs" v-model="form.heir_count" type="number" min="0" class="input" data-testid="succession-heirs" />
          </div>
          <div class="md:col-span-2">
            <label for="succNotes" class="label">{{ $t('owner.succession.form.notes') }}</label>
            <textarea id="succNotes" v-model="form.notes" rows="2" class="input" data-testid="succession-notes"></textarea>
          </div>
        </div>
        <p v-if="formError" class="text-sm text-red-600" role="alert">{{ formError }}</p>
        <div class="flex gap-3">
          <button type="submit" class="btn-primary" :disabled="saving" data-testid="succession-save">{{ $t('owner.succession.form.save') }}</button>
          <button type="button" class="btn-secondary" data-testid="succession-cancel" @click="closeForm">{{ $t('owner.succession.form.cancel') }}</button>
        </div>
      </form>
    </div>

    <!-- A person without a case: a discreet way to report a death -->
    <div v-if="canReport && !succession?.case" class="px-1 text-sm" data-testid="succession-report">
      <button
        v-if="!reporting"
        type="button"
        class="text-gray-500 hover:text-gray-700 underline"
        data-testid="succession-report-open"
        @click="openReport"
      >{{ $t('owner.succession.report.action') }}</button>
      <form v-else class="card p-6 space-y-4" data-testid="succession-report-form" @submit.prevent="save">
        <h3 class="text-lg font-medium text-gray-900">{{ $t('owner.succession.report.title') }}</h3>
        <p class="text-sm text-gray-600">{{ $t('owner.succession.report.explain') }}</p>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div class="flex gap-4">
            <div class="w-1/4 min-w-[5rem]">
              <label for="repSalutationD" class="label">{{ $t('owner.succession.form.salutation') }}</label>
              <SalutationSelect id="repSalutationD" v-model="form.salutation" class="input" />
            </div>
            <div class="flex-1">
              <label for="repNameD" class="label">{{ $t('owner.succession.form.deceasedName') }}</label>
              <input id="repNameD" v-model="form.name" type="text" class="input" data-testid="succession-name" />
            </div>
          </div>
          <div>
            <label for="repDeathD" class="label">{{ $t('owner.succession.form.deathDate') }}</label>
            <input id="repDeathD" v-model="form.death_date" type="date" class="input" data-testid="succession-death-date" />
          </div>
          <div class="md:col-span-2">
            <label for="repNotesD" class="label">{{ $t('owner.succession.form.notes') }}</label>
            <textarea id="repNotesD" v-model="form.notes" rows="2" class="input" data-testid="succession-notes"></textarea>
          </div>
        </div>
        <p v-if="formError" class="text-sm text-red-600" role="alert">{{ formError }}</p>
        <div class="flex gap-3">
          <button type="submit" class="btn-primary" :disabled="saving" data-testid="succession-report-save">{{ $t('owner.succession.report.save') }}</button>
          <button type="button" class="btn-secondary" data-testid="succession-cancel" @click="closeForm">{{ $t('owner.succession.form.cancel') }}</button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * The succession of an owner: the estate case (pending, verified, disputed), whether payouts are held
 * while it or the legal representative is unverified, and the entry point: report a death (a person).
 * Joint ownership is a category of its own and shows nothing here.
 */
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import SalutationSelect from '@/components/common/SalutationSelect.vue'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { useToast } from '@/composables/useToast'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { formatCalendarDate } from '@/utils/date'
import { isNaturalPersonCategory, normalizePartyCategory } from '@/utils/partyCategory'
import { withSalutation } from '@/utils/salutation'
import {
  ownerSuccessionApi,
  type OwnerSuccession,
  type SuccessionAction,
  type SuccessionInput,
  type SuccessionStatus,
} from '@/services/ownerSuccessionApi'

const props = defineProps<{
  ownerId: string
  ownerType?: string | null
  /** The owner's own name and title, to prefill "report a death". */
  ownerName?: string
  ownerSalutation?: string
}>()
const emit = defineEmits<{ (e: 'changed'): void }>()

const { t } = useI18n()
const toast = useToast()

const succession = ref<OwnerSuccession | null>(null)
const loading = ref(false)
const loadFailed = ref(false)
const showForm = ref(false)
const reporting = ref(false)
const saving = ref(false)
const formError = ref('')

const form = reactive({ salutation: '', name: '', death_date: '', reported_on: '', heir_count: '', notes: '' })

const category = computed(() => normalizePartyCategory(props.ownerType))
const isSuccessionOwner = computed(() => category.value === 'succession')
const canReport = computed(() => isNaturalPersonCategory(props.ownerType))
const visible = computed(
  () =>
    !!succession.value?.case ||
    !!succession.value?.payout_held ||
    isSuccessionOwner.value ||
    canReport.value,
)

const holdReason = computed(() => {
  const reason = succession.value?.payout_hold_reason
  return reason ? t(`owner.succession.held.${reason}`) : ''
})

const deceasedLabel = computed(() => {
  const c = succession.value?.case
  if (!c?.deceased_name) return t('owner.succession.notRecorded')
  return withSalutation(c.deceased_salutation ?? '', c.deceased_name, t)
})

const dateOrDash = (d?: string | null) => (d ? formatCalendarDate(d) : t('owner.succession.notRecorded'))

function statusClass(s: SuccessionStatus): string {
  if (s === 'verified') return 'bg-green-50 text-green-700'
  if (s === 'disputed') return 'bg-red-50 text-red-700'
  return 'bg-amber-50 text-amber-700'
}

async function load() {
  if (!props.ownerId) return
  loading.value = true
  loadFailed.value = false
  try {
    succession.value = await ownerSuccessionApi.get(props.ownerId)
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

function fillForm() {
  const c = succession.value?.case
  form.salutation = c?.deceased_salutation ?? ''
  form.name = c?.deceased_name ?? ''
  form.death_date = c?.death_date ?? ''
  form.reported_on = c?.reported_on ?? ''
  form.heir_count = c?.heir_count ? String(c.heir_count) : ''
  form.notes = c?.notes ?? ''
  formError.value = ''
}

function openEdit() {
  fillForm()
  reporting.value = false
  showForm.value = true
}

function openReport() {
  fillForm()
  form.salutation = props.ownerSalutation ?? ''
  form.name = props.ownerName ?? ''
  reporting.value = true
  showForm.value = true
}

function closeForm() {
  showForm.value = false
  reporting.value = false
  formError.value = ''
}

function buildBody(): SuccessionInput {
  const body: SuccessionInput = {}
  const c = succession.value?.case
  if (form.salutation || c?.deceased_salutation) body.deceased_salutation = form.salutation
  if (form.name.trim()) body.deceased_name = form.name.trim()
  if (form.death_date) body.death_date = form.death_date
  if (form.reported_on) body.reported_on = form.reported_on
  const heirs = parseInt(form.heir_count, 10)
  if (Number.isFinite(heirs) && heirs > 0) body.heir_count = heirs
  else if (c?.heir_count) body.heir_count = 0
  if (form.notes.trim() || c?.notes) body.notes = form.notes.trim()
  return body
}

async function save() {
  saving.value = true
  formError.value = ''
  const wasReport = reporting.value
  try {
    await ownerSuccessionApi.save(props.ownerId, buildBody())
    toast.success(t(wasReport ? 'owner.succession.report.done' : 'owner.succession.saved'))
    closeForm()
    await load()
    emit('changed')
  } catch (err) {
    formError.value = apiErrorMessage(err, t, 'owner.succession.actionError')
  } finally {
    saving.value = false
  }
}

async function act(action: SuccessionAction) {
  const ok = await confirmDialog({
    message: t(`owner.succession.confirm.${action}`),
    confirmLabel: t(`owner.succession.${action}`),
    tone: action === 'dispute' ? 'danger' : 'default',
  })
  if (!ok) return
  try {
    await ownerSuccessionApi.act(props.ownerId, action)
    toast.success(t('owner.succession.updated'))
    await load()
    emit('changed')
  } catch (err) {
    toast.error(apiErrorMessage(err, t, 'owner.succession.actionError'))
  }
}

function scrollToRepresentatives() {
  document.querySelector('[data-testid="owner-representatives"]')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

defineExpose({ reload: load })
onMounted(load)
watch(() => [props.ownerId, props.ownerType], load)
</script>
