<template>
  <DsCard data-testid="owner-representatives" :title="$t('owner.representatives.title')" :subtitle="$t('owner.representatives.subtitle')">
    <template v-if="!showForm" #actions>
      <DsButton variant="secondary" size="sm" data-testid="representative-add" @click="openCreate">
        {{ $t('owner.representatives.add') }}
      </DsButton>
    </template>

    <p v-if="loading" class="text-sm text-gray-500">{{ $t('common.loading') }}</p>
    <p v-else-if="loadFailed" class="text-sm text-red-600" role="alert">{{ $t('owner.representatives.loadError') }}</p>

    <template v-else>
      <p v-if="!representatives.length && !showForm" class="text-sm text-gray-500">
        {{ $t('owner.representatives.empty') }}
      </p>

      <div v-for="group in groups" :key="group.role" class="mb-4 last:mb-0">
        <h4 class="text-xs font-semibold uppercase tracking-wide text-gray-500 mb-2">
          {{ $t(`owner.representatives.roles.${group.role}`) }}
        </h4>
        <ul class="divide-y divide-gray-100 border border-gray-100 rounded-md">
          <li
            v-for="rep in group.items"
            :key="rep.id"
            class="p-3 flex flex-col gap-2 md:flex-row md:items-center md:justify-between"
            data-testid="representative-row"
            :data-role="rep.role"
          >
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-medium text-gray-900">{{ displayName(rep) }}</span>
                <span
                  v-if="rep.is_primary"
                  class="inline-flex rounded-full bg-primary-50 px-2 py-0.5 text-xs font-medium text-primary-700"
                  data-testid="representative-primary-badge"
                >{{ $t('owner.representatives.primary') }}</span>
                <span
                  class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium"
                  :class="statusClass(rep.verification_status)"
                >{{ $t(`owner.representatives.status.${rep.verification_status}`) }}</span>
              </div>
              <div class="text-xs text-gray-500 mt-1 flex flex-wrap gap-x-3">
                <span v-if="capacityLabelFor(rep.capacity)" data-testid="representative-capacity-label">{{ capacityLabelFor(rep.capacity) }}</span>
                <span v-if="rep.phone">{{ rep.phone }}</span>
                <span v-if="rep.email">{{ rep.email }}</span>
                <span v-if="rep.effective_from">{{ $t('owner.representatives.since', { date: formatCalendarDate(rep.effective_from) }) }}</span>
                <span v-if="rep.effective_to">{{ $t('owner.representatives.until', { date: formatCalendarDate(rep.effective_to) }) }}</span>
              </div>
            </div>
            <div class="flex flex-wrap gap-3 text-sm shrink-0">
              <button type="button" class="text-primary-600 hover:text-primary-500" data-testid="representative-edit" @click="openEdit(rep)">
                {{ $t('owner.representatives.edit') }}
              </button>
              <button
                v-if="!rep.is_primary"
                type="button"
                class="text-primary-600 hover:text-primary-500"
                data-testid="representative-make-primary"
                @click="makePrimary(rep)"
              >{{ $t('owner.representatives.makePrimary') }}</button>
              <button
                v-if="rep.verification_status !== 'verified'"
                type="button"
                class="text-primary-600 hover:text-primary-500"
                data-testid="representative-verify"
                @click="act(rep, 'verify')"
              >{{ $t('owner.representatives.verify') }}</button>
              <button
                v-if="rep.verification_status !== 'rejected'"
                type="button"
                class="text-primary-600 hover:text-primary-500"
                data-testid="representative-reject"
                @click="act(rep, 'reject')"
              >{{ $t('owner.representatives.reject') }}</button>
              <button type="button" class="text-red-600 hover:text-red-500" data-testid="representative-remove" @click="remove(rep)">
                {{ $t('owner.representatives.remove') }}
              </button>
            </div>
          </li>
        </ul>
      </div>
    </template>

    <form v-if="showForm" class="mt-4 border-t border-gray-100 pt-4 space-y-4" data-testid="representative-form" @submit.prevent="save">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label for="repRole" class="label">{{ $t('owner.representatives.form.role') }}</label>
          <SelectMenu id="repRole" v-model="form.role" :options="roleOptions" data-testid="representative-role" />
        </div>
        <div v-if="capacityAvailable">
          <label for="repCapacity" class="label">{{ $t('representative_capacity.label') }}</label>
          <SelectMenu
            id="repCapacity"
            v-model="form.capacity"
            :options="capacityOptions"
            data-testid="representative-capacity"
          />
        </div>
        <div class="flex gap-4">
          <div class="w-1/4 min-w-[5rem]">
            <label for="repSalutation" class="label">{{ $t('owner.representatives.form.salutation') }}</label>
            <SalutationSelect id="repSalutation" v-model="form.salutation" class="input" data-testid="representative-salutation" />
          </div>
          <div class="flex-1">
            <label for="repName" class="label">{{ $t('owner.representatives.form.fullName') }} *</label>
            <input id="repName" v-model="form.full_name" type="text" class="input" required data-testid="representative-name" />
          </div>
        </div>
        <div>
          <label for="repPhone" class="label">{{ $t('owner.representatives.form.phone') }}</label>
          <PhoneInput id="repPhone" v-model="form.phone" />
        </div>
        <div>
          <label for="repEmail" class="label">{{ $t('owner.representatives.form.email') }}</label>
          <input id="repEmail" v-model="form.email" type="email" class="input" data-testid="representative-email" />
        </div>
        <div>
          <label for="repFrom" class="label">{{ $t('owner.representatives.form.from') }}</label>
          <input id="repFrom" v-model="form.effective_from" type="date" class="input" data-testid="representative-from" />
        </div>
        <div>
          <label for="repTo" class="label">{{ $t('owner.representatives.form.to') }}</label>
          <input id="repTo" v-model="form.effective_to" type="date" class="input" data-testid="representative-to" />
        </div>
      </div>
      <label class="inline-flex items-center gap-2 text-sm text-gray-700">
        <input v-model="form.is_primary" type="checkbox" class="rounded border-gray-300" data-testid="representative-primary" />
        {{ $t('owner.representatives.form.primary') }}
      </label>
      <p v-if="formError" class="text-sm text-red-600" role="alert">{{ formError }}</p>
      <div class="flex gap-3">
        <button type="submit" class="btn-primary" :disabled="saving || !form.full_name.trim()" data-testid="representative-save">
          {{ $t('owner.representatives.form.save') }}
        </button>
        <button type="button" class="btn-secondary" data-testid="representative-cancel" @click="closeForm">
          {{ $t('owner.representatives.form.cancel') }}
        </button>
      </div>
    </form>
  </DsCard>
