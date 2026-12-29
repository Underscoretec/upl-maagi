<template>
  <div class="card p-6 mt-6" data-testid="lease-parties-card">
    <div class="flex items-start justify-between gap-4 mb-4">
      <div>
        <h3 class="text-lg font-medium text-gray-900">{{ $t('leases.leaseParties.title') }}</h3>
        <p class="text-sm text-gray-500">{{ $t('leases.leaseParties.subtitle') }}</p>
      </div>
      <button
        v-if="canEdit && !showForm"
        type="button"
        class="btn-secondary shrink-0"
        data-testid="lease-party-add"
        @click="openCreate"
      >
        {{ $t('leases.leaseParties.add') }}
      </button>
    </div>

    <p v-if="loading" class="text-sm text-gray-500">{{ $t('common.loading') }}</p>
    <p v-else-if="loadFailed" class="text-sm text-red-600" role="alert">{{ $t('leases.leaseParties.loadError') }}</p>

    <template v-else>
      <p v-if="!parties.length && !showForm" class="text-sm text-gray-500">
        {{ $t('leases.leaseParties.empty') }}
      </p>

      <ul v-if="parties.length" class="divide-y divide-gray-100 border border-gray-100 rounded-md">
        <li
          v-for="party in parties"
          :key="party.id"
          class="p-3 flex flex-col gap-2 md:flex-row md:items-center md:justify-between"
          data-testid="lease-party-row"
          :data-role="party.role"
        >
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-sm font-medium text-gray-900">{{ displayName(party) }}</span>
              <router-link
                v-if="party.renter_id"
                :to="{ name: 'renters-detail', params: { id: party.renter_id }, query: { fromLease: leaseId } }"
                class="text-xs text-primary-600 hover:text-primary-500"
                data-testid="lease-party-renter-link"
              >{{ $t('leases.leaseParties.viewRenter') }}</router-link>
              <span class="inline-flex rounded-full bg-primary-50 px-2 py-0.5 text-xs font-medium text-primary-700">
                {{ $t(`leases.leaseParties.roles.${party.role}`) }}
              </span>
              <span
                v-if="party.has_signed"
                class="inline-flex rounded-full bg-green-50 px-2 py-0.5 text-xs font-medium text-green-700"
                data-testid="lease-party-signed"
              >{{ $t('leases.leaseParties.signed') }}</span>
            </div>
            <div class="text-xs text-gray-500 mt-1 flex flex-wrap gap-x-3">
              <span v-if="party.phone">{{ party.phone }}</span>
              <span v-if="party.email">{{ party.email }}</span>
              <span v-if="party.responsible_share != null">{{ $t('leases.leaseParties.share', { share: party.responsible_share }) }}</span>
            </div>
          </div>
          <div v-if="canEdit" class="flex flex-wrap gap-3 text-sm shrink-0">
            <button type="button" class="text-primary-600 hover:text-primary-500" data-testid="lease-party-edit" @click="openEdit(party)">
              {{ $t('leases.leaseParties.edit') }}
            </button>
            <button type="button" class="text-red-600 hover:text-red-500" data-testid="lease-party-remove" @click="remove(party)">
              {{ $t('leases.leaseParties.remove') }}
            </button>
          </div>
        </li>
      </ul>
    </template>

    <form v-if="showForm" class="mt-4 border-t border-gray-100 pt-4 space-y-4" data-testid="lease-party-form" @submit.prevent="save">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label for="partyRole" class="label">{{ $t('leases.leaseParties.form.role') }}</label>
          <select id="partyRole" v-model="form.role" class="input" data-testid="lease-party-role" @change="onRoleChange">
            <option v-for="r in LEASE_PARTY_ROLES" :key="r" :value="r">{{ $t(`leases.leaseParties.roles.${r}`) }}</option>
          </select>
        </div>
        <div v-if="!editingId || editingIsRenter">
          <span class="label">{{ $t('leases.leaseParties.form.kind') }}</span>
          <div v-if="!editingId" class="flex gap-2" role="radiogroup">
            <button
              type="button"
              role="radio"
              :aria-checked="kind === 'renter'"
              class="flex-1 text-sm font-medium rounded-lg border px-3 py-2"
              :class="kind === 'renter' ? 'border-blue-500 bg-blue-50 text-blue-700' : 'border-gray-300 text-gray-600 hover:bg-gray-50'"
              data-testid="lease-party-kind-renter"
              @click="kind = 'renter'"
            >{{ $t('leases.leaseParties.form.kindRenter') }}</button>
            <button
              type="button"
              role="radio"
              :aria-checked="kind === 'person'"
              :disabled="renterOnly"
              class="flex-1 text-sm font-medium rounded-lg border px-3 py-2 disabled:opacity-50 disabled:cursor-not-allowed"
              :class="kind === 'person' ? 'border-blue-500 bg-blue-50 text-blue-700' : 'border-gray-300 text-gray-600 hover:bg-gray-50'"
              data-testid="lease-party-kind-person"
              @click="kind = 'person'"
            >{{ $t('leases.leaseParties.form.kindPerson') }}</button>
          </div>
          <p v-if="renterOnly" class="mt-1 text-xs text-gray-500" data-testid="lease-party-renter-only">
            {{ $t('leases.leaseParties.form.renterOnlyHint') }}
          </p>
        </div>
      </div>

      <!-- Existing renter picker (new party only) -->
      <div v-if="!editingId && kind === 'renter'">
        <div v-if="selectedRenter" class="flex items-center justify-between p-3 bg-blue-50 border border-blue-200 rounded-lg">
          <div class="min-w-0">
            <p class="font-medium text-gray-900 truncate" data-testid="lease-party-selected-renter">{{ renterLabel(selectedRenter) }}</p>
            <p class="text-sm text-gray-600 truncate">{{ selectedRenter.email }}</p>
          </div>
          <button type="button" class="text-sm text-primary-600 hover:text-primary-500" @click="selectedRenter = null">
            {{ $t('leases.leaseParties.form.changeRenter') }}
          </button>
        </div>
        <div v-else class="relative">
          <input
            v-model="renterSearch"
            type="text"
            class="input"
            :aria-label="$t('leases.leaseParties.form.searchRenter')"
            :placeholder="$t('leases.leaseParties.form.searchRenter')"
            data-testid="lease-party-renter-search"
            @focus="onSearch"
            @input="onSearch"
          />
          <ul
            v-if="showDropdown"
            class="absolute z-10 mt-1 w-full bg-white rounded-md shadow-lg border border-gray-200 max-h-60 overflow-auto py-1"
          >
            <li
              v-for="r in renterResults"
              :key="r.id"
              class="px-4 py-2 hover:bg-gray-100 cursor-pointer"
              data-testid="lease-party-renter-option"
              @click="pickRenter(r)"
            >
              <p class="font-medium text-gray-900">{{ renterLabel(r) }}</p>
              <p class="text-sm text-gray-500">{{ r.email }}</p>
            </li>
            <li v-if="!renterResults.length && !searching" class="px-4 py-2 text-gray-500">
              {{ $t('leases.leaseParties.form.noRenters') }}
            </li>
          </ul>
        </div>
      </div>

      <!-- Named person -->
      <div v-if="showPersonFields" class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div class="flex gap-4">
          <div class="w-1/4 min-w-[5rem]">
            <label for="partySalutation" class="label">{{ $t('leases.leaseParties.form.salutation') }}</label>
            <SalutationSelect id="partySalutation" v-model="form.salutation" class="input" data-testid="lease-party-salutation" />
          </div>
          <div class="flex-1">
            <label for="partyName" class="label">{{ $t('leases.leaseParties.form.fullName') }} *</label>
            <input id="partyName" v-model="form.full_name" type="text" class="input" data-testid="lease-party-full-name" />
          </div>
        </div>
        <div>
          <label for="partyPhone" class="label">{{ $t('leases.leaseParties.form.phone') }}</label>
          <PhoneInput id="partyPhone" v-model="form.phone" />
        </div>
        <div>
          <label for="partyEmail" class="label">{{ $t('leases.leaseParties.form.email') }}</label>
          <input id="partyEmail" v-model="form.email" type="email" class="input" data-testid="lease-party-email" />
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label for="partyShare" class="label">{{ $t('leases.leaseParties.form.share') }}</label>
          <input id="partyShare" v-model="form.share" type="number" min="0" max="100" step="any" class="input" data-testid="lease-party-share" />
        </div>
        <div>
          <label for="partyNotes" class="label">{{ $t('leases.leaseParties.form.notes') }}</label>
          <input id="partyNotes" v-model="form.notes" type="text" class="input" data-testid="lease-party-notes" />
        </div>
      </div>

      <p v-if="formError" class="text-sm text-red-600" role="alert" data-testid="lease-party-error">{{ formError }}</p>
      <div class="flex gap-3">
        <button type="submit" class="btn-primary" :disabled="saving" data-testid="lease-party-save">
          {{ $t('leases.leaseParties.form.save') }}
        </button>
        <button type="button" class="btn-secondary" data-testid="lease-party-cancel" @click="closeForm">
          {{ $t('leases.leaseParties.form.cancel') }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
/**
 * The parties of a lease: renters (primary, co-renter) and other people attached to it (occupants,
 * guarantors, authorized agents, signatories, payers). Primary and co-renters must be existing
 * renters; every other role can be a renter or a named person. Emits `changed` after a mutation.
 */
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import SalutationSelect from '@/components/common/SalutationSelect.vue'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import { promptDialog } from '@/composables/useConfirmDialog'
import { useToast } from '@/composables/useToast'
import { apiClient } from '@/services/apiClient'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { titledPartyName } from '@/utils/partyName'
import { withSalutation } from '@/utils/salutation'
import {
  leasePartiesApi,
  isRenterOnlyRole,
  LEASE_PARTY_ROLES,
  type LeaseParty,
  type LeasePartyRole,
} from '@/services/leasePartiesApi'

const props = withDefaults(defineProps<{ leaseId: string; canEdit?: boolean }>(), { canEdit: true })
const emit = defineEmits<{ (e: 'changed'): void }>()

const { t } = useI18n()
const toast = useToast()

const parties = ref<LeaseParty[]>([])
const loading = ref(false)
const loadFailed = ref(false)
const showForm = ref(false)
const saving = ref(false)
const formError = ref('')
const editingId = ref<string | null>(null)
const editingIsRenter = ref(false)
const kind = ref<'renter' | 'person'>('person')

const form = reactive({
  role: 'occupant' as LeasePartyRole,
  salutation: '',
  full_name: '',
  phone: '',
  email: '',
  share: '' as string | number,
  notes: '',
})

const renterOnly = computed(() => isRenterOnlyRole(form.role))
const showPersonFields = computed(() => (editingId.value ? !editingIsRenter.value : kind.value === 'person'))

// Renter search
const selectedRenter = ref<any | null>(null)
const renterSearch = ref('')
const renterResults = ref<any[]>([])
const showDropdown = ref(false)
const searching = ref(false)
let searchTimer: ReturnType<typeof setTimeout> | null = null

function renterLabel(r: any): string {
  return titledPartyName(r, t) || r.full_name || ''
}

async function runSearch() {
  searching.value = true
  try {
    const q = renterSearch.value.trim()
    const params = new URLSearchParams({ page_size: '20' })
    if (q) params.set('search', q)
    const res = await apiClient.get(`/renters?${params.toString()}`)
    const data = res.data?.data ?? {}
    renterResults.value = data.renter_profiles ?? data.renters ?? []
  } catch {
    renterResults.value = []
  } finally {
    searching.value = false
  }
}

function onSearch() {
  showDropdown.value = true
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => { void runSearch() }, 300)
}

