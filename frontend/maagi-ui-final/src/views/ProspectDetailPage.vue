<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useFormatting } from '@/composables/useFormatting'
import { prospectApi } from '@/services/prospectApi'
import { propertyApi } from '@/services/propertyApi'
import { documentApi } from '@/services/documentApi'
import type {
  Prospect,
  ApplicationReference,
  VettingStatusResponse,
  SubmitApplicationPayload,
} from '@/services/prospectApi'
import type { Property } from '@/types'
import Icon from '@/components/ui/Icon.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { toast } from '@/utils/toast'
import ScheduleVisitModal from '@/components/prospects/ScheduleVisitModal.vue'
import EntityDocumentsSection from '@/components/documents/EntityDocumentsSection.vue'
import CaptureVisitResultModal from '@/components/prospects/CaptureVisitResultModal.vue'
import ProspectApproveModal from '@/components/prospects/ProspectApproveModal.vue'
import PromoteToRenterModal from '@/components/prospects/PromoteToRenterModal.vue'
import ScheduleCalendar from '@/components/schedules/ScheduleCalendar.vue'
import GoogleCalendarEventModal from '@/components/schedules/GoogleCalendarEventModal.vue'
import { schedulesApi } from '@/services/schedulesApi'
import teamInvitationApi from '@/services/teamInvitationApi'
import type { TenantSchedule, ScheduleDefinition, CreateCalendarEventRequest } from '@/types/schedule'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useWorkflow } from '@/composables/useWorkflow'
import RecordPaymentWizard from '@/components/payments/RecordPaymentWizard.vue'
import PropertyPickerSheet from '@/components/properties/PropertyPickerSheet.vue'
import StartVettingModal from '@/components/prospects/StartVettingModal.vue'
import ProspectDocumentReadyModal from '@/components/prospects/ProspectDocumentReadyModal.vue'
import { waitForProspectDocument } from '@/composables/useProspectDocumentWait'
import { workflowConfigApi } from '@/services/workflowConfigApi'
import type { GeneratedDocument } from '@/services/documentApi'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const { can } = useRolePermissions()
const canCreateSchedule = computed(() => can('schedules:*') || can('schedules:write'))
const { dateLong, currency: formatCurrency } = useFormatting()

const prospect = ref<Prospect | null>(null)
const isLoading = ref(true)

// Full-page busy state shown while a CTA (Approve, Continue setup, Schedule
// inspection, Promote to Renter, etc.) is in flight. Holds the action's label
// so the overlay can describe what's happening; null when idle.
const ctaBusyLabel = ref<string | null>(null)
const isCtaBusy = computed(() => ctaBusyLabel.value !== null)

/**
 * Wrap a CTA click so the page shows a full-screen loading overlay until the
 * action resolves. Disables every CTA via the same `isCtaBusy` flag, which
 * prevents double-submits even if the user clicks a sibling button.
 */
async function runCtaAction(label: string, fn: () => unknown | Promise<unknown>) {
  if (ctaBusyLabel.value !== null) return
  ctaBusyLabel.value = label
  try {
    await Promise.resolve(fn())
  } finally {
    ctaBusyLabel.value = null
  }
}

import type { ActionItem } from '@/components/ui/ActionsMenu.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'


const showScheduleVisitModal = ref(false)
const showCaptureVisitResultModal = ref(false)
const showApproveModal = ref(false)
const showStartVettingModal = ref(false)
const isStartingVetting = ref(false)
const showPromoteToRenterModal = ref(false)

// PoC-parity: after `approve` / `create_lease` the backend's StageDocumentGenerator
// adapter auto-produces a document (proforma / first invoice). We open a modal
// in "generating…" state, listen on WebSocket for `document.generated` (10s
// timeout that falls back to polling /documents?related_entity=prospect:<id>),
// then swap in the PDF preview when the doc lands.
const showDocumentReadyModal = ref(false)
const isDocumentGenerating = ref(false)
const generatedDocuments = ref<GeneratedDocument[]>([])
type DocumentContext = 'approval' | 'lease_created'
const documentContext = ref<DocumentContext>('approval')
const showRecordPaymentModal = ref(false)

// Inline "set monthly rent" modal — opens during the Create Lease flow when
// the prospect has no budget_range.max set. Backend's createDraftLeaseForProspect
// reads monthlyRent from prospect.budget_range.max (or .min) and rejects 0,
// so we collect it inline before firing the transition.
const showSetRentModal = ref(false)
const setRentAmount = ref('')
const setRentCurrency = ref('XOF')
// Where to resume from after the operator sets the monthly rent. The same
// inline rent modal is used by two flows now: the existing create_lease
// retry, and the new pre-approve precheck (so the proforma assembler has a
// real rent figure instead of rendering 0 XOF — issue #512 follow-up).
const setRentContext = ref<'create_lease' | 'approve'>('create_lease')
const isSettingRent = ref(false)

// Workflow composable — loads the tenant-effective list of next actions for
// this prospect. Powers post-approval action buttons (Record Payment,
// advance_to_pre_delivery, advance_to_delivering, advance_to_keys_handed_over)
// driven by the backend's prospect_to_renter workflow definition.
const {
  canPerformAction,
  availableActions,
  loadTransitions,
  executeTransition,
} = useWorkflow('prospect_to_renter')
const selectedVisitId = ref<string | null>(null)
const selectedPropertyName = ref<string>('')

// Schedules
const schedules = ref<TenantSchedule[]>([])
const scheduleDefinitions = ref<ScheduleDefinition[]>([])
const isLoadingSchedules = ref(false)
const showCreateScheduleModal = ref(false)
const selectedSchedule = ref<TenantSchedule | null>(null)
const showScheduleDetailModal = ref(false)
const calendarView = ref<'calendar' | 'list'>('calendar')
const activeTab = ref<'overview' | 'schedules' | 'vetting' | 'documents'>('overview')

// Vetting pipeline
const vettingStatus = ref<VettingStatusResponse | null>(null)
const isLoadingVetting = ref(false)
const showSubmitApplicationModal = ref(false)
const isSubmittingApplication = ref(false)
const submitAppForm = ref<SubmitApplicationPayload>({
  personal_info: { date_of_birth: '' },
  employment_info: { employment_status: '' },
  // years_known is intentionally undefined (not 0) so the numeric input
  // renders empty with its placeholder instead of a literal `0`. Backend
  // accepts undefined and defaults appropriately.
  references: [{ name: '', relationship: '', phone: '', email: '', years_known: undefined }],
  documents: [],
  consent_credit_check: false,
})

// Sanity-band on date of birth — wider than the PoC's strict 18-100 so we
// don't fight the operator on edge cases (cosigners, dependents) but still
// block impossible values like "3 years old" or "200 years old".
const DOB_MIN_AGE = 16
const DOB_MAX_AGE = 120
const dobValidationError = computed<string | null>(() => {
  const raw = submitAppForm.value.personal_info?.date_of_birth
  if (!raw) return null
  const dob = new Date(raw)
  if (Number.isNaN(dob.getTime())) {
    return t('prospects.vetting.dateOfBirthInvalid', 'Enter a valid date of birth')
  }
  const now = new Date()
  if (dob.getTime() > now.getTime()) {
    return t('prospects.vetting.dateOfBirthFuture', 'Date of birth cannot be in the future')
  }
  let age = now.getFullYear() - dob.getFullYear()
  const m = now.getMonth() - dob.getMonth()
  if (m < 0 || (m === 0 && now.getDate() < dob.getDate())) age--
  if (age < DOB_MIN_AGE) {
    return t('prospects.vetting.dateOfBirthMin', {
      min: DOB_MIN_AGE,
      defaultValue: 'Applicant must be at least {{min}} years old',
    })
  }
  if (age > DOB_MAX_AGE) {
    return t('prospects.vetting.dateOfBirthMax', {
      max: DOB_MAX_AGE,
      defaultValue: 'Date of birth cannot be more than {{max}} years ago',
    })
  }
  return null
})

const EMPLOYMENT_STATUS_OPTIONS = computed(() => [
  { value: 'employed', label: t('prospects.employmentStatus.employed', 'Employed') },
  { value: 'self_employed', label: t('prospects.employmentStatus.selfEmployed', 'Self-employed') },
  { value: 'unemployed', label: t('prospects.employmentStatus.unemployed', 'Unemployed') },
  { value: 'student', label: t('prospects.employmentStatus.student', 'Student') },
  { value: 'retired', label: t('prospects.employmentStatus.retired', 'Retired') },
])

const translateEmploymentStatus = (status: string) => {
  const opt = EMPLOYMENT_STATUS_OPTIONS.value.find(o => o.value === status)
  return opt?.label || status
}

// Property assignment
const properties = ref<Property[]>([])
const assignedProperty = ref<Property | null>(null)
const interestedPropertiesList = ref<Property[]>([])
const showAssignPropertyModal = ref(false)
const selectedPropertyId = ref<string>('')
const isSubmittingProperty = ref(false)
const isLoadingProperties = ref(false)

const prospectId = computed(() => route.params.id as string)
const prospectName = computed(() => {
  if (!prospect.value) return ''
  return `${prospect.value.first_name} ${prospect.value.last_name}`.trim()
})

const prospectNameDisplay = computed(() => prospectName.value.toUpperCase())

const prospectIdShort = computed(() => {
  const id = prospectId.value
  if (!id || id.length < 12) return id || '—'
  return `${id.slice(0, 4)}…${id.slice(-4)}`
})

const copyProspectId = async () => {
  try {
    await navigator.clipboard.writeText(prospectId.value)
    toast.success({ key: 'idCopied', fallback: 'ID copied to clipboard' }, { timeout: 2000 })
  } catch {
    toast.error({ key: 'copyFailed', fallback: 'Failed to copy' }, { timeout: 2000 })
  }
}

const breadcrumbItems = computed(() => [
  {
    label: t('prospects.list.title', 'Prospect Management'),
    path: '/prospect-management',
  },
  { label: t('prospects.detail.title', 'Prospect Details') },
])

const loadProspect = async () => {
  isLoading.value = true
  interestedPropertiesList.value = []
  try {
    prospect.value = await prospectApi.getProspectById(prospectId.value)
    await loadSchedules()

    // Backend may store the chosen property in `property_id` (assigned) and/or in
    // `interested_properties`. Merge both so a property picked at creation always
    // appears in the Interested Properties list even if the backend dropped the array.
    const interestedIds = (prospect.value?.interested_properties || []).filter(
      (id): id is string => !!id,
    )
    const assignedId = prospect.value?.property_id || null
    const mergedIds = Array.from(
      new Set([...(assignedId ? [assignedId] : []), ...interestedIds]),
    )

    if (mergedIds.length > 0) {
      await loadAssignedProperty((assignedId || mergedIds[0]) as string)
      const list: Property[] = []
      await Promise.all(
        mergedIds.map(async (id) => {
          try {
            const p = await propertyApi.getPropertyById(id)
            list.push(p)
          } catch {
            list.push({ id, title: t('prospects.detail.propertyUnavailable', 'Property (unavailable)') } as Property)
          }
        }),
      )
      interestedPropertiesList.value = list
    } else {
      assignedProperty.value = null
    }
  } catch (error) {
    console.error('Failed to load prospect:', error)
    toast.error({
      key: 'toasts.prospect.loadFailed',
      fallback: 'Failed to load prospect',
    }, { timeout: 5000 })
  } finally {
    isLoading.value = false
  }

  // Load the tenant-effective workflow transitions for this prospect so the
  // action menu can surface Record Payment + post-approval stage advances.
  // Failure is non-fatal; transition-driven buttons will just stay hidden.
  if (prospectId.value) {
    try {
      await loadTransitions(prospectId.value)
    } catch (err) {
      console.warn('Failed to load prospect transitions:', err)
    }
  }
}

const loadAssignedProperty = async (propertyId: string) => {
  try {
    const property = await propertyApi.getPropertyById(propertyId)
    assignedProperty.value = property
  } catch (error) {
    console.error('Failed to load assigned property:', error)
    assignedProperty.value = null
  }
}

const loadProperties = async () => {
  isLoadingProperties.value = true
  try {
    // When the assign-property modal is being used to feed the Create Lease
    // transition, narrow the picker to properties that have an active rental
    // engagement — the backend rejects `create_lease` for any property that
    // doesn't, so showing the rest just confuses the agent.
    if (pendingCreateLeaseAfterAssign.value) {
      properties.value = await propertyApi.getLeasableProperties({
        has_active_engagement: 'rental',
      })
    } else {
      properties.value = await propertyApi.getLeasableProperties()
    }
  } catch (error) {
    console.error('Failed to load properties:', error)
    properties.value = []
  } finally {
    isLoadingProperties.value = false
  }
}

const propertyOptions = computed(() => {
  const list = [...properties.value]
  // Include assigned property in options if it's selected but not in the loaded list (e.g. different status)
  if (
    assignedProperty.value &&
    selectedPropertyId.value === assignedProperty.value.id &&
    !list.some((p) => p.id === assignedProperty.value!.id)
  ) {
    list.unshift(assignedProperty.value)
  }
  return list.map((p) => ({
    value: p.id,
    label: `${p.title || p.property_code || p.id}${p.property_code && p.title !== p.property_code ? ` (${p.property_code})` : ''} - ${formatPropertyAddress(p)}`.trimEnd(),
  }))
})

const handleAssignProperty = () => {
  // Initialize with property_id if available, otherwise use first from interested_properties
  const propertyId = prospect.value?.property_id
  const firstInterestedProperty = prospect.value?.interested_properties && prospect.value.interested_properties.length > 0
    ? prospect.value.interested_properties[0]
    : undefined
  selectedPropertyId.value = propertyId || firstInterestedProperty || ''
  loadProperties()
  showAssignPropertyModal.value = true
}

const handleAssignPropertySubmit = async () => {
  if (!selectedPropertyId.value) {
    toast.error({
      key: 'toasts.prospect.propertyRequired',
      fallback: 'Please select a property',
    }, { timeout: 3000 })
    return
  }

  isSubmittingProperty.value = true
  try {
    // Build update data - send both property_id and interested_properties
    // Backend might use interested_properties array as the source of truth
    const existingInterested = prospect.value?.interested_properties || []
    const updateData: Record<string, unknown> = {
      property_id: selectedPropertyId.value,
      // Ensure the selected property is in the interested_properties array
      interested_properties: existingInterested.includes(selectedPropertyId.value)
        ? existingInterested
        : [...existingInterested, selectedPropertyId.value],
    }

    const updatedProspect = await prospectApi.updateProspect(prospectId.value, updateData)

    // Determine which property to display
    let propertyIdToLoad = updatedProspect.property_id

    // If property_id is not in response, use first from interested_properties
    if (!propertyIdToLoad && updatedProspect.interested_properties && updatedProspect.interested_properties.length > 0) {
      propertyIdToLoad = updatedProspect.interested_properties[0]
      // Update the prospect ref for consistency
      if (prospect.value) {
        prospect.value.property_id = propertyIdToLoad
      }
    }

    // Load the property if we have an ID
    if (propertyIdToLoad) {
      await loadAssignedProperty(propertyIdToLoad)
    } else {
      assignedProperty.value = null
      console.warn('⚠️ No property_id found in response and interested_properties is empty')
    }

    // Reload prospect to get updated data
    await loadProspect()

    showAssignPropertyModal.value = false
    toast.success({
      key: 'toasts.prospect.propertyAssigned',
      fallback: 'Property assigned successfully',
    }, { timeout: 3000 })

    // If the agent triggered this flow by clicking Create Lease, resume the
    // create_lease transition now that the prospect has the required
    // interested property.
    if (pendingCreateLeaseAfterAssign.value) {
      pendingCreateLeaseAfterAssign.value = false
      await runCreateLeaseTransition()
    }
  } catch (error: unknown) {
    const errorObj = error as { response?: { data?: { message?: string } }; message?: string }
    console.error('❌ Failed to assign property:', error)
    console.error('Error details:', {
      message: errorObj?.message,
      response: errorObj?.response?.data,
      status: (errorObj as { response?: { status?: number } })?.response?.status,
    })
    toast.error({
      key: 'toasts.prospect.propertyAssignFailed',
      fallback: errorObj?.response?.data?.message || errorObj?.message || t('prospects.errors.assignFailed', 'Failed to assign property'),
    }, { timeout: 5000 })
  } finally {
    isSubmittingProperty.value = false
  }
}

const handleAssignPropertyClose = () => {
  showAssignPropertyModal.value = false
  selectedPropertyId.value = prospect.value?.property_id || ''
  // If the user opened the modal via Create Lease and then cancelled, drop
  // the pending flag so we don't re-trigger the transition unexpectedly.
  pendingCreateLeaseAfterAssign.value = false
}

/**
 * Remove one property from the prospect's interested_properties array.
 * Backend update fires immediately so the modal reflects the change without
 * needing a Save.
 */
const removingPropertyId = ref<string | null>(null)
const handleRemoveInterestedProperty = async (propertyId: string) => {
  if (!prospect.value || removingPropertyId.value) return
  removingPropertyId.value = propertyId
  const current = prospect.value.interested_properties || []
  const next = current.filter((id) => id !== propertyId)
  // If we're removing the current primary, fall back to the first remaining
  // entry (or clear it) so the prospect doesn't end up pointing at a property
  // that's no longer in its interested list.
  const nextPrimary =
    prospect.value.property_id === propertyId ? next[0] || undefined : prospect.value.property_id

  try {
    await prospectApi.updateProspect(prospectId.value, {
      interested_properties: next,
      property_id: nextPrimary,
    })
    await loadProspect()
    toast.success({
      key: 'toasts.prospect.propertyRemoved',
      fallback: 'Property removed from this prospect.',
    }, { timeout: 3000 })
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    toast.error({
      key: 'toasts.prospect.propertyRemoveFailed',
      fallback: msg || 'Failed to remove property',
    }, { timeout: 5000 })
  } finally {
    removingPropertyId.value = null
  }
}

/**
 * Properties available to ADD via the picker — excludes ones already in the
 * prospect's interested_properties so the user doesn't pick a duplicate.
 */
const addablePropertyOptions = computed(() => {
  const already = new Set(prospect.value?.interested_properties || [])
  return propertyOptions.value.filter((opt) => !already.has(opt.value))
})

const formatPropertyAddress = (property: Property) => {
  if (!property.address) return ''
  const parts = [
    property.address.street,
    property.address.city,
  ].filter(Boolean)
  return parts.join(', ')
}


const handleScheduleVisit = () => {
  showScheduleVisitModal.value = true
}

const handleViewSchedule = () => {
  router.push({ name: 'prospect-calendar', params: { id: prospectId.value } })
}

