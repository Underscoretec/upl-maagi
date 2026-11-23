<script setup lang="ts">
/**
 * OwnerPaymentDestinations — manages an owner's reusable disbursement
 * destinations (bank accounts, mobile-money wallets, etc.). Embedded as a
 * sidebar card on OwnerDetailPage and as the destination picker inside
 * RecordDisbursementModal.
 *
 * Backend: GET/POST/PATCH/DELETE /payment-destinations.
 * Backed by `usePaymentDestinationsStore` keyed by `owner:<id>`.
 */
import { ref, computed, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  Plus,
  Pencil,
  Check,
  Trash2,
  Building2,
  Landmark,
  Smartphone,
  Banknote,
  FileText,
  Globe2,
  CreditCard,
} from 'lucide-vue-next'
import { usePaymentDestinationsStore, payeeKey } from '@/stores/paymentDestinations'
import type {
  PaymentDestination,
  DestinationKind,
} from '@/services/paymentDestinationApi'
import DestinationKindForm from './DestinationKindForm.vue'
import type { DestinationFormValue } from './destinationKind'
import Button from '@/components/ui/Button.vue'
import { customConfirm } from '@/utils/confirm'

const props = defineProps<{
  ownerId: string
  /** Owner display name — required by the backend on destination create
   *  (frozen into the payee snapshot on disbursements). */
  ownerName: string
}>()

const { t } = useTranslation()
const destinationStore = usePaymentDestinationsStore()

const showAddForm = ref(false)
const editingDest = ref<PaymentDestination | null>(null)
const isSubmitting = ref(false)

function defaultForm(): DestinationFormValue {
  return {
    destinationKind: 'bank_transfer' as DestinationKind,
    displayLabel: '',
    isPrimary: false,
    details: {
      bank_name: '',
      account_number: '',
      account_name: '',
      iban: '',
      swift_code: '',
    },
  }
}

const destForm = ref<DestinationFormValue>(defaultForm())

const destinations = computed(() => destinationStore.getForPayee('owner', props.ownerId))

function kindIcon(kind: string): typeof Landmark {
  const icons: Record<string, typeof Landmark> = {
    bank_transfer: Landmark,
    mobile_money: Smartphone,
    cash_pickup: Banknote,
    check_to_payee: FileText,
    wire_swift: Globe2,
    other: CreditCard,
  }
  return icons[kind] ?? CreditCard
}

