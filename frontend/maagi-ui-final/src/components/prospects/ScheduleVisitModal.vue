<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Calendar, Clock, MapPin, X, Building2, Plus } from 'lucide-vue-next'

import { Input } from '@/components/ui/input'
import DatePicker from '@/components/ui/DatePicker.vue'
import { propertyApi } from '@/services/propertyApi'
import type { Property } from '@/types/property'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { Lock } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import PropertyPickerSheet from '@/components/properties/PropertyPickerSheet.vue'

interface Props {
  isOpen: boolean
  prospectId: string
  prospectName?: string
  /** Pre-select this property (e.g. prospect's interested property) */
  suggestedPropertyId?: string
}

interface Emits {
  (e: 'close'): void
  (e: 'success', data: {
    scheduled_at: string
    /** Primary property for the visit (the first one picked). */
    property_id: string
    /** All properties the operator picked — the caller should merge these
     *  into `prospect.interested_properties` (PoC behavior). */
    property_ids: string[]
    duration_minutes?: number
    meeting_point?: string
    notes?: string
    assigned_staff_id?: string
  }): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useTranslation()
const { record403Permission, isDenied } = useRolePermissions()

const properties = ref<Property[]>([])
const isLoadingProperties = ref(false)
const isSubmitting = ref(false)

function getDefaultDate(): string {
  const d = new Date()
  d.setDate(d.getDate() + 1) // tomorrow
  return d.toISOString().slice(0, 10)
}

function getDefaultTime(): string {
  return '10:00'
}

const formData = ref({
  // Multi-select (PoC parity): operator can pick up to N properties; the
  // first one becomes the visit's target, all of them are added to the
  // prospect's interested_properties by the caller after success.
  property_ids: [] as string[],
  scheduled_at: getDefaultDate(),
  scheduled_time: getDefaultTime(),
  duration: 30,
  meeting_point: '',
  notes: '',
  assigned_staff_id: '',
})

const showPicker = ref(false)

const selectedProperties = computed(() =>
  formData.value.property_ids
    .map((id) => properties.value.find((p) => p.id === id))
    .filter((p): p is Property => Boolean(p)),
)

const primaryProperty = computed(() => selectedProperties.value[0] ?? null)

const isFormValid = computed(() => {
  return (
    formData.value.property_ids.length > 0 &&
    !!formData.value.scheduled_at &&
    !!formData.value.scheduled_time
  )
})

const loadProperties = async () => {
  isLoadingProperties.value = true
  try {
    const list = await propertyApi.getLeasableProperties()
    properties.value = Array.isArray(list) ? list : []
    if (
      props.suggestedPropertyId &&
      properties.value.some((p) => p.id === props.suggestedPropertyId) &&
      formData.value.property_ids.length === 0
    ) {
      formData.value.property_ids = [props.suggestedPropertyId]
    }
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('properties:read')
    else console.error('Failed to load properties:', error)
    properties.value = []
  } finally {
    isLoadingProperties.value = false
  }
}

const resetForm = () => {
  formData.value = {
    property_ids: [],
    scheduled_at: getDefaultDate(),
    scheduled_time: getDefaultTime(),
    duration: 30,
    meeting_point: '',
    notes: '',
    assigned_staff_id: '',
  }
}

// Computed labels — kept in script so Vue's template parser doesn't choke
// on the `{{count}}` placeholder strings nested inside outer mustaches.
const pickerTriggerLabel = computed(() => {
  const n = formData.value.property_ids.length
  return n > 0
    ? (t('prospects.visits.selectedCount', { count: n, defaultValue: '{{count}} selected' }) as string)
    : t('prospects.visits.pickProperties', 'Pick properties…')
})

function onPickerConfirm(picked: Property[]) {
  formData.value.property_ids = picked.map((p) => p.id)
  // Cache picked-but-not-yet-loaded properties so the chips render even if
  // the picker fetched a wider list than `loadProperties` did.
  const known = new Set(properties.value.map((p) => p.id))
  for (const p of picked) {
    if (!known.has(p.id)) properties.value.push(p)
  }
}

function removePicked(id: string) {
  formData.value.property_ids = formData.value.property_ids.filter((x) => x !== id)
}

const handleSubmit = async () => {
  if (!isFormValid.value || !primaryProperty.value) return

  isSubmitting.value = true
  try {
    const scheduledDateTime = new Date(`${formData.value.scheduled_at}T${formData.value.scheduled_time}`)
    emit('success', {
      scheduled_at: scheduledDateTime.toISOString(),
      property_id: primaryProperty.value.id,
      property_ids: [...formData.value.property_ids],
      duration_minutes: formData.value.duration,
      meeting_point: formData.value.meeting_point || undefined,
      notes: formData.value.notes || undefined,
      assigned_staff_id: formData.value.assigned_staff_id || undefined,
    })
    resetForm()
  } catch (error) {
    console.error('Failed to schedule visit:', error)
  } finally {
    isSubmitting.value = false
  }
}

const handleClose = () => {
  emit('close')
}

watch(() => props.isOpen, (open) => {
  if (open) {
    resetForm()
    loadProperties()
  }
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
      @click.self="handleClose"
    >
      <div class="bg-card border border-border rounded-xl shadow-xl w-full max-w-2xl max-h-[90vh] overflow-hidden flex flex-col">
        <!-- Header -->
        <div class="flex items-center justify-between px-6 py-5 border-b border-border">
          <div>
            <h2 class="text-lg font-semibold text-foreground">
              {{ t('prospects.visits.scheduleVisit', 'Schedule Property Visit') }}
            </h2>
            <p v-if="prospectName" class="text-sm text-muted-foreground mt-0.5">
              {{ t('prospects.visits.forProspect', 'For') }} {{ prospectName }}
            </p>
          </div>
          <button
            type="button"
            @click="handleClose"
            class="p-2 rounded-2xl text-muted-foreground hover:bg-muted hover:text-foreground transition-colors"
            :aria-label="t('common.buttons.close', 'Close')"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <!-- Content -->
        <div class="flex-1 overflow-y-auto p-6 space-y-5">
          <!-- When user has no access to property list: ask manager to schedule visit -->
          <div
            v-if="isDenied('properties:read')"
            class="flex items-center gap-3 rounded-2xl border border-amber-200 bg-amber-50 px-4 py-4 text-sm text-amber-800"
          >
            <Lock class="h-5 w-5 shrink-0 text-amber-600" aria-hidden />
            <p class="m-0">
              {{ t('common.askManagerToScheduleVisit', 'You don\'t have access to the property list. Ask your manager to schedule the visit.') }}
            </p>
          </div>

          <template v-else>
          <!-- Properties (multi-select, PoC parity) — opens the rich-card
               picker. All selected properties become the visit's targets and
               are merged into prospect.interested_properties by the caller. -->
          <div>
            <label class="block text-sm font-medium text-foreground mb-1.5">
              {{ t('prospects.visits.selectProperties', 'Properties to visit') }} <span class="text-destructive">*</span>
            </label>
            <button
              type="button"
              class="w-full flex items-center justify-between gap-3 px-3 py-2.5 rounded-lg border border-input bg-background hover:bg-muted/40 transition-colors text-sm"
              @click="showPicker = true"
            >
              <span class="inline-flex items-center gap-2 text-muted-foreground">
                <Building2 class="w-4 h-4" />
                {{ pickerTriggerLabel }}
              </span>
              <Plus class="w-4 h-4 text-muted-foreground" />
            </button>

            <!-- Selected chips -->
            <ul v-if="selectedProperties.length > 0" class="mt-2 flex flex-wrap gap-1.5">
              <li
                v-for="(p, i) in selectedProperties"
                :key="p.id"
                class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-muted text-foreground text-xs"
              >
                <span
                  v-if="i === 0"
                  class="inline-flex items-center text-[10px] font-bold text-primary uppercase"
                  :title="t('prospects.visits.primaryProperty', 'Primary visit target')"
                >
                  ★
                </span>
                <span class="truncate max-w-[14rem]">{{ p.title || p.property_code }}</span>
                <button
                  type="button"
                  class="text-muted-foreground hover:text-destructive transition-colors"
                  @click="removePicked(p.id)"
                >
                  <X class="w-3 h-3" />
                </button>
              </li>
            </ul>
            <p v-if="selectedProperties.length > 1" class="mt-1.5 text-[11px] text-muted-foreground">
              {{ t('prospects.visits.primaryHint', 'First property (★) is the primary visit target; all selected properties are added to the prospect\'s interested list.') }}
            </p>
          </div>

          <!-- Date & time (defaults: tomorrow 10:00) -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-foreground mb-1.5">
                <Calendar class="w-4 h-4 inline mr-1.5 text-muted-foreground" />
                {{ t('prospects.visits.date', 'Date') }} <span class="text-destructive">*</span>
              </label>
              <DatePicker
                v-model="formData.scheduled_at"
                :disable-past="true"
                :placeholder="t('prospects.visits.selectDate', 'Select date')"
                class="w-full"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-foreground mb-1.5">
                <Clock class="w-4 h-4 inline mr-1.5 text-muted-foreground" />
                {{ t('prospects.visits.time', 'Time') }} <span class="text-destructive">*</span>
              </label>
              <Input
                v-model="formData.scheduled_time"
                type="time"
                class="w-full"
              />
            </div>
          </div>

          <!-- Duration -->
          <div>
            <label class="block text-sm font-medium text-foreground mb-1.5">
              {{ t('prospects.visits.duration', 'Duration (minutes)') }}
            </label>
            <Input
              v-model.number="formData.duration"
              type="number"
              min="15"
              max="120"
              step="15"
              class="w-full max-w-32"
            />
          </div>

          <!-- Meeting point (optional) -->
          <div>
            <label class="block text-sm font-medium text-foreground mb-1.5">
              {{ t('prospects.visits.meetingPoint', 'Meeting point') }}
            </label>
            <Input
              v-model="formData.meeting_point"
              type="text"
              :placeholder="t('prospects.visits.meetingPointPlaceholder', 'e.g., Main entrance')"
              class="w-full"
            />
          </div>

          <!-- Notes (optional) -->
          <div>
            <label class="block text-sm font-medium text-foreground mb-1.5">
              {{ t('prospects.visits.notes', 'Notes') }}
            </label>
            <textarea
              v-model="formData.notes"
              rows="2"
              class="w-full px-4 py-2.5 rounded-2xl border border-border bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary resize-y"
              :placeholder="t('prospects.visits.notesPlaceholder', 'Additional notes...')"
            />
          </div>
          </template>
        </div>

        <!-- Footer -->
        <div class="px-6 py-4 border-t border-border flex items-center justify-end gap-3 bg-muted/20">
          <Button variant="outline" @click="handleClose">
            {{ t('common.buttons.cancel', 'Cancel') }}
          </Button>
          <button
          class="px-6 py-2.5 rounded-xl font-semibold text-sm bg-linear-to-r from-primary to-primary/90 text-primary-foreground hover:from-primary/90 hover:to-primary/80 transition-all duration-200 shadow-md hover:shadow-lg disabled:opacity-50 disabled:cursor-not-allowed"
            @click="handleSubmit"
            :disabled="!isFormValid || isSubmitting || isDenied('properties:read')"
          >
            {{ isSubmitting ? t('common.labels.loading', 'Scheduling...') : t('prospects.visits.schedule', 'Schedule Visit') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Rich-card property picker (PoC parity, multi-select up to 3). -->
    <PropertyPickerSheet
      :is-open="showPicker"
      mode="multi"
      :model-value="formData.property_ids"
      :max-selections="3"
      :title="t('prospects.visits.pickPropertiesTitle', 'Select properties to visit')"
      @update:model-value="(ids: string[]) => (formData.property_ids = ids)"
      @confirm="onPickerConfirm"
      @close="showPicker = false"
    />
  </Teleport>
</template>