</template>

<script setup lang="ts">
/**
 * The people who act for an owner: legal representative, authorized signatory, main contact, payee.
 * A natural person has no legal representative. The owner's manager name mirrors the primary legal
 * representative, so the parent re-fetches the owner on `changed`.
 */
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsButton, DsCard } from '@/shared/components/ds'
import SalutationSelect from '@/components/common/SalutationSelect.vue'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import { useRepresentativeCapacities } from '@/composables/useRepresentativeCapacities'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { useToast } from '@/composables/useToast'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { formatCalendarDate } from '@/utils/date'
import { isNaturalPersonCategory } from '@/utils/partyCategory'
import { withSalutation } from '@/utils/salutation'
import {
  ownerRepresentativesApi,
  REPRESENTATIVE_ROLES,
  type OwnerRepresentative,
  type RepresentativeRole,
  type VerificationStatus,
} from '@/services/ownerRepresentativesApi'

const props = defineProps<{ ownerId: string; ownerType?: string | null }>()
const emit = defineEmits<{ (e: 'changed'): void }>()

const { t } = useI18n()
const { options: capacityOptions, available: capacityAvailable, labelFor: capacityLabelFor } = useRepresentativeCapacities()
const toast = useToast()

const representatives = ref<OwnerRepresentative[]>([])
const loading = ref(false)
const loadFailed = ref(false)
const showForm = ref(false)
const saving = ref(false)
const formError = ref('')
const editingId = ref<string | null>(null)

const form = reactive({
  role: 'contact' as RepresentativeRole,
  salutation: '',
  capacity: '',
  full_name: '',
  phone: '',
  email: '',
  is_primary: false,
  effective_from: '',
  effective_to: '',
})

const availableRoles = computed<RepresentativeRole[]>(() =>
  REPRESENTATIVE_ROLES.filter(
    (r) => !(r === 'legal_representative' && isNaturalPersonCategory(props.ownerType ?? '')),
  ),
)

