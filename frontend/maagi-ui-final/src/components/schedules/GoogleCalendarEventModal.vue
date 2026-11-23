<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Calendar, MapPin, Repeat, ChevronDown, ChevronUp, X, Home, Wrench, Handshake, Mail } from 'lucide-vue-next'
import CronExpressionBuilder from './CronExpressionBuilder.vue'
import { schedulesApi } from '@/services/schedulesApi'
import { apiClient } from '@/services/apiClient'
import { propertyApi } from '@/services/propertyApi'
import { getCurrentTenant, getTenantTimezone } from '@/services/tenantApi'
import type { Property } from '@/types/property'
import type { ScheduleDefinition } from '@/types/schedule'
import { toast } from '@/utils/toast'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import DatePicker from '@/components/ui/DatePicker.vue'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

import type { TenantSchedule } from '@/types/schedule'

interface Props {
  isOpen: boolean
  initialDate?: Date
  initialStartTime?: string
  initialEndTime?: string
  schedule?: TenantSchedule | null
}

const props = withDefaults(defineProps<Props>(), {
  isOpen: false,
  initialDate: () => new Date(),
  initialStartTime: '09:00',
  initialEndTime: '10:00',
  schedule: null,
})

const isEditMode = computed(() => !!props.schedule)

const emit = defineEmits<{
  close: []
  save: [data: EventData]
}>()

const { t } = useTranslation()

// Event data
const title = ref('')
const description = ref('')
const location = ref('')
const isAllDay = ref(false)
const showRecurrence = ref(false)

// Collapsible sections
const showLocation = ref(true) // Default to visible for better UX
const showDescription = ref(false)
const showRecurrenceSection = ref(false)

// Property picker for location
const propertySearchQuery = ref('')
const availableProperties = ref<Property[]>([])
const selectedProperty = ref<Property | null>(null)
const isLoadingProperties = ref(false)
const showPropertyPicker = ref(false)

// Date and time
const selectedDate = ref<Date>(new Date(props.initialDate))
const startTime = ref<string>(props.initialStartTime)
const endTime = ref<string>(props.initialEndTime)
const endDate = ref<Date | null>(null)

// Recurrence
const recurrencePattern = ref<string>('')

// Timezone
// Initial value = browser TZ. On open we upgrade to the agency TZ (from
// GET /tenants/current: localization.timezone → settings.timezone) so schedules
// default to the agency-wide timezone the user actually operates in.
const browserTimezone = (() => {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
})()
const timezone = ref<string>(browserTimezone)

// Schedule definitions
const definitions = ref<ScheduleDefinition[]>([])
const filteredDefinitions = ref<ScheduleDefinition[]>([])
const selectedDefinitionId = ref<string>('')
const selectedCategory = ref<string>('all')
const isLoadingDefinitions = ref(false)
const selectedDefinition = computed(() => {
  return definitions.value.find(d => d.id === selectedDefinitionId.value)
})

// Category filtering removed - using icon chips for common types instead

// Recipients
const recipients = ref<string[]>([])
const availableUsers = ref<Array<{ id: string; name: string; email: string; role: string }>>([])
const isLoadingUsers = ref(false)
const showRecipients = ref(false)

// Check if recipients are required
// The API uses config_schema with "required": true instead of a required_fields array
const isRecipientsRequired = computed(() => {
  const def = selectedDefinition.value
  if (!def) return false

  // Check if required_fields array exists (legacy support)
  if (def.required_fields && Array.isArray(def.required_fields)) {
    return def.required_fields.includes('recipients')
  }

  // Check config_schema for required: true on recipients field
  if (def.config_schema && typeof def.config_schema === 'object') {
    const recipientsField = (def.config_schema as Record<string, unknown>).recipients
    if (recipientsField && typeof recipientsField === 'object') {
      const recipientsConfig = recipientsField as Record<string, unknown>
      return recipientsConfig.required === true
    }
  }

  return false
})

// Calculate end time (default 1 hour after start)
const calculateEndTime = () => {
  if (!isAllDay.value && startTime.value) {
    const timeParts = startTime.value.split(':').map(Number)
    const startHours = timeParts[0] ?? 9
    const startMinutes = timeParts[1] ?? 0
    const startTotalMinutes = startHours * 60 + startMinutes
    const endTotalMinutes = startTotalMinutes + 60 // 1 hour default
    const endHours = Math.floor(endTotalMinutes / 60) % 24
    const endMins = endTotalMinutes % 60
    endTime.value = `${endHours.toString().padStart(2, '0')}:${endMins.toString().padStart(2, '0')}`
  }
}

watch(startTime, () => {
  if (!isAllDay.value) {
    calculateEndTime()
  }
})

watch(isAllDay, (newVal) => {
  if (newVal) {
    endTime.value = ''
  } else {
    calculateEndTime()
  }
})

// Watch for location/description changes to auto-expand
watch(location, (newVal) => {
  if (newVal && newVal.trim() !== '') {
    showLocation.value = true
  }
})

watch(description, (newVal) => {
  if (newVal && newVal.trim() !== '') {
    showDescription.value = true
  }
})

watch(recurrencePattern, (newVal) => {
  if (newVal && newVal.trim() !== '') {
    showRecurrenceSection.value = true
    showRecurrence.value = true
  }
})