const handleVisitScheduled = async (data: {
  scheduled_at: string
  property_id: string
  /** All properties the operator picked in the visit modal (PoC parity).
   *  Merged into prospect.interested_properties so subsequent transitions
   *  (Submit Application, Promote to Renter) see the full short-list. */
  property_ids?: string[]
  duration_minutes?: number
  meeting_point?: string
  notes?: string
  assigned_staff_id?: string
}) => {
  try {
    // Use existing Schedules API (no backend changes): create a one-time calendar event
    // with config.prospect_id and config.property_id so it appears in this prospect's Schedules tab
    const defResponse = await schedulesApi.getScheduleDefinitions({ active_only: true })
    const definitions = defResponse.data.definitions || []
    const viewingDef = definitions.find(
      (d: ScheduleDefinition) => d.schedule_type === 'calendar_viewing'
    ) as ScheduleDefinition | undefined
    const definition = viewingDef ?? definitions.find(
      (d: ScheduleDefinition) => d.schedule_type?.startsWith('calendar_')
    ) as ScheduleDefinition | undefined
    if (!definition?.id) {
      toast.error(
        t('schedules.errors.definitionRequired', 'Please ensure a calendar event type (e.g. Property Viewing) is configured.')
      )
      return
    }

    const durationMs = (data.duration_minutes ?? 30) * 60 * 1000
    const startTime = new Date(data.scheduled_at)
    const endTime = new Date(startTime.getTime() + durationMs)
    const prospectName = prospect.value
      ? [prospect.value.first_name, prospect.value.last_name].filter(Boolean).join(' ').trim() || prospect.value.email
      : 'Prospect'

    const calendarEventData: CreateCalendarEventRequest = {
      definition_id: definition.id,
      start_date: startTime.toISOString(),
      end_date: endTime.toISOString(),
      calendar_event_type: 'viewing',
      event_title: `${t('prospects.visits.eventTitlePrefix', 'Property visit')} – ${prospectName}`,
      event_description: data.notes ?? undefined,
      event_location: data.meeting_point ?? undefined,
      event_start_time: startTime.toISOString(),
      event_end_time: endTime.toISOString(),
      is_all_day: false,
      config: {
        start_date: startTime.toISOString(),
        end_date: endTime.toISOString(),
        prospect_id: prospectId.value,
        property_id: data.property_id,
        ...((definition?.schedule_type === 'invoice_generation' || definition?.required_fields?.includes('invoice_config')) ? { invoice_config: {} } : {}),
      },
    }
    await schedulesApi.createCalendarEvent(calendarEventData)

    // Merge ALL picked properties into prospect.interested_properties (PoC
    // parity). Backend dedups, but compute the union client-side so the
    // PATCH is exact and the page state is consistent before reload.
    const pickedIds = data.property_ids?.length ? data.property_ids : [data.property_id]
    if (prospect.value && pickedIds.length > 0) {
      const existing = prospect.value.interested_properties || []
      const merged = Array.from(new Set([...existing, ...pickedIds]))
      const added = merged.filter((id) => !existing.includes(id))
      if (added.length > 0) {
        try {
          await prospectApi.updateProspect(prospect.value.id, {
            interested_properties: merged,
            // Also set property_id when prospect had none — gives the proforma
            // assembler a real property right away.
            ...(prospect.value.property_id ? {} : { property_id: pickedIds[0] }),
          } as Record<string, unknown>)
          await loadProspect()
        } catch (e) {
          console.warn('Could not merge interested_properties after visit scheduling:', e)
        }
      }
    }

    showScheduleVisitModal.value = false
    await loadSchedules()
  } catch (error: unknown) {
    const errorObj = error as { message?: string }
    console.error('Failed to schedule visit:', error)
    toast.error({
      key: 'toasts.prospect.visitScheduleFailed',
      fallback: errorObj?.message || t('prospects.errors.scheduleVisitFailed', 'Failed to schedule visit'),
    }, { timeout: 5000 })
  }
}

const handleCaptureVisitResult = (visitId: string, propertyName: string) => {
  selectedVisitId.value = visitId
  selectedPropertyName.value = propertyName
  showCaptureVisitResultModal.value = true
}

const handleVisitResultCaptured = async (data: {
  interested: boolean
  reasons?: string
  comments?: string
  interest_level?: string
}) => {
  if (!selectedVisitId.value) return

  try {
    await prospectApi.captureVisitResult(prospectId.value, selectedVisitId.value, data)
    toast.success({
      key: 'toasts.prospect.visitResultCaptured',
      fallback: 'Visit result captured successfully',
    }, { timeout: 3000 })

    // If not interested, show message about closing prospect
    if (!data.interested) {
      toast.info({
        key: 'toasts.prospect.prospectMayBeClosed',
        fallback: 'Prospect may be closed after report is shared with owner',
      }, { timeout: 5000 })
    }

    await loadProspect() // Reload to update prospect status if needed
    showCaptureVisitResultModal.value = false
    selectedVisitId.value = null
    selectedPropertyName.value = ''
  } catch (error: unknown) {
    const errorObj = error as { message?: string }
    console.error('Failed to capture visit result:', error)
    toast.error({
      key: 'toasts.prospect.visitResultFailed',
      fallback: errorObj?.message || t('prospects.errors.captureResultFailed', 'Failed to capture visit result'),
    }, { timeout: 5000 })
  }
}

/**
 * Start Vetting handler — opens the modal so the operator can pick the
 * workflow type + auto-approve toggle. Backend transitions
 * applicant → in_vetting and (when auto_approve=true) may transition
 * straight to approved if every check passes.
 */
const handleStartVetting = () => {
  if (!prospect.value) return
  showStartVettingModal.value = true
}

async function handleStartVettingSubmit(payload: {
  workflow_type: 'standard' | 'expedited'
  auto_approve: boolean
}) {
  if (!prospect.value) return
  isStartingVetting.value = true
  try {
    await prospectApi.startVetting(prospect.value.id, payload)
    showStartVettingModal.value = false
    toast.success(
      t('prospects.vetting.startSuccess', 'Vetting started. Status updated to In Vetting.'),
      { timeout: 4000 },
    )
    await loadProspect()
    if (activeTab.value === 'vetting') await loadVettingStatus()
    // If the prospect auto-advanced past in_vetting (auto-approve, all
    // checks passed), kick the next-step chain so the Approve / proforma
    // flow doesn't stall on the operator.
    if (prospect.value?.status === 'approved') {
      await handleApproveSuccess()
    }
  } catch (err: unknown) {
    const axiosErr = err as {
      response?: { data?: { details?: string; message?: string } }
      message?: string
    }
    const msg =
      axiosErr?.response?.data?.details ||
      axiosErr?.response?.data?.message ||
      axiosErr?.message ||
      t('prospects.vetting.startFailed', 'Failed to start vetting')
    toast.error(msg, { timeout: 5000 })
  } finally {
    isStartingVetting.value = false
  }
}

const handleApprove = async () => {
  if (!prospect.value) return
  // (1) Property precheck — backend's proforma assembler reads
  // `prospect.property_id`. If the prospect was created before we started
  // defaulting it from `interested_properties[0]`, patch it now so the
  // auto-generated proforma has a real property block instead of empty
  // strings (issue #512).
  if (
    !prospect.value.property_id &&
    prospect.value.interested_properties &&
    prospect.value.interested_properties.length > 0
  ) {
    try {
      await prospectApi.updateProspect(prospect.value.id, {
        property_id: prospect.value.interested_properties[0],
      } as Record<string, unknown>)
      await loadProspect()
    } catch (e) {
      console.warn('Could not pre-assign property_id before approve:', e)
    }
  }
  // (2) Budget precheck — without budget_range.max the proforma renders
  // 0 XOF on every line. Stop the assembler-blank-proforma at the source by
  // prompting the operator inline. handleSetRentSubmit branches on
  // setRentContext and resumes here once the rent has been saved.
  const budget = prospect.value?.budget_range
  const hasRent =
    (budget?.max?.amount && budget.max.amount > 0) ||
    (budget?.min?.amount && budget.min.amount > 0)
  if (!hasRent) {
    setRentContext.value = 'approve'
    setRentCurrency.value = budget?.currency || budget?.max?.currency || budget?.min?.currency || 'XOF'
    setRentAmount.value = ''
    showSetRentModal.value = true
    return
  }
  showApproveModal.value = true
}

const handleApproveSuccess = async () => {
  await loadProspect()
  // PoC parity: backend's StageDocumentGeneratorAdapter fires the proforma on
  // the `approved` transition — but ONLY if the tenant has the
  // proposal_invoice output enabled on that stage. We must read the
  // tenant-effective config from `active_stages` (not the system default in
  // `all_stages`, where the value can differ). If it's disabled, skip the
  // "Generating document…" modal entirely — opening it just to time out
  // after 10s with "No document was generated" is worse UX than not opening.
  const proformaEnabled = await workflowConfigApi.isDocumentOutputEnabled(
    'prospect_to_renter',
    'approved',
    'proposal_invoice',
  )

  if (proformaEnabled) {
    documentContext.value = 'approval'
    isDocumentGenerating.value = true
    generatedDocuments.value = []
    showDocumentReadyModal.value = true

    // The ApproveProspectModal already finished the approve call before emitting
    // success. The event may have fired in that window — the helper polls on
    // timeout as a safety net.
    const docs = await waitForProspectDocument(prospectId.value, {
      documentType: 'proposal_invoice',
    })
    generatedDocuments.value = docs
    isDocumentGenerating.value = false
  }

  // Keep the existing documents-tab refresh for parity with the rest of the
  // app (toast + tab badge update) — fires regardless of whether the
  // proforma modal was shown, since other docs could have been generated.
  await notifyAndRefreshDocuments()

  // No auto-advance after approve. Per Serge's product direction the order is
  // now: approve → record_payment → create_lease (rationale: we don't draft a
  // lease for a renter who hasn't paid yet). Whichever transition the backend
  // exposes next will surface automatically as the primary CTA on this page
  // (e.g. Record Payment) — we just don't force it from here.
}

/** After a stage transition that may have produced auto-generated documents,
 *  reload the documents tab and surface a toast summarising what was generated.
 *  Falls back silently if the listing fails (the transition itself succeeded). */
async function notifyAndRefreshDocuments() {
  try {
    const before = (await documentApi.listDocuments({
      related_entity: `prospect:${prospectId.value}`,
      limit: 1,
      sort_by: 'created_at',
      sort_order: 'desc',
    })).total
    // Wait briefly for the backend to commit the generated documents (events
    // post-commit, then the document service writes). 1.2s covers the typical
    // single-doc generation; longer pipelines just refresh on tab open.
    await new Promise((r) => setTimeout(r, 1200))
    const res = await documentApi.listDocuments({
      related_entity: `prospect:${prospectId.value}`,
      // Same backend listing limit/offset bug — small limits work, big ones
      // return zero rows even when total > 0. 5 is enough for a single
      // transition's docs.
      limit: 5,
      sort_by: 'created_at',
      sort_order: 'desc',
    })
    const newDocs = (res.documents || []).slice(0, Math.max(0, (res.total || 0) - before))
    await documentsSectionRef.value?.refresh?.()
    if (newDocs.length > 0) {
      const types = newDocs
        .map((d) => {
          const key = `common.settings.workflows.documentTypes.${d.document_type}`
          return t(key, { defaultValue: d.document_type }) as string
        })
        .join(', ')
      toast.success(
        t('prospects.detail.docsGenerated', {
          types,
          count: newDocs.length,
          defaultValue: '{{count}} document(s) generated: {{types}}',
        }),
        { timeout: 6000 },
      )
    }
  } catch {
    // Silent — the transition itself didn't fail.
  }
}

const handleReject = async () => {
  if (!prospect.value) return
  const reason = prompt(t('prospects.detail.rejectPrompt', 'Please enter a reason for rejection:'))
  if (reason) {
    try {
      await prospectApi.rejectProspect(prospectId.value, reason)
      await loadProspect()
    } catch (error) {
      console.error('Failed to reject prospect:', error)
    }
  }
}

const loadVettingStatus = async () => {
  if (!prospectId.value) return
  isLoadingVetting.value = true
  vettingStatus.value = null
  try {
    vettingStatus.value = await prospectApi.getVettingStatus(prospectId.value)
  } catch (error) {
    console.error('Failed to load vetting status:', error)
    // No vetting workflow yet is normal for new prospects
  } finally {
    isLoadingVetting.value = false
  }
}

// Backend: only prospect → applicant via SubmitApplication (internal/modules/rental/domain/prospect.go)
const canSubmitApplication = computed(() => {
  const s = prospect.value?.status
  return s === 'prospect'
})

// Backend's `/transitions` only exposes `approve` once vetting has begun.
// Trying to approve from `applicant` 409s, so we narrow the visible Approve
// CTA to `in_vetting` only. Start Vetting is the precursor (canStartVetting).
const canApprove = computed(() => prospect.value?.status === 'in_vetting')
const canStartVetting = computed(() => {
  const s = prospect.value?.status
  return s === 'applicant' || s === 'application_submitted'
})

// Backend: prospect, applicant, in_vetting, approved can transition to rejected
const canReject = computed(() => {
  const s = prospect.value?.status
  return ['prospect', 'applicant', 'application_submitted', 'in_vetting', 'approved'].includes(s || '')
})

// Send portal invitation (team invitation with role renter) — preferred flow: prospect accepts, then backend may link/create renter
const isSendingInvitation = ref(false)
// Temporarily hidden — prospect portal invitation flow is disabled in the UI for now.
// Keep the underlying handler/imports intact so we can re-enable by flipping this back to the email check.
const canSendPortalInvitation = computed(() => {
  void prospect.value
  return false
})

const handleSendPortalInvitation = async () => {
  const p = prospect.value
  if (!p?.email?.trim()) {
    toast.error(t('prospects.sendInvitation.noEmail', 'Prospect has no email. Add an email first.'))
    return
  }
  isSendingInvitation.value = true
  try {
    const result = await teamInvitationApi.createBulkInvitations([
      { email: p.email.trim(), role: 'renter' },
    ])
    if (result.summary?.successful > 0) {
      toast.success(t('prospects.sendInvitation.sent', 'Portal invitation sent. After they accept, the backend may link this prospect to a renter profile.'))
      return
    }
    const firstError = result.failed?.[0]?.error ?? ''
    const isAlreadyPending =
      firstError.includes('pending invitation already exists') ||
      firstError.includes('invitation_already_exists')
    if (result.summary?.failed > 0 && isAlreadyPending) {
      const { invitations } = await teamInvitationApi.listInvitations({
        email: p.email.trim(),
        status: 'pending',
      })
      const pending = invitations.find(
        (inv) => inv.email.toLowerCase() === p.email.trim().toLowerCase() && inv.status === 'pending',
      )
      if (pending) {
        await teamInvitationApi.resendInvitation(pending.id)
        toast.success(t('prospects.sendInvitation.resent', 'Invitation was already pending; resend sent.'))
        return
      }
    }
    toast.error(firstError || t('prospects.sendInvitation.failed', 'Failed to send invitation.'))
  } catch (e) {
    const msg = (e as Error)?.message || t('prospects.sendInvitation.failed', 'Failed to send invitation.')
    toast.error(msg)
  } finally {
    isSendingInvitation.value = false
  }
}

// Workflow-driven: the backend exposes `convert_to_renter` in the available
// transitions only when the prospect is in the right state for promotion.
// Per Serge's canonical flow (and the maagi-ui PoC), conversion happens AFTER
// `payment_received`, not on `approved`. We defer that ordering decision to
// the backend's tenant-effective workflow definition rather than hardcoding a
// status check here — the hardcoded `status === 'approved'` gate was the
// source of the "out of order" bug Serge flagged.
const canPromoteToRenter = computed(() => {
  const p = prospect.value
  if (!p || p.renter_profile_id) return false
  return canPerformAction('convert_to_renter')
})

const handlePromoteToRenter = () => {
  showPromoteToRenterModal.value = true
}

/**
 * Post-approval flow (mirrors the maagi-ui PoC):
 *   approved → create_lease → lease_created → record_payment → payment_received → convert_to_renter → renter
 *
 * Each action's visibility is workflow-driven via `canPerformAction(...)` so
 * the backend's tenant-effective transitions list controls when each button
 * surfaces. We never hardcode status checks here — that was the source of
 * the original ordering bug Serge flagged.
 */
const canCreateLease = computed(() => canPerformAction('create_lease'))
const canRecordPayment = computed(() => canPerformAction('record_payment'))

/**
 * True when the agent clicked Create Lease but the prospect didn't have an
 * interested property yet. The assign-property modal opens; after a
 * successful assignment we resume the create_lease transition.
 */
const pendingCreateLeaseAfterAssign = ref(false)

async function runCreateLeaseTransition() {
  try {
    // Tenant-effective check: only listen + show the modal if this tenant
    // actually has the `invoice` output enabled on the `lease_created` stage.
    // Reads from active_stages (the override-resolved truth), never all_stages.
    const invoiceEnabled = await workflowConfigApi.isDocumentOutputEnabled(
      'prospect_to_renter',
      'lease_created',
      'invoice',
    )

    // PoC parity: subscribe BEFORE triggering the transition so we cannot miss
    // the document.generated event for fast generations.
    const docsPromise = invoiceEnabled
      ? waitForProspectDocument(prospectId.value, { documentType: 'invoice' })
      : null
    await executeTransition(prospectId.value, 'create_lease')
    await loadProspect()
    toast.success({
      key: 'prospects.actions.create_lease.success',
      fallback: 'Lease created. Next step: record the initial payment.',
    }, { timeout: 5000 })

    if (docsPromise) {
      // Show the generated first invoice in the same success modal pattern.
      documentContext.value = 'lease_created'
      isDocumentGenerating.value = true
      generatedDocuments.value = []
      showDocumentReadyModal.value = true
      const docs = await docsPromise
      generatedDocuments.value = docs
      isDocumentGenerating.value = false
    }
  } catch (err) {
    // Surface specific, actionable errors for the common create_lease
    // rejection reasons. Backend is the source of truth — we map known
    // failure messages onto toasts + helpful navigation. Read the backend's
    // `details`/`message` from the axios response, NOT err.message (which is
    // just "Request failed with status code 500").
    const axiosErr = err as { response?: { data?: { details?: string; message?: string } }; message?: string }
    const msg =
      axiosErr?.response?.data?.details ||
      axiosErr?.response?.data?.message ||
      axiosErr?.message ||
      String(err)

    // Property has no rental engagement → send agent to create one.
    // Backend messages seen: "no active rental engagement", "no rental engagement for this property".
    if (/no\s+(?:active\s+)?rental\s+engagement/i.test(msg)) {
      const propertyId = prospect.value?.property_id || prospect.value?.interested_properties?.[0]
      toast.error({
        key: 'prospects.actions.noActiveEngagement',
        fallback: 'This property has no active rental engagement. Create one first, then retry.',
      }, { timeout: 8000 })
      if (propertyId) {
        // Defer the navigation slightly so the toast registers before the
        // route changes — otherwise the toast container un-mounts immediately.
        setTimeout(() => {
          router.push({ name: 'engagements-create', query: { property_id: propertyId, return_to: route.fullPath } })
        }, 1200)
      }
      return
    }

    // Engagement (or unit) has 0 monthly rent → can't create a lease without
    // valid rent. Point the agent at the engagement detail to set it.
    if (/monthly rent must be positive/i.test(msg) || /rent.*positive/i.test(msg)) {
      const propertyId = prospect.value?.property_id || prospect.value?.interested_properties?.[0]
      toast.error({
        key: 'prospects.actions.zeroMonthlyRent',
        fallback: 'Monthly rent is 0 on this property\'s engagement. Set a valid rent first, then retry.',
      }, { timeout: 8000 })
      if (propertyId) {
        setTimeout(() => {
          router.push({ name: 'property-detail', params: { id: propertyId } })
        }, 1200)
      }
      return
    }

    toast.error({
      key: 'prospects.actions.transitionFailed',
      fallback: msg || 'Failed to create lease',
    })
  }
}

const handleCreateLease = async () => {
  // Backend requires at least one interested property on the prospect before
  // it can spin up a draft lease. If none is attached, prompt the agent to
  // pick one inline — the existing assign-property modal already handles the
  // PATCH, and we resume the create_lease transition after it succeeds.
  const interested = prospect.value?.interested_properties ?? []
  const hasProperty = !!(prospect.value?.property_id) || interested.length > 0
  if (!hasProperty) {
    pendingCreateLeaseAfterAssign.value = true
    handleAssignProperty()
    return
  }

  // Backend reads monthly rent from prospect.budget_range.max (or .min). If
  // both are absent or zero, the lease creator rejects with "monthly rent
  // must be positive". Prompt the agent for the rent inline before firing
  // the transition — patch the prospect with the entered value, then run
  // create_lease.
  const budget = prospect.value?.budget_range
  const hasRent =
    (budget?.max?.amount && budget.max.amount > 0) ||
    (budget?.min?.amount && budget.min.amount > 0)
  if (!hasRent) {
    setRentContext.value = 'create_lease'
    setRentCurrency.value = budget?.currency || budget?.max?.currency || budget?.min?.currency || 'XOF'
    setRentAmount.value = ''
    showSetRentModal.value = true
    return
  }

  await runCreateLeaseTransition()
}