function pickRenter(r: any) {
  selectedRenter.value = r
  showDropdown.value = false
}

function onRoleChange() {
  if (renterOnly.value) kind.value = 'renter'
}

function displayName(p: LeaseParty): string {
  if (p.renter_id) return withSalutation(p.renter_salutation, p.renter_name ?? '', t)
  return withSalutation(p.salutation, p.full_name ?? '', t)
}

async function load() {
  if (!props.leaseId) return
  loading.value = true
  loadFailed.value = false
  try {
    parties.value = (await leasePartiesApi.list(props.leaseId)) ?? []
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.role = 'occupant'
  form.salutation = ''
  form.full_name = ''
  form.phone = ''
  form.email = ''
  form.share = ''
  form.notes = ''
  formError.value = ''
  selectedRenter.value = null
  renterSearch.value = ''
  renterResults.value = []
  showDropdown.value = false
  kind.value = 'person'
}

function openCreate() {
  editingId.value = null
  editingIsRenter.value = false
  resetForm()
  showForm.value = true
}

function openEdit(p: LeaseParty) {
  resetForm()
  editingId.value = p.id
  editingIsRenter.value = !!p.renter_id
  form.role = p.role
  form.salutation = p.salutation ?? ''
  form.full_name = p.full_name ?? ''
  form.phone = p.phone ?? ''
  form.email = p.email ?? ''
  form.share = p.responsible_share ?? ''
  form.notes = p.notes ?? ''
  showForm.value = true
}

function closeForm() {
  showForm.value = false
  editingId.value = null
  formError.value = ''
}

async function afterChange() {
  await load()
  emit('changed')
}

function errorText(err: any): string {
  const status = err?.status ?? err?.response?.status
  if (status === 409) return t('leases.leaseParties.alreadyParty')
  return apiErrorMessage(err, t, 'leases.leaseParties.saveError')
}

function shareValue(): number | undefined {
  if (form.share === '' || form.share == null) return undefined
  const n = Number(form.share)
  return Number.isFinite(n) ? n : undefined
}

async function save() {
  formError.value = ''
  const isPerson = showPersonFields.value
  if (!editingId.value) {
    if (!isPerson && !selectedRenter.value) { formError.value = t('leases.leaseParties.renterRequired'); return }
    if (isPerson && !form.full_name.trim()) { formError.value = t('leases.leaseParties.nameRequired'); return }
  } else if (isPerson && !form.full_name.trim()) {
    formError.value = t('leases.leaseParties.nameRequired')
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await leasePartiesApi.update(props.leaseId, editingId.value, {
        role: form.role,
        responsible_share: shareValue(),
        notes: form.notes,
        ...(isPerson
          ? { salutation: form.salutation, full_name: form.full_name.trim(), phone: form.phone, email: form.email.trim() }
          : {}),
      })
      toast.success(t('leases.leaseParties.updated'))
    } else {
      await leasePartiesApi.create(props.leaseId, {
        role: form.role,
        responsible_share: shareValue(),
        notes: form.notes.trim() || undefined,
        ...(isPerson
          ? {
              salutation: form.salutation || undefined,
              full_name: form.full_name.trim(),
              phone: form.phone || undefined,
              email: form.email.trim() || undefined,
            }
          : { renter_id: selectedRenter.value.id }),
      })
      toast.success(t('leases.leaseParties.saved'))
    }
    closeForm()
    await afterChange()
  } catch (err) {
    formError.value = errorText(err)
  } finally {
    saving.value = false
  }
}

async function remove(p: LeaseParty) {
  const reason = await promptDialog({
    message: t('leases.leaseParties.confirmRemove', { name: displayName(p) }),
    inputLabel: t('leases.leaseParties.removeReason'),
    required: false,
    tone: 'danger',
    confirmLabel: t('leases.leaseParties.remove'),
  })
  if (reason === null) return
  try {
    await leasePartiesApi.remove(props.leaseId, p.id, reason || undefined)
    toast.success(t('leases.leaseParties.removed'))
    await afterChange()
  } catch (err) {
    toast.error(errorText(err))
  }
}

onMounted(load)
watch(() => props.leaseId, load)
</script>