// When user expands Recurrence section, set a default cron so "Recurring" is actually sent (builder only emits on user change)
const DEFAULT_RECURRENCE_CRON = '0 9 * * *' // daily at 9:00
watch(showRecurrenceSection, (isExpanded) => {
  if (isExpanded) {
    if (!recurrencePattern.value || recurrencePattern.value.trim() === '') {
      recurrencePattern.value = DEFAULT_RECURRENCE_CRON
    }
    showRecurrence.value = true
  } else {
    recurrencePattern.value = ''
  }
})

// Initialize times
if (props.initialStartTime) {
  startTime.value = props.initialStartTime
}
if (props.initialEndTime) {
  endTime.value = props.initialEndTime
}

interface EventData {
  title: string
  description?: string
  location?: string
  start: string
  end: string
  allDay: boolean
  recurrence?: string
  timezone?: string
  definition_id?: string
  recipients?: string[]
  /** Schedule type from definition (e.g. invoice_generation) for backend config */
  schedule_type?: string
}

const handleSave = () => {
  if (!title.value.trim()) {
    toast.error(t('schedules.validation.nameRequired', 'Name is required'))
    return
  }

  const startDateTime = new Date(selectedDate.value)
  let endDateTime = endDate.value ? new Date(endDate.value) : new Date(selectedDate.value)

  if (!isAllDay.value) {
    const startParts = startTime.value.split(':').map(Number)
    const endParts = endTime.value.split(':').map(Number)
    const startHour = startParts[0] ?? 9
    const startMin = startParts[1] ?? 0
    const endHour = endParts[0] ?? 10
    const endMin = endParts[1] ?? 0

    startDateTime.setHours(startHour, startMin, 0, 0)
    endDateTime.setHours(endHour, endMin, 0, 0)
  } else {
    startDateTime.setHours(0, 0, 0, 0)
    endDateTime.setHours(23, 59, 59, 999)
  }

  // Ensure end is always after start — auto-correct if needed
  if (endDateTime <= startDateTime) {
    endDateTime = new Date(startDateTime)
    endDateTime.setHours(startDateTime.getHours() + 1)
  }

  // Include recurrence if the section is expanded AND a pattern is provided
  // If recurrence section is expanded and has a pattern, it means user wants recurrence
  const hasValidRecurrence = showRecurrenceSection.value && recurrencePattern.value && recurrencePattern.value.trim() !== ''

  if (!selectedDefinitionId.value) {
    toast.error(t('schedules.errors.definitionRequired', 'Please select a schedule type'))
    return
  }

  // Validate recipients if required
  if (isRecipientsRequired.value && recipients.value.length === 0) {
    toast.error(t('schedules.errors.recipientsRequired', 'Please select at least one recipient'))
    return
  }

  const eventData: EventData = {
    title: title.value.trim(),
    description: description.value.trim() || undefined,
    location: location.value.trim() || undefined,
    start: startDateTime.toISOString(),
    end: endDateTime.toISOString(),
    allDay: isAllDay.value,
    recurrence: hasValidRecurrence ? recurrencePattern.value.trim() : undefined,
    timezone: timezone.value,
    definition_id: selectedDefinitionId.value ? selectedDefinitionId.value : undefined,
    recipients: recipients.value.length > 0 ? recipients.value : (isRecipientsRequired.value ? [] : undefined),
    schedule_type: selectedDefinition.value?.schedule_type,
  }
  emit('save', eventData)
}

const handleClose = () => {
  title.value = ''
  description.value = ''
  location.value = ''
  isAllDay.value = false
  showRecurrence.value = false
  recurrencePattern.value = ''
  selectedDate.value = new Date(props.initialDate)
  startTime.value = props.initialStartTime
  endTime.value = props.initialEndTime
  endDate.value = null
  showLocation.value = true
  showDescription.value = false
  showRecurrenceSection.value = false
  selectedDefinitionId.value = ''
  selectedCategory.value = 'all'
  recipients.value = []
  showRecipients.value = false
  propertySearchQuery.value = ''
  selectedProperty.value = null
  availableProperties.value = []
  showPropertyPicker.value = false
  notifyViaEmail.value = false
  notifyOwner.value = false
  notifyTenant.value = false
  emit('close')
}

// Filter definitions by category
const filterDefinitions = () => {
  if (selectedCategory.value === 'all') {
    filteredDefinitions.value = definitions.value
  } else {
    filteredDefinitions.value = definitions.value.filter(
      def => def.category === selectedCategory.value
    )
  }
  // Auto-select first definition if available and none selected
  if (filteredDefinitions.value.length > 0 && !selectedDefinitionId.value) {
    const firstDef = filteredDefinitions.value[0]
    if (firstDef?.id) {
      selectedDefinitionId.value = firstDef.id
    }
  }
}

// Watch category changes
watch(selectedCategory, () => {
  filterDefinitions()
})

// Load schedule definitions
const loadDefinitions = async () => {
  isLoadingDefinitions.value = true
  try {
    const response = await schedulesApi.getScheduleDefinitions({ active_only: true })
      definitions.value = response.data.definitions || []
      filterDefinitions()

    // After loading definitions, check if current selection requires recipients
    if (selectedDefinitionId.value) {
      setTimeout(() => {
        const def = selectedDefinition.value
        if (def && isRecipientsRequired.value) {
          showRecipients.value = true
          if (availableUsers.value.length === 0) {
            loadUsers()
          }
        }
      }, 100)
    }
  } catch (error) {
    console.error('Failed to load schedule definitions:', error)
  } finally {
    isLoadingDefinitions.value = false
  }
}

