<template>
  <div v-if="rule || lease.rentWithholding" class="mt-6" data-testid="lease-rent-withholding">
    <h3 class="mb-4 text-lg font-medium text-gray-900">{{ t('leases.withholding.detailTitle') }}</h3>
    <div class="rounded-lg border bg-white p-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <p class="text-sm text-gray-900" data-testid="withholding-status">{{ statusText }}</p>
          <p v-if="rateHint" class="mt-1 text-xs text-gray-500">{{ rateHint }}</p>
        </div>
        <div v-if="!editing && canEdit" class="flex gap-2">
          <button type="button" class="btn-outline text-sm" data-testid="withholding-edit" @click="startEdit">
            {{ t('leases.withholding.edit') }}
          </button>
          <button
            v-if="lease.rentWithholding"
            type="button"
            class="btn-outline border-red-200 text-sm text-red-600 hover:bg-red-50"
            data-testid="withholding-stop"
            :disabled="saving"
            @click="save(null)"
          >
            {{ t('leases.withholding.stop') }}
          </button>
        </div>
      </div>
      <form v-if="editing" class="mt-4 flex flex-wrap items-end gap-3" @submit.prevent="save({ from })">
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-700" for="withholding-from-detail">
            {{ t('leases.withholding.from') }}
          </label>
          <input
            id="withholding-from-detail"
            v-model="from"
            type="date"
            required
            class="rounded-md border-gray-300 text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500"
            data-testid="withholding-from-detail"
          />
        </div>
        <button type="submit" class="btn-primary text-sm" :disabled="!from || saving || needsTaxNumber" data-testid="withholding-save">
          {{ t('leases.withholding.save') }}
        </button>
        <button type="button" class="btn-outline text-sm" @click="editing = false">{{ t('common.cancel') }}</button>
      </form>
      <div v-if="(lease.rentWithholding || editing) && lease.renterId" class="mt-3 border-t border-gray-100 pt-3">
        <p v-if="editing && needsTaxNumber" class="mb-2 text-xs text-amber-700" data-testid="withholding-needs-tax-number">
          {{ t('leases.withholding.needsTaxNumber') }}
        </p>
        <RenterTaxNumberPrompt
          :renter-id="lease.renterId"
          input-id="lease-withholding-tax-number"
          @known="renterHasTaxNumber = $event"
        />
      </div>
      <p v-if="errorMessage" class="mt-2 text-sm text-red-600" role="alert" data-testid="withholding-error">
        {{ errorMessage }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { leaseApi } from '@/services/leaseApi'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { formatCalendarDate } from '@/utils/date'
import { useToast } from '@/composables/useToast'
import type { Lease, RentWithholding, RentWithholdingRule } from '@/types/lease'
import RenterTaxNumberPrompt from './RenterTaxNumberPrompt.vue'
import { withholdingRateHint } from '../composables/rentWithholding'

const props = defineProps<{ lease: Lease }>()
const emit = defineEmits<{ (e: 'saved'): void }>()
const { t, locale } = useI18n()
const toast = useToast()

const rule = ref<RentWithholdingRule | null>(null)
const editing = ref(false)
const saving = ref(false)
const from = ref('')
const errorMessage = ref('')
const renterHasTaxNumber = ref(true)

// The country may require the renter's tax number before it withholds.
const needsTaxNumber = computed(() => !!rule.value?.requires_renter_tax_number && !renterHasTaxNumber.value)

const canEdit = computed(() => !!rule.value && !['terminated', 'expired', 'cancelled'].includes(props.lease.status))
const rateHint = computed(() => withholdingRateHint(rule.value, locale.value, t))
const statusText = computed(() => {
  const w = props.lease.rentWithholding
  if (!w) return t('leases.withholding.detailNone')
  if (w.to) return t('leases.withholding.detailUntil', { from: formatCalendarDate(w.from), to: formatCalendarDate(w.to) })
  return t('leases.withholding.detailSince', { date: formatCalendarDate(w.from) })
})

watch(
  () => props.lease.startDate,
  async (start) => {
    try {
      const today = new Date().toISOString().slice(0, 10)
      rule.value = await leaseApi.getRentWithholdingRule(start && start > today ? start.slice(0, 10) : today)
    } catch {
      rule.value = null
    }
  },
  { immediate: true },
)

function startEdit() {
  errorMessage.value = ''
  from.value = props.lease.rentWithholding?.from || props.lease.startDate?.slice(0, 10) || ''
  editing.value = true
}

async function save(value: RentWithholding | null) {
  saving.value = true
  errorMessage.value = ''
  try {
    await leaseApi.setRentWithholding(props.lease.id, value)
    editing.value = false
    toast.success(t('leases.withholding.saved'))
    emit('saved')
  } catch (err) {
    errorMessage.value = apiErrorMessage(err, t, 'leases.withholding.notAllowed')
  } finally {
    saving.value = false
  }
}
</script>