const handleSetRentClose = () => {
  showSetRentModal.value = false
  setRentAmount.value = ''
  setRentContext.value = 'create_lease'
}

const handleSetRentSubmit = async () => {
  const amount = parseInt(setRentAmount.value, 10)
  if (!Number.isFinite(amount) || amount <= 0) {
    toast.error({
      key: 'prospects.actions.invalidRent',
      fallback: 'Monthly rent must be a positive number.',
    }, { timeout: 4000 })
    return
  }
  isSettingRent.value = true
  try {
    const currency = setRentCurrency.value || 'XOF'
    await prospectApi.updateProspect(prospectId.value, {
      budget_range: {
        max: { amount, currency },
        currency,
      },
    } as Record<string, unknown>)
    await loadProspect()
    showSetRentModal.value = false
    setRentAmount.value = ''
    // Resume whichever flow asked for the rent. Default is the legacy
    // create_lease retry; the new pre-approve precheck sets the context to
    // 'approve' so we resume by reopening the Approve modal instead.
    if (setRentContext.value === 'approve') {
      setRentContext.value = 'create_lease'
      showApproveModal.value = true
    } else {
      await runCreateLeaseTransition()
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    toast.error({
      key: 'prospects.actions.transitionFailed',
      fallback: msg || 'Failed to save monthly rent',
    })
  } finally {
    isSettingRent.value = false
  }
}

const handleRecordPayment = () => {
  showRecordPaymentModal.value = true
}

const handlePaymentRecorded = async () => {
  showRecordPaymentModal.value = false
  // Non-fatal — the payment is recorded even if the workflow transition fails
  // (e.g. timing race with backend status check). Surface the error in the
  // console but don't block the user.
  try {
    await executeTransition(prospectId.value, 'record_payment')
  } catch (err) {
    console.warn('record_payment transition failed:', err)
  }
  await loadProspect()
  // Conversion to renter is a MANUAL step (mirrors PoC). The dedicated
  // `POST /prospects/:id/convert-to-renter` endpoint needs property +
  // move-in date input from the operator (the PromoteToRenterModal collects
  // it). We do NOT auto-fire it here — the user wires the prospect to a
  // renter explicitly via the "Promote to Renter" CTA when the backend
  // workflow exposes `convert_to_renter` as the next action.
}

/**
 * Catch-all handler for config-driven post-approval stage transitions
 * (`advance_to_pre_delivery`, `advance_to_delivering`, `advance_to_keys_handed_over`).
 * The PoC labels these from the action string; we do the same so future
 * stages added on the backend appear automatically.
 */
const handleAdvanceStage = async (action: string) => {
  try {
    await executeTransition(prospectId.value, action)
    await loadProspect()
    // Success messages live under prospects.actions.success.<action> so the
    // action key itself can hold the button label (used by primary CTAs and
    // by getActionLabel() in the dropdown). Splitting them avoids the
    // object-vs-string collision t() can't resolve.
    toast.success({
      key: `prospects.actions.success.${action}`,
      fallback: `Moved to ${action.replace(/^advance_to_/, '').replace(/_/g, ' ')}`,
    }, { timeout: 4000 })
  } catch (err) {
    const axiosErr = err as { response?: { data?: { details?: string; message?: string } }; message?: string }
    const msg =
      axiosErr?.response?.data?.details ||
      axiosErr?.response?.data?.message ||
      axiosErr?.message ||
      String(err)
    toast.error({
      key: 'prospects.actions.transitionFailed',
      fallback: msg || 'Stage transition failed',
    }, { timeout: 5000 })
  }
}

/**
 * Friendly label for a workflow action string. Tries the localized key first
 * and falls back to a humanised form ("advance_to_pre_delivery" → "Pre delivery").
 */
function getActionLabel(action: string): string {
  const key = `prospects.actions.${action}`
  const translated = t(key, '')
  if (translated && translated !== key) return translated
  return action.replace(/^advance_to_/, '').replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())
}

/**
 * Actions handled by dedicated buttons in this page (Approve, Reject,
 * Promote to Renter, Record Payment, etc.). The action menu surfaces the
 * rest of `availableActions` as generic stage buttons.
 */
const knownActions = [
  'submit_application',
  'start_vetting',
  'approve',
  'rejected',
  'closed',
  'reopen',
  'schedule_visit',
  'create_lease',
  'record_payment',
  // Post-payment stage walk — primary CTA renders these directly, so don't
  // also dump them into the generic action dropdown.
  'schedule_inspection',
  'start_delivery',
  'hand_over_keys',
  'convert_to_renter',
]

const dynamicStageActions = computed(() =>
  availableActions.value.filter((a) => !knownActions.includes(a)),
)

const handlePromoteSuccess = async (payload?: unknown) => {
  showPromoteToRenterModal.value = false
  loadProspect()
  toast.success({
    key: 'prospects.promote.successCreateLeaseHint',
    fallback: 'Renter created. Next step: create a lease to start tracking rent and payments.',
  }, { timeout: 6000 })
  // Backend's stage adapter generates the proforma + invoice +
  // lease_agreement when the relevant stage transitions fire. Just refresh
  // the docs list so the auto-generated documents surface.
  void notifyAndRefreshDocuments()

  // PromoteToRenterModal now emits the converted PROSPECT aggregate from
  // POST /convert-to-renter, not a renter object. The renter id lives at
  // `prospect.renter_profile_id`. Fall back to the prospect detail page if
  // (somehow) the backend response was missing the field — better to stay
  // here than route to a 404.
  const updated = payload as { renter_profile_id?: string } | undefined
  if (updated?.renter_profile_id) {
    router.push(`/renter-management/${updated.renter_profile_id}`)
  }
}

// Vetting tab: interpret API response (backend returns 0/0 and score 0 when no workflow or workflow has no steps)
const vettingShowProgress = computed(() => {
  const v = vettingStatus.value
  return !!(v && v.total_steps != null && v.total_steps > 0)
})

const vettingShowScore = computed(() => {
  const v = vettingStatus.value
  if (!v) return false
  const done = v.status === 'completed' || v.status === 'failed'
  return done || (vettingShowProgress.value && (v.overall_score ?? 0) > 0)
})

/**
 * Vetting tab state machine. PoC parity + the missing `'started'` state:
 *   none       → no workflow record at all (truly empty)
 *   started    → workflow exists, status=pending with 0 configured steps.
 *                Common case when tenant hasn't enabled automated checks —
 *                operator is expected to approve manually. Previously hit
 *                the "No vetting workflow yet" empty state by mistake.
 *   in_progress→ workflow exists and total_steps > 0, status pending
 *   completed  → status completed
 *   failed     → status failed
 */
const hasVettingWorkflow = computed(() => {
  const v = vettingStatus.value
  return !!(v && (v.vetting_workflow_id || v.started_at || v.status))
})

const vettingState = computed(() => {
  const v = vettingStatus.value
  if (!hasVettingWorkflow.value) return 'none'
  if (v?.status === 'completed') return 'completed'
  if (v?.status === 'failed') return 'failed'
  if (vettingShowProgress.value) return 'in_progress'
  return 'started'
})

const hasApplicationBeenSubmitted = computed(() => {
  const s = prospect.value?.status
  return ['applicant', 'application_submitted', 'in_vetting'].includes(s || '')
})

/**
 * When the application was first submitted — i.e. the earliest transition
 * into an application-like status. Falls back to null if no status history.
 */
const applicationSubmittedAt = computed<string | null>(() => {
  const history = prospect.value?.status_history
  if (!history || history.length === 0) return null
  const appStatuses = ['applicant', 'application_submitted', 'in_vetting']
  const entry = history.find((h) => appStatuses.includes(h.to_status))
  return entry?.transition_at ?? null
})

/**
 * "Property to Apply For" — single-select pinned to the top of the Submit
 * Application modal (PoC parity). When the operator picks a property here we
 * PATCH `prospect.property_id` to that choice before submitting so the
 * downstream proforma / lease creation use the application's target.
 *
 * Defaults to the prospect's current `property_id`, otherwise the first
 * interested property. The PropertyPickerSheet opens when the operator
 * wants to add a property that isn't already on the interested list.
 */
const selectedApplicationPropertyId = ref<string>('')
const showApplicationPropertyPicker = ref(false)

const openSubmitApplicationModal = () => {
  submitAppForm.value = {
    personal_info: { date_of_birth: '' },
    employment_info: { employment_status: '' },
    // years_known is intentionally undefined (not 0) so the numeric input
  // renders empty with its placeholder instead of a literal `0`. Backend
  // accepts undefined and defaults appropriately.
  references: [{ name: '', relationship: '', phone: '', email: '', years_known: undefined }],
    documents: [],
    consent_credit_check: false,
  }
  // Seed property selection: prefer current property_id, else first interested.
  const interested = prospect.value?.interested_properties || []
  selectedApplicationPropertyId.value =
    prospect.value?.property_id ||
    (interested.length > 0 ? (interested[0] || '') : '')
  showSubmitApplicationModal.value = true
}

/** Picker callback: merge any new IDs into prospect.interested_properties and
 *  set the just-picked one as the application's target. */
async function onApplicationPropertyPicked(picked: Property[]) {
  const chosen = picked[0]
  if (!chosen || !prospect.value) return
  selectedApplicationPropertyId.value = chosen.id
  const existing = prospect.value.interested_properties || []
  if (!existing.includes(chosen.id)) {
    try {
      const merged = Array.from(new Set([...existing, chosen.id]))
      await prospectApi.updateProspect(prospect.value.id, {
        interested_properties: merged,
      } as Record<string, unknown>)
      await loadProspect()
    } catch (e) {
      console.warn('Could not merge picked property into interested list:', e)
    }
  }
}
 
const handleSubmitApplicationWithForm = async () => {
  if (!prospect.value) return
  const dob = submitAppForm.value.personal_info?.date_of_birth
  const employmentStatus = submitAppForm.value.employment_info?.employment_status
  const refs = submitAppForm.value.references?.filter(
    (r) => r && (r as { name?: string; phone?: string }).name?.trim() && (r as { phone?: string }).phone?.trim(),
  )
  if (!dob?.trim()) {
    toast.error(t('prospects.vetting.dateOfBirthRequired', 'Date of birth is required'))
    return
  }
  // Sanity-band on age. Blocks impossible values (3 years old, 200 years
  // old) without enforcing the PoC's strict 18-100 — keeps the form usable
  // for cosigners, dependents, edge cases. Inline error reads from the
  // same computed used by the field.
  if (dobValidationError.value) {
    toast.error(dobValidationError.value)
    return
  }
  if (!employmentStatus?.trim()) {
    toast.error(t('prospects.vetting.employmentStatusRequired', 'Employment status is required'))
    return
  }
  if (!refs?.length) {
    toast.error(t('prospects.vetting.atLeastOneReferenceRequired', 'At least one reference (name and phone) is required'))
    return
  }
  // PoC parity: the prospect must be applying FOR a specific property.
  // Without it the proforma assembler renders empty property fields and the
  // downstream lease creation has no engagement to bind to.
  if (!selectedApplicationPropertyId.value) {
    toast.error(t('prospects.vetting.propertyRequired', 'Pick the property the prospect is applying for.'))
    return
  }
  isSubmittingApplication.value = true
  try {
    // If the operator picked a different target property than what's
    // currently on the prospect, PATCH it first so backend's
    // submit-application + downstream transitions see the right target.
    if (
      selectedApplicationPropertyId.value &&
      selectedApplicationPropertyId.value !== prospect.value?.property_id
    ) {
      try {
        await prospectApi.updateProspect(prospectId.value, {
          property_id: selectedApplicationPropertyId.value,
        } as Record<string, unknown>)
      } catch (e) {
        console.warn('Could not pre-set property_id before submit-application:', e)
      }
    }
    const payload: SubmitApplicationPayload = {
      personal_info: {
        ...submitAppForm.value.personal_info,
        date_of_birth: dob.includes('T') ? dob : `${dob}T00:00:00Z`,
      },
      employment_info: {
        ...submitAppForm.value.employment_info,
        employment_status: employmentStatus,
      },
      references: refs as SubmitApplicationPayload['references'],
      documents: submitAppForm.value.documents ?? [],
      consent_credit_check: submitAppForm.value.consent_credit_check,
    }
    await prospectApi.submitApplicationWithPayload(prospectId.value, payload)
    showSubmitApplicationModal.value = false
    await loadProspect()
    if (activeTab.value === 'vetting') await loadVettingStatus()
  } catch (error: unknown) {
    const e = error as { response?: { data?: { message?: string } }; message?: string }
    toast.error(
      e?.response?.data?.message ?? e?.message ?? t('prospects.vetting.submitFailed', 'Failed to submit application'),
      { timeout: 5000 },
    )
  } finally {
    isSubmittingApplication.value = false
  }
}

/** Opens the Submit Application modal so the user can fill required fields (date of birth, employment, references). Do not submit with empty payload - backend requires date_of_birth. */
const handleSubmitApplication = () => {
  openSubmitApplicationModal()
}

const getStatusBadgeClass = (status: string) => {
  const statusClasses: Record<string, string> = {
    prospect: 'bg-muted text-muted-foreground',
    applicant: 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-300',
    application_submitted: 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-300',
    in_vetting: 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-300',
    approved: 'bg-primary-100 text-primary-700 dark:bg-primary-700/40 dark:text-primary-300',
    lease_created: 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-300',
    payment_received: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300',
    pre_delivery: 'bg-violet-100 text-violet-700 dark:bg-violet-900/30 dark:text-violet-300',
    delivering: 'bg-violet-100 text-violet-700 dark:bg-violet-900/30 dark:text-violet-300',
    keys_handed_over: 'bg-violet-100 text-violet-700 dark:bg-violet-900/30 dark:text-violet-300',
    rejected: 'bg-rose-100 text-rose-700 dark:bg-rose-900/30 dark:text-rose-300',
    closed: 'bg-slate-200 text-slate-700 dark:bg-slate-700 dark:text-slate-300',
    renter: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300',
  }
  return statusClasses[status] || statusClasses.prospect
}

/**
 * Dot color for the Status History timeline — same palette as the status
 * badge so the eye can read the dot independently of the badge.
 */
const getStatusTimelineDotClass = (status: string, _isLatest = false) => {
  const map: Record<string, string> = {
    prospect: 'bg-slate-400',
    applicant: 'bg-amber-500',
    application_submitted: 'bg-amber-500',
    in_vetting: 'bg-amber-500',
    approved: 'bg-primary-500',
    lease_created: 'bg-blue-500',
    payment_received: 'bg-emerald-500',
    pre_delivery: 'bg-violet-500',
    delivering: 'bg-violet-500',
    keys_handed_over: 'bg-violet-500',
    rejected: 'bg-rose-500',
    closed: 'bg-slate-500',
    renter: 'bg-emerald-500',
  }
  return map[status] || 'bg-slate-400'
}

/**
 * Per-status icon for the Status History timeline. Each node renders the icon
 * inside a colored circle so the agent can scan the journey visually instead
 * of reading every label.
 */
const getStatusTimelineIcon = (status: string): string => {
  const map: Record<string, string> = {
    prospect: 'mdi:account-plus-outline',
    applicant: 'mdi:clipboard-list-outline',
    application_submitted: 'mdi:clipboard-check-outline',
    in_vetting: 'mdi:account-search-outline',
    approved: 'mdi:check-decagram-outline',
    lease_created: 'mdi:file-document-outline',
    payment_received: 'mdi:credit-card-check-outline',
    pre_delivery: 'mdi:home-search-outline',
    delivering: 'mdi:truck-delivery-outline',
    keys_handed_over: 'mdi:key-variant',
    rejected: 'mdi:close-circle-outline',
    closed: 'mdi:archive-outline',
    renter: 'mdi:account-check-outline',
  }
  return map[status] || 'mdi:circle-medium'
}

/**
 * Tinted ring/background for the timeline icon node. Same palette as the badge
 * but as a soft fill so the icon (white) reads clearly on top.
 */
const getStatusTimelineRingClass = (status: string): string => {
  const map: Record<string, string> = {
    prospect: 'bg-slate-500 ring-slate-100 dark:ring-slate-900/40',
    applicant: 'bg-amber-500 ring-amber-100 dark:ring-amber-900/40',
    application_submitted: 'bg-amber-500 ring-amber-100 dark:ring-amber-900/40',
    in_vetting: 'bg-amber-500 ring-amber-100 dark:ring-amber-900/40',
    approved: 'bg-primary ring-primary/20',
    lease_created: 'bg-blue-500 ring-blue-100 dark:ring-blue-900/40',
    payment_received: 'bg-emerald-500 ring-emerald-100 dark:ring-emerald-900/40',
    pre_delivery: 'bg-violet-500 ring-violet-100 dark:ring-violet-900/40',
    delivering: 'bg-violet-500 ring-violet-100 dark:ring-violet-900/40',
    keys_handed_over: 'bg-violet-500 ring-violet-100 dark:ring-violet-900/40',
    rejected: 'bg-rose-500 ring-rose-100 dark:ring-rose-900/40',
    closed: 'bg-slate-500 ring-slate-100 dark:ring-slate-900/40',
    renter: 'bg-emerald-500 ring-emerald-100 dark:ring-emerald-900/40',
  }
  return map[status] || 'bg-slate-500 ring-slate-100 dark:ring-slate-900/40'
}

/**
 * Humanise the `reason` field on a status_history entry. The backend often
 * writes the raw transition action (`create_lease`, `record_payment`, etc.);
 * we map those to translated friendly labels, with sensible fallbacks for
 * non-action reasons ("Approved from prospect detail").
 */
function getTransitionLabel(history: {
  // Backend serializes the initial transition with `from_status: null`
  // (not undefined), so accept both shapes here to keep TS happy.
  from_status?: string | null
  to_status: string
  reason?: string
}): string {
  const raw = (history.reason || '').trim()
  if (raw) {
    // Try a transition-action translation first (record_payment → "Recorded payment", etc.)
    const slug = raw.toLowerCase().replace(/\s+/g, '_')
    const transitionKey = `prospects.transitions.${slug}`
    const fromTransition = t(transitionKey, '')
    if (fromTransition && fromTransition !== transitionKey) return fromTransition
    // Otherwise try the existing statusReasons namespace
    const reasonKey = `prospects.statusReasons.${slug}`
    const fromReason = t(reasonKey, '')
    if (fromReason && fromReason !== reasonKey) return fromReason
    // Last resort: return the raw text as-is (still readable)
    return raw
  }
  // No reason on the entry — describe the destination status.
  if (!history.from_status) {
    return t('prospects.transitions.prospect_created', 'Prospect created')
  }
  return t(`prospects.status.${history.to_status}`, history.to_status)
}

const formatDate = (dateString: string) => {
  return dateLong(dateString)
}

/** Format budget range for display (e.g. "2,000 – 4,000 XOF") */
const formatBudgetRange = (range: { min?: { amount?: number }; max?: { amount?: number }; currency?: string } | null | undefined) => {
  if (!range) return null
  const cur = range.currency || 'XOF'
  const min = range.min?.amount
  const max = range.max?.amount
  if (min != null && max != null) return `${formatCurrency(min)} – ${formatCurrency(max)} ${cur}`
  if (min != null) return `${formatCurrency(min)} ${cur} ${t('prospects.detail.minBudget', 'min')}`
  if (max != null) return `${formatCurrency(max)} ${cur} ${t('prospects.detail.maxBudget', 'max')}`
  return range.currency ? `${cur}` : null
}