const roleOptions = computed(() => availableRoles.value.map((r) => ({ value: r, label: t(`owner.representatives.roles.${r}`) })))

const groups = computed(() =>
  REPRESENTATIVE_ROLES.map((role) => ({
    role,
    items: representatives.value.filter((r) => r.role === role),
  })).filter((g) => g.items.length > 0),
)

function displayName(rep: OwnerRepresentative): string {
  return withSalutation(rep.salutation, rep.full_name, t)
}

function statusClass(s: VerificationStatus): string {
  if (s === 'verified') return 'bg-green-50 text-green-700'
  if (s === 'rejected') return 'bg-red-50 text-red-700'
  return 'bg-gray-100 text-gray-600'
}

async function load() {
  if (!props.ownerId) return
  loading.value = true
  loadFailed.value = false
  try {
    representatives.value = (await ownerRepresentativesApi.list(props.ownerId)) ?? []
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.role = availableRoles.value.includes('legal_representative') ? 'legal_representative' : 'contact'
  form.salutation = ''
  form.capacity = ''
  form.full_name = ''
  form.phone = ''
  form.email = ''
  form.is_primary = false
  form.effective_from = ''
  form.effective_to = ''
  formError.value = ''
}

function openCreate() {
  editingId.value = null
  resetForm()
  showForm.value = true
}

function openEdit(rep: OwnerRepresentative) {
  editingId.value = rep.id
  form.role = rep.role
  form.salutation = rep.salutation ?? ''
  form.capacity = rep.capacity ?? ''
  form.full_name = rep.full_name
  form.phone = rep.phone ?? ''
  form.email = rep.email ?? ''
  form.is_primary = rep.is_primary
  form.effective_from = rep.effective_from ?? ''
  form.effective_to = rep.effective_to ?? ''
  formError.value = ''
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

async function save() {
  if (!form.full_name.trim()) return
  saving.value = true
  formError.value = ''
  try {
    if (editingId.value) {
      await ownerRepresentativesApi.update(props.ownerId, editingId.value, {
        role: form.role,
        salutation: form.salutation,
        capacity: capacityAvailable.value ? form.capacity : undefined,
        full_name: form.full_name.trim(),
        phone: form.phone,
        email: form.email.trim(),
        is_primary: form.is_primary,
        effective_from: form.effective_from,
        effective_to: form.effective_to,
      })
      toast.success(t('owner.representatives.updated'))
    } else {
      await ownerRepresentativesApi.create(props.ownerId, {
        role: form.role,
        salutation: form.salutation || undefined,
        capacity: form.capacity || undefined,
        full_name: form.full_name.trim(),
        phone: form.phone || undefined,
        email: form.email.trim() || undefined,
        is_primary: form.is_primary,
        effective_from: form.effective_from || undefined,
        effective_to: form.effective_to || undefined,
      })
      toast.success(t('owner.representatives.saved'))
    }
    closeForm()
    await afterChange()
  } catch (err) {
    formError.value = apiErrorMessage(err, t, 'owner.representatives.saveError')
  } finally {
    saving.value = false
  }
}

async function run(action: () => Promise<unknown>, successKey: string) {
  try {
    await action()
    toast.success(t(successKey))
    await afterChange()
  } catch (err) {
    toast.error(apiErrorMessage(err, t, 'owner.representatives.saveError'))
  }
}

function makePrimary(rep: OwnerRepresentative) {
  return run(() => ownerRepresentativesApi.update(props.ownerId, rep.id, { is_primary: true }), 'owner.representatives.updated')
}

function act(rep: OwnerRepresentative, action: 'verify' | 'reject') {
  const call = action === 'verify' ? ownerRepresentativesApi.verify : ownerRepresentativesApi.reject
  return run(() => call(props.ownerId, rep.id), 'owner.representatives.updated')
}

async function remove(rep: OwnerRepresentative) {
  const ok = await confirmDialog({
    message: t('owner.representatives.confirmRemove', { name: displayName(rep) }),
    tone: 'danger',
    confirmLabel: t('owner.representatives.remove'),
  })
  if (!ok) return
  await run(() => ownerRepresentativesApi.remove(props.ownerId, rep.id), 'owner.representatives.removed')
}

onMounted(load)
watch(() => props.ownerId, load)
</script>