function startEdit(dest: PaymentDestination): void {
  editingDest.value = dest
  destForm.value = {
    destinationKind: dest.kind,
    displayLabel: dest.label,
    isPrimary: dest.is_primary,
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
        display_label: destForm.value.displayLabel,
        is_primary: destForm.value.isPrimary,
        details: destForm.value.details,
      })
    } else {
      await destinationStore.create({
        payee_type: 'owner',
        payee_id: props.ownerId,
        payee_name: props.ownerName,
        destination_kind: destForm.value.destinationKind,
        display_label: destForm.value.displayLabel,
        is_primary: destForm.value.isPrimary,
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
  const confirmed = await customConfirm(
    t('disbursement.destinations.deleteConfirm', 'Are you sure you want to delete this destination?'),
    {
      title: t('disbursement.destinations.delete', 'Delete destination'),
      type: 'danger',
      confirmText: t('disbursement.destinations.delete', 'Delete'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    },
  )
  if (!confirmed) return
  const key = payeeKey('owner', props.ownerId)
  await destinationStore.softDelete(id, key)
}

onMounted(async () => {
  await destinationStore.fetchForPayee('owner', props.ownerId)
})
</script>

<template>
  <div class="bg-white border border-slate-100 rounded-xl shadow-sm overflow-hidden">
    <!-- Header -->
    <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
      <h3 class="text-base font-semibold text-slate-900 flex items-center gap-2">
        <Building2 class="w-4 h-4 text-slate-400" />
        {{ t('disbursement.destinations.title', 'Payment Destinations') }}
      </h3>
      <button
        v-if="!showAddForm && !editingDest"
        type="button"
        class="text-sm font-medium text-primary-700 hover:underline"
        @click="showAddForm = true"
      >
        + {{ t('disbursement.destinations.add', 'Add a destination') }}
      </button>
    </div>

    <div class="p-6">
      <!-- Loading -->
      <div v-if="destinationStore.loading && destinations.length === 0" class="flex justify-center py-4">
        <div class="animate-spin rounded-full h-6 w-6 border-2 border-slate-200 border-t-primary" />
      </div>

      <!-- Error -->
      <div
        v-else-if="destinationStore.error && destinations.length === 0"
        class="rounded-md bg-rose-50 p-3 border border-rose-200 text-sm text-rose-700"
      >
        {{ t(`disbursement.errors.${destinationStore.error}`, destinationStore.error) }}
      </div>

      <!-- Empty state -->
      <button
        v-else-if="destinations.length === 0 && !showAddForm"
        type="button"
        class="w-full rounded-xl border-2 border-dashed border-slate-200 bg-slate-50/30 py-6 px-4 text-sm font-medium text-slate-500 hover:border-primary-300 hover:bg-primary-50/30 hover:text-primary-700 transition-colors flex items-center justify-center gap-2"
        @click="showAddForm = true"
      >
        <Plus class="w-4 h-4" />
        {{ t('disbursement.destinations.add', 'Add a destination') }}
      </button>

      <!-- List -->
      <div v-else-if="destinations.length > 0" class="space-y-2">
        <div
          v-for="dest in destinations"
          :key="dest.id"
          class="flex items-center gap-3 p-3 rounded-xl border border-slate-100 bg-slate-50/50"
        >
          <!-- Kind icon -->
          <div class="flex-shrink-0 w-8 h-8 rounded-full bg-primary-50 flex items-center justify-center text-primary-700">
            <component :is="kindIcon(dest.kind)" class="w-4 h-4" />
          </div>

          <!-- Info -->
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2 flex-wrap">
              <span class="text-sm font-medium text-slate-900 truncate">{{ dest.label }}</span>
              <span
                v-if="dest.is_primary"
                class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-amber-100 text-amber-700"
              >
                {{ t('disbursement.destinations.primary', 'Primary') }}
              </span>
              <span
                v-if="dest.verified"
                class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-emerald-100 text-emerald-700"
              >
                {{ t('disbursement.destinations.verified', 'Verified') }}
              </span>
            </div>
            <p class="text-xs text-slate-500">
              {{ t(`disbursement.destinationKind.${dest.kind}`, dest.kind) }}
            </p>
          </div>

          <!-- Actions -->
          <div class="flex items-center gap-1 flex-shrink-0">
            <button
              type="button"
              class="p-1.5 text-slate-400 hover:text-primary-600 rounded focus:outline-none focus:ring-2 focus:ring-primary-300"
              :title="t('disbursement.destinations.edit', 'Edit')"
              @click="startEdit(dest)"
            >
              <Pencil class="w-4 h-4" />
            </button>
            <button
              v-if="!dest.verified"
              type="button"
              class="p-1.5 text-slate-400 hover:text-emerald-600 rounded focus:outline-none focus:ring-2 focus:ring-emerald-300"
              :title="t('disbursement.destinations.verify', 'Mark verified')"
              @click="handleVerify(dest.id)"
            >
              <Check class="w-4 h-4" />
            </button>
            <button
              type="button"
              class="p-1.5 text-slate-400 hover:text-rose-600 rounded focus:outline-none focus:ring-2 focus:ring-rose-300"
              :title="t('disbursement.destinations.delete', 'Delete')"
              @click="handleDelete(dest.id)"
            >
              <Trash2 class="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>

      <!-- Add / Edit form -->
      <div
        v-if="showAddForm || editingDest"
        class="mt-4 p-4 rounded-xl border border-dashed border-slate-200 bg-slate-50/50"
      >
        <h4 class="text-sm font-semibold text-slate-900 mb-3">
          {{
            editingDest
              ? t('disbursement.destinations.edit', 'Edit destination')
              : t('disbursement.destinations.addNew', 'Add new destination')
          }}
        </h4>
        <DestinationKindForm v-model="destForm" />
        <div class="mt-3 flex justify-end gap-2">
          <Button variant="outline" size="sm" @click="cancelForm">
            {{ t('common.cancel', 'Cancel') }}
          </Button>
          <Button size="sm" :disabled="isSubmitting" @click="submitForm">
            {{
              editingDest
                ? t('common.save', 'Save')
                : t('disbursement.destinations.add', 'Add a destination')
            }}
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
