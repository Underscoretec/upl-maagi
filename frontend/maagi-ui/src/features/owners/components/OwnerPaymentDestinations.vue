<template>
  <div class="space-y-4">
    <!-- Header -->
    <div class="flex items-center justify-between">
      <h3 class="text-base font-medium text-gray-900">
        {{ t('disbursement.destinations.title') }}
      </h3>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 px-3 py-1.5 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        @click="showAddForm = !showAddForm"
        data-testid="add-destination-btn"
      >
        <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
        {{ t('disbursement.destinations.add') }}
      </button>
    </div>

    <!-- Loading -->
    <div v-if="destinationStore.loading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600" />
    </div>

    <!-- Error -->
    <div v-else-if="destinationStore.error" class="rounded-md bg-red-50 p-3 border border-red-200 text-sm text-red-700">
      {{ destinationStore.error }}
    </div>

    <!-- Empty state -->
    <div
      v-else-if="destinations.length === 0 && !showAddForm"
      class="text-center py-10 bg-gray-50 rounded-lg border-2 border-dashed border-gray-200"
      data-testid="empty-state"
    >
      <svg class="mx-auto h-10 w-10 text-gray-300" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z" />
      </svg>
      <p class="mt-3 text-sm text-gray-500">{{ t('disbursement.destinations.noDestinations') }}</p>
      <button
        type="button"
        class="mt-3 text-sm text-blue-600 hover:text-blue-700 font-medium"
        @click="showAddForm = true"
      >
        {{ t('disbursement.destinations.add') }}
      </button>
    </div>

    <!-- Destination list -->
    <div v-else-if="destinations.length > 0" class="space-y-2" data-testid="destinations-list">
      <div
        v-for="dest in destinations"
        :key="dest.id"
        class="flex items-center gap-3 p-3 rounded-lg border border-gray-200 hover:border-gray-300 bg-white"
        :data-testid="`destination-row-${dest.id}`"
      >
        <!-- Kind icon -->
        <div class="flex-shrink-0 w-8 h-8 rounded-full bg-blue-100 flex items-center justify-center">
          <span class="text-sm">{{ kindIcon(dest.destinationKind) }}</span>
        </div>

        <!-- Info -->
        <div class="flex-1 min-w-0">
          <div class="flex items-center gap-2 flex-wrap">
            <span class="text-sm font-medium text-gray-900 truncate">{{ dest.displayLabel }}</span>
            <span
              v-if="dest.isPrimary"
              class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-yellow-100 text-yellow-700"
              :data-testid="`badge-primary-${dest.id}`"
            >
              {{ t('disbursement.destinations.primary') }}
            </span>
            <span
              v-if="dest.isVerified"
              class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-green-100 text-green-700"
              :data-testid="`badge-verified-${dest.id}`"
            >
              {{ t('disbursement.destinations.verified') }}
            </span>
          </div>
          <p class="text-xs text-gray-500">{{ t(`disbursement.destinationKind.${dest.destinationKind}`) }}</p>
        </div>

        <!-- Actions -->
        <div class="flex items-center gap-1 flex-shrink-0">
          <button
            type="button"
            class="p-1.5 text-gray-400 hover:text-blue-600 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
            :title="t('disbursement.destinations.edit')"
            :data-testid="`edit-dest-${dest.id}`"
            @click="startEdit(dest)"
          >
            <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
            </svg>
          </button>
          <button
            v-if="!dest.isVerified"
            type="button"
            class="p-1.5 text-gray-400 hover:text-green-600 rounded focus:outline-none focus:ring-2 focus:ring-green-500"
            :title="t('disbursement.destinations.verify')"
            :data-testid="`verify-dest-${dest.id}`"
            @click="handleVerify(dest.id)"
          >
            <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
          </button>
          <button
            type="button"
            class="p-1.5 text-gray-400 hover:text-red-600 rounded focus:outline-none focus:ring-2 focus:ring-red-500"
            :title="t('disbursement.destinations.delete')"
            :data-testid="`delete-dest-${dest.id}`"
            @click="handleDelete(dest.id)"
          >
            <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
            </svg>
          </button>
        </div>
      </div>
    </div>

    <!-- Add / Edit form -->
    <div
      v-if="showAddForm || editingDest"
      class="mt-4 p-4 rounded-lg border border-dashed border-gray-300 bg-gray-50"
      data-testid="destination-form"
    >
      <h4 class="text-sm font-medium text-gray-900 mb-3">
        {{ editingDest ? t('disbursement.destinations.edit') : t('disbursement.destinations.addNew') }}
      </h4>
      <DestinationKindForm v-model="destForm" />
      <div class="mt-3 flex justify-end gap-2">
        <button
          type="button"
          class="px-3 py-1.5 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-blue-500"
          @click="cancelForm"
        >
          {{ t('common.cancel') }}
        </button>
        <button
          type="button"
          class="px-3 py-1.5 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
          :disabled="isSubmitting"
          @click="submitForm"
          data-testid="submit-destination-btn"
        >
          {{ editingDest ? t('common.save') : t('disbursement.destinations.add') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePaymentDestinationsStore, payeeKey } from '@/stores/paymentDestinations'
import type { PaymentDestination } from '@/services/paymentDestinationApi'
import DestinationKindForm from '@/features/financial/components/disbursements/DestinationKindForm.vue'
import type { DestinationFormValue } from '@/features/financial/components/disbursements/destinationKind'
import type { DestinationKind } from '@/services/paymentDestinationApi'

const { t } = useI18n()
const destinationStore = usePaymentDestinationsStore()

// ─── Props ────────────────────────────────────────────────────────────────────

const props = defineProps<{
  ownerId: string
}>()

// ─── State ────────────────────────────────────────────────────────────────────

const showAddForm = ref(false)
const editingDest = ref<PaymentDestination | null>(null)
const isSubmitting = ref(false)

const defaultForm = (): DestinationFormValue => ({
  destinationKind: 'bank_account' as DestinationKind,
  displayLabel: '',
  isPrimary: false,
  details: {
    bank_name: '',
    account_holder: '',
    account_number: '',
    swift: '',
    iban: '',
  },
})

const destForm = ref<DestinationFormValue>(defaultForm())

// ─── Computed ─────────────────────────────────────────────────────────────────

const destinations = computed(() =>
  destinationStore.getForPayee('owner', props.ownerId)
)

// ─── Helpers ──────────────────────────────────────────────────────────────────

function kindIcon(kind: string): string {
  const icons: Record<string, string> = {
    bank_account: '🏦',
    mobile_money: '📱',
    cash_pickup: '💵',
    check_to_payee: '📄',
    wire_swift: '🌐',
    other: '📋',
  }
  return icons[kind] ?? '💳'
}

function startEdit(dest: PaymentDestination): void {
  editingDest.value = dest
  destForm.value = {
    destinationKind: dest.destinationKind,
    displayLabel: dest.displayLabel,
    isPrimary: dest.isPrimary,
    details: { ...dest.details },
  }
  showAddForm.value = false
}

function cancelForm(): void {
  showAddForm.value = false
  editingDest.value = null
  destForm.value = defaultForm()
}

async function submitForm(): Promise<void> {
  isSubmitting.value = true
  try {
    const key = payeeKey('owner', props.ownerId)
    if (editingDest.value) {
      await destinationStore.update(editingDest.value.id, key, {
        displayLabel: destForm.value.displayLabel,
        isPrimary: destForm.value.isPrimary,
        details: destForm.value.details,
      })
    } else {
      await destinationStore.create({
        payeeType: 'owner',
        payeeId: props.ownerId,
        destinationKind: destForm.value.destinationKind,
        displayLabel: destForm.value.displayLabel,
        isPrimary: destForm.value.isPrimary,
        details: destForm.value.details,
      })
    }
    cancelForm()
  } finally {
    isSubmitting.value = false
  }
}

async function handleVerify(id: string): Promise<void> {
  const key = payeeKey('owner', props.ownerId)
  await destinationStore.verify(id, key, 'manual_review')
}

async function handleDelete(id: string): Promise<void> {
  if (!window.confirm(t('disbursement.destinations.deleteConfirm'))) return
  const key = payeeKey('owner', props.ownerId)
  await destinationStore.softDelete(id, key)
}

// ─── Lifecycle ────────────────────────────────────────────────────────────────

onMounted(async () => {
  await destinationStore.fetchForPayee('owner', props.ownerId)
})
</script>