const hasPersonalInfo = (p: Prospect) => {
  const pi = p.personal_info as Record<string, unknown> | undefined
  if (!pi) return false
  if (pi.number_of_children !== undefined && pi.number_of_children !== null) return true
  const prev = pi.previous_address as Record<string, string> | undefined
  if (prev && (prev.street || prev.city || prev.country)) return true
  const ec = pi.emergency_contact as Record<string, string> | undefined
  if (ec && (ec.name || ec.phone_number)) return true
  return false
}

const hasEmploymentInfo = (p: Prospect) => {
  const ei = p.employment_info as Record<string, unknown> | undefined
  if (!ei) return false
  if (ei.employment_status && String(ei.employment_status).trim()) return true
  const ec = ei.employer_contact as Record<string, string> | undefined
  if (ec && (ec.name || ec.phone_number)) return true
  if (ei.income_verified !== undefined || ei.years_employed !== undefined) return true
  return false
}

// Schedule functions
const loadSchedules = async () => {
  isLoadingSchedules.value = true
  try {
    // Load all schedules and filter by prospect_id in config
    const response = await schedulesApi.getSchedules({ limit: 100 })
    const allSchedules = response.data.schedules || []

    // Filter schedules that are related to this prospect
    // Check if config contains prospect_id or if event_description/name mentions the prospect
    schedules.value = allSchedules.filter((schedule: TenantSchedule) => {
      const config = schedule.config || {}
      const prospectIdInConfig = config.prospect_id === prospectId.value
      const prospectNameLower = prospectName.value.toLowerCase()
      const prospectIdInName = schedule.name?.toLowerCase().includes(prospectNameLower)
      const prospectIdInDescription = schedule.description?.toLowerCase().includes(prospectNameLower)

      return prospectIdInConfig || prospectIdInName || prospectIdInDescription
    })
  } catch (error) {
    console.error('Failed to load schedules:', error)
    schedules.value = []
  } finally {
    isLoadingSchedules.value = false
  }
}

const loadScheduleDefinitions = async () => {
  try {
    const response = await schedulesApi.getScheduleDefinitions({ active_only: true })
    scheduleDefinitions.value = response.data.definitions || []
  } catch (error) {
    console.error('Failed to load schedule definitions:', error)
    scheduleDefinitions.value = []
  }
}

const handleCreateSchedule = () => {
  selectedSchedule.value = null
  showCreateScheduleModal.value = true
}

const handleScheduleEventSave = async (eventData: {
  definition_id?: string
  selectedDefinitionId?: string
  title?: string
  name?: string
  description?: string
  showRecurrence?: boolean
  recurrencePattern?: string
  recurrence?: string // From modal
  timezone?: string
  config?: Record<string, unknown>
  startDate?: Date | string
  endDate?: Date | string
  start?: string // ISO string from modal
  end?: string // ISO string from modal
  eventStartTime?: string
  eventEndTime?: string
  allDay?: boolean
  isAllDay?: boolean
  location?: string
  recipients?: string[]
  reminderMinutes?: number
}) => {
  try {
    // Add prospect_id to config
    const config = {
      ...(eventData.config || {}),
      prospect_id: prospectId.value,
      prospect_name: prospectName.value,
    }

    // Determine if this is a one-time event (no recurrence)
    // Check both recurrencePattern (from old interface) and recurrence (from modal)
    const recurrencePattern = eventData.recurrence || eventData.recurrencePattern
    const hasRecurrence = recurrencePattern && recurrencePattern.trim() !== '' && (eventData.showRecurrence !== false)
    const isOneTime = !hasRecurrence

    // For one-time events, event_start_time and event_end_time are required
    // Use start/end from modal (ISO strings) if available, otherwise fall back to other fields
    const eventStartTime = isOneTime
      ? (eventData.start || eventData.eventStartTime || (eventData.startDate ? new Date(eventData.startDate).toISOString() : undefined))
      : undefined

    const eventEndTime = isOneTime
      ? (eventData.end || eventData.eventEndTime || (eventData.endDate ? new Date(eventData.endDate).toISOString() : undefined))
      : undefined

    // For recurring schedules, end_date should be when recurrence stops
    let endDate = eventData.end || (eventData.endDate ? new Date(eventData.endDate).toISOString() : undefined)
    if (hasRecurrence && endDate) {
      // For recurring schedules, use the event end time as the recurrence end date
      // Or set a default end date (1 year from start) if not significantly later
      const startDate = new Date(eventData.start || eventData.startDate || new Date())
      const oneYearLater = new Date(startDate)
      oneYearLater.setFullYear(oneYearLater.getFullYear() + 1)
      const eventEndDate = new Date(endDate)
      if (eventEndDate <= oneYearLater) {
        endDate = oneYearLater.toISOString()
      }
    }

    if (selectedSchedule.value) {
      // Update existing schedule - only send fields that changed to avoid backend issues
      const existingHasCron = selectedSchedule.value.cron_expression && selectedSchedule.value.cron_expression.trim() !== ''
      const isOneTimeSchedule = selectedSchedule.value.occurrence_type === 'one_time' || !existingHasCron
      const isChangingToRecurring = hasRecurrence && !existingHasCron
      const isChangingToOneTime = !hasRecurrence && existingHasCron

      // Backend cannot convert one-time to recurring (no cron job to unregister).
      if (isOneTimeSchedule && isChangingToRecurring) {
        toast.error(t('schedules.errors.cannotConvertToRecurring', 'One-time schedules cannot be converted to recurring. Create a new schedule for a recurring version.'))
        return
      }

      const updateData: Record<string, unknown> = {
        name: eventData.title || eventData.name || '',
        description: eventData.description || '',
        config: config,
      }
      if (!isOneTimeSchedule) {
        updateData.timezone = eventData.timezone || Intl.DateTimeFormat().resolvedOptions().timeZone
      }

      // Only send cron/occurrence_type for recurring schedules; never convert one-time to recurring via update
      if (!isOneTimeSchedule) {
        if (isChangingToOneTime) {
          updateData.occurrence_type = 'one_time'
          // When switching to one-time, do not send cron_expression
        } else if (hasRecurrence && recurrencePattern?.trim()) {
          if (isChangingToRecurring || recurrencePattern.trim() !== selectedSchedule.value.cron_expression) {
            updateData.occurrence_type = 'recurring'
            updateData.cron_expression = recurrencePattern.trim()
          }
        }
      }

      // For one-time events, include event times
      if (isOneTime || !hasRecurrence) {
        if (eventStartTime) updateData.event_start_time = eventStartTime
        if (eventEndTime) updateData.event_end_time = eventEndTime
      }

      // Include dates
      if (eventData.start || eventData.startDate) {
        updateData.start_date = eventData.start || (eventData.startDate ? new Date(eventData.startDate).toISOString() : undefined)
      }
      if (endDate) {
        updateData.end_date = endDate
      }

      // Calendar event fields
      updateData.event_title = eventData.title || eventData.name || ''
      updateData.event_description = eventData.description || ''
      updateData.event_location = eventData.location || ''
      updateData.is_all_day = eventData.isAllDay || eventData.allDay || false
      updateData.event_attendees = eventData.recipients || []
      if (eventData.reminderMinutes !== undefined) {
        updateData.event_reminder_minutes = eventData.reminderMinutes
      }

      await schedulesApi.updateSchedule(selectedSchedule.value.id, updateData)
      toast.success({
        key: 'toasts.schedule.updated',
        fallback: t('schedules.messages.updated', 'Schedule updated successfully'),
      }, { timeout: 3000 })
    } else {
      // Create new schedule
      if (isOneTime && eventStartTime && eventEndTime) {
        // Use /schedules/events endpoint for one-time calendar events
        const definitionId = eventData.definition_id || eventData.selectedDefinitionId

        // Check if recipients are required for this definition
        let definition = scheduleDefinitions.value.find(
          (def: ScheduleDefinition) => def.id === definitionId
        )

        // If definition not found in cache, try to fetch it
        if (!definition && definitionId) {
          try {
            const defResponse = await schedulesApi.getScheduleDefinitions({ active_only: true })
            definition = defResponse.data.definitions.find(
              (def: ScheduleDefinition) => def.id === definitionId
            )
          } catch (error) {
            console.warn('Could not fetch definition:', error)
          }
        }

        const requiresRecipients = definition?.required_fields?.includes('recipients') || false

        // Build config - backend validates config against definition's required_fields (e.g. start_date, invoice_config)
        const eventConfig: Record<string, unknown> = {
          start_date: eventStartTime,
          end_date: eventEndTime,
        }
        if (definition?.schedule_type === 'invoice_generation' || definition?.required_fields?.includes('invoice_config')) {
          eventConfig.invoice_config = eventConfig.invoice_config ?? {}
        }
        if (Array.isArray(eventData.recipients) && eventData.recipients.length > 0) {
          eventConfig.recipients = eventData.recipients
        } else if (requiresRecipients) {
          eventConfig.recipients = []
        }

        // Validate that recipients are provided if required
        if (requiresRecipients && (!eventData.recipients || eventData.recipients.length === 0)) {
          toast.error(t('schedules.errors.recipientsRequired', 'Please select at least one recipient'))
          return
        }

        const calendarEventData: CreateCalendarEventRequest = {
          definition_id: definitionId || undefined,
          start_date: eventStartTime,
          end_date: eventEndTime,
          event_title: eventData.title || eventData.name || '',
          event_description: eventData.description || '',
          event_location: eventData.location || '',
          event_start_time: eventStartTime,
          event_end_time: eventEndTime,
          is_all_day: eventData.isAllDay || eventData.allDay || false,
          event_reminder_minutes: eventData.reminderMinutes || undefined,
          calendar_event_type: 'meeting',
          config: definitionId ? eventConfig : undefined,
        }
        await schedulesApi.createCalendarEvent(calendarEventData)
      } else {
        // Use regular createSchedule for recurring schedules (config must include start_date/end_date for definition validation)
        const startDateVal = eventData.start || (eventData.startDate ? new Date(eventData.startDate).toISOString() : undefined)
        const createData = {
          definition_id: eventData.definition_id || eventData.selectedDefinitionId || '',
          name: eventData.title || eventData.name || '',
          description: eventData.description || '',
          occurrence_type: hasRecurrence ? 'recurring' : 'one_time' as 'recurring' | 'one_time',
          cron_expression: hasRecurrence ? recurrencePattern.trim() : undefined,
          timezone: eventData.timezone || Intl.DateTimeFormat().resolvedOptions().timeZone,
          config: {
            ...config,
            start_date: startDateVal,
            end_date: endDate,
            ...(((eventData as { schedule_type?: string }).schedule_type === 'invoice_generation') ? { invoice_config: {} } : {}),
          },
          start_date: startDateVal,
          end_date: endDate,
          // Calendar event fields - event_start_time is REQUIRED for one-time events
          calendar_event_type: 'meeting',
          event_title: eventData.title || eventData.name || '',
          event_description: eventData.description || '',
          event_location: eventData.location || '',
          event_start_time: eventStartTime, // Required for one-time events
          event_end_time: eventEndTime, // Required for one-time events
          is_all_day: eventData.isAllDay || eventData.allDay || false,
          event_attendees: eventData.recipients || [],
          event_reminder_minutes: eventData.reminderMinutes || undefined,
        }
        await schedulesApi.createSchedule(createData)
      }
      toast.success({
        key: 'toasts.schedule.created',
        fallback: 'Schedule created successfully',
      }, { timeout: 3000 })
    }

    showCreateScheduleModal.value = false
    selectedSchedule.value = null
    await loadSchedules()
  } catch (error: unknown) {
    const errorObj = error as { response?: { data?: { message?: string } }; message?: string }
    console.error('Failed to save schedule:', error)
    toast.error({
      key: 'toasts.schedule.saveFailed',
      fallback: errorObj?.response?.data?.message || errorObj?.message || t('schedules.errors.saveFailed', 'Failed to save schedule'),
    }, { timeout: 5000 })
  }
}

const handleScheduleClick = (schedule: TenantSchedule) => {
  selectedSchedule.value = schedule
  showScheduleDetailModal.value = true
}

const handleEditSchedule = () => {
  if (selectedSchedule.value) {
    showScheduleDetailModal.value = false
    showCreateScheduleModal.value = true
  }
}

const handleDeleteSchedule = async (scheduleId: string) => {
  try {
    await schedulesApi.deleteSchedule(scheduleId)
    toast.success({
      key: 'toasts.schedule.deleted',
      fallback: 'Schedule deleted successfully',
    }, { timeout: 3000 })
    await loadSchedules()
  } catch (error: unknown) {
    const errorObj = error as { response?: { data?: { message?: string } }; message?: string }
    console.error('Failed to delete schedule:', error)
    toast.error({
      key: 'toasts.schedule.deleteFailed',
      fallback: errorObj?.response?.data?.message || errorObj?.message || t('schedules.errors.deleteFailed', 'Failed to delete schedule'),
    }, { timeout: 5000 })
  }
}

const onTabChange = (tab: 'overview' | 'schedules' | 'vetting' | 'documents') => {
  activeTab.value = tab
  if (tab === 'vetting') loadVettingStatus()
  if (tab === 'documents') void documentsSectionRef.value?.refresh?.()
}

/** Ref to the EntityDocumentsSection so we can refresh it programmatically
 *  after stage transitions (Approve, Promote to Renter, etc.) which produce
 *  new auto-generated documents. */
const documentsSectionRef = ref<{ refresh?: () => Promise<void> } | null>(null)

const handleClickOutsideActions = (e: MouseEvent) => {
  if (actionsDropdownRef.value && !actionsDropdownRef.value.contains(e.target as Node)) {
    closeActionsDropdown()
  }
}

onMounted(() => {
  loadProspect()
  loadScheduleDefinitions()
  document.addEventListener('click', handleClickOutsideActions)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutsideActions)
})

const handleEditProspect = () => {
  if (prospect.value?.id) router.push(`/prospect-management/${prospect.value.id}/edit`)
}

const getProspectActions = (): ActionItem[] => {
  if (!prospect.value) return []
  const s = prospect.value.status
  const items: ActionItem[] = []

  // Always available
  items.push({ id: 'edit-prospect', label: t('prospects.detail.editProspect', 'Edit Prospect'), icon: 'mdi:pencil-outline', onClick: handleEditProspect })

  // Schedule visit — available while still a prospect (even if they already have visits, can schedule more)
  if (s === 'prospect') {
    items.push({
      id: 'schedule-visit',
      label: hasScheduledVisits.value
        ? t('prospects.visits.scheduleAnother', 'Schedule Another Visit')
        : t('prospects.visits.scheduleVisit', 'Schedule Visit'),
      icon: 'mdi:calendar',
      onClick: handleScheduleVisit,
    })
  }

  // View schedule — always available
  items.push({ id: 'view-schedule', label: t('prospects.visits.viewSchedule', 'View Schedule'), icon: 'mdi:calendar-clock', onClick: handleViewSchedule })

  // Submit application — only while in prospect status
  if (canSubmitApplication.value) {
    items.push({ id: 'submit-application', label: t('prospects.vetting.submitApplication', 'Submit Application'), icon: 'mdi:clipboard-list-outline', onClick: openSubmitApplicationModal })
  }

  // Start Vetting — when prospect is applicant (precedes Approve)
  if (canStartVetting.value) {
    items.push({ id: 'start-vetting', label: t('prospects.vetting.startVetting', 'Start Vetting'), icon: 'mdi:shield-search', onClick: handleStartVetting, variant: 'default' })
  }

  // Approve — only after vetting has started
  if (canApprove.value) {
    items.push({ id: 'approve', label: t('prospects.detail.approve', 'Approve'), icon: 'mdi:check-circle-outline', onClick: handleApprove, variant: 'default' })
  }

  // Reject — available for most active statuses
  if (canReject.value) {
    items.push({ id: 'reject', label: t('prospects.detail.reject', 'Reject'), icon: 'mdi:close-circle-outline', onClick: handleReject, variant: 'destructive' })
  }

  // Send portal invitation — when approved
  if (canSendPortalInvitation.value) {
    items.push({
      id: 'send-invitation',
      label: isSendingInvitation.value ? t('prospects.sendInvitation.sending', 'Sending...') : t('prospects.sendInvitation.button', 'Send portal invitation'),
      icon: 'mdi:account-plus-outline',
      onClick: handleSendPortalInvitation,
      disabled: isSendingInvitation.value,
    })
  }

  // Create Lease CTA intentionally hidden: lease creation is no longer a
  // manual prospect action — it's driven by the downstream workflow (record
  // payment / promote-to-renter path).

  // Promote to renter — surfaced once the workflow exposes
  // `convert_to_renter` (after payment_received).
  if (canPromoteToRenter.value) {
    items.push({ id: 'promote-renter', label: t('prospects.promote.button', 'Promote to Renter'), icon: 'mdi:account-check-outline', onClick: handlePromoteToRenter })
  }

  // Record Payment — surfaced by the workflow once a lease exists and the
  // next step is the initial payment.
  if (canRecordPayment.value) {
    items.push({
      id: 'record-payment',
      label: t('prospects.actions.record_payment', 'Record Payment'),
      icon: 'mdi:credit-card-outline',
      onClick: handleRecordPayment,
      variant: 'default',
    })
  }

  // Config-driven post-approval stage advances (pre_delivery, delivering,
  // keys_handed_over, etc.) — picked up automatically from the workflow.
  for (const action of dynamicStageActions.value) {
    items.push({
      id: `stage-${action}`,
      label: getActionLabel(action),
      icon: 'mdi:arrow-right-circle-outline',
      onClick: () => handleAdvanceStage(action),
    })
  }

  return items
}

/**
 * True when this prospect has at least one scheduled property-viewing.
 *
 * There is no dedicated visits endpoint yet — the Visits tab has been hidden
 * for that reason. But property viewings scheduled via `ScheduleVisitModal`
 * are created as real calendar-event schedules (`calendar_event_type ===
 * 'viewing'`, see `handleVisitScheduled`) and live in `schedules.value` —
 * the same source the Schedules tab's calendar reads from. That real data is
 * enough to drive the lifecycle button.
 */
const hasScheduledVisits = computed(() =>
  schedules.value.some((s) => s.calendar_event_type === 'viewing'),
)

/**
 * Primary "next step" action for the current prospect lifecycle stage.
 * Shows the single most relevant action as the main button.
 *
 * Lifecycle flow:
 *   prospect (no visits)  → Schedule Visit
 *   prospect (has visits) → Submit Application
 *   applicant / application_submitted / in_vetting → Approve
 *   approved (no renter)  → Promote to Renter / Send portal invitation
 *   rejected / renter     → (none)
 */
