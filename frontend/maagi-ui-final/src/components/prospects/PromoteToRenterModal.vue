<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { X, Calendar, FileText, Lock } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import { prospectApi } from '@/services/prospectApi'
import { propertyApi } from '@/services/propertyApi'
import type { Property } from '@/types/property'
import { useTranslation } from 'i18next-vue'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { toast } from '@/utils/toast'

interface Props {
  isOpen: boolean
  prospectId: string
  prospectName: string
  /** When property list cannot be loaded (e.g. property manager permissions), use prospect's assigned/interested property. */
  suggestedPropertyId?: string
  suggestedPropertyLabel?: string
  /** Draft lease created during the prospect workflow. Passed through to the backend so it can link the new renter to it (mirrors the PoC). */
  leaseId?: string
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
  success: [prospect: unknown]
}>()

const { t } = useTranslation()
const { record403Permission, isDenied } = useRolePermissions()

const isLoading = ref(false)
const isSubmitting = ref(false)
const properties = ref<Property[]>([])
const isLoadingProperties = ref(false)

// Form data
const selectedPropertyId = ref<string>('')
const moveInDate = ref<string>('')
const notes = ref<string>('')

// Validation
const errors = ref<{
  property_id?: string
  move_in_date?: string
}>({})

const canSubmit = computed(() => {
  return (
    selectedPropertyId.value &&
    moveInDate.value &&
    !isSubmitting.value &&
    !isDenied('properties:read')
  )
})

const selectedProperty = computed(() => {
  return properties.value.find((p) => p.id === selectedPropertyId.value)
})

/**
 * Rich-text property option (PoC parity, issue #512 comment). Same shape used
 * on CreateProspectPage: title + street/city for visual disambiguation, code
 * + type as a secondary description. Without this, properties with similar
 * names render as bare "Villa Sunset" strings and operators can't tell them
 * apart.
 */
function buildPropertyLabel(p: Property): string {
  const title = (p.title || p.property_code || t('prospects.promote.propertyFromProspect', 'Property')).trim()
  const addr = p.address as { street?: string; city?: string; region?: string } | undefined
  const cityRaw = addr?.city || (p as Property & { city?: string }).city || ''
  const locality = [addr?.street, cityRaw, addr?.region].filter(Boolean).join(', ').trim()
  return locality ? `${title} — ${locality}` : title
}

function buildPropertyDescription(p: Property): string | undefined {
  const code = p.property_code
  const typeKey = p.property_type ? `features.properties.${p.property_type}` : ''
  const type = typeKey ? t(typeKey, { defaultValue: p.property_type ?? '' }) : ''
  const bits = [code, type].filter(Boolean) as string[]
  return bits.length ? bits.join(' · ') : undefined
}

const propertyOptions = computed(() =>
  properties.value.map((p) => ({
    value: p.id,
    label: buildPropertyLabel(p),
    description: buildPropertyDescription(p),
  })),
)

onMounted(async () => {
  if (props.isOpen) {
    await fetchAvailableProperties()
  }
})

const fetchAvailableProperties = async () => {
  isLoadingProperties.value = true
  try {
    properties.value = await propertyApi.getLeasableProperties({ page_size: 100 })
    applySuggestedPropertyIfNeeded()
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) {
      record403Permission('properties:read')
    }
    console.error('Failed to fetch properties:', error)
    properties.value = []
    applySuggestedPropertyIfNeeded()
  } finally {
    isLoadingProperties.value = false
  }
}

/** When user cannot see property list (e.g. property manager), use prospect's assigned/interested property so they can still promote. */
function applySuggestedPropertyIfNeeded() {
  const id = props.suggestedPropertyId
  const label = props.suggestedPropertyLabel
  if (!id) return
  if (properties.value.length > 0) {
    const exists = properties.value.some((p) => p.id === id)
    if (!exists) {
      properties.value = [{ id, title: label || t('prospects.promote.propertyFromProspect', 'Property from prospect'), property_code: id.slice(0, 8) } as Property, ...properties.value]
    }
    if (!selectedPropertyId.value) selectedPropertyId.value = id
    return
  }
  properties.value = [{ id, title: label || t('prospects.promote.propertyFromProspect', 'Property from prospect'), property_code: id.slice(0, 8) } as Property]
  selectedPropertyId.value = id
}

