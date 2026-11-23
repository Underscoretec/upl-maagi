<template>
  <div data-testid="fee-catalog-editor" class="bg-white border border-gray-200 rounded-2xl shadow-sm">
    <div class="px-4 py-5 sm:p-6">
      <div class="mb-4 flex items-start justify-between gap-3">
        <div>
          <h3 class="text-lg font-medium text-gray-900">{{ t('leaseDefaults.feeCatalog.title') }}</h3>
          <p class="mt-1 text-sm text-gray-500 max-w-2xl">{{ t('leaseDefaults.feeCatalog.subtitle') }}</p>
        </div>
        <button
          v-if="!editingNew"
          type="button"
          data-testid="fee-add-button"
          class="inline-flex items-center px-3 py-1.5 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
          @click="startNew"
        >
          + {{ t('leaseDefaults.feeCatalog.addButton') }}
        </button>
      </div>

      <!-- Empty state = inheriting the country-pack defaults (no agency override) -->
      <div v-if="fees.length === 0 && !editingNew" data-testid="fee-empty" class="rounded-lg bg-blue-50 border border-blue-100 px-4 py-4 text-sm text-blue-700" data-inheriting>
        <span data-testid="fee-catalog-inheriting">{{ t('leaseDefaults.feeCatalog.inheriting') }}</span>
      </div>

      <!-- Fee list -->
      <ul v-else class="divide-y divide-gray-200 -my-2">
        <li
          v-for="(fee, idx) in fees"
          :key="fee.code + idx"
          :data-testid="`fee-row-${fee.code}`"
          class="py-3 flex items-start justify-between gap-3"
        >
          <template v-if="editingIndex === idx">
            <FeeRowForm
              :model-value="editingDraft"
              @save="saveExisting(idx, $event)"
              @cancel="cancelEdit"
            />
          </template>
          <template v-else>
            <div class="flex-1 min-w-0">
              <p class="text-sm font-medium text-gray-900">
                <code class="font-mono text-xs bg-gray-100 px-1.5 py-0.5 rounded">{{ fee.code }}</code>
                <span class="ml-2 text-gray-700">{{ feeLabel(fee) }}</span>
              </p>
              <p class="mt-1 text-xs text-gray-500">
                {{ fee.defaultAmount }} {{ fee.currency }} ·
                {{ t(`leaseDefaults.feeCatalog.kind.${fee.defaultKind}`) }}
              </p>
            </div>
            <div class="flex items-center gap-1 shrink-0">
              <button
                type="button"
                :data-testid="`fee-edit-${fee.code}`"
                class="text-xs text-primary-600 hover:text-primary-800 px-2 py-1"
                @click="startEdit(idx)"
              >
                {{ t('leaseDefaults.feeCatalog.feeForm.save').toLowerCase() === 'enregistrer' ? 'Modifier' : 'Edit' }}
              </button>
              <button
                type="button"
                :data-testid="`fee-delete-${fee.code}`"
                class="text-xs text-red-600 hover:text-red-800 px-2 py-1"
                @click="deleteRow(idx)"
              >
                {{ t('leaseDefaults.feeCatalog.feeForm.delete') }}
              </button>
            </div>
          </template>
        </li>

        <!-- New row form -->
        <li v-if="editingNew" data-testid="fee-row-new" class="py-3">
          <FeeRowForm
            :model-value="newDraft"
            @save="saveNew"
            @cancel="cancelNew"
          />
        </li>
      </ul>

      <!-- Error -->
      <div v-if="errorMessage" data-testid="fee-catalog-error" class="mt-4 rounded-md bg-red-50 p-3 text-sm text-red-700">
        {{ errorMessage }}
      </div>

      <!-- Footer: reset-to-country-defaults (left) + save (right) -->
      <div class="flex items-center justify-between gap-3 pt-4 mt-4 border-t">
        <div>
          <!-- Inline confirm -->
          <div v-if="confirmingReset" class="flex items-center gap-2">
            <span class="text-sm text-gray-600">{{ t('leaseDefaults.feeCatalog.resetConfirm') }}</span>
            <button type="button" :disabled="resetting" data-testid="fee-catalog-reset-confirm"
              class="inline-flex items-center rounded-md border border-transparent bg-red-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-red-700 disabled:opacity-50"
              @click="confirmReset">
              {{ resetting ? t('leaseDefaults.feeCatalog.saving') : t('leaseDefaults.feeCatalog.resetConfirmYes') }}
            </button>
            <button type="button" :disabled="resetting" class="rounded-md border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
              @click="confirmingReset = false">
              {{ t('leaseDefaults.feeCatalog.resetCancel') }}
            </button>
          </div>
          <!-- Reset trigger (only when this agency has its own override to clear) -->
          <button v-else-if="fees.length > 0" type="button" :disabled="saving || editingIndex !== null || editingNew"
            data-testid="fee-catalog-reset"
            class="inline-flex items-center gap-2 rounded-md border border-gray-300 px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
            @click="confirmingReset = true">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path d="M3 12a9 9 0 1 0 2.6-6.4M3 4v4h4" /></svg>
            {{ t('leaseDefaults.feeCatalog.resetButton') }}
          </button>
        </div>
        <button
          type="button"
          :disabled="saving || editingIndex !== null || editingNew"
          data-testid="fee-catalog-save"
          class="inline-flex justify-center rounded-md border border-transparent bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
          @click="handleSave"
        >
          {{ saving ? t('leaseDefaults.feeCatalog.saving') : t('leaseDefaults.feeCatalog.saveButton') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestChangeReason } from '@/composables/useChangeReason'
import {
  leaseDefaultsApi,
  LeaseDefaultsApiError,
  type CatalogFee,
} from '@/services/leaseDefaultsApi'
import FeeRowForm from './FeeRowForm.vue'

const props = defineProps<{
  initial: CatalogFee[]
}>()

const emit = defineEmits<{
  (e: 'saved', fees: CatalogFee[]): void
}>()

const { t, locale } = useI18n()

const fees = ref<CatalogFee[]>([])
const editingIndex = ref<number | null>(null)
const editingDraft = ref<CatalogFee>(blankFee())
const editingNew = ref(false)
const newDraft = ref<CatalogFee>(blankFee())
const saving = ref(false)
const errorMessage = ref('')
const confirmingReset = ref(false)
const resetting = ref(false)

watch(
  () => props.initial,
  (incoming) => {
    fees.value = (incoming ?? []).map(f => ({ ...f, translations: { ...f.translations } }))
  },
  { immediate: true, deep: true }
)

function blankFee(): CatalogFee {
  return {
    code: '',
    translations: { en: '', fr: '' },
    defaultAmount: '0',
    currency: 'XOF',
    defaultKind: 'fixed',
  }
}

function feeLabel(fee: CatalogFee): string {
  return fee.translations?.[locale.value] || fee.translations?.fr || fee.translations?.en || fee.code
}

function startNew() {
  newDraft.value = blankFee()
  editingNew.value = true
}

function cancelNew() {
  editingNew.value = false
}

function saveNew(fee: CatalogFee) {
  fees.value = [...fees.value, fee]
  editingNew.value = false
}

function startEdit(idx: number) {
  editingIndex.value = idx
  editingDraft.value = { ...fees.value[idx], translations: { ...fees.value[idx].translations } }
}

function cancelEdit() {
  editingIndex.value = null
}

function saveExisting(idx: number, fee: CatalogFee) {
  fees.value = fees.value.map((f, i) => (i === idx ? fee : f))
  editingIndex.value = null
}

function deleteRow(idx: number) {
  fees.value = fees.value.filter((_, i) => i !== idx)
}

// Reset = clear this agency's L2 fee-catalog override (PUT empty) so it inherits the country pack (L1).
// The tenant write path can't express L1's richer kinds (percent_of_base / fixed_per_unit / operator_input),
// so inheriting is the only way back to the correct regulatory rules.
async function confirmReset() {
  const reason = await requestChangeReason({
    kind: 'reset',
    summary: t('changeReason.summary.feeCatalogReset'),
  })
  if (!reason) return
  resetting.value = true
  errorMessage.value = ''
  try {
    const updated = await leaseDefaultsApi.replaceFeeCatalog([], reason)
    fees.value = []
    confirmingReset.value = false
    emit('saved', updated.feeCatalog ?? [])
  } catch (err) {
    if (err instanceof LeaseDefaultsApiError) {
      const key = `leaseDefaults.errors.${err.code}`
      const localised = t(key)
      errorMessage.value = localised === key ? err.message : localised
    } else {
      errorMessage.value = t('leaseDefaults.save.error')
    }
  } finally {
    resetting.value = false
  }
}

async function handleSave() {
  const reason = await requestChangeReason({
    kind: 'save',
    summary: t('changeReason.summary.feeCatalog'),
  })
  if (!reason) return
  saving.value = true
  errorMessage.value = ''
  try {
    const updated = await leaseDefaultsApi.replaceFeeCatalog(fees.value, reason)
    emit('saved', updated.feeCatalog ?? fees.value)
  } catch (err) {
    if (err instanceof LeaseDefaultsApiError) {
      const key = `leaseDefaults.errors.${err.code}`
      const localised = t(key)
      errorMessage.value = localised === key ? err.message : localised
    } else {
      errorMessage.value = t('leaseDefaults.save.error')
    }
  } finally {
    saving.value = false
  }
}
</script>