// Load users for recipients
const loadUsers = async () => {
  isLoadingUsers.value = true
  try {
    const response = await apiClient.get('/users', {
      params: {
        page: 1,
        page_size: 100,
      },
    })

    const responseData = response.data?.data || response.data
    const usersData = responseData.data || responseData.users || []

    availableUsers.value = usersData.map((user: Record<string, unknown>) => {
      const roles = Array.isArray(user.roles) ? user.roles : []
      const firstName = (user.first_name as string) || (user.firstName as string) || ''
      const lastName = (user.last_name as string) || (user.lastName as string) || ''
      const name = `${firstName} ${lastName}`.trim() || (user.email as string) || ''

      return {
        id: (user.id as string) || '',
        name,
        email: (user.email as string) || '',
        role: (user.primary_role as string) || (roles[0] as string) || 'User',
      }
    })
  } catch (error) {
    console.error('Failed to load users:', error)
    availableUsers.value = []
  } finally {
    isLoadingUsers.value = false
  }
}

// Handle definition change
const handleDefinitionChange = (value: unknown) => {
  const newDefinitionId = String(value || '')
  selectedDefinitionId.value = newDefinitionId


  // Use nextTick to ensure computed is updated
  setTimeout(() => {
    const def = selectedDefinition.value
    const requires = isRecipientsRequired.value


    if (def && requires) {
      showRecipients.value = true
      // Always load users when recipients are required
      if (availableUsers.value.length === 0) {
        loadUsers()
      }
    } else {
      // Only hide if not required - allow optional recipients
      if (!requires) {
        showRecipients.value = false
        recipients.value = []
      }
    }
  }, 100) // Increased timeout to ensure computed updates
}

// Watch for definition changes to check if recipients are required
watch(selectedDefinitionId, (id) => {
  if (id && selectedDefinition.value) {
    if (isRecipientsRequired.value) {
      showRecipients.value = true
      // Always load users when recipients are required
      if (availableUsers.value.length === 0) {
        loadUsers()
      }
    } else {
      // Only hide if not required - allow optional recipients
      if (!isRecipientsRequired.value) {
        showRecipients.value = false
        recipients.value = []
      }
    }
  }
})

// Also watch the selectedDefinition computed to catch changes
  watch(selectedDefinition, (def) => {

  if (def) {
    // Check config_schema for required: true on recipients
    let requires = false
    if (def.required_fields && Array.isArray(def.required_fields)) {
      requires = def.required_fields.includes('recipients')
    } else if (def.config_schema && typeof def.config_schema === 'object') {
      const recipientsField = (def.config_schema as Record<string, unknown>).recipients
      if (recipientsField && typeof recipientsField === 'object') {
        const recipientsConfig = recipientsField as Record<string, unknown>
        requires = recipientsConfig.required === true
      }
    }
    if (requires) {
      showRecipients.value = true
      // Always load users when recipients are required
      if (availableUsers.value.length === 0) {
        loadUsers()
      }
    } else {
      // Only hide if not required - allow optional recipients
      showRecipients.value = false
      recipients.value = []
    }
  }
}, { immediate: true })

// Load schedule data when editing
watch([() => props.isOpen, () => props.schedule], ([isOpen, schedule]) => {
  if (isOpen) {
    loadDefinitions()
    if (schedule) {
      loadScheduleData(schedule)
    } else {
      // Reset form when creating new schedule
      recipients.value = []
      showRecipients.value = false
    }
  }
})

// Load schedule data into form
const loadScheduleData = (schedule: TenantSchedule) => {
  title.value = schedule.name || schedule.event_title || ''
  description.value = schedule.description || schedule.event_description || ''
  location.value = schedule.event_location || ''
  isAllDay.value = schedule.is_all_day || false

  // ---- Stale root-date workaround (GH #394) ----
  // After a reschedule, the backend only updates `config.start_date` /
  // `config.end_date`. The root-level `event_start_time` / `event_end_time` /
  // `start_date` / `end_date` columns stay stale. For calendar-event
  // schedules we prefer the config-level values so the edit form pre-fills
  // with the user's most recent edit, not the original create-time values.
  const configObj =
    schedule.config && typeof schedule.config === 'object'
      ? (schedule.config as Record<string, unknown>)
      : null
  const configStart = typeof configObj?.start_date === 'string' ? configObj.start_date : undefined
  const configEnd = typeof configObj?.end_date === 'string' ? configObj.end_date : undefined
  const isCalendarEvent =
    schedule.is_calendar_event === true ||
    schedule.occurrence_type === 'one_time' ||
    !!schedule.calendar_event_type

  const resolvedStart = (isCalendarEvent && configStart) || schedule.event_start_time || (isCalendarEvent ? undefined : schedule.start_date)
  const resolvedEnd = (isCalendarEvent && configEnd) || schedule.event_end_time || (isCalendarEvent ? undefined : schedule.end_date)

  // Set dates and times
  if (resolvedStart) {
    const startDate = new Date(resolvedStart)
    selectedDate.value = startDate
    if (!isAllDay.value) {
      startTime.value = `${startDate.getHours().toString().padStart(2, '0')}:${startDate.getMinutes().toString().padStart(2, '0')}`
    }
  } else if (schedule.start_date) {
    selectedDate.value = new Date(schedule.start_date)
  }

  if (resolvedEnd) {
    const endDateObj = new Date(resolvedEnd)
    if (isAllDay.value) {
      endDate.value = endDateObj
    } else {
      endTime.value = `${endDateObj.getHours().toString().padStart(2, '0')}:${endDateObj.getMinutes().toString().padStart(2, '0')}`
    }
  } else if (schedule.end_date) {
    endDate.value = new Date(schedule.end_date)
  }

  // Set recurrence
  if (schedule.cron_expression && schedule.cron_expression.trim() !== '') {
    recurrencePattern.value = schedule.cron_expression
    showRecurrenceSection.value = true
    showRecurrence.value = true
  }

  // Set timezone
  if (schedule.timezone) {
    timezone.value = schedule.timezone
  }

  // Set definition
  if (schedule.schedule_definition_id) {
    selectedDefinitionId.value = schedule.schedule_definition_id
  }

  // Set recipients from config
  if (schedule.config && schedule.config.recipients) {
    const configRecipients = schedule.config.recipients
    if (Array.isArray(configRecipients)) {
      recipients.value = configRecipients.map((r: unknown) => String(r))
      showRecipients.value = true
    }
  }
}