const validate = (): boolean => {
  errors.value = {}

  if (!selectedPropertyId.value) {
    errors.value.property_id = 'Property is required'
  }

  if (!moveInDate.value) {
    errors.value.move_in_date = 'Move-in date is required'
  } else {
    const selectedDate = new Date(moveInDate.value)
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    if (selectedDate < today) {
      errors.value.move_in_date = 'Move-in date cannot be in the past'
    }
  }

  return Object.keys(errors.value).length === 0
}

const handleSubmit = async () => {
  if (!validate()) {
    return
  }

  isSubmitting.value = true
  try {
    // Backend's POST /prospects/:id/convert-to-renter is ATOMIC: validates
    // the prospect is in a convertible status (approved → keys_handed_over),
    // creates the RenterProfile, links it to the draft lease (if any),
    // transitions the prospect status to `renter`, and publishes a
    // RenterActivatedEvent — all in one transaction. We used to
    // (incorrectly) re-call /approve then POST /renters separately, which
    // 409'd on already-approved prospects and didn't transition the prospect.
    // Backend parses move_in_date as RFC3339; send a full timestamp, not a bare date.
    const moveInIso = new Date(`${moveInDate.value}T00:00:00Z`).toISOString()
    const prospect = await prospectApi.convertToRenter(props.prospectId, {
      property_id: selectedPropertyId.value,
      move_in_date: moveInIso,
      lease_id: props.leaseId || undefined,
      notes: notes.value || undefined,
    })

    // `prospect.renter_profile_id` is now set on the returned aggregate; the
    // parent uses that to navigate to the renter detail page.
    emit('success', prospect)
    handleClose()
  } catch (error: unknown) {
    const err = error as {
      response?: { status?: number; data?: { message?: string; code?: string } }
    }
    if (err?.response?.status === 403) {
      record403Permission('renters:write')
      toast.error(
        t('common.noPermissionForAction', 'You don\'t have permission to perform this action.'),
        { timeout: 5000 },
      )
    } else if (err?.response?.status === 409) {
      // Backend rejects the conversion when the prospect status is not in the
      // accepted set. Surface the backend's message verbatim so the operator
      // sees the specific reason.
      const msg =
        err.response?.data?.message ||
        t('prospects.promote.notReady', 'This prospect is not ready to be converted to a renter.')
      toast.error(msg, { timeout: 6000 })
    } else {
      console.error('Failed to convert prospect to renter:', error)
      toast.error(
        t('prospects.promote.failed', 'Failed to convert prospect to renter.'),
        { timeout: 5000 },
      )
    }
  } finally {
    isSubmitting.value = false
  }
}

const handleClose = () => {
  selectedPropertyId.value = ''
  moveInDate.value = ''
  notes.value = ''
  errors.value = {}
  emit('close')
}