const primaryProspectAction = computed((): ActionItem | null => {
  if (!prospect.value) return null
  const s = prospect.value.status

  if (s === 'prospect') {
    // If prospect already has scheduled/completed visits, the next step is "Submit Application"
    if (hasScheduledVisits.value) {
      return { id: 'submit-application', label: t('prospects.vetting.submitApplication', 'Submit Application'), icon: 'mdi:clipboard-list-outline', onClick: openSubmitApplicationModal }
    }
    return { id: 'schedule-visit', label: t('prospects.visits.scheduleVisit', 'Schedule Visit'), icon: 'mdi:calendar', onClick: handleScheduleVisit }
  }

  // PoC parity: after the application is submitted, the next step is
  // Start Vetting (backend transitions applicant → in_vetting). Only once
  // vetting has begun does Approve become the primary CTA. This matches the
  // backend's `/transitions` exposure — `approve` isn't returned for
  // `applicant`/`application_submitted`, so the prior Approve CTA here
  // would 409.
  if (['applicant', 'application_submitted'].includes(s || '')) {
    return {
      id: 'start-vetting',
      label: t('prospects.vetting.startVetting', 'Start Vetting'),
      icon: 'mdi:shield-search',
      onClick: handleStartVetting,
      variant: 'default',
    }
  }
  if (s === 'in_vetting') {
    return { id: 'approve', label: t('prospects.detail.approve', 'Approve'), icon: 'mdi:check-circle-outline', onClick: handleApprove, variant: 'default' }
  }

  // Post-approval. The primary CTA is whatever the backend's /transitions
  // endpoint actually exposes — we don't hardcode an order. Per the latest
  // product direction (Serge): payment should precede lease creation
  // ("if you have not paid, why are we drafting a lease for you?"). Our
  // ordering below reflects that PREFERENCE only — if the backend doesn't
  // expose `record_payment` from `approved`, we fall through to whatever it
  // does expose, just like the PoC. No auto-fire here; the operator drives
  // the next step explicitly.
  if (s === 'approved' && !prospect.value.renter_profile_id) {
    if (canRecordPayment.value) {
      return { id: 'record-payment', label: t('prospects.actions.record_payment', 'Record Payment'), icon: 'mdi:credit-card-outline', onClick: handleRecordPayment, variant: 'default' }
    }
    if (canCreateLease.value) {
      return {
        id: 'create-lease',
        label: t('prospects.actions.create_lease', 'Create Lease'),
        icon: 'mdi:file-document-edit-outline',
        onClick: handleCreateLease,
        variant: 'default',
      }
    }
    if (canSendPortalInvitation.value) {
      return {
        id: 'send-invitation',
        label: isSendingInvitation.value ? t('prospects.sendInvitation.sending', 'Sending...') : t('prospects.sendInvitation.button', 'Send portal invitation'),
        icon: 'mdi:account-plus-outline',
        onClick: handleSendPortalInvitation,
        disabled: isSendingInvitation.value,
      }
    }
  }

  // On `lease_created` (and any state where the backend exposes
  // `record_payment`), Record Payment is the primary next step.
  if (canRecordPayment.value) {
    return { id: 'record-payment', label: t('prospects.actions.record_payment', 'Record Payment'), icon: 'mdi:credit-card-outline', onClick: handleRecordPayment, variant: 'default' }
  }

  // Post-payment stage walk. Backend's `NextActiveStage` exposes exactly one
  // forward action per status: schedule_inspection → start_delivery →
  // hand_over_keys → convert_to_renter. Each gets the primary CTA seat so the
  // operator advances the workflow with a single explicit click per stage
  // (matches Serge's diagram chain: pre-delivery visit → schedule delivery →
  // handover → renter).
  const POST_PAYMENT_STAGE_ACTIONS: { action: string; label: string; icon: string }[] = [
    { action: 'schedule_inspection', label: t('prospects.actions.schedule_inspection', 'Schedule inspection'), icon: 'mdi:clipboard-check-outline' },
    { action: 'start_delivery',     label: t('prospects.actions.start_delivery',     'Start delivery'),       icon: 'mdi:truck-delivery-outline' },
    { action: 'hand_over_keys',     label: t('prospects.actions.hand_over_keys',     'Hand over keys'),       icon: 'mdi:key-outline' },
  ]
  for (const stage of POST_PAYMENT_STAGE_ACTIONS) {
    if (canPerformAction(stage.action)) {
      return {
        id: `stage-${stage.action}`,
        label: stage.label,
        icon: stage.icon,
        onClick: () => handleAdvanceStage(stage.action),
        variant: 'default',
      }
    }
  }

  // Final stage: `keys_handed_over` exposes `convert_to_renter` and the
  // backend's atomic /convert-to-renter endpoint creates the renter +
  // transitions the prospect in one call.
  if (!prospect.value.renter_profile_id && canPromoteToRenter.value) {
    return { id: 'promote-renter', label: t('prospects.promote.button', 'Promote to Renter'), icon: 'mdi:account-check-outline', onClick: handlePromoteToRenter, variant: 'default' }
  }

  return null
})

/**
 * Secondary "next likely" action surfaced inline next to the primary so the
 * agent sees the typical follow-up move without opening the dropdown.
 *
 * Pairing rule (one step ahead of primary):
 *   prospect (no visits)  → primary: Schedule Visit       · next: Submit Application
 *   prospect (has visits) → primary: Submit Application   · next: Schedule Another Visit
 *   applicant/in_vetting  → primary: Approve              · next: Reject
 *   approved (no renter)  → primary: Promote to Renter    · next: Send portal invitation
 */
const nextProspectAction = computed((): ActionItem | null => {
  if (!prospect.value) return null
  const primary = primaryProspectAction.value
  if (!primary) return null
  const all = getProspectActions()

  const candidatesByPrimary: Record<string, string[]> = {
    'schedule-visit': ['submit-application'],
    'submit-application': ['schedule-visit'],
    'approve': ['reject'],
    'promote-renter': ['send-invitation'],
    'send-invitation': ['promote-renter'],
  }
  const wanted = candidatesByPrimary[primary.id] || []
  for (const id of wanted) {
    const found = all.find((a) => a.id === id)
    if (found) return found
  }
  return null
})

/** All other actions (excluding primary + next) for the "Actions" dropdown. */
const otherProspectActions = computed((): ActionItem[] => {
  const primary = primaryProspectAction.value
  const next = nextProspectAction.value
  const all = getProspectActions()
  return all.filter((a) => a.id !== primary?.id && a.id !== next?.id)
})

/** Prospect has already been promoted to a renter. Surface a static
 *  "Already a renter ✓" pill that links to the renter detail page. */
const isAlreadyRenter = computed(() => !!prospect.value?.renter_profile_id)

const showActionsDropdown = ref(false)
const actionsDropdownRef = ref<HTMLElement | null>(null)
const closeActionsDropdown = () => { showActionsDropdown.value = false }
const toggleActionsDropdown = () => { showActionsDropdown.value = !showActionsDropdown.value }

const onActionClick = (action: ActionItem) => {
  if (action.disabled || isCtaBusy.value) return
  closeActionsDropdown()
  runCtaAction(action.label, () => action.onClick())
}