// Load the agency TZ once and upgrade the default, but never stomp on
// a TZ the user has explicitly picked or one carried by an existing schedule.
const applyTenantTimezone = async () => {
  try {
    const tenant = await getCurrentTenant()
    const tenantTz = getTenantTimezone(tenant)
    if (tenantTz && timezone.value === browserTimezone) {
      timezone.value = tenantTz
    }
  } catch (error) {
    console.warn('Could not load tenant timezone for calendar event modal.', error)
  }
}

onMounted(() => {
  if (props.isOpen) {
    loadDefinitions()
    if (props.schedule) {
      loadScheduleData(props.schedule)
    } else {
      // Only seed the default TZ when creating a new event; edits keep the
      // schedule's own timezone so we don't silently shift stored times.
      void applyTenantTimezone()
    }
  }
})

// Date input handlers
// Computed properties for DatePicker (converts Date to/from YYYY-MM-DD string)
const selectedDateString = computed({
  get: () => {
    if (!selectedDate.value) return ''
    const year = selectedDate.value.getFullYear()
    const month = String(selectedDate.value.getMonth() + 1).padStart(2, '0')
    const day = String(selectedDate.value.getDate()).padStart(2, '0')
    return `${year}-${month}-${day}`
  },
  set: (value: string) => {
    if (value) {
      selectedDate.value = new Date(value + 'T00:00:00')
    }
  }
})

const endDateString = computed({
  get: () => {
    if (!endDate.value) return ''
    const year = endDate.value.getFullYear()
    const month = String(endDate.value.getMonth() + 1).padStart(2, '0')
    const day = String(endDate.value.getDate()).padStart(2, '0')
    return `${year}-${month}-${day}`
  },
  set: (value: string) => {
    if (value) {
      endDate.value = new Date(value + 'T00:00:00')
    } else {
      endDate.value = null
    }
  }
})

// Calculate duration for tooltip
const duration = computed(() => {
  if (isAllDay.value) return null
  if (!startTime.value || !endTime.value) return null

  const startParts = startTime.value.split(':').map(Number)
  const endParts = endTime.value.split(':').map(Number)
  const startMinutes = (startParts[0] || 0) * 60 + (startParts[1] || 0)
  const endMinutes = (endParts[0] || 0) * 60 + (endParts[1] || 0)

  let diffMinutes = endMinutes - startMinutes
  if (diffMinutes < 0) diffMinutes += 24 * 60 // Handle next day

  const hours = Math.floor(diffMinutes / 60)
  const minutes = diffMinutes % 60

  if (hours === 0) return `${minutes} mins`
  if (minutes === 0) return `${hours} ${hours === 1 ? 'hour' : 'hours'}`
  return `${hours}h ${minutes}m`
})

// Dynamic placeholder based on schedule type
const eventTitlePlaceholder = computed(() => {
  if (!selectedDefinition.value) {
    return t('schedules.eventTitlePlaceholder', 'Enter event title')
  }

  const defName = selectedDefinition.value.name?.toLowerCase() || ''
  const defType = selectedDefinition.value.schedule_type?.toLowerCase() || ''

  if (defName.includes('maintenance') || defType.includes('maintenance')) {
    return t('schedules.placeholders.maintenance', 'e.g., Fix leaking tap in Unit 4B')
  }
  if (defName.includes('showing') || defType.includes('showing') || defName.includes('visit')) {
    return t('schedules.placeholders.showing', 'e.g., Property viewing with prospective tenant')
  }
  if (defName.includes('closing') || defType.includes('closing')) {
    return t('schedules.placeholders.closing', 'e.g., Final walkthrough with Mr. Diop')
  }
  if (defName.includes('inspection') || defType.includes('inspection')) {
    return t('schedules.placeholders.inspection', 'e.g., Monthly property inspection')
  }

  return t('schedules.eventTitlePlaceholder', 'Enter event title')
})