// Watch for modal open to fetch properties
watch(
  () => props.isOpen,
  async (isOpen) => {
    if (isOpen) {
      await fetchAvailableProperties()
    }
  },
)
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm"
    @click.self="handleClose"
  >
    <div
      class="relative w-full max-w-2xl mx-4 bg-background rounded-xl shadow-xl border border-border overflow-hidden"
    >
      <!-- Header -->
      <div class="flex items-center justify-between px-6 py-4 border-b border-border bg-primary/5">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-2xl bg-primary flex items-center justify-center">
            <Icon icon="mdi:home-outline" :size="20" class="text-white" />
          </div>
          <div>
            <h2 class="text-lg font-semibold text-foreground">
              {{ t('prospects.promote.title', 'Promote to Renter') }}
            </h2>
            <p class="text-sm text-muted-foreground">
              {{ t('prospects.promote.subtitle', 'Convert prospect to active renter') }}
            </p>
          </div>
        </div>
        <button
          @click="handleClose"
          class="p-2 rounded-md hover:bg-muted transition-colors"
          type="button"
        >
          <X class="w-5 h-5 text-muted-foreground" />
        </button>
      </div>

      <!-- Content: when 403 on properties, show only ask-manager message -->
      <div class="p-6 max-h-[70vh] overflow-y-auto">
        <template v-if="isDenied('properties:read')">
          <div class="flex items-center gap-2 rounded-2xl border border-amber-200 bg-amber-50 dark:border-amber-800 dark:bg-amber-950/40 px-4 py-3 text-sm text-amber-800 dark:text-amber-200">
            <Lock class="h-4 w-4 shrink-0 text-amber-600 dark:text-amber-400" aria-hidden />
            <span>{{ t('common.askManagerToSetUp', 'You don\'t have access to this. Ask your manager to set it up.') }}</span>
          </div>
        </template>
        <template v-else>
          <div class="space-y-6">
            <!-- Prospect Info -->
            <div class="bg-muted/50 rounded-2xl p-4 border border-border">
              <p class="text-sm text-muted-foreground mb-1">
                {{ t('prospects.promote.prospectLabel', 'Prospect') }}
              </p>
              <p class="text-base font-medium text-foreground">{{ prospectName }}</p>
            </div>

            <!-- Property Selection -->
            <div>
              <label class="block text-sm font-medium text-foreground mb-2">
                {{ t('prospects.promote.propertyLabel', 'Property') }}
                <span class="text-destructive">*</span>
              </label>
              <SearchableSelect
                :model-value="selectedPropertyId"
                @update:model-value="(val: string) => selectedPropertyId = val"
                :options="propertyOptions"
                :placeholder="t('prospects.promote.selectProperty', 'Select a property')"
                :search-placeholder="t('common.search', 'Search...')"
                :disabled="isLoadingProperties || isSubmitting"
                :loading="isLoadingProperties"
                :required="true"
                class="w-full"
              />
              <p v-if="errors.property_id" class="mt-1 text-sm text-destructive">
                {{ errors.property_id }}
              </p>
              <p v-if="selectedProperty" class="mt-2 text-sm text-muted-foreground">
                {{ t('prospects.promote.propertyCode', 'Property Code') }}: {{ selectedProperty.property_code }}
              </p>
            </div>

            <!-- Move-in Date -->
            <div>
              <label class="block text-sm font-medium text-foreground mb-2">
                <Calendar class="w-4 h-4 inline mr-1" />
                {{ t('prospects.promote.moveInDateLabel', 'Move-in Date') }}
                <span class="text-destructive">*</span>
              </label>
              <DatePicker
                v-model="moveInDate"
                :disable-past="true"
                :disabled="isSubmitting"
                :placeholder="t('prospects.promote.selectMoveInDate', 'Select move-in date')"
                :error="errors.move_in_date"
              />
              <p v-if="errors.move_in_date" class="mt-1 text-sm text-destructive">
                {{ errors.move_in_date }}
              </p>
            </div>

            <!-- Notes -->
            <div>
              <label class="block text-sm font-medium text-foreground mb-2">
                <FileText class="w-4 h-4 inline mr-1" />
                {{ t('prospects.promote.notesLabel', 'Notes (Optional)') }}
              </label>
              <textarea
                v-model="notes"
                :disabled="isSubmitting"
                rows="3"
                class="w-full px-4 py-3 rounded-xl border border-border/50 bg-background text-foreground placeholder:text-muted-foreground/60 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary/40 transition-all duration-200 text-sm font-medium disabled:opacity-50 disabled:cursor-not-allowed resize-none"
                :placeholder="t('prospects.promote.notesPlaceholder', 'Add any additional notes about this conversion...')"
              />
            </div>
          </div>
        </template>
      </div>

      <!-- Footer -->
      <div class="flex justify-end gap-3 px-6 py-4 border-t border-border bg-muted/30">
        <button
          @click="handleClose"
          :disabled="isSubmitting"
          class="px-5 py-2.5 rounded-xl border border-border/50 hover:bg-accent transition-colors text-sm font-medium disabled:opacity-50 disabled:cursor-not-allowed"
          type="button"
        >
          {{ t('common.buttons.cancel', 'Cancel') }}
        </button>
        <button
          v-if="!isDenied('properties:read')"
          @click="handleSubmit"
          :disabled="!canSubmit"
          class="px-6 py-2.5 rounded-xl bg-primary text-white hover:bg-primary/90 active:scale-[0.98] transition-all duration-200 text-sm font-medium shadow-sm disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
          type="button"
        >
          <Icon v-if="!isSubmitting" icon="mdi:home-outline" :size="16" />
          <span v-if="isSubmitting" class="animate-spin rounded-full h-4 w-4 border-2 border-primary-foreground border-t-transparent"></span>
          {{ isSubmitting ? t('common.loading', 'Processing...') : t('prospects.promote.submitButton', 'Promote to Renter') }}
        </button>
      </div>
    </div>
  </div>
</template>