</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
    <!-- Page Header -->
    <PageHeader
      :breadcrumbs="breadcrumbItems"
    />

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
      <div
        class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary"
      ></div>
    </div>

    <!-- Prospect Details -->
    <div v-else-if="prospect" class="max-w-6xl mx-auto">
      <!-- Back link only — actions moved to the hero card -->
      <div class="mb-4">
        <button
          @click="router.push('/prospect-management')"
          class="inline-flex items-center gap-2 text-sm text-slate-500 hover:text-foreground transition-colors"
        >
          <Icon icon="mdi:arrow-left" :size="16" />
          {{ t('prospects.detail.backToProspects', 'Back to Prospects') }}
        </button>
      </div>

      <!-- Profile Header Card (hero) — identity left, lifecycle CTAs right -->
      <div class="bg-white border border-zinc-100 rounded-xl p-4 sm:p-6 mb-6 shadow-sm">
        <div class="flex flex-col lg:flex-row lg:items-start gap-4 lg:gap-6">
          <div class="w-14 h-14 sm:w-16 sm:h-16 rounded-full bg-primary-50 text-primary flex items-center justify-center shrink-0">
            <span class="text-lg sm:text-xl font-semibold">{{ prospectNameDisplay?.split(' ').map((n: string) => n[0]).join('').slice(0, 2).toUpperCase() }}</span>
          </div>
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2 flex-wrap">
              <h1 class="text-xl sm:text-2xl font-bold text-zinc-900">{{ prospectNameDisplay }}</h1>
              <span :class="['inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium border', getStatusBadgeClass(prospect.status)]">
                {{ t(`prospects.status.${prospect.status}`, prospect.status) }}
              </span>
              <span v-if="prospect.source" class="inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium bg-zinc-50 text-zinc-600 border border-zinc-200">
                {{ t(`prospects.sources.${prospect.source}`, prospect.source) }}
              </span>
              <button type="button" :title="t('prospects.detail.copyId', 'Copy Prospect ID')" class="group inline-flex items-center gap-1 font-mono text-xs text-zinc-400 bg-zinc-50 hover:bg-zinc-100 px-2 py-0.5 rounded border border-zinc-200 transition-colors" @click="copyProspectId">
                {{ prospectIdShort }}
                <Icon icon="mdi:content-copy" :size="12" class="opacity-0 group-hover:opacity-100 transition-opacity shrink-0" />
              </button>
            </div>
            <div class="flex flex-wrap items-center gap-3 mt-1.5 text-sm text-zinc-500">
              <span v-if="prospect.email" class="truncate">{{ prospect.email }}</span>
              <span v-if="prospect.phone_number || prospect.phone">{{ prospect.phone_number || prospect.phone || prospect.PhoneNumber }}</span>
            </div>
            <div class="flex flex-wrap items-center gap-4 mt-2 text-xs text-zinc-400">
              <span v-if="prospect.desired_move_date" class="flex items-center gap-1">
                <Icon icon="mdi:calendar" :size="14" />
                {{ t('prospects.form.desiredMoveDate', 'Move date') }}: {{ formatDate(prospect.desired_move_date) }}
              </span>
              <span v-if="formatBudgetRange(prospect.budget_range)" class="flex items-center gap-1">
                <Icon icon="mdi:currency-usd" :size="14" />
                {{ formatBudgetRange(prospect.budget_range) }}
              </span>
              <span class="flex items-center gap-1">
                <Icon icon="mdi:home-outline" :size="14" />
                <template v-if="interestedPropertiesList.length > 0">{{ interestedPropertiesList.length }} {{ t('prospects.detail.interestedProperties', 'properties') }}</template>
                <template v-else-if="assignedProperty">{{ assignedProperty.title }}</template>
                <template v-else>{{ t('prospects.detail.noPropertyAssigned', 'No property') }}</template>
              </span>
            </div>
          </div>

          <!-- Lifecycle CTAs in the hero (primary · next · more) -->
          <div class="flex items-center gap-2 flex-wrap lg:justify-end shrink-0">
            <!-- Already-a-renter pill — replaces "Promote to renter" once the
                 prospect has been promoted. Links to the renter detail page. -->
            <RouterLink
              v-if="isAlreadyRenter"
              :to="{ name: 'renter-detail', params: { id: prospect.renter_profile_id! } }"
              class="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg border border-emerald-200 bg-emerald-50 text-emerald-800 text-sm font-semibold hover:bg-emerald-100 transition-colors"
              :title="t('prospects.detail.viewRenter', 'View renter')"
            >
              <Icon icon="mdi:check-circle" :size="18" class="text-emerald-600" />
              <span>{{ t('prospects.detail.alreadyRenter', 'Already a renter') }}</span>
            </RouterLink>
            <template v-if="primaryProspectAction">
              <button
                type="button"
                :disabled="primaryProspectAction.disabled || isCtaBusy"
                class="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg bg-primary text-white hover:bg-primary/90 text-sm font-semibold shadown-xs transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                @click="runCtaAction(primaryProspectAction.label, () => primaryProspectAction!.onClick())"
              >
                <Icon v-if="typeof primaryProspectAction.icon === 'string'" :icon="primaryProspectAction.icon" :size="18" />
                <span>{{ primaryProspectAction.label }}</span>
              </button>
            </template>
            <template v-if="nextProspectAction">
              <button
                type="button"
                :disabled="nextProspectAction.disabled || isCtaBusy"
                :class="[
                  'inline-flex items-center gap-2 px-4 py-2.5 rounded-lg text-sm font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed',
                  nextProspectAction.variant === 'destructive'
                    ? 'border border-destructive/30 text-destructive hover:bg-destructive/5'
                    : 'border border-border bg-card text-foreground hover:bg-muted',
                ]"
                @click="runCtaAction(nextProspectAction.label, () => nextProspectAction!.onClick())"
              >
                <Icon v-if="typeof nextProspectAction.icon === 'string'" :icon="nextProspectAction.icon" :size="18" />
                <span>{{ nextProspectAction.label }}</span>
              </button>
            </template>
            <div v-if="otherProspectActions.length > 0" ref="actionsDropdownRef" class="relative inline-block">
              <button
                type="button"
                class="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg bg-primary text-primary-foreground hover:bg-primary/90 text-sm font-semibold shadown-xs transition-colors"
                @click.stop="toggleActionsDropdown"
              >
                <Icon icon="mdi:dots-horizontal" :size="18" />
                <span>{{ t('prospects.detail.moreActions', 'Actions') }}</span>
                <Icon icon="mdi:chevron-down" :size="16" :class="showActionsDropdown ? 'rotate-180 transition-transform' : 'transition-transform'" />
              </button>
              <Transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="opacity-0 scale-95"
                enter-to-class="opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="opacity-100 scale-100"
                leave-to-class="opacity-0 scale-95"
              >
                <div
                  v-show="showActionsDropdown"
                  class="absolute right-0 mt-2 w-56 rounded-lg border border-border bg-card shadown-md z-50 py-1"
                >
                  <button
                    v-for="action in otherProspectActions"
                    :key="action.id"
                    type="button"
                    :disabled="action.disabled"
                    class="w-full flex items-center gap-2.5 px-3 py-2.5 text-sm text-left transition-colors"
                    :class="[
                      action.variant === 'destructive'
                        ? 'text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20'
                        : 'text-foreground hover:bg-accent',
                      action.disabled ? 'opacity-50 cursor-not-allowed' : 'cursor-pointer',
                    ]"
                    @click="onActionClick(action)"
                  >
                    <Icon v-if="typeof action.icon === 'string'" :icon="action.icon" :size="16" class="shrink-0" />
                    <span class="flex-1">{{ action.label }}</span>
                  </button>
                </div>
              </Transition>
            </div>
          </div>
        </div>
      </div>

      <!-- Tabs -->
      <div class="bg-white border border-zinc-100 rounded-xl shadow-sm mb-6 overflow-hidden">
        <div class="border-b border-slate-200 dark:border-slate-700">
          <div class="flex gap-1 p-2">
            <button
              @click="onTabChange('overview')"
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md transition-colors',
                activeTab === 'overview'
                  ? 'bg-primary text-white'
                  : 'text-muted-foreground hover:text-foreground hover:bg-accent'
              ]"
            >
              {{ t('common.overview', 'Overview') }}
            </button>
            <button
              @click="onTabChange('schedules')"
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md transition-colors',
                activeTab === 'schedules'
                  ? 'bg-primary text-white'
                  : 'text-muted-foreground hover:text-foreground hover:bg-accent'
              ]"
            >
              {{ t('prospects.schedules.title', 'Schedules') }}
            </button>
            <button
              @click="onTabChange('vetting')"
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md transition-colors',
                activeTab === 'vetting'
                  ? 'bg-primary text-white'
                  : 'text-muted-foreground hover:text-foreground hover:bg-accent'
              ]"
            >
              {{ t('prospects.vetting.title', 'Vetting') }}
            </button>
            <button
              @click="onTabChange('documents')"
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md transition-colors',
                activeTab === 'documents'
                  ? 'bg-primary text-white'
                  : 'text-muted-foreground hover:text-foreground hover:bg-accent'
              ]"
            >
              {{ t('prospects.detail.documentsTab', 'Documents') }}
            </button>
          </div>
        </div>

        <!-- Tab Content -->
        <div class="p-6">
          <!-- Overview Tab -->
          <div v-if="activeTab === 'overview'" class="space-y-6">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4 sm:gap-6">
              <!-- Interested Properties -->
              <div class="bg-white border border-zinc-100 rounded-xl p-5 shadow-sm">
                <div class="flex items-center justify-between mb-3">
                  <h3 class="text-sm font-semibold text-zinc-900 flex items-center gap-2">
                    <Icon icon="mdi:home-outline" :size="16" class="text-primary" />
                    {{ t('prospects.detail.interestedProperties', 'Interested Properties') }}
                  </h3>
                  <button
                    @click="handleAssignProperty"
                    class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-medium border border-zinc-200 hover:bg-zinc-50 transition-colors"
                  >
                    <Icon icon="mdi:pencil" :size="12" />
                    {{ assignedProperty ? t('common.edit', 'Edit') : t('prospects.detail.assignProperty', 'Assign') }}
                  </button>
                </div>
                <!-- Each property: title + status + key specs + address.
                     Falls back to assignedProperty if interested list is empty.
                     Clickable → opens the property detail page. -->
                <div
                  v-if="interestedPropertiesList.length > 0 || assignedProperty"
                  class="space-y-3"
                >
                  <RouterLink
                    v-for="prop in (interestedPropertiesList.length > 0 ? interestedPropertiesList : [assignedProperty]).filter(Boolean)"
                    :key="(prop as Property).id"
                    :to="{ name: 'property-detail', params: { id: (prop as Property).id } }"
                    class="block rounded-lg border border-zinc-200 hover:border-primary/40 hover:bg-primary/5 transition-colors p-3 -mx-1"
                  >
                    <div class="flex items-start justify-between gap-2 mb-1.5">
                      <p class="font-semibold text-zinc-900 text-sm truncate">
                        {{ (prop as Property).title || t('prospects.detail.propertyUnavailable', 'Property (unavailable)') }}
                      </p>
                      <span
                        v-if="(prop as Property).property_status"
                        class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border whitespace-nowrap shrink-0"
                        :class="(prop as Property).property_status === 'available'
                          ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
                          : 'bg-zinc-50 text-zinc-600 border-zinc-200'"
                      >
                        {{ t(`properties.status.${(prop as Property).property_status}`, ((prop as Property).property_status as string).replace(/_/g, ' ')) }}
                      </span>
                    </div>
                    <p v-if="(prop as Property).address" class="text-xs text-zinc-500 mb-2">
                      {{ formatPropertyAddress(prop as Property) }}
                    </p>
                    <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-zinc-600">
                      <span v-if="(prop as Property).property_type" class="flex items-center gap-1 capitalize">
                        <Icon icon="mdi:home-variant-outline" :size="12" class="text-zinc-400" />
                        {{ t(`properties.types.${(prop as Property).property_type}`, ((prop as Property).property_type as string)) }}
                      </span>
                      <span v-if="(prop as Property).characteristics?.bedrooms" class="flex items-center gap-1">
                        <Icon icon="mdi:bed-outline" :size="12" class="text-zinc-400" />
                        {{ (prop as Property).characteristics?.bedrooms }} {{ t('properties.bedroomsShort', 'bd') }}
                      </span>
                      <span v-if="(prop as Property).characteristics?.bathrooms" class="flex items-center gap-1">
                        <Icon icon="mdi:shower" :size="12" class="text-zinc-400" />
                        {{ (prop as Property).characteristics?.bathrooms }} {{ t('properties.bathroomsShort', 'ba') }}
                      </span>
                      <span v-if="(prop as Property).characteristics?.total_area" class="flex items-center gap-1">
                        <Icon icon="mdi:ruler-square" :size="12" class="text-zinc-400" />
                        {{ (prop as Property).characteristics?.total_area }} m²
                      </span>
                      <span v-if="(prop as Property).characteristics?.parking_spaces" class="flex items-center gap-1">
                        <Icon icon="mdi:car" :size="12" class="text-zinc-400" />
                        {{ (prop as Property).characteristics?.parking_spaces }}
                      </span>
                      <span v-if="(prop as Property).characteristics?.furnishing && (prop as Property).characteristics?.furnishing !== 'unfurnished'" class="capitalize">
                        {{ (prop as Property).characteristics?.furnishing }}
                      </span>
                    </div>
                  </RouterLink>
                </div>
                <div v-else class="text-sm text-zinc-400">{{ t('prospects.detail.noPropertyAssigned', 'No property assigned') }}</div>
              </div>

              <!-- Source Details -->
              <div v-if="prospect.source || prospect.source_details" class="bg-white border border-zinc-100 rounded-xl p-5 shadow-sm">
                <h3 class="text-sm font-semibold text-zinc-900 mb-3 flex items-center gap-2">
                  <Icon icon="mdi:office-building" :size="16" class="text-primary" />
                  {{ t('prospects.detail.source', 'Source') }}
                </h3>
                <p class="text-sm font-medium text-zinc-900 capitalize">{{ t(`prospects.sources.${prospect.source}`, prospect.source ?? '') }}</p>
                <div v-if="prospect.source_details && Object.keys(prospect.source_details).length > 0" class="mt-2 text-xs text-zinc-500 space-y-0.5">
                  <template v-for="(val, key) in prospect.source_details" :key="key">
                    <div v-if="val != null && val !== ''">
                      <span class="capitalize">{{ String(key).replace(/_/g, ' ') }}:</span> {{ String(val) }}
                    </div>
                  </template>
                </div>
              </div>

              <!-- Personal Information (only when has data) -->
              <div v-if="hasPersonalInfo(prospect)" class="bg-white border border-zinc-100 rounded-xl p-5 shadow-sm">
                <h3 class="text-sm font-semibold text-foreground mb-3 flex items-center gap-2">
                  <Icon icon="mdi:account-group-outline" :size="16" class="text-slate-500" />
                  {{ t('prospects.detail.personalInfo', 'Personal Information') }}
                </h3>
                <dl class="space-y-2 text-sm">
                  <div>
                    <dt class="text-muted-foreground">{{ t('prospects.detail.numberOfChildren', 'Number of Children') }}</dt>
                    <dd class="mt-0.5 text-foreground">
                      {{ prospect.personal_info && (prospect.personal_info as any).number_of_children !== undefined ? (prospect.personal_info as any).number_of_children : '—' }}
                    </dd>
                  </div>
                  <div>
                    <dt class="text-muted-foreground">{{ t('prospects.detail.previousAddress', 'Previous Address') }}</dt>
                    <dd class="mt-0.5 text-foreground">
                      <template v-if="prospect.personal_info?.previous_address && typeof prospect.personal_info.previous_address === 'object'">
                        <span v-if="(prospect.personal_info.previous_address as any).street || (prospect.personal_info.previous_address as any).city || (prospect.personal_info.previous_address as any).country">
                          {{ [(prospect.personal_info.previous_address as any).street, (prospect.personal_info.previous_address as any).city, (prospect.personal_info.previous_address as any).country].filter(Boolean).join(', ') }}
                        </span>
                        <span v-else>—</span>
                      </template>
                      <span v-else>—</span>
                    </dd>
                  </div>
                  <div>
                    <dt class="text-muted-foreground">{{ t('prospects.detail.emergencyContact', 'Emergency Contact') }}</dt>
                    <dd class="mt-0.5 text-foreground">
                      <template v-if="prospect.personal_info?.emergency_contact && typeof prospect.personal_info.emergency_contact === 'object'">
                        <span v-if="(prospect.personal_info.emergency_contact as any).name || (prospect.personal_info.emergency_contact as any).phone_number">
                          {{ (prospect.personal_info.emergency_contact as any).name || '—' }}
                          <span v-if="(prospect.personal_info.emergency_contact as any).phone_number" class="text-muted-foreground"> · {{ (prospect.personal_info.emergency_contact as any).phone_number }}</span>
                        </span>
                        <span v-else>—</span>
                      </template>
                      <span v-else>—</span>
                    </dd>
                  </div>
                </dl>
              </div>

              <!-- Employment Information (only when has data) -->
              <div v-if="hasEmploymentInfo(prospect)" class="bg-white border border-zinc-100 rounded-xl p-5 shadow-sm">
                <h3 class="text-sm font-semibold text-foreground mb-3 flex items-center gap-2">
                  <Icon icon="mdi:briefcase-outline" :size="16" class="text-slate-500" />
                  {{ t('prospects.detail.employmentInfo', 'Employment Information') }}
                </h3>
                <dl class="space-y-2 text-sm">
                  <div>
                    <dt class="text-muted-foreground">{{ t('prospects.detail.employmentStatus', 'Employment Status') }}</dt>
                    <dd class="mt-0.5 text-foreground">
                      {{ (prospect.employment_info as any)?.employment_status ? translateEmploymentStatus(String((prospect.employment_info as any).employment_status)) : '—' }}
                    </dd>
                  </div>
                  <div>
                    <dt class="text-muted-foreground">{{ t('prospects.detail.employerContact', 'Employer Contact') }}</dt>
                    <dd class="mt-0.5 text-foreground">
                      <template v-if="prospect.employment_info?.employer_contact && typeof prospect.employment_info.employer_contact === 'object'">
                        <span v-if="(prospect.employment_info.employer_contact as any).name || (prospect.employment_info.employer_contact as any).phone_number">
                          {{ (prospect.employment_info.employer_contact as any).name || '—' }}
                          <span v-if="(prospect.employment_info.employer_contact as any).phone_number" class="text-muted-foreground"> · {{ (prospect.employment_info.employer_contact as any).phone_number }}</span>
                        </span>
                        <span v-else>—</span>
                      </template>
                      <span v-else>—</span>
                    </dd>
                  </div>
                  <div>
                    <dt class="text-muted-foreground">{{ t('prospects.detail.incomeVerified', 'Income Verified') }}</dt>
                    <dd class="mt-0.5" :class="(prospect.employment_info as any)?.income_verified ? 'text-green-600 font-medium' : 'text-muted-foreground'">
                      {{ (prospect.employment_info as any)?.income_verified !== undefined ? ((prospect.employment_info as any).income_verified ? t('common.yes', 'Yes') : t('common.no', 'No')) : '—' }}
                    </dd>
                  </div>
                  <div>
                    <dt class="text-muted-foreground">{{ t('prospects.detail.yearsEmployed', 'Years Employed') }}</dt>
                    <dd class="mt-0.5 text-foreground">
                      {{ (prospect.employment_info as any)?.years_employed !== undefined ? (prospect.employment_info as any).years_employed : '—' }}
                    </dd>
                  </div>
                </dl>
              </div>
            </div>

            <!-- Status History (timeline) -->
            <div v-if="prospect.status_history && prospect.status_history.length > 0" class="bg-card border border-border rounded-xl shadow-sm overflow-hidden">
              <div class="px-5 py-3.5 border-b border-border flex items-center justify-between">
                <h3 class="text-sm font-semibold text-foreground flex items-center gap-2">
                  <Icon icon="mdi:timeline-clock-outline" :size="18" class="text-primary shrink-0" />
                  {{ t('prospects.detail.statusHistory', 'Status History') }}
                </h3>
                <span class="inline-flex items-center gap-1 text-[11px] font-medium text-muted-foreground bg-muted/60 rounded-full px-2 py-0.5">
                  <Icon icon="mdi:map-marker-path" :size="12" aria-hidden="true" />
                  {{ prospect.status_history.length }}
                  {{ t('prospects.detail.statusHistorySteps', prospect.status_history.length === 1 ? 'step' : 'steps') }}
                </span>
              </div>
              <div class="px-5 py-5">
                <ol class="relative">
                  <!-- Vertical connector line spanning the timeline. Positioned to pass
                       through the center of the 28px icon nodes (28/2 = 14px). -->
                  <span
                    class="absolute left-[14px] top-4 bottom-4 w-px bg-gradient-to-b from-border via-border to-transparent"
                    aria-hidden="true"
                  />
                  <li
                    v-for="(history, index) in prospect.status_history"
                    :key="index"
                    class="relative flex gap-4 items-start"
                    :class="index !== prospect.status_history.length - 1 ? 'pb-5' : ''"
                  >
                    <!-- Icon node: white icon on a status-coloured fill with a soft ring -->
                    <span
                      class="relative z-[1] shrink-0 w-7 h-7 rounded-full text-white flex items-center justify-center ring-4 shadow-sm"
                      :class="getStatusTimelineRingClass(history.to_status)"
                      aria-hidden="true"
                    >
                      <Icon :icon="getStatusTimelineIcon(history.to_status)" :size="14" />
                    </span>
                    <div class="min-w-0 flex-1 -mt-0.5">
                      <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                        <span
                          class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold"
                          :class="getStatusBadgeClass(history.to_status)"
                        >
                          {{ t(`prospects.status.${history.to_status}`, history.to_status) }}
                        </span>
                        <span
                          v-if="history.from_status && history.from_status !== history.to_status"
                          class="inline-flex items-center gap-1 text-[11px] text-muted-foreground"
                        >
                          <Icon icon="mdi:arrow-right-thin" :size="12" aria-hidden="true" />
                          {{ t('prospects.detail.from', 'from') }}
                          <span class="font-medium text-foreground/80">
                            {{ t(`prospects.status.${history.from_status}`, history.from_status) }}
                          </span>
                        </span>
                      </div>
                      <p class="mt-1.5 text-sm font-medium text-foreground leading-snug">
                        {{ getTransitionLabel(history) }}
                      </p>
                      <div class="mt-1 flex items-center gap-1.5 text-[11px] text-muted-foreground tabular-nums">
                        <Icon icon="mdi:clock-outline" :size="12" aria-hidden="true" />
                        {{ formatDate(history.transition_at) }}
                      </div>
                    </div>
                  </li>
                </ol>
              </div>
            </div>

            <!-- References -->
            <div v-if="prospect.references && prospect.references.length > 0" class="bg-card border border-border rounded-xl shadow-sm overflow-hidden">
              <div class="px-5 py-3 border-b border-border flex items-center gap-2">
                <Icon icon="mdi:account-group-outline" :size="18" class="text-primary shrink-0" />
                <h3 class="text-sm font-semibold text-foreground">
                  {{ t('prospects.detail.references', 'References') }}
                </h3>
                <span class="ml-auto text-xs text-muted-foreground">
                  {{ (prospect.references as ApplicationReference[]).length }}
                </span>
              </div>
              <ul class="divide-y divide-border">
                <li
                  v-for="(reference, index) in (prospect.references as ApplicationReference[])"
                  :key="index"
                  class="px-5 py-4"
                >
                  <div class="flex items-start gap-3">
                    <!-- Initials avatar -->
                    <div class="shrink-0 w-9 h-9 rounded-full bg-primary-100 dark:bg-primary-700/30 flex items-center justify-center">
                      <span class="text-xs font-semibold text-primary-700 dark:text-primary-300">
                        {{ reference.name
                            ? reference.name.split(/\s+/).map((p) => p[0]).filter(Boolean).slice(0,2).join('').toUpperCase()
                            : '?' }}
                      </span>
                    </div>
                    <div class="min-w-0 flex-1">
                      <p class="text-sm font-semibold text-foreground truncate">
                        {{ reference.name || t('prospects.vetting.referenceName', 'Name') }}
                      </p>
                      <p v-if="reference.relationship" class="text-xs text-muted-foreground mt-0.5">
                        {{ reference.relationship }}
                      </p>
                    </div>
                    <span
                      v-if="reference.years_known != null"
                      class="shrink-0 inline-flex items-center gap-1 rounded-full bg-muted/60 px-2 py-0.5 text-[11px] font-medium text-muted-foreground"
                    >
                      <Icon icon="mdi:clock-outline" :size="11" />
                      {{ reference.years_known }} {{ t('prospects.detail.yearsLabel', 'yrs') }}
                    </span>
                  </div>
                  <dl
                    v-if="reference.phone || reference.email"
                    class="mt-3 grid grid-cols-1 sm:grid-cols-2 gap-x-4 gap-y-1.5"
                  >
                    <div v-if="reference.phone" class="flex items-center gap-2 text-sm min-w-0">
                      <Icon icon="mdi:phone-outline" :size="14" class="text-muted-foreground shrink-0" />
                      <a :href="`tel:${reference.phone}`" class="text-foreground hover:text-primary truncate">
                        {{ reference.phone }}
                      </a>
                    </div>
                    <div v-if="reference.email" class="flex items-center gap-2 text-sm min-w-0">
                      <Icon icon="mdi:email-outline" :size="14" class="text-muted-foreground shrink-0" />
                      <a :href="`mailto:${reference.email}`" class="text-foreground hover:text-primary truncate">
                        {{ reference.email }}
                      </a>
                    </div>
                  </dl>
                </li>
              </ul>
            </div>

            <!-- Documents -->
            <div v-if="prospect.documents && prospect.documents.length > 0" class="bg-muted/30 rounded-lg p-4">
              <h3 class="font-semibold text-foreground mb-4 flex items-center gap-2">
                <Icon icon="mdi:file-document-outline" :size="20" class="text-muted-foreground" />
                {{ t('prospects.detail.documents', 'Documents') }}
              </h3>
              <div class="space-y-2">
                <div
                  v-for="(document, index) in prospect.documents"
                  :key="index"
                  class="p-3 bg-background rounded border border-border text-sm"
                >
                  <pre class="text-xs whitespace-pre-wrap">{{ JSON.stringify(document, null, 2) }}</pre>
                </div>
              </div>
            </div>

            <!-- Tags -->
            <div v-if="prospect.tags && prospect.tags.length > 0" class="bg-muted/30 rounded-lg p-4">
              <h3 class="font-semibold text-foreground mb-4 flex items-center gap-2">
                <Icon icon="mdi:tag-outline" :size="20" class="text-muted-foreground" />
                {{ t('prospects.detail.tags', 'Tags') }}
              </h3>
              <div class="flex flex-wrap gap-2">
                <span
                  v-for="(tag, index) in prospect.tags"
                  :key="index"
                  class="px-2 py-1 rounded-full text-xs bg-primary/10 text-primary border border-primary/20"
                >
                  {{ tag }}
                </span>
              </div>
            </div>

            <!-- Metadata (when present) -->
            <div v-if="prospect.metadata && Object.keys(prospect.metadata).length > 0" class="bg-card border border-border rounded-xl shadow-sm overflow-hidden">
              <div class="px-5 py-3 border-b border-border flex items-center gap-2">
                <Icon icon="mdi:file-check-outline" :size="18" class="text-primary shrink-0" />
                <h3 class="text-sm font-semibold text-foreground">
                  {{ t('prospects.detail.metadata', 'Metadata') }}
                </h3>
              </div>
              <pre class="px-5 py-4 text-xs whitespace-pre-wrap text-muted-foreground overflow-x-auto">{{ JSON.stringify(prospect.metadata, null, 2) }}</pre>
            </div>

            <!-- Meta footer: consent + audit dates in a single subtle strip -->
            <div class="flex flex-wrap items-center gap-x-5 gap-y-2 rounded-xl border border-border bg-muted/30 px-4 py-2.5 text-xs">
              <div v-if="prospect.consent_credit_check !== undefined" class="flex items-center gap-1.5">
                <Icon
                  :icon="prospect.consent_credit_check ? 'mdi:shield-check' : 'mdi:shield-off-outline'"
                  :size="14"
                  :class="prospect.consent_credit_check ? 'text-emerald-600 dark:text-emerald-400' : 'text-muted-foreground'"
                />
                <span class="text-muted-foreground">
                  {{ t('prospects.detail.consentCreditCheck', 'Credit check consent') }}
                </span>
                <span
                  :class="prospect.consent_credit_check ? 'font-medium text-emerald-700 dark:text-emerald-300' : 'text-muted-foreground'"
                >
                  {{ prospect.consent_credit_check ? t('common.yes', 'Yes') : t('common.no', 'No') }}
                </span>
              </div>
              <span class="hidden sm:inline text-border" aria-hidden="true">·</span>
              <div class="flex items-center gap-1.5 text-muted-foreground">
                <Icon icon="mdi:calendar-plus-outline" :size="14" />
                <span>{{ t('prospects.detail.createdAt', 'Created') }}</span>
                <span class="text-foreground tabular-nums">{{ formatDate(prospect.created_at) }}</span>
              </div>
              <template v-if="prospect.updated_at">
                <span class="hidden sm:inline text-border" aria-hidden="true">·</span>
                <div class="flex items-center gap-1.5 text-muted-foreground">
                  <Icon icon="mdi:calendar-edit-outline" :size="14" />
                  <span>{{ t('prospects.detail.updatedAt', 'Last updated') }}</span>
                  <span class="text-foreground tabular-nums">{{ formatDate(prospect.updated_at) }}</span>
                </div>
              </template>
            </div>

            <!-- Quick Actions -->
            <!-- <div class="pt-6 border-t border-border">
              <h3 class="font-semibold text-foreground mb-4">{{ t('prospects.detail.actions', 'Quick Actions') }}</h3>
              <div class="flex flex-wrap gap-3">
                <button
                  v-if="prospect.status === 'prospect'"
                  @click="handleSubmitApplication"
                  class="inline-flex items-center gap-2 px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 transition-colors text-sm font-medium"
                >
                  <Icon icon="mdi:file-document-outline" :size="16" />
                  {{ t('prospects.detail.submitApplication', 'Submit Application') }}
                </button>
              </div>
            </div> -->
          </div>

          <!-- Schedules Tab -->
          <div v-if="activeTab === 'schedules'">
            <div class="flex items-center justify-between mb-4">
              <div class="flex items-center gap-2 border border-border rounded-md p-1">
                <button
                  @click="calendarView = 'calendar'"
                  :class="[
                    'px-3 py-1.5 rounded text-sm font-medium transition-colors',
                    calendarView === 'calendar'
                      ? 'bg-primary text-white'
                      : 'text-muted-foreground hover:text-foreground'
                  ]"
                >
                  {{ t('common.calendar', 'Calendar') }}
                </button>
                <button
                  @click="calendarView = 'list'"
                  :class="[
                    'px-3 py-1.5 rounded text-sm font-medium transition-colors',
                    calendarView === 'list'
                      ? 'bg-primary text-white'
                      : 'text-muted-foreground hover:text-foreground'
                  ]"
                >
                  {{ t('common.list', 'List') }}
                </button>
              </div>
              <button
                v-if="canCreateSchedule"
                @click="handleCreateSchedule"
                class="inline-flex items-center gap-2 px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 transition-colors text-sm font-medium"
              >
                <Icon icon="mdi:calendar" :size="16" />
                {{ t('schedules.createButton', 'Create Schedule') }}
              </button>
            </div>

            <!-- Loading State -->
            <div v-if="isLoadingSchedules" class="flex items-center justify-center py-12">
              <div class="animate-spin rounded-full h-8 w-8 border-4 border-border border-t-primary"></div>
            </div>

            <!-- Calendar View -->
            <div v-else-if="calendarView === 'calendar'">
              <ScheduleCalendar
                :schedules="schedules"
                :schedule-definitions="scheduleDefinitions"
                :use-api="true"
                @event-click="handleScheduleClick"
              />
            </div>

            <!-- List View -->
            <div v-else class="space-y-3">
              <div v-if="schedules.length === 0" class="text-center py-12 text-muted-foreground">
                <Icon icon="mdi:calendar" :size="48" class="mx-auto mb-4 opacity-50" />
                <p>{{ t('prospects.schedules.noSchedules', 'No schedules found for this prospect') }}</p>
              </div>
              <div
                v-for="schedule in schedules"
                :key="schedule.id"
                class="p-4 border border-border rounded-lg hover:bg-accent/50 transition-colors cursor-pointer"
                @click="handleScheduleClick(schedule)"
              >
                <div class="flex items-start justify-between">
                  <div class="flex-1">
                    <h4 class="font-semibold text-foreground mb-1">{{ schedule.name }}</h4>
                    <p v-if="schedule.description" class="text-sm text-muted-foreground mb-2">
                      {{ schedule.description }}
                    </p>
                    <div class="flex items-center gap-4 text-xs text-muted-foreground">
                      <span v-if="schedule.next_run_at">
                        {{ t('schedules.nextRun', 'Next Run') }}: {{ formatDate(schedule.next_run_at) }}
                      </span>
                      <span :class="[
                        'px-2 py-0.5 rounded-full',
                        schedule.status === 'active' ? 'bg-green-100 text-green-700' :
                        schedule.status === 'paused' ? 'bg-yellow-100 text-yellow-700' :
                        'bg-zinc-100 text-zinc-700'
                      ]">
                        {{ t(`schedules.status.${schedule.status}`, schedule.status) }}
                      </span>
                    </div>
                  </div>
                  <button
                    @click.stop="handleDeleteSchedule(schedule.id)"
                    class="ml-4 p-2 text-destructive hover:bg-destructive/10 rounded transition-colors"
                  >
                    <Icon icon="mdi:close-circle-outline" :size="16" />
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Vetting Tab -->
          <div v-if="activeTab === 'vetting'" class="space-y-6">
            <div class="flex items-center justify-between mb-4">
              <h3 class="font-semibold text-foreground flex items-center gap-2">
                <Icon icon="mdi:shield-outline" :size="20" class="text-muted-foreground" />
                {{ t('prospects.vetting.title', 'Vetting') }}
              </h3>
              <button
                v-if="canSubmitApplication"
                @click="openSubmitApplicationModal"
                class="inline-flex items-center gap-2 px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 transition-colors text-sm font-medium"
              >
                <Icon icon="mdi:clipboard-list-outline" :size="16" />
                {{ t('prospects.vetting.submitApplication', 'Submit Application') }}
              </button>
            </div>

            <div v-if="isLoadingVetting" class="py-12 text-center text-muted-foreground">
              {{ t('prospects.vetting.loading', 'Loading vetting status...') }}
            </div>
            <div v-else-if="vettingStatus" class="space-y-4">
              <!-- Application submitted, vetting workflow not yet started: richer "in queue" UI -->
              <div
                v-if="vettingState === 'none' && hasApplicationBeenSubmitted"
                class="space-y-4"
              >
                <!-- Success hero -->
                <div
                  class="bg-gradient-to-br from-primary-50 to-primary-100/60 border border-primary-200/70 rounded-xl p-6 dark:from-primary-900/20 dark:to-primary-800/20 dark:border-primary-800/40"
                >
                  <div class="flex items-start gap-4">
                    <div class="shrink-0 w-12 h-12 rounded-full bg-primary text-white flex items-center justify-center shadow-sm">
                      <Icon icon="mdi:check" :size="28" />
                    </div>
                    <div class="flex-1 min-w-0">
                      <h4 class="text-lg font-semibold text-foreground">
                        {{ t('prospects.vetting.applicationSubmittedTitle', 'Application submitted') }}
                      </h4>
                      <p class="text-sm text-muted-foreground mt-1">
                        {{ t('prospects.vetting.applicationReceivedBody', "Thanks — we've received the application. The vetting workflow will kick off shortly.") }}
                      </p>
                      <p
                        v-if="applicationSubmittedAt"
                        class="text-xs text-muted-foreground mt-3 flex items-center gap-1.5"
                      >
                        <Icon icon="mdi:clock-outline" :size="14" />
                        {{ t('prospects.vetting.submittedOn', 'Submitted on') }}
                        {{ formatDate(applicationSubmittedAt) }}
                      </p>
                    </div>
                  </div>
                </div>

                <!-- What's next timeline -->
                <div class="bg-white border border-border rounded-xl p-5 dark:bg-card">
                  <h5 class="text-sm font-semibold text-foreground mb-4 flex items-center gap-2">
                    <Icon icon="mdi:progress-clock" :size="18" class="text-muted-foreground" />
                    {{ t('prospects.vetting.whatsNext', "What's next") }}
                  </h5>
                  <ol class="space-y-4">
                    <!-- Step 1: Received -->
                    <li class="flex items-start gap-3">
                      <div class="shrink-0 w-7 h-7 rounded-full bg-primary text-white flex items-center justify-center mt-0.5">
                        <Icon icon="mdi:check" :size="16" />
                      </div>
                      <div class="flex-1 min-w-0">
                        <p class="text-sm font-medium text-foreground">
                          {{ t('prospects.vetting.step1Title', 'Application received') }}
                        </p>
                        <p class="text-xs text-muted-foreground mt-0.5">
                          {{ t('prospects.vetting.step1Desc', 'The application has been captured and queued for review.') }}
                        </p>
                      </div>
                    </li>
                    <!-- Step 2: Vetting pending -->
                    <li class="flex items-start gap-3">
                      <div class="shrink-0 w-7 h-7 rounded-full bg-primary-100 text-primary flex items-center justify-center mt-0.5 relative dark:bg-primary-900/40">
                        <Icon icon="mdi:clock-outline" :size="16" />
                        <span class="absolute inset-0 rounded-full animate-ping bg-primary/30"></span>
                      </div>
                      <div class="flex-1 min-w-0">
                        <p class="text-sm font-medium text-foreground">
                          {{ t('prospects.vetting.step2Title', 'Vetting in progress') }}
                        </p>
                        <p class="text-xs text-muted-foreground mt-0.5">
                          {{ t('prospects.vetting.step2Desc', 'Progress and score will appear here as the workflow runs.') }}
                        </p>
                      </div>
                    </li>
                    <!-- Step 3: Decision -->
                    <li class="flex items-start gap-3">
                      <div class="shrink-0 w-7 h-7 rounded-full bg-muted text-muted-foreground flex items-center justify-center mt-0.5">
                        <Icon icon="mdi:gavel" :size="14" />
                      </div>
                      <div class="flex-1 min-w-0">
                        <p class="text-sm font-medium text-muted-foreground">
                          {{ t('prospects.vetting.step3Title', 'Decision') }}
                        </p>
                        <p class="text-xs text-muted-foreground mt-0.5">
                          {{ t('prospects.vetting.step3Desc', 'Approve or reject once vetting completes.') }}
                        </p>
                      </div>
                    </li>
                  </ol>

                  <!-- Quick decision actions -->
                  <div
                    v-if="canApprove || canReject"
                    class="mt-5 pt-4 border-t border-border flex flex-wrap gap-2"
                  >
                    <button
                      v-if="canApprove"
                      type="button"
                      @click="handleApprove"
                      class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-primary text-white hover:bg-primary/90 text-sm font-medium transition-colors"
                    >
                      <Icon icon="mdi:check-circle-outline" :size="16" />
                      {{ t('prospects.detail.approve', 'Approve') }}
                    </button>
                    <button
                      v-if="canReject"
                      type="button"
                      @click="handleReject"
                      class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg border border-border text-red-600 hover:bg-red-50 dark:hover:bg-red-950/30 text-sm font-medium transition-colors"
                    >
                      <Icon icon="mdi:close-circle-outline" :size="16" />
                      {{ t('prospects.detail.reject', 'Reject') }}
                    </button>
                  </div>
                </div>
              </div>

              <!-- Workflow started but no automated checks configured —
                   common case. Show real workflow info + a small note. -->
              <div
                v-else-if="vettingState === 'started'"
                class="bg-card border border-border rounded-xl p-5 space-y-3"
              >
                <div class="flex items-start gap-3">
                  <div class="shrink-0 w-10 h-10 rounded-full bg-primary/10 text-primary flex items-center justify-center">
                    <Icon icon="mdi:shield-search" :size="20" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2 flex-wrap">
                      <p class="text-sm font-semibold text-foreground">
                        {{ t('prospects.vetting.workflowStarted', 'Vetting workflow started') }}
                      </p>
                      <span
                        v-if="vettingStatus?.status"
                        class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-medium uppercase tracking-wide bg-amber-50 text-amber-700 ring-1 ring-amber-200 dark:bg-amber-900/30 dark:text-amber-300 dark:ring-amber-800/60"
                      >
                        {{ vettingStatus.status }}
                      </span>
                    </div>
                    <p
                      v-if="vettingStatus?.started_at"
                      class="text-xs text-muted-foreground mt-0.5"
                    >
                      {{ t('prospects.vetting.startedOn', 'Started') }}
                      <DateTimeDisplay :value="vettingStatus.started_at" />
                    </p>
                  </div>
                </div>
                <p class="text-xs text-muted-foreground">
                  {{ t('prospects.vetting.noAutomatedChecks', 'No automated checks are configured for this tenant — proceed with manual review and approve when ready.') }}
                </p>
                <div v-if="prospect && prospect.status === 'approved'" class="flex items-center gap-2 text-xs text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-900/20 px-3 py-2 rounded-lg ring-1 ring-emerald-200 dark:ring-emerald-800/60">
                  <Icon icon="mdi:check-circle-outline" :size="14" />
                  {{ t('prospects.vetting.manuallyApproved', 'Prospect has been approved manually.') }}
                </div>
              </div>

              <!-- No workflow record at all (rare): truly empty state -->
              <div
                v-else-if="vettingState === 'none'"
                class="bg-muted/30 rounded-xl border border-border p-6 text-center"
              >
                <Icon icon="mdi:shield-outline" :size="48" class="mx-auto mb-3 text-muted-foreground" />
                <p class="text-foreground font-medium mb-1">
                  {{ t('prospects.vetting.noWorkflowYetTitle', 'No vetting workflow yet') }}
                </p>
                <p class="text-sm text-muted-foreground max-w-md mx-auto">
                  {{ t('prospects.vetting.noWorkflowYetDesc', 'Submit an application to begin the vetting process. Progress and score will appear here once the workflow is started.') }}
                </p>
              </div>

              <!-- Workflow in progress or completed: show progress and/or result -->
              <div v-else class="bg-muted/30 rounded-lg p-4 space-y-4">
                <template v-if="vettingShowProgress">
                  <div class="flex items-center justify-between mb-2">
                    <span class="text-sm font-medium text-foreground">
                      {{ t('prospects.vetting.progress', 'Progress') }}
                    </span>
                    <span class="text-sm text-muted-foreground">
                      {{ vettingStatus.completed_steps }} / {{ vettingStatus.total_steps }}
                      {{ t('prospects.vetting.steps', 'steps') }}
                    </span>
                  </div>
                  <div class="w-full bg-muted rounded-full h-2">
                    <div
                      class="bg-primary h-2 rounded-full transition-all"
                      :style="{
                        width: `${(100 * vettingStatus.completed_steps) / vettingStatus.total_steps}%`,
                      }"
                    />
                  </div>
                </template>
                <div class="flex flex-wrap items-center gap-2">
                  <span
                    :class="[
                      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                      vettingStatus.passed === true
                        ? 'bg-primary-100 text-primary-700 dark:bg-primary-700/30 dark:text-primary-300'
                        : vettingStatus.passed === false
                          ? 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
                          : 'bg-muted text-muted-foreground',
                    ]"
                  >
                    {{ t('prospects.vetting.status', 'Status') }}: {{ vettingStatus.status }}
                  </span>
                  <span v-if="vettingShowScore && vettingStatus.overall_score != null" class="text-xs text-muted-foreground">
                    {{ t('prospects.vetting.score', 'Score') }}: {{ vettingStatus.overall_score.toFixed(1) }}
                  </span>
                  <span v-else-if="vettingShowProgress && !vettingShowScore" class="text-xs text-muted-foreground">
                    {{ t('prospects.vetting.scorePending', 'Score: —') }}
                  </span>
                </div>
                <ul
                  v-if="vettingStatus.failure_reasons && vettingStatus.failure_reasons.length > 0"
                  class="list-disc list-inside text-sm text-red-600 dark:text-red-400"
                >
                  <li v-for="(reason, i) in vettingStatus.failure_reasons" :key="i">{{ reason }}</li>
                </ul>
              </div>
            </div>
            <div v-else class="py-12 text-center">
              <Icon icon="mdi:shield-outline" :size="48" class="mx-auto mb-4 text-muted-foreground opacity-50" />
              <p class="text-muted-foreground mb-4">{{ t('prospects.vetting.noVettingYet', 'No vetting workflow has been started yet. Submit an application to begin vetting.') }}</p>
              <button
                v-if="canSubmitApplication"
                type="button"
                @click="openSubmitApplicationModal"
                class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-primary text-primary-foreground hover:bg-primary/90 text-sm font-semibold shadow-sm transition-colors"
              >
                <Icon icon="mdi:clipboard-list-outline" :size="18" />
                {{ t('prospects.vetting.submitApplication', 'Submit Application') }}
              </button>
            </div>
          </div>

          <!-- Documents Tab — generated documents tied to this prospect.
               Auto-refreshes after Approve / Promote-to-Renter transitions. -->
          <div v-if="activeTab === 'documents'" class="space-y-4">
            <div class="flex items-center justify-between mb-2">
              <h3 class="font-semibold text-foreground flex items-center gap-2">
                <Icon icon="mdi:file-document-multiple-outline" :size="20" class="text-muted-foreground" />
                {{ t('prospects.detail.documentsTab', 'Documents') }}
              </h3>
              <button
                type="button"
                class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-foreground hover:bg-muted text-sm font-medium transition-colors"
                @click="router.push({ name: 'generate-proposal-invoice', query: { prospect_id: prospectId } })"
              >
                <Icon icon="mdi:plus" :size="16" />
                {{ t('prospects.detail.generateProforma', 'Generate proforma') }}
              </button>
            </div>
            <EntityDocumentsSection
              ref="documentsSectionRef"
              entity-type="prospect"
              :entity-id="prospectId"
              :default-recipient-email="prospect.email || ''"
            >
              <template #empty-action>
                <button
                  type="button"
                  class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-primary text-white text-sm font-semibold hover:bg-primary/90 transition-colors"
                  @click="router.push({ name: 'generate-proposal-invoice', query: { prospect_id: prospectId } })"
                >
                  <Icon icon="mdi:plus" :size="16" />
                  {{ t('prospects.detail.generateProforma', 'Generate proforma') }}
                </button>
              </template>
            </EntityDocumentsSection>
          </div>
        </div>
      </div>
    </div>

    <!-- Not Found -->
    <div v-else class="text-center py-12">
      <Icon icon="mdi:alert-circle-outline" :size="64" class="text-muted-foreground mx-auto mb-4" />
      <h3 class="text-lg font-semibold text-foreground mb-2">
        {{ t('prospects.detail.notFound', 'Prospect not found') }}
      </h3>
      <p class="text-muted-foreground mb-4">
        {{ t('prospects.detail.notFoundMessage', "The prospect you're looking for doesn't exist.") }}
      </p>
      <button
        @click="router.push('/prospect-management')"
        class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
      >
        <Icon icon="mdi:arrow-left" :size="16" />
        {{ t('prospects.detail.backToProspects', 'Back to Prospects') }}
      </button>
    </div>

    <!-- Modals -->
    <ProspectDocumentReadyModal
      :is-open="showDocumentReadyModal"
      :is-loading="isDocumentGenerating"
      :documents="generatedDocuments"
      :context="documentContext"
      :title="documentContext === 'lease_created'
        ? t('prospects.documentReady.titleLeaseInvoice', 'First invoice ready')
        : (isDocumentGenerating
          ? t('prospects.documentReady.titleGeneratingProforma', 'Generating proforma invoice…')
          : t('prospects.documentReady.titleProformaReady', 'Proforma invoice ready'))"
      @close="showDocumentReadyModal = false"
    />
    <ScheduleVisitModal
      :is-open="showScheduleVisitModal"
      :prospect-id="prospectId"
      :prospect-name="prospectName"
      :suggested-property-id="prospect?.property_id || prospect?.interested_properties?.[0]"
      @close="showScheduleVisitModal = false"
      @success="handleVisitScheduled"
    />

    <CaptureVisitResultModal
      :is-open="showCaptureVisitResultModal"
      :visit-id="selectedVisitId || undefined"
      :property-name="selectedPropertyName"
      :prospect-name="prospectName"
      @close="showCaptureVisitResultModal = false"
      @success="handleVisitResultCaptured"
    />

    <ProspectApproveModal
      v-if="prospect"
      :is-open="showApproveModal"
      :prospect="prospect"
      @close="showApproveModal = false"
      @success="handleApproveSuccess"
    />

    <!-- Start Vetting (Slice 4) — primary CTA on `applicant` status. -->
    <StartVettingModal
      :is-open="showStartVettingModal"
      :prospect-name="prospectName"
      :is-submitting="isStartingVetting"
      @close="showStartVettingModal = false"
      @submit="handleStartVettingSubmit"
    />

    <PromoteToRenterModal
      :is-open="showPromoteToRenterModal"
      :prospect-id="prospectId"
      :prospect-name="prospectName"
      :suggested-property-id="prospect?.property_id || prospect?.interested_properties?.[0]"
      :suggested-property-label="assignedProperty?.title || interestedPropertiesList[0]?.title"
      :lease-id="prospect?.lease_id"
      @close="showPromoteToRenterModal = false"
      @success="handlePromoteSuccess"
    />

    <!-- Post-approval Record Payment. On success, fire the `record_payment`
         transition so the prospect status advances to `payment_received` and
         the next workflow action (convert_to_renter) becomes available. -->
    <RecordPaymentWizard
      v-model:open="showRecordPaymentModal"
      scope="invoice"
      @success="handlePaymentRecorded"
    />

    <!-- Create/Edit Schedule Modal -->
    <GoogleCalendarEventModal
      :is-open="showCreateScheduleModal"
      :schedule="selectedSchedule"
      @close="showCreateScheduleModal = false"
      @save="handleScheduleEventSave"
    />

    <!-- Schedule Detail Modal -->
    <div
      v-if="showScheduleDetailModal && selectedSchedule"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4"
      @click.self="showScheduleDetailModal = false"
    >
      <div class="bg-card border border-border rounded-lg p-6 max-w-2xl w-full max-h-[90vh] overflow-y-auto">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-xl font-bold text-foreground">{{ selectedSchedule.name }}</h2>
          <button
            @click="showScheduleDetailModal = false"
            class="text-muted-foreground hover:text-foreground"
          >
            <Icon icon="mdi:close" :size="20" />
          </button>
        </div>
        <div class="space-y-4">
          <div v-if="selectedSchedule.description">
            <p class="text-sm text-muted-foreground mb-1">{{ t('common.description', 'Description') }}</p>
            <p class="text-foreground">{{ selectedSchedule.description }}</p>
          </div>
          <div>
            <p class="text-sm text-muted-foreground mb-1">{{ t('common.status', 'Status') }}</p>
            <span :class="[
              'px-2 py-1 rounded-full text-xs font-medium',
              selectedSchedule.status === 'active' ? 'bg-green-100 text-green-700' :
              selectedSchedule.status === 'paused' ? 'bg-yellow-100 text-yellow-700' :
              'bg-zinc-100 text-zinc-700'
            ]">
              {{ t(`schedules.status.${selectedSchedule.status}`, selectedSchedule.status) }}
            </span>
          </div>
          <div v-if="selectedSchedule.next_run_at">
            <p class="text-sm text-muted-foreground mb-1">{{ t('schedules.nextRun', 'Next Run') }}</p>
            <p class="text-foreground">{{ formatDate(selectedSchedule.next_run_at) }}</p>
          </div>
          <div class="flex gap-3 pt-4">
            <button
              @click="handleEditSchedule"
              class="flex-1 px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 transition-colors text-sm font-medium"
            >
              <Icon icon="mdi:pencil" :size="16" class="inline mr-2" />
              {{ t('common.edit', 'Edit') }}
            </button>
            <button
              @click="handleDeleteSchedule(selectedSchedule.id); showScheduleDetailModal = false"
              class="flex-1 px-4 py-2 rounded-md bg-destructive text-destructive-foreground hover:bg-destructive/90 transition-colors text-sm font-medium"
            >
              <Icon icon="mdi:close" :size="16" class="inline mr-2" />
              {{ t('common.delete', 'Delete') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Set Monthly Rent Modal (opens during Create Lease when prospect has no budget) -->
    <div
      v-if="showSetRentModal"
      class="fixed inset-0 bg-zinc-900/40 backdrop-blur-sm flex items-center justify-center z-50 p-4"
      @click.self="handleSetRentClose"
      role="dialog"
      aria-modal="true"
      aria-labelledby="set-rent-title"
    >
      <div class="bg-card border border-border rounded-xl shadow-xl max-w-md w-full flex flex-col">
        <div class="flex items-start justify-between gap-4 px-6 py-4 border-b border-border">
          <div class="min-w-0">
            <h2 id="set-rent-title" class="text-lg font-semibold text-foreground">
              {{ t('prospects.detail.setMonthlyRentTitle', 'Set monthly rent') }}
            </h2>
            <p class="mt-0.5 text-xs text-muted-foreground">
              {{ t('prospects.detail.setMonthlyRentHint', 'The lease will be created with this rent. You can adjust it later on the lease itself.') }}
            </p>
          </div>
          <button
            type="button"
            class="shrink-0 -mr-1 rounded-md p-1.5 text-muted-foreground hover:bg-accent hover:text-foreground transition-colors focus:outline-none focus:ring-2 focus:ring-primary"
            :aria-label="t('common.buttons.close', 'Close')"
            @click="handleSetRentClose"
            :disabled="isSettingRent"
          >
            <Icon icon="mdi:close" :size="18" />
          </button>
        </div>

        <form @submit.prevent="handleSetRentSubmit" class="flex flex-col">
          <div class="px-6 py-5">
            <label for="set-rent-amount" class="block text-sm font-medium text-foreground mb-1.5">
              {{ t('prospects.detail.monthlyRent', 'Monthly rent') }}
              <span class="text-rose-500" aria-hidden="true">*</span>
            </label>
            <div class="flex rounded-lg border border-input bg-background overflow-hidden focus-within:ring-2 focus-within:ring-primary/30 focus-within:border-primary">
              <select
                v-model="setRentCurrency"
                class="shrink-0 w-20 px-3 py-2 bg-muted/30 border-r border-border text-sm font-bold text-foreground cursor-pointer outline-none"
                :disabled="isSettingRent"
              >
                <option value="XOF">XOF</option>
                <option value="USD">USD</option>
                <option value="EUR">EUR</option>
                <option value="GBP">GBP</option>
                <option value="NGN">NGN</option>
                <option value="GHS">GHS</option>
                <option value="KES">KES</option>
                <option value="ZAR">ZAR</option>
                <option value="MAD">MAD</option>
                <option value="TND">TND</option>
              </select>
              <input
                id="set-rent-amount"
                v-model="setRentAmount"
                type="number"
                min="1"
                step="1"
                inputmode="numeric"
                autofocus
                :placeholder="t('prospects.detail.monthlyRentPlaceholder', 'e.g. 150000')"
                class="flex-1 px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground bg-transparent outline-none"
                :disabled="isSettingRent"
              />
              <div class="shrink-0 flex items-center pr-3 text-xs text-muted-foreground">
                / {{ t('common.month', 'month') }}
              </div>
            </div>
          </div>

          <div class="flex items-center justify-end gap-3 px-6 py-4 border-t border-border bg-muted/30 rounded-b-xl">
            <button
              type="button"
              @click="handleSetRentClose"
              :disabled="isSettingRent"
              class="px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-accent transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="submit"
              :disabled="isSettingRent || !setRentAmount"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-primary text-sm font-semibold text-primary-foreground hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              <Icon v-if="isSettingRent" icon="mdi:loading" :size="14" class="animate-spin" />
              {{ isSettingRent
                  ? t('prospects.detail.creatingLease', 'Creating lease…')
                  : t('prospects.detail.saveAndCreateLease', 'Save & create lease') }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Assign Property Modal -->
    <div
      v-if="showAssignPropertyModal"
      class="fixed inset-0 bg-zinc-900/40 backdrop-blur-sm flex items-center justify-center z-50 p-4"
      @click.self="handleAssignPropertyClose"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="'assign-property-title'"
    >
      <div class="bg-card border border-border rounded-xl shadow-xl max-w-lg w-full flex flex-col">
        <!-- Header -->
        <div class="flex items-start justify-between gap-4 px-6 py-4 border-b border-border">
          <div class="min-w-0">
            <h2 id="assign-property-title" class="text-lg font-semibold text-foreground">
              {{ t('prospects.detail.assignProperty', 'Assign Property') }}
            </h2>
            <p class="mt-0.5 text-xs text-muted-foreground">
              <template v-if="pendingCreateLeaseAfterAssign">
                {{ t('prospects.detail.assignPropertyForLease', 'Pick the property to lease — only properties with an active rental engagement are shown.') }}
              </template>
              <template v-else>
                {{ t('prospects.detail.propertyAssignmentNote', 'Link this prospect to a specific property. Required before creating a lease or converting to a renter.') }}
              </template>
            </p>
          </div>
          <button
            type="button"
            class="shrink-0 -mr-1 rounded-md p-1.5 text-muted-foreground hover:bg-accent hover:text-foreground transition-colors focus:outline-none focus:ring-2 focus:ring-primary"
            :aria-label="t('common.buttons.close', 'Close')"
            @click="handleAssignPropertyClose"
            :disabled="isSubmittingProperty"
          >
            <Icon icon="mdi:close" :size="18" />
          </button>
        </div>

        <!-- Body -->
        <form @submit.prevent="handleAssignPropertySubmit" class="flex flex-col">
          <div class="px-6 py-5 space-y-5">
            <!-- Existing interested properties (with remove) -->
            <div v-if="interestedPropertiesList.length > 0">
              <p class="text-xs font-medium text-muted-foreground uppercase tracking-wide mb-2">
                {{ t('prospects.detail.linkedProperties', 'Linked properties') }}
                ({{ interestedPropertiesList.length }})
              </p>
              <ul class="space-y-2">
                <li
                  v-for="p in interestedPropertiesList"
                  :key="p.id"
                  class="flex items-center gap-3 rounded-lg border border-border bg-muted/30 px-3 py-2"
                >
                  <div class="min-w-0 flex-1">
                    <p class="text-sm font-medium text-foreground truncate">
                      {{ p.title || p.property_code || p.id }}
                    </p>
                    <p class="text-xs text-muted-foreground truncate">
                      {{ formatPropertyAddress(p) || p.property_code || '—' }}
                    </p>
                  </div>
                  <span
                    v-if="prospect?.property_id === p.id"
                    class="shrink-0 inline-flex items-center rounded-full bg-primary-100 dark:bg-primary-700/30 px-2 py-0.5 text-[10px] font-medium text-primary-700 dark:text-primary-300 uppercase tracking-wide"
                  >
                    {{ t('prospects.detail.primary', 'Primary') }}
                  </span>
                  <button
                    type="button"
                    @click="handleRemoveInterestedProperty(p.id)"
                    :disabled="removingPropertyId === p.id || isSubmittingProperty"
                    class="shrink-0 inline-flex items-center justify-center h-7 w-7 rounded-md text-muted-foreground hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/30 transition-colors focus:outline-none focus:ring-2 focus:ring-rose-500 disabled:opacity-50"
                    :aria-label="t('common.remove', 'Remove')"
                  >
                    <Icon
                      :icon="removingPropertyId === p.id ? 'mdi:loading' : 'mdi:close'"
                      :size="14"
                      :class="removingPropertyId === p.id ? 'animate-spin' : ''"
                    />
                  </button>
                </li>
              </ul>
            </div>

            <!-- Add another property -->
            <div>
              <label class="block text-sm font-medium text-foreground mb-1.5">
                {{ interestedPropertiesList.length > 0
                  ? t('prospects.detail.addAnotherProperty', 'Add another property')
                  : t('prospects.form.property', 'Property') }}
                <span v-if="interestedPropertiesList.length === 0" class="text-rose-500" aria-hidden="true">*</span>
              </label>
              <SearchableSelect
                v-model="selectedPropertyId"
                :options="addablePropertyOptions"
                :placeholder="isLoadingProperties ? t('common.loading', 'Loading...') : t('prospects.form.selectProperty', 'Select a property')"
                :search-placeholder="t('prospects.form.searchProperty', 'Search properties...')"
                :disabled="isLoadingProperties || isSubmittingProperty"
              />
              <p v-if="isLoadingProperties" class="mt-2 text-xs text-muted-foreground flex items-center gap-1.5">
                <Icon icon="mdi:loading" :size="12" class="animate-spin" />
                {{ t('common.loading', 'Loading...') }}
              </p>
              <p v-else-if="addablePropertyOptions.length === 0" class="mt-2 text-xs text-amber-700 dark:text-amber-300">
                {{ propertyOptions.length === 0
                    ? (pendingCreateLeaseAfterAssign
                        ? t('prospects.detail.noEngagementProperties', 'No properties with an active rental engagement found. Create an engagement first.')
                        : t('prospects.detail.noProperties', 'No properties available.'))
                    : t('prospects.detail.allPropertiesLinked', 'All available properties are already linked to this prospect.') }}
              </p>
            </div>
          </div>

          <!-- Footer -->
          <div class="flex items-center justify-end gap-3 px-6 py-4 border-t border-border bg-muted/30 rounded-b-xl">
            <button
              type="button"
              @click="handleAssignPropertyClose"
              :disabled="isSubmittingProperty"
              class="px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-accent transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="submit"
              :disabled="isSubmittingProperty || !selectedPropertyId"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-primary text-sm font-semibold text-primary-foreground hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              <Icon v-if="isSubmittingProperty" icon="mdi:loading" :size="14" class="animate-spin" />
              {{
                isSubmittingProperty
                  ? t('prospects.detail.assigning', 'Assigning...')
                  : interestedPropertiesList.length > 0
                    ? t('prospects.detail.addProperty', 'Add Property')
                    : t('prospects.detail.assign', 'Assign Property')
              }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Submit Application Modal -->
    <div
      v-if="showSubmitApplicationModal"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 backdrop-blur-sm"
      @click.self="showSubmitApplicationModal = false"
    >
      <div class="bg-card border border-border rounded-lg shadown-sm max-w-lg w-full mx-4 p-6 max-h-[90vh] overflow-y-auto">
        <h3 class="text-lg font-semibold text-foreground mb-4">
          {{ t('prospects.vetting.submitApplicationTitle', 'Submit Application') }}
        </h3>
        <p class="text-sm text-muted-foreground mb-4">
          {{ t('prospects.vetting.submitApplicationDesc', 'Complete the required fields to submit the rental application.') }}
        </p>

        <div class="space-y-4 mb-4">
          <!-- Property to Apply For (PoC parity). Operator must pick ONE
               property; we PATCH prospect.property_id before submitting so
               the proforma assembler and downstream lease creation use it. -->
          <div>
            <p class="text-sm font-semibold text-foreground mb-2">
              {{ t('prospects.vetting.propertyToApplyFor', 'Property to Apply For') }}
              <span class="text-red-500">*</span>
            </p>
            <template v-if="interestedPropertiesList.length > 0">
              <ul class="space-y-2">
                <li v-for="p in interestedPropertiesList" :key="p.id">
                  <label
                    :class="[
                      'flex items-start gap-3 p-3 rounded-lg border cursor-pointer transition-all duration-150 ease-out active:scale-[0.99]',
                      selectedApplicationPropertyId === p.id
                        ? 'border-primary bg-primary/5 ring-1 ring-primary/30 shadow-sm'
                        : 'border-border bg-card hover:border-primary/30 hover:bg-muted/30 hover:shadow-sm',
                    ]"
                  >
                    <input
                      v-model="selectedApplicationPropertyId"
                      type="radio"
                      :value="p.id"
                      class="mt-1 accent-primary"
                    />
                    <div class="min-w-0 flex-1">
                      <div class="flex items-center gap-2 min-w-0">
                        <span class="text-sm font-medium text-foreground truncate">{{ p.title || p.property_code }}</span>
                        <span
                          v-if="p.property_code"
                          class="text-[9px] font-mono uppercase text-muted-foreground bg-muted px-1.5 py-0.5 rounded shrink-0"
                        >
                          {{ p.property_code }}
                        </span>
                      </div>
                      <p
                        v-if="p.address?.street || p.address?.city || p.city"
                        class="text-[11px] text-muted-foreground truncate mt-0.5"
                      >
                        {{ [p.address?.street, p.address?.city || p.city].filter(Boolean).join(', ') }}
                      </p>
                    </div>
                  </label>
                </li>
              </ul>
              <button
                type="button"
                class="mt-2 text-xs font-semibold text-primary hover:underline"
                @click="showApplicationPropertyPicker = true"
              >
                + {{ t('prospects.vetting.pickDifferentProperty', 'Pick a different property…') }}
              </button>
            </template>
            <template v-else>
              <button
                type="button"
                class="w-full px-3 py-2.5 rounded-lg border border-dashed border-border bg-muted/20 text-sm text-muted-foreground hover:bg-muted/40 transition-colors"
                @click="showApplicationPropertyPicker = true"
              >
                + {{ t('prospects.vetting.pickProperty', 'Pick a property…') }}
              </button>
            </template>
          </div>

          <div>
            <Label for="app-dob" class="block text-sm font-medium text-muted-foreground mb-1">
              {{ t('prospects.vetting.dateOfBirth', 'Date of birth') }} <span class="text-red-500">*</span>
            </Label>
            <DatePicker
              id="app-dob"
              :model-value="submitAppForm.personal_info?.date_of_birth ?? ''"
              :placeholder="t('prospects.vetting.dateOfBirth', 'Date of birth')"
              :disable-future="true"
              class="w-full"
              @update:model-value="(v: string) => { if (submitAppForm.personal_info) submitAppForm.personal_info.date_of_birth = v }"
            />
            <p v-if="dobValidationError" class="mt-1 text-xs text-destructive">
              {{ dobValidationError }}
            </p>
          </div>
          <div>
            <label for="app-employment" class="block text-sm font-medium text-muted-foreground mb-1">
              {{ t('prospects.vetting.employmentStatus', 'Employment status') }} <span class="text-red-500">*</span>
            </label>
            <select
              id="app-employment"
              v-model="submitAppForm.employment_info.employment_status"
              class="w-full px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary bg-background"
            >
              <option value="">{{ t('prospects.vetting.selectEmploymentStatus', 'Select...') }}</option>
              <option
                v-for="opt in EMPLOYMENT_STATUS_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </option>
            </select>
          </div>

          <div class="border-t border-border pt-4">
            <h4 class="text-sm font-medium text-foreground mb-2">
              {{ t('prospects.vetting.reference', 'Reference') }} <span class="text-red-500">*</span>
            </h4>
            <p class="text-xs text-muted-foreground mb-2">
              {{ t('prospects.vetting.atLeastOneReference', 'At least one reference (name and phone) is required.') }}
            </p>
            <div v-if="submitAppForm.references && submitAppForm.references[0]" class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <input
                v-model="(submitAppForm.references[0] as Record<string, unknown>).name"
                type="text"
                class="px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary bg-background"
                :placeholder="t('prospects.vetting.referenceName', 'Name')"
              />
              <!-- Reference relationship: dropdown (PoC parity). Closed set
                   matches backend's expected values; free-text "other" lets
                   the operator escape if none fit. -->
              <select
                v-model="(submitAppForm.references[0] as Record<string, unknown>).relationship"
                class="px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary bg-background"
              >
                <option value="">{{ t('prospects.vetting.referenceRelationship', 'Relationship') }}</option>
                <option value="former_landlord">{{ t('prospects.relationship.former_landlord', 'Former Landlord') }}</option>
                <option value="employer">{{ t('prospects.relationship.employer', 'Employer') }}</option>
                <option value="colleague">{{ t('prospects.relationship.colleague', 'Colleague') }}</option>
                <option value="friend">{{ t('prospects.relationship.friend', 'Friend') }}</option>
                <option value="family">{{ t('prospects.relationship.family', 'Family') }}</option>
                <option value="other">{{ t('prospects.relationship.other', 'Other') }}</option>
              </select>
              <input
                v-model="(submitAppForm.references[0] as Record<string, unknown>).phone"
                type="text"
                class="px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary bg-background"
                :placeholder="t('prospects.vetting.referencePhone', 'Phone')"
              />
              <input
                v-model="(submitAppForm.references[0] as Record<string, unknown>).email"
                type="email"
                class="px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary bg-background"
                :placeholder="t('prospects.vetting.referenceEmail', 'Email (optional)')"
              />
              <input
                v-model.number="(submitAppForm.references[0] as Record<string, unknown>).years_known"
                type="number"
                min="0"
                class="px-3 py-2 border border-border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-primary bg-background sm:col-span-2"
                :placeholder="t('prospects.vetting.yearsKnown', 'Years known')"
              />
            </div>
          </div>

          <div class="flex items-center gap-2">
            <Checkbox
              id="consent-credit"
              v-model:checked="submitAppForm.consent_credit_check"
            />
            <Label for="consent-credit" class="text-sm text-foreground cursor-pointer">
              {{ t('prospects.vetting.consentCreditCheck', 'I consent to a credit check') }}
            </Label>
          </div>
        </div>

        <div class="mt-6 flex justify-end gap-2">
          <button
            type="button"
            class="px-4 py-2 rounded-md border border-border text-sm text-muted-foreground hover:bg-accent transition-colors"
            @click="showSubmitApplicationModal = false"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="button"
            class="px-4 py-2 rounded-md bg-primary text-white text-sm font-medium hover:bg-primary/90 transition-colors disabled:opacity-50"
            :disabled="isSubmittingApplication"
            @click="handleSubmitApplicationWithForm"
          >
            {{ isSubmittingApplication ? t('common.labels.loading', 'Loading...') : t('prospects.vetting.submitApplication', 'Submit Application') }}
          </button>
        </div>
      </div>
    </div>

    <!-- "Pick a different property" picker, opened from the Submit Application
         modal (PoC parity, single-select). On confirm, the prospect's
         interested_properties is merged with the chosen ID and the radio
         auto-targets that one. -->
    <PropertyPickerSheet
      :is-open="showApplicationPropertyPicker"
      mode="single"
      :model-value="selectedApplicationPropertyId ? [selectedApplicationPropertyId] : []"
      :title="t('prospects.vetting.pickPropertyTitle', 'Pick the property to apply for')"
      @update:model-value="(ids: string[]) => (selectedApplicationPropertyId = ids[0] || '')"
      @confirm="onApplicationPropertyPicked"
      @close="showApplicationPropertyPicker = false"
    />
    </div>
    <Teleport to="body">
      <Transition
        enter-active-class="transition ease-out duration-150"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition ease-in duration-100"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="isCtaBusy"
          class="fixed inset-0 z-[100] flex items-center justify-center bg-background/70 backdrop-blur-sm"
          role="status"
          aria-live="polite"
        >
          <div class="flex flex-col items-center gap-4 rounded-2xl bg-card border border-border px-8 py-6 shadow-xl">
            <span class="animate-spin rounded-full h-10 w-10 border-[3px] border-primary border-t-transparent" aria-hidden="true"></span>
            <div class="text-sm font-semibold text-foreground">{{ ctaBusyLabel }}</div>
            <div class="text-xs text-muted-foreground">{{ t('common.pleaseWait', 'Please wait…') }}</div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>