// Email notification toggle
const notifyViaEmail = ref(false)
const notifyOwner = ref(false)
const notifyTenant = ref(false)

// Load properties for searchable picker
const loadProperties = async (query: string = '') => {
  if (query.length < 2 && !query) {
    availableProperties.value = []
    return
  }

  isLoadingProperties.value = true
  try {
    const response = await propertyApi.getProperties({
      search: query,
      page: 1,
      page_size: 10,
    })
    availableProperties.value = response.data.properties || []
  } catch (error) {
    console.error('Failed to load properties:', error)
    availableProperties.value = []
  } finally {
    isLoadingProperties.value = false
  }
}

// Watch property search query
watch(propertySearchQuery, (newQuery) => {
  if (newQuery.trim()) {
    loadProperties(newQuery)
    showPropertyPicker.value = true
  } else {
    showPropertyPicker.value = false
    availableProperties.value = []
  }
})

// Select property
const selectProperty = (property: Property) => {
  selectedProperty.value = property
  location.value = property.title || ''
  if (property.address) {
    const addr = property.address
    const fullAddress = [addr.street, addr.city, addr.district, addr.country].filter(Boolean).join(', ')
    if (fullAddress) {
      location.value = `${location.value}${location.value ? ' - ' : ''}${fullAddress}`
    }
  }
  propertySearchQuery.value = property.title || ''
  showPropertyPicker.value = false
  availableProperties.value = []
}

// Helper function to translate schedule type name
const getTranslatedScheduleName = (def: ScheduleDefinition): string => {
  if (!def || !def.schedule_type) return def?.name || ''
  const translationKey = `schedules.types.${def.schedule_type}`
  const translated = t(translationKey, def.name)
  // If translation returns the key (no translation found), use the original name
  // i18next returns the key if translation is missing, so check if it's different
  return translated && translated !== translationKey ? translated : def.name
}

// Helper function to translate schedule type description
const getTranslatedScheduleDescription = (def: ScheduleDefinition): string => {
  if (!def || !def.schedule_type) return def?.description || ''
  const translationKey = `schedules.typeDescriptions.${def.schedule_type}`
  const translated = t(translationKey, def.description)
  // If translation returns the key (no translation found), use the original description
  return translated && translated !== translationKey ? translated : def.description
}

// Get common schedule types for icon chips (most frequently used)
const commonScheduleTypes = computed(() => {
  const common = filteredDefinitions.value
    .filter(def => {
      const name = def.name?.toLowerCase() || ''
      const type = def.schedule_type?.toLowerCase() || ''
      return name.includes('maintenance') ||
             name.includes('showing') ||
             name.includes('visit') ||
             name.includes('inspection') ||
             name.includes('closing') ||
             type.includes('maintenance') ||
             type.includes('showing')
    })
    .slice(0, 4) // Top 4 most common

  return common.map(def => ({
    id: def.id,
    name: getTranslatedScheduleName(def),
    icon: getScheduleIcon(def),
    color: getScheduleColor(def),
  }))
})

const getScheduleIcon = (def: ScheduleDefinition) => {
  const name = def.name?.toLowerCase() || ''
  const type = def.schedule_type?.toLowerCase() || ''
  if (name.includes('maintenance') || type.includes('maintenance')) return Wrench
  if (name.includes('showing') || name.includes('visit') || type.includes('showing')) return Home
  if (name.includes('closing')) return Handshake
  return Calendar
}

const getScheduleColor = (def: ScheduleDefinition) => {
  const name = def.name?.toLowerCase() || ''
  const type = def.schedule_type?.toLowerCase() || ''
  if (name.includes('maintenance') || type.includes('maintenance')) return 'amber'
  if (name.includes('showing') || name.includes('visit') || type.includes('showing')) return 'blue'
  if (name.includes('closing')) return 'blue'
  return 'slate'
}

const isFormValid = computed(() => {
  return title.value.trim() !== '' && selectedDefinitionId.value !== '' && (!isRecipientsRequired.value || recipients.value.length > 0)
})
</script>

