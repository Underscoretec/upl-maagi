<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
    @click.self="$emit('close')"
  >
    <div class="bg-white rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-lg font-semibold text-gray-900">
          {{ t('calendar.createEvent', 'New Event') }}
        </h3>
        <button
          type="button"
          class="text-gray-400 hover:text-gray-600 text-xl leading-none"
          :aria-label="t('common.cancel', 'Cancel')"
          @click="$emit('close')"
        >
          &times;
        </button>
      </div>

      <form class="space-y-4" @submit.prevent="handleSubmit">
        <!-- Event Title -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('calendar.eventTitle', 'Title') }} *
          </label>
          <input
            v-model="form.title"
            type="text"
            required
            class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
          />
        </div>

        <!-- Event Type -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('calendar.eventType', 'Type') }}
          </label>
          <select
            v-model="form.eventType"
            class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
          >
            <option value="viewing">{{ t('calendar.types.viewing', 'Visit') }}</option>
            <option value="interview">{{ t('calendar.types.interview', 'Interview') }}</option>
            <option value="inspection">{{ t('calendar.types.inspection', 'Inspection') }}</option>
            <option value="deadline">{{ t('calendar.types.deadline', 'Deadline') }}</option>
            <option value="meeting">{{ t('calendar.types.meeting', 'Meeting') }}</option>
            <option value="follow_up">{{ t('calendar.types.follow_up', 'Follow-up') }}</option>
            <option value="contract_signing">
              {{ t('calendar.types.contract_signing', 'Contract Signing') }}
            </option>
            <option value="delivery">{{ t('calendar.types.delivery', 'Delivery') }}</option>
          </select>
        </div>

        <!-- Date -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('calendar.date', 'Date') }} *
          </label>
          <input
            v-model="form.date"
            type="date"
            required
            class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
          />
        </div>

        <!-- All Day Toggle -->
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-700">{{ t('calendar.allDay', 'All day') }}</span>
          <label class="relative inline-flex items-center cursor-pointer">
            <input type="checkbox" v-model="form.allDay" class="sr-only peer" />
            <div
              class="w-11 h-6 bg-gray-200 peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"
            ></div>
          </label>
        </div>

        <!-- Time fields (hidden when all-day) -->
        <div v-if="!form.allDay" class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('calendar.startTime', 'Start') }}
            </label>
            <input
              v-model="form.startTime"
              type="time"
              class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ t('calendar.endTime', 'End') }}
            </label>
            <input
              v-model="form.endTime"
              type="time"
              class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
        </div>

        <!-- Location -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('calendar.location', 'Location') }}
          </label>
          <input
            v-model="form.location"
            type="text"
            class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            :placeholder="t('calendar.locationPlaceholder', 'Property address or meeting point')"
          />
        </div>

        <!-- Description -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('calendar.description', 'Description') }}
          </label>
          <textarea
            v-model="form.description"
            rows="2"
            class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
          ></textarea>
        </div>

        <!-- Actions -->
        <div class="flex justify-end gap-3 pt-2">
          <button
            type="button"
            class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
            @click="$emit('close')"
          >
            {{ t('common.cancel', 'Cancel') }}
          </button>
          <button
            type="submit"
            :disabled="submitting"
            class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ submitting ? t('common.processing', 'Processing...') : t('calendar.create', 'Create') }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useToast } from '@/composables/useToast'
import { schedulesApi } from '@/services/schedulesApi'

// ─── Props & Emits ─────────────────────────────────────────────────────────────

const props = defineProps<{
  isOpen: boolean
  initialDate?: Date | null
  initialTitle?: string
  initialLocation?: string
  initialEventType?: string
  initialDescription?: string
}>()

const emit = defineEmits<{
  close: []
  created: []
}>()

// ─── Composables ───────────────────────────────────────────────────────────────

const { t } = useI18n()
const toast = useToast()

// ─── State ─────────────────────────────────────────────────────────────────────

const submitting = ref(false)
const definitionMap = ref<Record<string, string>>({}) // calendar_event_type → definition_id

// Fetch definitions from API on mount to avoid hardcoded UUIDs
onMounted(async () => {
  try {
    const defs = await schedulesApi.getScheduleDefinitions()
    for (const def of defs) {
      // Map schedule_type (e.g., "calendar_viewing") to the event type key (e.g., "viewing")
      const typeKey = def.schedule_type?.replace('calendar_', '') || ''
      if (typeKey && def.id) {
        definitionMap.value[typeKey] = def.id
      }
    }
  } catch {
    // Non-critical — event creation will fail if definitions can't be loaded
  }
})

const defaultForm = () => ({
  title: props.initialTitle || '',
  eventType: props.initialEventType || 'viewing',
  date: props.initialDate
    ? props.initialDate.toISOString().split('T')[0]
    : new Date().toISOString().split('T')[0],
  startTime: '09:00',
  endTime: '10:00',
  allDay: false,
  location: props.initialLocation || '',
  description: props.initialDescription || '',
})

const form = ref(defaultForm())

// Reset form whenever the modal opens
watch(
  () => props.isOpen,
  (open) => {
    if (open) {
      form.value = defaultForm()
    }
  },
)

// ─── Handlers ──────────────────────────────────────────────────────────────────

async function handleSubmit() {
  submitting.value = true
  try {
    const startDateTime = form.value.allDay
      ? `${form.value.date}T00:00:00Z`
      : `${form.value.date}T${form.value.startTime}:00Z`

    const endDateTime =
      form.value.allDay ? undefined : `${form.value.date}T${form.value.endTime}:00Z`

    await schedulesApi.createCalendarEvent({
      definition_id: definitionMap.value[form.value.eventType] || definitionMap.value['meeting'] || '',
      event_title: form.value.title,
      event_start_time: startDateTime,
      event_end_time: endDateTime,
      is_all_day: form.value.allDay,
      calendar_event_type: form.value.eventType,
      event_location: form.value.location || undefined,
      event_description: form.value.description || undefined,
    })

    toast.success(t('calendar.eventCreated', 'Event created'))
    emit('created')
  } catch (err: any) {
    toast.error(err?.message || t('calendar.createFailed', 'Failed to create event'))
  } finally {
    submitting.value = false
  }
}
</script>