<template>
  <!-- Overlay -->
  <div v-if="isOpen" class="fixed inset-0 bg-black/50 z-50 transition-opacity" @click="handleClose"></div>

  <!-- Drawer -->
  <div
    :class="[
      'fixed right-0 top-0 h-full w-full sm:max-w-[520px] bg-white border-l border-zinc-200 shadow-lg z-50 transition-transform duration-300 ease-in-out overflow-y-auto',
      isOpen ? 'translate-x-0' : 'translate-x-full',
    ]"
    @click.stop
  >
    <div class="flex flex-col h-full">
      <!-- Header -->
      <div class="flex items-center justify-between p-5 border-b border-zinc-100 shrink-0">
        <div class="flex-1 min-w-0">
          <h2 class="text-lg font-semibold text-zinc-900">
            {{ isEditMode ? t('schedules.editEvent', 'Edit Event') : t('schedules.createEvent', 'Create Event') }}
          </h2>
          <p class="text-xs text-zinc-400 italic mt-0.5">
            {{ selectedDefinition ? getTranslatedScheduleDescription(selectedDefinition) : (isEditMode ? t('schedules.editEventDescription', 'Update the schedule event. Modify recurrence to change the pattern.') : t('schedules.createEventDescription', 'Create a new schedule event. Add recurrence to make it recurring.')) }}
          </p>
        </div>
        <button @click="handleClose" class="p-2 hover:bg-zinc-100 rounded-xl transition-colors shrink-0 ml-3">
          <X class="w-5 h-5 text-zinc-500" />
        </button>
      </div>

      <!-- Content -->
      <div class="flex-1 overflow-y-auto p-5" @click="showPropertyPicker = false">
        <form @submit.prevent="handleSave" class="space-y-5" @click.stop>
          <!-- Schedule Type Hero - Icon Chips for Common Types -->
          <div class="space-y-2.5">
            <Label class="text-xs font-medium text-zinc-500">{{ t('schedules.form.definition', 'Schedule Type') }} *</Label>

            <!-- Icon Chips for Common Types -->
            <div v-if="commonScheduleTypes.length > 0 && !isLoadingDefinitions" class="grid grid-cols-2 gap-2">
              <button
                v-for="type in commonScheduleTypes"
                :key="type.id"
                type="button"
                @click="handleDefinitionChange(type.id)"
                :class="[
                  'flex items-center gap-2 px-3 py-2.5 rounded-xl border transition-all',
                  selectedDefinitionId === type.id
                    ? 'border-primary-200 bg-primary-50 text-primary-700 shadow-sm'
                    : 'border-zinc-200 bg-white hover:bg-zinc-50 text-zinc-900'
                ]"
              >
                <component :is="type.icon" :class="['w-4 h-4 shrink-0', selectedDefinitionId === type.id ? `text-${type.color}-600` : 'text-zinc-500']" />
                <span class="text-xs font-medium truncate">{{ type.name }}</span>
              </button>
            </div>

            <!-- Fallback Dropdown for Other Types -->
            <Select
              :model-value="selectedDefinitionId"
              @update:model-value="handleDefinitionChange"
              :disabled="isLoadingDefinitions"
            >
              <SelectTrigger id="definition-id" class="w-full h-11">
                <SelectValue :placeholder="isLoadingDefinitions ? t('common.labels.loading', 'Loading...') : (commonScheduleTypes.length > 0 ? t('schedules.form.selectOtherType', 'Other types...') : t('schedules.form.selectDefinition', 'Select a schedule type...'))" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem
                  v-for="def in filteredDefinitions.filter(d => !commonScheduleTypes.find(ct => ct.id === d.id))"
                  :key="def.id"
                  :value="def.id"
                >
                  {{ getTranslatedScheduleName(def) }} - {{ getTranslatedScheduleDescription(def) }}
                </SelectItem>
              </SelectContent>
            </Select>

            <p v-if="filteredDefinitions.length === 0 && !isLoadingDefinitions" class="text-xs text-zinc-500 mt-1">
              {{ t('schedules.form.noDefinitionsInCategory', 'No schedule types available in this category') }}
            </p>
            <p v-if="isRecipientsRequired" class="text-xs text-primary font-medium mt-1">
              {{ t('schedules.form.recipientsRequired', 'Recipients are required for this schedule type') }}
            </p>
          </div>

          <!-- Title - Always visible -->
          <div class="space-y-2">
            <Label for="event-title" class="text-xs font-medium text-zinc-500">{{ t('schedules.eventTitle', 'Event Title') }}</Label>
            <Input
              id="event-title"
              v-model="title"
              :placeholder="eventTitlePlaceholder"
              required
              autofocus
              class="h-11 text-sm"
            />
          </div>

          <!-- Time-Strip Layout -->
          <div class="space-y-3">
            <Label class="text-xs font-medium text-zinc-500 flex items-center gap-2">
              <Calendar class="w-3.5 h-3.5" />
              {{ t('schedules.dateAndTime', 'Date & Time') }}
            </Label>

            <!-- Row 1: Start Date | Start Time -->
            <div class="grid grid-cols-2 gap-3">
              <div class="space-y-1.5">
                <Label for="start-date" class="text-xs font-medium text-zinc-500">{{ t('schedules.startDate', 'Start Date') }}</Label>
                <DatePicker
                  id="start-date"
                  v-model="selectedDateString"
                  :placeholder="t('schedules.selectStartDate', 'Select start date')"
                  required
                  class="h-11 text-sm"
                />
              </div>
              <div v-if="!isAllDay" class="space-y-1.5">
                <Label for="start-time" class="text-xs font-medium text-zinc-500">{{ t('schedules.startTime', 'Start Time') }}</Label>
                <Input
                  id="start-time"
                  type="time"
                  v-model="startTime"
                  @change="calculateEndTime"
                  required
                  class="h-11 text-sm"
                />
              </div>
            </div>

            <!-- Row 2: End Date (if all day) | End Time (if not all day) with Duration Badge -->
            <div v-if="!isAllDay" class="grid grid-cols-2 gap-3">
              <div class="space-y-1.5">
                <Label for="end-time" class="text-xs font-medium text-zinc-500 flex items-center gap-2">
                  {{ t('schedules.endTime', 'End Time') }}
                  <span v-if="duration" class="text-xs font-normal text-zinc-400 bg-zinc-100 px-1.5 py-0.5 rounded">
                    {{ duration }}
                  </span>
                </Label>
                <Input
                  id="end-time"
                  type="time"
                  v-model="endTime"
                  required
                  class="h-11 text-sm"
                />
              </div>
            </div>

            <div v-if="isAllDay" class="grid grid-cols-2 gap-3">
              <div class="space-y-1.5">
                <Label for="end-date" class="text-xs font-medium text-zinc-500">{{ t('schedules.endDate', 'End Date') }}</Label>
                <DatePicker
                  id="end-date"
                  v-model="endDateString"
                  :min="selectedDateString || undefined"
                  :placeholder="t('schedules.selectEndDate', 'Select end date')"
                  class="h-11 text-sm"
                />
              </div>
            </div>

            <!-- All Day Toggle -->
            <div class="pt-1">
              <div class="flex items-center space-x-2">
                <Checkbox id="all-day" :checked="isAllDay" @update:checked="(val: boolean) => { isAllDay = val }" />
                <Label for="all-day" class="cursor-pointer text-xs font-medium text-zinc-900">
                  {{ t('schedules.allDay', 'All day') }}
                </Label>
              </div>
            </div>
          </div>

          <!-- Location Section - Searchable Property Picker -->
          <div class="space-y-2">
            <Label class="text-xs font-medium text-zinc-500 flex items-center gap-2">
              <MapPin class="w-3.5 h-3.5" />
              {{ t('schedules.addLocation', 'Location') }}
              <span class="text-xs font-normal text-zinc-400">({{ t('common.optional', 'Optional') }})</span>
            </Label>

            <div class="relative">
              <div class="relative">
                <Input
                  id="location"
                  v-model="propertySearchQuery"
                  :placeholder="t('schedules.addLocationPlaceholder', 'Search for property...')"
                  class="h-11 text-sm"
                  @focus="showPropertyPicker = true"
                />
              </div>

              <!-- Property Picker Dropdown -->
              <div
                v-if="showPropertyPicker && (availableProperties.length > 0 || isLoadingProperties)"
                class="absolute z-10 w-full mt-1 bg-white border border-zinc-200 rounded-2xl shadow-lg max-h-60 overflow-y-auto"
              >
                <div v-if="isLoadingProperties" class="p-3 text-xs text-zinc-500 text-center">
                  {{ t('common.loading', 'Loading...') }}
                </div>
                <button
                  v-for="property in availableProperties"
                  :key="property.id"
                  type="button"
                  @click="selectProperty(property)"
                  class="w-full px-3 py-2.5 text-left hover:bg-zinc-100/50 transition-colors border-b border-zinc-200 last:border-b-0"
                >
                  <div class="font-medium text-sm text-zinc-900">{{ property.title }}</div>
                  <div v-if="property.address" class="text-xs text-zinc-500 mt-0.5">
                    {{ [property.address.street, property.address.city].filter(Boolean).join(', ') }}
                  </div>
                </button>
              </div>
            </div>

            <!-- Manual location input fallback -->
            <div v-if="selectedProperty || location" class="mt-2">
              <Input
                v-model="location"
                :placeholder="t('schedules.addLocationPlaceholderManual', 'Or enter address manually...')"
                class="h-11 text-sm"
              />
            </div>
          </div>

          <!-- Description Section -->
          <div class="space-y-2">
            <button
              type="button"
              @click="showDescription = !showDescription"
              class="w-full flex items-center justify-between text-xs font-medium text-zinc-500 hover:text-zinc-900 transition-colors"
            >
              <span>{{ t('schedules.addDescription', 'Description') }}</span>
              <component :is="showDescription ? ChevronUp : ChevronDown" class="w-3.5 h-3.5 text-zinc-400" />
            </button>
            <div v-if="showDescription" class="mt-2">
              <textarea
                id="description"
                v-model="description"
                :placeholder="t('schedules.addDescriptionPlaceholder', 'Enter description (optional)')"
                rows="3"
                class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2.5 text-sm placeholder:text-zinc-400 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/20 focus-visible:border-primary-500 resize-none"
              />
            </div>
          </div>

          <!-- Recipients Section (if required) -->
          <div
            v-if="selectedDefinition && (isRecipientsRequired || showRecipients)"
            class="border-t border-zinc-100 pt-3 mt-3"
            :key="`recipients-${selectedDefinitionId}-${isRecipientsRequired}`"
          >
            <div class="space-y-2">
              <Label for="recipients" class="text-sm font-medium text-zinc-700">
                {{ t('schedules.form.recipients', 'Recipients') }}
                <span v-if="isRecipientsRequired" class="text-red-500">*</span>
              </Label>
              <p v-if="isRecipientsRequired" class="text-xs text-primary font-medium">
                {{ t('schedules.form.recipientsRequired', 'Recipients are required for this schedule type') }}
              </p>
              <div class="space-y-2 max-h-48 overflow-y-auto border border-zinc-200 rounded-lg p-2">
                <div
                  v-for="user in availableUsers"
                  :key="user.id"
                  class="flex items-center space-x-2 p-2 hover:bg-zinc-50 rounded"
                >
                  <input
                    type="checkbox"
                    :id="`recipient-${user.id}`"
                    :value="user.id"
                    v-model="recipients"
                    class="w-4 h-4 text-primary border-zinc-200 rounded focus:ring-primary-500"
                  />
                  <label
                    :for="`recipient-${user.id}`"
                    class="flex-1 text-sm text-zinc-700 cursor-pointer"
                  >
                    <div class="font-medium">{{ user.name }}</div>
                    <div class="text-xs text-zinc-500">{{ user.email }} - {{ user.role }}</div>
                  </label>
                </div>
                <p v-if="availableUsers.length === 0 && !isLoadingUsers" class="text-xs text-zinc-500 text-center py-2">
                  {{ t('schedules.form.noUsersAvailable', 'No users available') }}
                </p>
                <p v-if="isLoadingUsers" class="text-xs text-zinc-500 text-center py-2">
                  {{ t('common.loading', 'Loading...') }}
                </p>
              </div>
              <p v-if="recipients.length > 0" class="text-xs text-primary font-medium">
                {{ t('schedules.form.selectedRecipients', 'Selected: {count} recipient(s)', { count: recipients.length }) }}
              </p>
              <p v-if="recipients.length === 0 && !isLoadingUsers && isRecipientsRequired" class="text-xs text-red-600 font-medium">
                {{ t('schedules.form.selectAtLeastOneRecipient', 'Please select at least one recipient') }}
              </p>
            </div>
          </div>

          <!-- Email Notification Toggle -->
          <div class="space-y-3 pt-2 border-t border-zinc-200">
            <div class="flex items-center space-x-2">
              <Checkbox id="notify-email" :checked="notifyViaEmail" @update:checked="(val: boolean) => { notifyViaEmail = val }" />
              <Label for="notify-email" class="cursor-pointer text-xs font-medium text-zinc-900 flex items-center gap-2">
                <Mail class="w-3.5 h-3.5" />
                {{ t('schedules.notifyViaEmail', 'Notify Owner/Tenant via Email') }}
              </Label>
            </div>
            <div v-if="notifyViaEmail" class="pl-6 space-y-2">
              <div class="flex items-center space-x-2">
                <Checkbox id="notify-owner" :checked="notifyOwner" @update:checked="(val: boolean) => { notifyOwner = val }" />
                <Label for="notify-owner" class="cursor-pointer text-xs text-zinc-900">
                  {{ t('schedules.notifyOwner', 'Notify Owner') }}
                </Label>
              </div>
              <div class="flex items-center space-x-2">
                <Checkbox id="notify-tenant" :checked="notifyTenant" @update:checked="(val: boolean) => { notifyTenant = val }" />
                <Label for="notify-tenant" class="cursor-pointer text-xs text-zinc-900">
                  {{ t('schedules.notifyTenant', 'Notify Tenant') }}
                </Label>
              </div>
            </div>
          </div>

          <!-- Collapsible Recurrence Section -->
          <div class="space-y-2 pt-2 border-t border-zinc-200">
            <button
              type="button"
              @click="showRecurrenceSection = !showRecurrenceSection"
              class="w-full flex items-center justify-between text-xs font-medium text-zinc-500 hover:text-zinc-900 transition-colors"
            >
              <div class="flex items-center gap-2">
                <Repeat class="w-3.5 h-3.5" />
                <span>{{ t('schedules.recurrence', 'Recurrence') }}</span>
                <span class="text-xs font-normal text-zinc-400">({{ t('common.optional', 'Optional') }})</span>
              </div>
              <component :is="showRecurrenceSection ? ChevronUp : ChevronDown" class="w-3.5 h-3.5 text-zinc-400" />
            </button>
            <div v-if="showRecurrenceSection" class="mt-2 space-y-2">
              <p class="text-xs text-zinc-500">
                {{ t('schedules.recurrenceDescription', 'Set up a recurrence pattern for this event. Leave empty for a one-time event.') }}
              </p>
              <div @click="showRecurrence = true" @focus="showRecurrence = true">
                <CronExpressionBuilder
                  :model-value="recurrencePattern"
                  @update:model-value="(value: string) => {
                    recurrencePattern = value
                    if (value && value.trim() !== '') {
                      showRecurrence = true
                    }
                  }"
                />
              </div>
            </div>
          </div>
        </form>
      </div>

      <!-- Footer - Right-Aligned Compact Buttons -->
      <div class="p-5 border-t border-zinc-200 bg-zinc-50 shrink-0">
        <div class="flex items-center justify-end gap-2">
          <button
            type="button"
            @click="handleClose"
            class="px-4 py-2 rounded-2xl border border-zinc-200 hover:bg-zinc-100 transition-colors text-xs font-medium text-zinc-900"
          >
            {{ t('common.cancel', 'Cancel') }}
          </button>
          <button
            type="button"
            @click="handleSave"
            :disabled="!isFormValid"
            class="px-4 py-2 rounded-2xl bg-primary text-white hover:bg-primary-700 transition-colors text-xs font-medium disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ isEditMode ? t('common.update', 'Update') : t('common.save', 'Save') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* Custom scrollbar for the form content */
.overflow-y-auto::-webkit-scrollbar {
  width: 6px;
}

.overflow-y-auto::-webkit-scrollbar-track {
  background: transparent;
}

.overflow-y-auto::-webkit-scrollbar-thumb {
  background: #cbd5e1;
  border-radius: 3px;
}

.overflow-y-auto::-webkit-scrollbar-thumb:hover {
  background: #94a3b8;
}

/* Ensure drawer slides in from right on mobile too */
@media (max-width: 640px) {
  .sm\:max-w-\[520px\] {
    max-width: 100%;
  }
}
</style>
