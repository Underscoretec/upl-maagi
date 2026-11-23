<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { maintenanceApi } from '@/services/maintenanceApi'
import { propertyApi } from '@/services/propertyApi'
import { renterApi } from '@/services/renterApi'
import { leaseApi, type Lease } from '@/services/leaseApi'
import { useAuthStore } from '@/stores/auth'
import Icon from '@/components/ui/Icon.vue'
import type { MaintenanceRequest } from '@/services/maintenanceApi'
import type { Money } from '@/types'
import type { Property } from '@/types'
import type { Renter } from '@/types/renter'
import type { Contractor } from '@/services/maintenanceApi'
import {
  ArrowLeft,
  Receipt,
  CheckCircle,
  XCircle,
  Clock,
  AlertCircle,
  User,
  Calendar,
  FileText,
  MapPin,
  Phone,
  Image,
  File,
  RefreshCw,
  Shield,
  MessageSquare,
  UserCheck,
  Star,
  Ban,
  ChevronDown,
} from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import { toast } from '@/utils/toast'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const authStore = useAuthStore()

const request = ref<MaintenanceRequest | null>(null)
const property = ref<Property | null>(null)
/** When property is empty (e.g. renter has no property read), show lease info instead */
const leaseForProperty = ref<Lease | null>(null)
const renter = ref<Renter | null>(null)
const isLoading = ref(true)
const isUpdatingCost = ref(false)
const showCostModal = ref(false)
const newCost = ref<number | null>(null)
const costNotes = ref('')
const showApproveModal = ref(false)
const showRejectModal = ref(false)
const showAssignModal = ref(false)
const createWorkOrderOnAssign = ref(false)
const showCompleteModal = ref(false)
const showCancelModal = ref(false)
const showFollowUpModal = ref(false)
const followUpReason = ref('')
const showRatingModal = ref(false)
const showHoldModal = ref(false)
const rejectReason = ref('')
const assignContractorId = ref('')
const completeActualCost = ref<number | null>(null)
const completeNotes = ref('')
const cancelReason = ref('')
const holdReason = ref('')
const satisfactionRating = ref<number>(0)
const satisfactionFeedback = ref('')
const isProcessing = ref(false)
const availableContractors = ref<Contractor[]>([])
const contractorsLoading = ref(false)

const requestId = computed(() => route.params.id as string)
const isAgency = computed(() => {
  const user = authStore.user
  if (!user) return false
  const roles = user.roles || []
  return roles.some(
    (role: any) =>
      role.name?.includes('Agency') ||
      role.name?.includes('Manager') ||
      role.name?.includes('Administrator'),
  )
})
const isRenter = computed(() => {
  const user = authStore.user
  if (!user) return false
  const roles = user.roles || []
  return roles.some((role: any) => role.name?.includes('Renter'))
})

const currentStatus = computed(() => request.value?.status || 'submitted')

const breadcrumbItems = computed(() => [
  { label: t('maintenance.title', 'Maintenance'), path: '/maintenance/requests' },
  { label: t('maintenance.requestDetails', 'Request Details') },
])

const canAddCost = computed(() => {
  return isAgency.value && request.value && request.value.status !== 'cancelled'
})

const canEdit = computed(() => {
  if (isAgency.value) return true
  if (isRenter.value && request.value?.reported_by === authStore.user?.id) return false
  return false
})

// Lifecycle-aware action availability — must match backend domain (CanBeApproved, CanBeAssigned, etc.)
// Backend: Approve only from reviewing | assessing. Assign from approved OR (submitted && !approval_required). Complete only from in_progress | follow_up.
const canApprove = computed(
  () =>
    !!request.value &&
    ['reviewing', 'assessing'].includes(currentStatus.value),
)

const canReject = computed(
  () =>
    !!request.value &&
    ['submitted', 'reviewing', 'assessing'].includes(currentStatus.value),
)

const canAssign = computed(
  () =>
    !!request.value &&
    (currentStatus.value === 'approved' ||
      (currentStatus.value === 'submitted' && !request.value.approval_required)),
)

const canConvertToWorkOrder = computed(
  () =>
    !!request.value &&
    !request.value.contractor_id &&
    ['approved', 'scheduled', 'assigned'].includes(currentStatus.value),
)

const canComplete = computed(
  () =>
    !!request.value &&
    currentStatus.value === 'in_progress',
)

const canCancel = computed(
  () =>
    !!request.value &&
    !['completed', 'cancelled'].includes(currentStatus.value),
)

const canPutOnHold = computed(
  () => !!request.value && ['assigned', 'scheduled', 'in_progress'].includes(currentStatus.value),
)

const canResume = computed(
  () => !!request.value && currentStatus.value === 'on_hold',
)

const canRequireFollowUp = computed(
  () => !!request.value && ['in_progress', 'completed'].includes(currentStatus.value),
)

// Transitions that move request along the pipeline (backend: StartReview, StartAssessment, StartWork)
const canStartReview = computed(
  () => !!request.value && currentStatus.value === 'submitted',
)

const canStartAssessment = computed(
  () =>
    !!request.value &&
    ['submitted', 'reviewing'].includes(currentStatus.value),
)

const canStartWork = computed(
  () =>
    !!request.value &&
    ['assigned', 'scheduled'].includes(currentStatus.value),
)

const canSetRating = computed(() => {
  return isRenter.value && request.value?.status === 'completed' && request.value?.reported_by === authStore.user?.id
})

const hasAnyAction = computed(
  () =>
    canStartReview.value ||
    canStartAssessment.value ||
    canApprove.value ||
    canReject.value ||
    canAssign.value ||
    canConvertToWorkOrder.value ||
    canComplete.value ||
    canCancel.value ||
    canSetRating.value ||
    canStartWork.value ||
    canPutOnHold.value ||
    canResume.value ||
    canRequireFollowUp.value,
)

// Whether there are secondary or destructive actions to show in "More" dropdown
const hasSecondaryOrDestructiveActions = computed(() => {
  if (!hasAnyAction.value) return false
  const primary = primaryAction.value
  return (
    (canStartReview.value && primary !== 'start_review') ||
    (canStartAssessment.value && primary !== 'start_assessment') ||
    (canApprove.value && primary !== 'approve') ||
    (canAssign.value && primary !== 'assign') ||
    (canStartWork.value && primary !== 'start_work') ||
    canPutOnHold.value ||
    canResume.value ||
    canRequireFollowUp.value ||
    canConvertToWorkOrder.value ||
    (canComplete.value && primary !== 'complete') ||
    (canSetRating.value && primary !== 'rate') ||
    canReject.value ||
    canCancel.value ||
    canRequireFollowUp.value
  )
})

// Primary lifecycle action for current status (for visual emphasis) — matches backend flow
const primaryAction = computed<
  'start_review' | 'start_assessment' | 'approve' | 'assign' | 'start_work' | 'complete' | 'rate' | null
>(() => {
  const s = currentStatus.value
  const req = request.value
  if (s === 'submitted') {
    if (req && !req.approval_required) return 'assign'
    return 'start_review'
  }
  if (s === 'reviewing') return 'start_assessment'
  if (s === 'assessing') return 'approve'
  if (s === 'approved') return 'assign'
  if (['assigned', 'scheduled'].includes(s)) return 'start_work'
  if (['in_progress', 'follow_up'].includes(s)) return 'complete'
  if (s === 'completed') return 'rate'
  return null
})

// Status timeline steps
const lifecycleSteps = computed(() => {
  const s = request.value?.status
  const isRejected = s === 'rejected'
  const isCancelled = s === 'cancelled'

  const steps = [
    { key: 'pending', label: t('maintenance.status.pending', 'Pending'), icon: Clock },
    { key: 'approved', label: t('maintenance.status.approved', 'Approved'), icon: CheckCircle },
    { key: 'assigned', label: t('maintenance.status.assigned', 'Assigned'), icon: UserCheck },
    { key: 'in_progress', label: t('maintenance.status.in_progress', 'In Progress'), icon: RefreshCw },
    { key: 'follow_up', label: t('maintenance.status.follow_up', 'Follow up'), icon: AlertCircle },
    { key: 'completed', label: t('maintenance.status.completed', 'Completed'), icon: CheckCircle },
  ]

  const normalizedStatus = (() => {
    if (!s) return 'pending'
    if (['submitted', 'reviewing', 'assessing', 'pending'].includes(s)) return 'pending'
    if (s === 'scheduled') return 'assigned'
    if (s === 'on_hold') return 'in_progress'
    return s
  })()
  const order = ['pending', 'approved', 'assigned', 'in_progress', 'follow_up', 'completed']
  const currentIndex = order.indexOf(normalizedStatus)

  return steps.map((step, i) => ({
    ...step,
    state: isRejected || isCancelled
      ? (i === 0 ? 'done' as const : 'inactive' as const)
      : i < currentIndex ? 'done' as const
      : i === currentIndex ? 'current' as const
      : 'inactive' as const,
  }))
})

const currentStatusLabel = computed(() => {
  const s = request.value?.status || 'pending'
  return t(`maintenance.status.${s}`, s.replace('_', ' '))
})

const loadContractors = async () => {
  contractorsLoading.value = true
  try {
    availableContractors.value = await maintenanceApi.findAvailableContractors()
  } catch {
    availableContractors.value = []
  } finally {
    contractorsLoading.value = false
  }
}

const openAssignModal = () => {
  showAssignModal.value = true
  loadContractors()
}

/** Property or lease display when property API is empty (e.g. for renters) */
const propertyOrLeaseDisplay = computed(() => {
  if (property.value?.title) return property.value.title
  const lease = leaseForProperty.value
  if (lease) {
    const name = lease.property_name || lease.property_code || lease.property?.title
    const part = name ? `${name}` : ''
    const unit = lease.unit_number ? ` – ${lease.unit_number}` : ''
    const leaseNum = lease.lease_number ? ` (${lease.lease_number})` : ''
    return part ? `${part}${unit}${leaseNum}` : lease.lease_number || request.value?.property_id?.slice(-8) || '—'
  }
  return request.value?.property_id ? `Property ${request.value.property_id.slice(-8)}` : '—'
})

const loadRequest = async () => {
  isLoading.value = true
  try {
    const requestData = await maintenanceApi.getRequest(requestId.value)
    request.value = requestData

    // Load property (may fail for renters – no property read permission)
    if (requestData.property_id) {
      try {
        const propertyData = await propertyApi.getPropertyById(requestData.property_id)
        property.value = propertyData
      } catch (error) {
        console.error('Failed to load property:', error)
      }
      // When property is empty, resolve lease for this property_id so we can show property/lease info
      if (!property.value) {
        try {
          const allLeases = await leaseApi.getLeases()
          const match = (allLeases || []).find(
            (l: Lease) => l.property_id === requestData.property_id,
          )
          leaseForProperty.value = match || null
        } catch (err) {
          console.error('Failed to load lease for property fallback:', err)
        }
      }
    }

    // Load renter if reported_by is available
    if (requestData.reported_by) {
      try {
        // Try to get renter by user_id
        const rentersResponse = await renterApi.getRenters({ page_size: 100 })
        const renterData = rentersResponse.data.renters.find(
          (r: Renter) => r.user_id === requestData.reported_by,
        )
        if (renterData) {
          renter.value = renterData
        }
      } catch (error) {
        console.error('Failed to load renter:', error)
      }
    }
  } catch (error) {
    console.error('Failed to load maintenance request:', error)
    toast.error({
      key: 'toasts.maintenance.loadFailed',
      fallback: 'Failed to load maintenance request',
    }, { timeout: 5000 })
  } finally {
    isLoading.value = false
  }
}

const addMaintenanceCost = async () => {
  if (!newCost.value || newCost.value <= 0) {
    toast.error({
      key: 'toasts.maintenance.invalidCost',
      fallback: 'Please enter a valid cost amount',
    }, { timeout: 3000 })
    return
  }

  isUpdatingCost.value = true
  try {
    // Backend only allows setting estimated_cost via the approve endpoint
    // If the request is already approved, we'll need to use a different approach
    // For now, we'll use the approve endpoint which will also approve the request if it's in "submitted" status
    const updatedRequest = await maintenanceApi.approveRequest(requestId.value, {
      estimated_cost: { amount: Math.round(newCost.value), currency: 'XOF' },
      notes: costNotes.value || request.value?.notes || '',
    })

    // Update the request in the local state
    request.value = updatedRequest

    showCostModal.value = false
    newCost.value = null
    costNotes.value = ''

    toast.success({
      key: 'toasts.maintenance.costAdded',
      fallback: 'Maintenance cost added successfully',
    }, { timeout: 4000 })
  } catch (error) {
    console.error('Failed to add maintenance cost:', error)
    toast.error({
      key: 'toasts.maintenance.costFailed',
      fallback: 'Failed to add maintenance cost',
    }, { timeout: 5000 })
  } finally {
    isUpdatingCost.value = false
  }
}

const handleApprove = async () => {
  if (!newCost.value || newCost.value <= 0) {
    toast.error({
      key: 'toasts.maintenance.invalidCost',
      fallback: 'Please enter a valid cost amount',
    }, { timeout: 3000 })
    return
  }

  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.approveRequest(requestId.value, {
      estimated_cost: {
        amount: Math.round(newCost.value),
        currency: 'XOF',
      },
      notes: costNotes.value || request.value?.notes || '',
    })
    request.value = updatedRequest
    showApproveModal.value = false
    newCost.value = null
    costNotes.value = ''
    toast.success({
      key: 'toasts.maintenance.approved',
      fallback: 'Maintenance request approved successfully',
    }, { timeout: 4000 })
  } catch (error) {
    console.error('Failed to approve maintenance request:', error)
    const err = error as Error
    let message = err?.message || t('maintenance.errors.approveFailed', 'Failed to approve maintenance request')
    if (message.toLowerCase().includes('cannot be approved in current status')) {
      message =
        'This request cannot be approved in its current status. Use Assign / Complete / Cancel depending on where it is in the lifecycle.'
    }
    toast.error(message, { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleStartReview = async () => {
  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.transitionRequest(requestId.value, { action: 'start_review' })
    request.value = updatedRequest
    toast.success(t('maintenance.lifecycle.startedReview', 'Request is now under review'), { timeout: 4000 })
  } catch (error) {
    console.error('Failed to start review:', error)
    toast.error((error as Error)?.message || t('maintenance.errors.startReviewFailed', 'Failed to start review'), { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleStartAssessment = async () => {
  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.transitionRequest(requestId.value, { action: 'start_assessment' })
    request.value = updatedRequest
    toast.success(t('maintenance.lifecycle.startedAssessment', 'Request is now being assessed'), { timeout: 4000 })
  } catch (error) {
    console.error('Failed to start assessment:', error)
    toast.error((error as Error)?.message || t('maintenance.errors.startAssessmentFailed', 'Failed to start assessment'), { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleStartWork = async () => {
  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.transitionRequest(requestId.value, { action: 'start_work' })
    request.value = updatedRequest
    toast.success(t('maintenance.lifecycle.startedWork', 'Work has started'), { timeout: 4000 })
  } catch (error) {
    console.error('Failed to start work:', error)
    toast.error((error as Error)?.message || t('maintenance.errors.startWorkFailed', 'Failed to start work'), { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handlePutOnHold = async () => {
  if (!holdReason.value.trim()) {
    toast.error(t('maintenance.toasts.holdReasonRequired', 'Please provide a reason for hold'), { timeout: 3000 })
    return
  }
  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.transitionRequest(requestId.value, {
      action: 'put_on_hold',
      reason: holdReason.value.trim(),
    })
    request.value = updatedRequest
    showHoldModal.value = false
    holdReason.value = ''
    toast.success(t('maintenance.messages.onHold', 'Request moved to on hold'), { timeout: 4000 })
  } catch (error) {
    toast.error((error as Error)?.message || t('maintenance.errors.holdFailed', 'Failed to put request on hold'), { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleResume = async () => {
  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.transitionRequest(requestId.value, {
      action: 'resume',
    })
    request.value = updatedRequest
    toast.success(t('maintenance.messages.resumed', 'Request resumed'), { timeout: 4000 })
  } catch (error) {
    toast.error((error as Error)?.message || t('maintenance.errors.resumeFailed', 'Failed to resume request'), { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleRequireFollowUp = async () => {
  if (!followUpReason.value.trim()) {
    toast.error(t('maintenance.toasts.followUpReasonRequired', 'Please provide a follow-up reason'), { timeout: 3000 })
    return
  }
  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.transitionRequest(requestId.value, {
      action: 'require_follow_up',
      reason: followUpReason.value.trim(),
    })
    request.value = updatedRequest
    showFollowUpModal.value = false
    followUpReason.value = ''
    toast.success(t('maintenance.messages.followUpRequested', 'Follow-up has been requested'), { timeout: 4000 })
  } catch (error) {
    toast.error((error as Error)?.message || t('maintenance.errors.followUpFailed', 'Failed to require follow-up'), { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleReject = async () => {
  if (!rejectReason.value.trim()) {
    toast.error({
      key: 'toasts.maintenance.reasonRequired',
      fallback: 'Please provide a reason for rejection',
    }, { timeout: 3000 })
    return
  }

  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.rejectRequest(requestId.value, rejectReason.value)
    request.value = updatedRequest
    showRejectModal.value = false
    rejectReason.value = ''
    toast.success({
      key: 'toasts.maintenance.rejected',
      fallback: 'Maintenance request rejected',
    }, { timeout: 4000 })
  } catch (error) {
    console.error('Failed to reject maintenance request:', error)
    toast.error({
      key: 'toasts.maintenance.rejectFailed',
      fallback: 'Failed to reject maintenance request',
    }, { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleConvertToWorkOrder = async () => {
  isProcessing.value = true
  try {
    const workOrder = await maintenanceApi.createWorkOrder({
      request_id: requestId.value,
      property_id: request.value?.property_id || '',
      title: request.value?.title || 'Work Order',
      description: request.value?.description || '',
      priority: request.value?.priority || 'medium',
      contractor_id: assignContractorId.value || undefined,
    })
    // Update the request to reflect the work order creation
    if (request.value) {
      request.value = { ...request.value, contractor_id: workOrder.contractor_id, work_order_id: workOrder.id }
    }

    toast.success({
      key: 'toasts.maintenance.convertedToWorkOrder',
      fallback: 'Maintenance request converted to work order successfully',
    }, { timeout: 4000 })

    // Navigate to work order if created
    if (workOrder) {
      router.push(`/maintenance/work-orders/${workOrder.id}`)
    }
  } catch (error) {
    console.error('Failed to convert to work order:', error)
    toast.error({
      key: 'toasts.maintenance.convertFailed',
      fallback: 'Failed to convert to work order',
    }, { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleAssign = async () => {
  if (!assignContractorId.value) {
    toast.error({
      key: 'toasts.maintenance.contractorRequired',
      fallback: 'Please select a contractor',
    }, { timeout: 3000 })
    return
  }

  isProcessing.value = true
  try {
    // Pass the current user ID as assigned_by (backend will use auth context if not provided)
    const updatedRequest = await maintenanceApi.assignRequest(
      requestId.value,
      assignContractorId.value,
      authStore.user?.id,
      createWorkOrderOnAssign.value, // Pass createWorkOrder flag
    )
    request.value = updatedRequest
    const wasCreatingWorkOrder = createWorkOrderOnAssign.value
    showAssignModal.value = false
    assignContractorId.value = ''
    createWorkOrderOnAssign.value = false

    if (wasCreatingWorkOrder) {
      toast.success({
        key: 'toasts.maintenance.assignedAndWorkOrderCreated',
        fallback: 'Maintenance request assigned and work order created successfully',
      }, { timeout: 4000 })
    } else {
      toast.success({
        key: 'toasts.maintenance.assigned',
        fallback: 'Maintenance request assigned successfully',
      }, { timeout: 4000 })
    }
  } catch (error) {
    console.error('Failed to assign maintenance request:', error)
    toast.error({
      key: 'toasts.maintenance.assignFailed',
      fallback: 'Failed to assign maintenance request',
    }, { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleComplete = async () => {
  if (!completeNotes.value.trim()) {
    toast.error({
      key: 'toasts.maintenance.notesRequired',
      fallback: 'Please provide completion notes',
    }, { timeout: 3000 })
    return
  }

  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.completeRequest(requestId.value, {
      completion_notes: completeNotes.value.trim(),
      ...(completeActualCost.value != null &&
        completeActualCost.value > 0 && {
          actual_cost: { amount: Math.round(completeActualCost.value), currency: 'XOF' },
        }),
    })
    request.value = updatedRequest
    showCompleteModal.value = false
    completeActualCost.value = null
    completeNotes.value = ''
    toast.success({
      key: 'toasts.maintenance.completed',
      fallback: 'Maintenance request completed successfully',
    }, { timeout: 4000 })
  } catch (error) {
    console.error('Failed to complete maintenance request:', error)
    toast.error({
      key: 'toasts.maintenance.completeFailed',
      fallback: 'Failed to complete maintenance request',
    }, { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleCancel = async () => {
  if (!cancelReason.value.trim()) {
    toast.error({
      key: 'toasts.maintenance.reasonRequired',
      fallback: 'Please provide a reason for cancellation',
    }, { timeout: 3000 })
    return
  }

  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.cancelRequest(requestId.value, cancelReason.value)
    request.value = updatedRequest
    showCancelModal.value = false
    cancelReason.value = ''
    toast.success({
      key: 'toasts.maintenance.cancelled',
      fallback: 'Maintenance request cancelled',
    }, { timeout: 4000 })
  } catch (error) {
    console.error('Failed to cancel maintenance request:', error)
    toast.error({
      key: 'toasts.maintenance.cancelFailed',
      fallback: 'Failed to cancel maintenance request',
    }, { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const handleSetRating = async () => {
  if (!satisfactionRating.value || satisfactionRating.value < 1 || satisfactionRating.value > 5) {
    toast.error({
      key: 'toasts.maintenance.invalidRating',
      fallback: 'Please provide a rating between 1 and 5',
    }, { timeout: 3000 })
    return
  }

  isProcessing.value = true
  try {
    const updatedRequest = await maintenanceApi.setSatisfactionRating(
      requestId.value,
      satisfactionRating.value,
      satisfactionFeedback.value || undefined,
    )
    request.value = updatedRequest
    showRatingModal.value = false
    satisfactionRating.value = 0
    satisfactionFeedback.value = ''
    toast.success({
      key: 'toasts.maintenance.ratingSet',
      fallback: 'Satisfaction rating submitted successfully',
    }, { timeout: 4000 })
  } catch (error) {
    console.error('Failed to set satisfaction rating:', error)
    toast.error({
      key: 'toasts.maintenance.ratingFailed',
      fallback: 'Failed to submit satisfaction rating',
    }, { timeout: 5000 })
  } finally {
    isProcessing.value = false
  }
}

const formatDate = (dateString?: string) => {
  if (!dateString) return t('common.na', 'N/A')
  return new Date(dateString).toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const translateLogMessage = (message: string): string => {
  if (!message) return ''
  const knownMessages: Record<string, string> = {
    'Your maintenance request has been approved and will be scheduled soon.': t('maintenance.log.approved', 'Your maintenance request has been approved and will be scheduled soon.'),
    'Your maintenance request is now being reviewed by our team.': t('maintenance.log.reviewing', 'Your maintenance request is now being reviewed by our team.'),
    'Your maintenance request is being assessed for scope and cost estimation.': t('maintenance.log.assessing', 'Your maintenance request is being assessed for scope and cost estimation.'),
    'Your maintenance request has been assigned and will be scheduled.': t('maintenance.log.assigned', 'Your maintenance request has been assigned and will be scheduled.'),
    'Work has started on your maintenance request.': t('maintenance.log.workStarted', 'Work has started on your maintenance request.'),
    'Your maintenance request has been resumed and is back in progress.': t('maintenance.log.resumed', 'Your maintenance request has been resumed and is back in progress.'),
  }
  if (knownMessages[message]) return knownMessages[message]
  // Messages with dynamic suffixes
  const prefixes: Array<{ prefix: string; key: string; fallback: string }> = [
    { prefix: 'Your maintenance request has been rejected. Reason: ', key: 'maintenance.log.rejected', fallback: 'Your maintenance request has been rejected. Reason: ' },
    { prefix: 'Your maintenance request has been cancelled. ', key: 'maintenance.log.cancelled', fallback: 'Your maintenance request has been cancelled. ' },
    { prefix: 'Your maintenance request has been completed. ', key: 'maintenance.log.completed', fallback: 'Your maintenance request has been completed. ' },
    { prefix: 'Your maintenance request has been put on hold. Reason: ', key: 'maintenance.log.onHold', fallback: 'Your maintenance request has been put on hold. Reason: ' },
    { prefix: 'Your maintenance request requires additional follow-up. Reason: ', key: 'maintenance.log.followUp', fallback: 'Your maintenance request requires additional follow-up. Reason: ' },
  ]
  for (const { prefix, key, fallback } of prefixes) {
    if (message.startsWith(prefix)) {
      const detail = message.slice(prefix.length)
      return t(key, fallback) + detail
    }
  }
  return message
}

const getStatusBadgeClass = (status: string) => {
  const statusClasses = {
    pending: 'bg-muted text-muted-foreground',
    submitted: 'bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300',
    reviewing: 'bg-indigo-100 text-indigo-700 dark:bg-indigo-900 dark:text-indigo-300',
    assessing: 'bg-cyan-100 text-cyan-700 dark:bg-cyan-900 dark:text-cyan-300',
    approved: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    rejected: 'bg-destructive/10 text-destructive',
    assigned: 'bg-primary/10 text-primary',
    scheduled: 'bg-violet-100 text-violet-700 dark:bg-violet-900 dark:text-violet-300',
    in_progress: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    on_hold: 'bg-amber-100 text-amber-700 dark:bg-amber-900 dark:text-amber-300',
    follow_up: 'bg-orange-100 text-orange-700 dark:bg-orange-900 dark:text-orange-300',
    completed: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    cancelled: 'bg-muted text-muted-foreground',
  }
  return statusClasses[status as keyof typeof statusClasses] || statusClasses.pending
}

const getPriorityBadgeClass = (priority: string) => {
  const priorityClasses = {
    low: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    medium: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    high: 'bg-orange-100 text-orange-700 dark:bg-orange-900 dark:text-orange-300',
    emergency: 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300',
  }
  return priorityClasses[priority as keyof typeof priorityClasses] || priorityClasses.medium
}

const getCostValue = (cost?: number | Money): number | undefined => {
  if (!cost) return undefined
  if (typeof cost === 'number') return cost
  if (typeof cost === 'object' && cost.amount) return cost.amount
  return undefined
}

const formatCurrency = (amount?: number | Money) => {
  const value = getCostValue(amount)
  if (!value) return 'N/A'
  const currency = typeof amount === 'object' && amount.currency ? amount.currency : 'XOF'
  const f = String(Math.round(value)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? `${f} FCFA` : `${f} ${currency}`
}

onMounted(() => {
  loadRequest()
})
</script>

<template>
  <div class="bg-zinc-50 text-foreground">
    <div class="max-w-7xl mx-auto space-y-6">
      <PageHeader
        :title="t('maintenance.detail.pageTitle', 'Maintenance Request')"
        :description="t('maintenance.detail.pageDescription', 'Request details and status')"
        :breadcrumbs="breadcrumbItems"
      />

      <header
        class="bg-card rounded-2xl border border-slate-200/70 dark:border-slate-700/60 shadow-sm p-4 sm:p-5"
      >
        <div class="flex flex-wrap items-center justify-between gap-3">
          <!-- Status pill — left side, matches lease-detail status presentation -->
          <div v-if="request" class="flex items-center gap-2">
            <span :class="['px-3 py-1 rounded-full text-xs font-semibold uppercase tracking-wide', getStatusBadgeClass(request.status)]">
              {{ currentStatusLabel }}
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-2">
          <!-- Back: small ghost button with arrow icon, matches lease-detail back affordance -->
          <button
            @click="router.push({ name: 'maintenance-requests' })"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm font-medium text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            {{ t('maintenance.detail.backToRequests', 'Back to Requests') }}
          </button>
          <button
            v-if="canAddCost"
            @click="showCostModal = true"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm font-medium text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
          >
            <Receipt class="w-4 h-4" />
            {{ t('maintenance.detail.addCost', 'Add Cost') }}
          </button>
          <!-- Actions (when request loaded and user can act) -->
          <template v-if="request && (isAgency || canSetRating) && hasAnyAction">
            <!-- Primary action -->
            <button
              v-if="primaryAction === 'start_review' && canStartReview"
              type="button"
              @click="handleStartReview"
              :disabled="isProcessing"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-semibold bg-amber-600 text-white hover:bg-amber-700 border border-amber-600 transition-colors disabled:opacity-50"
            >
              <Clock class="w-4 h-4" />
              {{ t('maintenance.actions.startReview', 'Start review') }}
            </button>
            <button
              v-else-if="primaryAction === 'start_assessment' && canStartAssessment"
              type="button"
              @click="handleStartAssessment"
              :disabled="isProcessing"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-semibold bg-amber-600 text-white hover:bg-amber-700 border border-amber-600 transition-colors disabled:opacity-50"
            >
              <FileText class="w-4 h-4" />
              {{ t('maintenance.actions.startAssessment', 'Start assessment') }}
            </button>
            <button
              v-else-if="primaryAction === 'approve' && canApprove"
              type="button"
              @click="showApproveModal = true"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-semibold bg-green-600 text-white hover:bg-green-700 border border-green-600 transition-colors"
            >
              <CheckCircle class="w-4 h-4" />
              {{ t('maintenance.actions.approve', 'Approve') }}
            </button>
            <button
              v-else-if="primaryAction === 'assign' && canAssign"
              type="button"
              @click="openAssignModal"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-semibold bg-primary text-white hover:bg-primary-700 border border-primary transition-colors"
            >
              <UserCheck class="w-4 h-4" />
              {{ t('maintenance.actions.assign', 'Assign') }}
            </button>
            <button
              v-else-if="primaryAction === 'start_work' && canStartWork"
              type="button"
              @click="handleStartWork"
              :disabled="isProcessing"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-semibold bg-primary text-white hover:bg-primary-700 border border-primary transition-colors disabled:opacity-50"
            >
              <RefreshCw class="w-4 h-4" />
              {{ t('maintenance.actions.startWork', 'Start work') }}
            </button>
            <button
              v-else-if="primaryAction === 'complete' && canComplete"
              type="button"
              @click="showCompleteModal = true"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-semibold bg-green-600 text-white hover:bg-green-700 border border-green-600 transition-colors"
            >
              <CheckCircle class="w-4 h-4" />
              {{ t('maintenance.actions.complete', 'Complete') }}
            </button>
            <button
              v-else-if="primaryAction === 'rate' && canSetRating"
              type="button"
              @click="showRatingModal = true"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-semibold bg-amber-500 text-slate-900 hover:bg-amber-600 border border-amber-500 transition-colors"
            >
              <Star class="w-4 h-4" />
              {{ t('maintenance.actions.rate', 'Rate & Feedback') }}
            </button>
            <!-- More actions dropdown -->
            <div class="relative inline-block" v-if="hasSecondaryOrDestructiveActions">
              <details class="group">
                <summary class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors cursor-pointer list-none">
                  {{ t('maintenance.detail.moreActions', 'More actions') }}
                  <ChevronDown class="w-4 h-4 opacity-70 group-open:rotate-180 transition-transform" />
                </summary>
                <div class="absolute right-0 top-full mt-1 min-w-[200px] py-1 rounded-lg border border-border bg-card shadow-lg z-10">
                  <template v-if="canStartReview && primaryAction !== 'start_review'">
                    <button type="button" @click="handleStartReview" :disabled="isProcessing" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50 disabled:opacity-50">
                      <Clock class="w-4 h-4" /> {{ t('maintenance.actions.startReview', 'Start review') }}
                    </button>
                  </template>
                  <template v-if="canStartAssessment && primaryAction !== 'start_assessment'">
                    <button type="button" @click="handleStartAssessment" :disabled="isProcessing" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50 disabled:opacity-50">
                      <FileText class="w-4 h-4" /> {{ t('maintenance.actions.startAssessment', 'Start assessment') }}
                    </button>
                  </template>
                  <template v-if="canApprove && primaryAction !== 'approve'">
                    <button type="button" @click="showApproveModal = true" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50">
                      <CheckCircle class="w-4 h-4" /> {{ t('maintenance.actions.approve', 'Approve') }}
                    </button>
                  </template>
                  <template v-if="canAssign && primaryAction !== 'assign'">
                    <button type="button" @click="openAssignModal" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50">
                      <UserCheck class="w-4 h-4" /> {{ t('maintenance.actions.assign', 'Assign') }}
                    </button>
                  </template>
                  <template v-if="canStartWork && primaryAction !== 'start_work'">
                    <button type="button" @click="handleStartWork" :disabled="isProcessing" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50 disabled:opacity-50">
                      <RefreshCw class="w-4 h-4" /> {{ t('maintenance.actions.startWork', 'Start work') }}
                    </button>
                  </template>
                  <template v-if="canPutOnHold">
                    <button type="button" @click="showHoldModal = true" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50">
                      <Clock class="w-4 h-4" /> {{ t('maintenance.actions.putOnHold', 'Put on hold') }}
                    </button>
                  </template>
                  <template v-if="canResume">
                    <button type="button" @click="handleResume" :disabled="isProcessing" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50 disabled:opacity-50">
                      <RefreshCw class="w-4 h-4" /> {{ t('maintenance.actions.resume', 'Resume') }}
                    </button>
                  </template>
                  <template v-if="canRequireFollowUp">
                    <button type="button" @click="showFollowUpModal = true" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50">
                      <AlertCircle class="w-4 h-4" /> {{ t('maintenance.actions.requireFollowUp', 'Require follow-up') }}
                    </button>
                  </template>
                  <template v-if="canConvertToWorkOrder">
                    <button type="button" @click="handleConvertToWorkOrder" :disabled="isProcessing" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50 disabled:opacity-50">
                      <Receipt class="w-4 h-4" /> {{ t('maintenance.actions.convertToWorkOrder', 'Convert to Work Order') }}
                    </button>
                  </template>
                  <template v-if="canComplete && primaryAction !== 'complete'">
                    <button type="button" @click="showCompleteModal = true" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50">
                      <CheckCircle class="w-4 h-4" /> {{ t('maintenance.actions.complete', 'Complete') }}
                    </button>
                  </template>
                  <template v-if="canSetRating && primaryAction !== 'rate'">
                    <button type="button" @click="showRatingModal = true" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50">
                      <Star class="w-4 h-4" /> {{ t('maintenance.actions.rate', 'Rate & Feedback') }}
                    </button>
                  </template>
                  <template v-if="canRequireFollowUp">
                    <button type="button" @click="showFollowUpModal = true" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-amber-700 hover:bg-amber-50 dark:hover:bg-amber-900/20">
                      <RefreshCw class="w-4 h-4" /> {{ t('maintenance.actions.requireFollowUp', 'Request follow-up') }}
                    </button>
                  </template>
                  <template v-if="canReject || canCancel">
                    <div class="border-t border-border my-1" />
                    <button v-if="canReject" type="button" @click="showRejectModal = true" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20">
                      <XCircle class="w-4 h-4" /> {{ t('maintenance.actions.reject', 'Reject') }}
                    </button>
                    <button v-if="canCancel" type="button" @click="showCancelModal = true" class="w-full text-left inline-flex items-center gap-2 px-3 py-2 text-sm text-foreground hover:bg-muted/50">
                      <Ban class="w-4 h-4" /> {{ t('maintenance.actions.cancel', 'Cancel') }}
                    </button>
                  </template>
                </div>
              </details>
            </div>
          </template>
        </div>
        </div>
      </header>

      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
        <div
          class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary"
        ></div>
      </div>

      <!-- Request Details -->
      <div v-else-if="request" class="max-w-7xl mx-auto">
        <!-- Request Card (same style as Reports/Dashboard cards) -->
        <div class="bg-card border border-slate-100 rounded-3xl overflow-hidden shadow-sm">
        <!-- Header Section -->
        <div class="p-4 sm:p-6 md:p-8 border-b border-slate-100">
          <div class="flex flex-wrap items-start justify-between gap-4">
            <div class="flex-1 min-w-0">
              <h2 class="text-2xl font-bold text-slate-900 tracking-tight">{{ request.title }}</h2>
              <p v-if="request.description" class="text-sm text-slate-500 mt-1">{{ request.description }}</p>
            </div>
            <div class="flex gap-2 shrink-0">
              <span
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium',
                  getStatusBadgeClass(request.status),
                ]"
              >
                {{ t(`maintenance.status.${request.status}`, request.status) }}
              </span>
              <span
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium',
                  getPriorityBadgeClass(request.priority),
                ]"
              >
                {{ t(`maintenance.priority.${request.priority}`, request.priority) }}
              </span>
            </div>
          </div>

          <!-- Status Timeline -->
          <div class="mt-8 flex items-center gap-0 overflow-x-auto">
            <template v-for="(step, i) in lifecycleSteps" :key="step.key">
              <div class="flex items-center gap-2 shrink-0">
                <div
                  :class="[
                    'w-8 h-8 rounded-full flex items-center justify-center transition-colors',
                    step.state === 'done' ? 'bg-slate-900 text-white' :
                    step.state === 'current' ? 'bg-primary text-white ring-4 ring-primary-100' :
                    'bg-slate-100 text-slate-300',
                  ]"
                >
                  <component :is="step.icon" class="w-4 h-4" />
                </div>
                <span
                  :class="[
                    'text-[10px] font-bold uppercase tracking-wider whitespace-nowrap',
                    step.state === 'done' ? 'text-slate-900' :
                    step.state === 'current' ? 'text-primary-700' :
                    'text-slate-300',
                  ]"
                >{{ step.label }}</span>
              </div>
              <div
                v-if="i < lifecycleSteps.length - 1"
                :class="[
                  'flex-1 min-w-6 h-0.5 mx-2 rounded-full',
                  step.state === 'done' ? 'bg-slate-900' : 'bg-slate-100',
                ]"
              />
            </template>
          </div>
          <!-- Rejected / Cancelled badge below timeline -->
          <div v-if="request.status === 'rejected'" class="mt-4 flex items-center gap-2">
            <XCircle class="w-5 h-5 text-rose-500" />
            <span class="text-xs font-bold text-rose-600 uppercase tracking-wider">{{ t('maintenance.statuses.rejected', 'Rejected') }}</span>
          </div>
          <div v-else-if="request.status === 'cancelled'" class="mt-4 flex items-center gap-2">
            <Ban class="w-5 h-5 text-slate-400" />
            <span class="text-xs font-bold text-slate-500 uppercase tracking-wider">{{ t('maintenance.statuses.cancelled', 'Cancelled') }}</span>
          </div>
        </div>

        <!-- Details Section -->
        <div class="p-4 sm:p-6 md:p-8">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 sm:gap-6 md:gap-8">
            <!-- Property / Lease Information -->
            <div>
              <div class="flex items-center gap-2 mb-3">
                <Icon icon="mdi:home-outline" :size="20" class="text-slate-400" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">
                  {{ property ? t('maintenance.detail.property', 'Property') : t('maintenance.detail.propertyOrLease', 'Property / Lease') }}
                </h3>
              </div>
              <p v-if="property" class="text-foreground">{{ property.title }}</p>
              <template v-else-if="leaseForProperty">
                <p class="text-foreground">{{ propertyOrLeaseDisplay }}</p>
                <p v-if="leaseForProperty.lease_number" class="text-sm text-muted-foreground">
                  {{ t('maintenance.detail.lease', 'Lease') }}: {{ leaseForProperty.lease_number }}
                </p>
              </template>
              <p v-else-if="request?.property_id" class="text-foreground">{{ propertyOrLeaseDisplay }}</p>
              <p v-else class="text-muted-foreground">—</p>
            </div>

            <!-- Renter Information -->
            <div v-if="renter">
              <div class="flex items-center gap-2 mb-3">
                <User class="w-5 h-5 text-slate-400" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.reportedBy', 'Reported by') }}</h3>
              </div>
              <p class="text-foreground">
                {{ renter.first_name }} {{ renter.last_name }}
              </p>
              <p class="text-sm text-muted-foreground">{{ renter.email }}</p>
            </div>

            <!-- Dates -->
            <div>
              <div class="flex items-center gap-2 mb-3">
                <Calendar class="w-5 h-5 text-slate-400" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.dates', 'Dates') }}</h3>
              </div>
              <div class="space-y-1 text-sm">
                <div>
                  <span class="text-muted-foreground">{{ t('maintenance.detail.requested', 'Demandé le') }}:</span>
                  <span class="ml-2 text-foreground">{{ formatDate(request.requested_date) }}</span>
                </div>
                <div v-if="request.scheduled_date">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.scheduled', 'Planifié le') }}:</span>
                  <span class="ml-2 text-foreground">{{ formatDate(request.scheduled_date) }}</span>
                </div>
                <div v-if="request.completed_date">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.completed', 'Terminé le') }}:</span>
                  <span class="ml-2 text-foreground">{{ formatDate(request.completed_date) }}</span>
                </div>
              </div>
            </div>

            <!-- Cost Information -->
            <div>
              <div class="flex items-center gap-2 mb-3">
                <Receipt class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.cost', 'Coût') }}</h3>
              </div>
              <div class="space-y-1 text-sm">
                <div v-if="getCostValue(request.estimated_cost)">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.estimated', 'Estimé') }}:</span>
                  <span class="ml-2 text-foreground font-medium">
                    {{ formatCurrency(getCostValue(request.estimated_cost)) }}
                  </span>
                </div>
                <div v-if="getCostValue(request.actual_cost)">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.actual', 'Réel') }}:</span>
                  <span class="ml-2 text-foreground font-medium">
                    {{ formatCurrency(getCostValue(request.actual_cost)) }}
                  </span>
                </div>
                <div v-if="!getCostValue(request.estimated_cost) && !getCostValue(request.actual_cost)">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.noCost', 'Aucune information de coût disponible') }}</span>
                </div>
              </div>
            </div>

            <!-- Category -->
            <div v-if="request?.category">
              <div class="flex items-center gap-2 mb-3">
                <FileText class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.category', 'Catégorie') }}</h3>
              </div>
              <p class="text-foreground capitalize">{{ request.category }}</p>
            </div>

            <!-- Requestor Type -->
            <div v-if="request?.requestor_type">
              <div class="flex items-center gap-2 mb-3">
                <User class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.requestorType', 'Type de demandeur') }}</h3>
              </div>
              <p class="text-foreground">
                {{ t(`maintenance.requestorType.${request.requestor_type}`, request.requestor_type.replace('_', ' ')) }}
              </p>
            </div>

            <!-- Location -->
            <div v-if="request?.location">
              <div class="flex items-center gap-2 mb-3">
                <MapPin class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.location', 'Emplacement') }}</h3>
              </div>
              <p class="text-foreground">{{ request.location }}</p>
            </div>

            <!-- Access Instructions -->
            <div v-if="request?.access_instructions">
              <div class="flex items-center gap-2 mb-3">
                <AlertCircle class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.accessInstructions', 'Instructions d\'accès') }}</h3>
              </div>
              <p class="text-foreground whitespace-pre-wrap">{{ request.access_instructions }}</p>
            </div>

            <!-- Contact Information -->
            <div v-if="request?.contact_info && (request.contact_info.name || request.contact_info.email || request.contact_info.phone)">
              <div class="flex items-center gap-2 mb-3">
                <Phone class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.contactInfo', 'Informations de contact') }}</h3>
              </div>
              <div class="space-y-1 text-sm">
                <div v-if="request.contact_info.name">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.name', 'Nom') }}:</span>
                  <span class="ml-2 text-foreground">{{ request.contact_info.name }}</span>
                </div>
                <div v-if="request.contact_info.email">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.email', 'Email') }}:</span>
                  <span class="ml-2 text-foreground">{{ request.contact_info.email }}</span>
                </div>
                <div v-if="request.contact_info.phone">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.phone', 'Téléphone') }}:</span>
                  <span class="ml-2 text-foreground">{{ request.contact_info.phone }}</span>
                </div>
                <div v-if="request.contact_info.preferred_contact">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.preferredContact', 'Contact préféré') }}:</span>
                  <span class="ml-2 text-foreground capitalize">{{ request.contact_info.preferred_contact }}</span>
                </div>
              </div>
            </div>

            <!-- Preferred Time Slot -->
            <div v-if="request?.preferred_time_slot && (request.preferred_time_slot.start_time || request.preferred_time_slot.end_time)">
              <div class="flex items-center gap-2 mb-3">
                <Clock class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.preferredTimeSlot', 'Créneau horaire préféré') }}</h3>
              </div>
              <div class="space-y-1 text-sm">
                <div v-if="request.preferred_time_slot.start_time">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.start', 'Début') }}:</span>
                  <span class="ml-2 text-foreground">{{ request.preferred_time_slot.start_time }}</span>
                </div>
                <div v-if="request.preferred_time_slot.end_time">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.end', 'Fin') }}:</span>
                  <span class="ml-2 text-foreground">{{ request.preferred_time_slot.end_time }}</span>
                </div>
              </div>
            </div>

            <!-- Approval Required -->
            <div v-if="request?.approval_required !== undefined">
              <div class="flex items-center gap-2 mb-3">
                <Shield class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.approval', 'Approbation') }}</h3>
              </div>
              <p class="text-foreground">
                <span :class="request.approval_required ? 'text-yellow-600' : 'text-green-600'">
                  {{ request.approval_required ? t('maintenance.detail.required', 'Requise') : t('maintenance.detail.notRequired', 'Non requise') }}
                </span>
              </p>
            </div>

            <!-- Is Overdue -->
            <div v-if="request?.is_overdue">
              <div class="flex items-center gap-2 mb-3">
                <AlertCircle class="w-5 h-5 text-red-500" />
                <h3 class="font-semibold text-red-600">{{ t('maintenance.detail.status', 'Statut') }}</h3>
              </div>
              <p class="text-red-600 font-medium">{{ t('maintenance.detail.overdue', 'En retard') }}</p>
            </div>

            <!-- Is Recurring -->
            <div v-if="request.is_recurring">
              <div class="flex items-center gap-2 mb-3">
                <RefreshCw class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.recurring', 'Récurrent') }}</h3>
              </div>
              <div class="space-y-1 text-sm">
                <p class="text-foreground">{{ t('common.yes', 'Oui') }}</p>
                <div v-if="request.recurrence_pattern">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.frequency', 'Fréquence') }}:</span>
                  <span class="ml-2 text-foreground capitalize">{{ request.recurrence_pattern.frequency || 'N/A' }}</span>
                </div>
                <div v-if="request.recurrence_pattern?.interval">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.interval', 'Intervalle') }}:</span>
                  <span class="ml-2 text-foreground">{{ request.recurrence_pattern.interval }}</span>
                </div>
              </div>
            </div>

            <!-- Is Warranty Claim -->
            <div v-if="request.is_warranty_claim">
              <div class="flex items-center gap-2 mb-3">
                <Shield class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.warrantyClaim', 'Garantie') }}</h3>
              </div>
              <p class="text-foreground">Yes</p>
              <div v-if="request.warranty_details" class="mt-2 space-y-1 text-sm">
                <div v-if="request.warranty_details.warranty_type">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.type', 'Type') }}:</span>
                  <span class="ml-2 text-foreground">{{ request.warranty_details.warranty_type }}</span>
                </div>
                <div v-if="request.warranty_details.claim_reason">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.reason', 'Raison') }}:</span>
                  <span class="ml-2 text-foreground">{{ request.warranty_details.claim_reason }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- Additional Information Section -->
          <div class="mt-6 pt-6 border-t border-border space-y-6">
            <!-- Initial Assessment -->
            <div v-if="request.initial_assessment && (request.initial_assessment.severity || request.initial_assessment.urgency_level || request.initial_assessment.notes)">
              <div class="flex items-center gap-2 mb-3">
                <FileText class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.initialAssessment', 'Évaluation initiale') }}</h3>
              </div>
              <div class="space-y-2 text-sm">
                <div v-if="request.initial_assessment.severity">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.severity', 'Gravité') }}:</span>
                  <span class="ml-2 text-foreground capitalize">{{ request.initial_assessment.severity }}</span>
                </div>
                <div v-if="request.initial_assessment.urgency_level">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.urgency', 'Urgence') }}:</span>
                  <span class="ml-2 text-foreground capitalize">{{ request.initial_assessment.urgency_level }}</span>
                </div>
                <div v-if="request.initial_assessment.estimated_duration">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.duration', 'Durée estimée') }}:</span>
                  <span class="ml-2 text-foreground">{{ request.initial_assessment.estimated_duration }} hours</span>
                </div>
                <div v-if="request.initial_assessment.safety_considerations">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.safety', 'Considérations de sécurité') }}:</span>
                  <span class="ml-2 text-foreground">{{ request.initial_assessment.safety_considerations }}</span>
                </div>
                <div v-if="request.initial_assessment.notes">
                  <span class="text-muted-foreground">{{ t('maintenance.detail.notes', 'Notes') }}:</span>
                  <span class="ml-2 text-foreground whitespace-pre-wrap">{{ request.initial_assessment.notes }}</span>
                </div>
              </div>
            </div>

            <!-- Completion Notes -->
            <div v-if="request.completion_notes">
              <div class="flex items-center gap-2 mb-3">
                <CheckCircle class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.completionNotes', 'Notes de fin') }}</h3>
              </div>
              <p class="text-muted-foreground whitespace-pre-wrap">{{ request.completion_notes }}</p>
            </div>

            <!-- Customer Feedback -->
            <div v-if="request.customer_feedback">
              <div class="flex items-center gap-2 mb-3">
                <MessageSquare class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.customerFeedback', 'Retour client') }}</h3>
              </div>
              <p class="text-muted-foreground whitespace-pre-wrap">{{ request.customer_feedback }}</p>
            </div>

            <!-- Before Images -->
            <div v-if="request.before_images && request.before_images.length > 0">
              <div class="flex items-center gap-2 mb-3">
                <Image class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.beforeImages', 'Photos avant') }}</h3>
              </div>
              <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
                <a
                  v-for="(image, index) in request.before_images"
                  :key="index"
                  :href="image"
                  target="_blank"
                  class="relative aspect-square rounded-lg overflow-hidden border border-border hover:border-primary transition-colors"
                >
                  <img :src="image" :alt="`Before image ${index + 1}`" class="w-full h-full object-cover" />
                </a>
              </div>
            </div>

            <!-- After Images -->
            <div v-if="request.after_images && request.after_images.length > 0">
              <div class="flex items-center gap-2 mb-3">
                <Image class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.afterImages', 'Photos après') }}</h3>
              </div>
              <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
                <a
                  v-for="(image, index) in request.after_images"
                  :key="index"
                  :href="image"
                  target="_blank"
                  class="relative aspect-square rounded-lg overflow-hidden border border-border hover:border-primary transition-colors"
                >
                  <img :src="image" :alt="`After image ${index + 1}`" class="w-full h-full object-cover" />
                </a>
              </div>
            </div>

            <!-- Document URLs -->
            <div v-if="request.document_urls && request.document_urls.length > 0">
              <div class="flex items-center gap-2 mb-3">
                <File class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.documents', 'Documents') }}</h3>
              </div>
              <div class="space-y-2">
                <a
                  v-for="(url, index) in request.document_urls"
                  :key="index"
                  :href="url"
                  target="_blank"
                  class="block text-sm text-primary hover:underline"
                >
                  {{ t('maintenance.detail.document', 'Document') }} {{ index + 1 }}
                </a>
              </div>
            </div>

            <!-- Communication Log -->
            <div v-if="request.communication_log && request.communication_log.length > 0">
              <div class="flex items-center gap-2 mb-4">
                <MessageSquare class="w-5 h-5 text-slate-400" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.communicationLog', 'Communication Log') }}</h3>
              </div>
              <div class="relative ml-3">
                <!-- Timeline line -->
                <div class="absolute left-3 top-3 bottom-3 w-px bg-slate-200" />
                <div
                  v-for="(log, index) in request.communication_log"
                  :key="index"
                  class="relative flex gap-4 pb-5 last:pb-0"
                >
                  <!-- Timeline dot -->
                  <div class="relative z-10 flex items-center justify-center w-6 h-6 rounded-full shrink-0"
                    :class="log.type === 'system' ? 'bg-primary-100 text-primary' : 'bg-primary-100 text-primary'"
                  >
                    <MessageSquare class="w-3 h-3" />
                  </div>
                  <!-- Content -->
                  <div class="flex-1 min-w-0 pt-0.5">
                    <div class="flex items-center gap-2 flex-wrap">
                      <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider"
                        :class="log.type === 'system' ? 'bg-primary-50 text-primary-700' : 'bg-primary-50 text-primary-700'"
                      >
                        {{ log.type === 'system' ? t('maintenance.log.system', 'System') : t('maintenance.log.communication', 'Communication') }}
                      </span>
                      <span class="text-[10px] text-slate-400 font-medium">{{ formatDate(log.date || log.created_at) }}</span>
                    </div>
                    <p v-if="log.message" class="text-sm text-slate-600 mt-1.5 leading-relaxed">{{ translateLogMessage(log.message) }}</p>
                    <p v-if="log.notes" class="text-sm text-slate-500 mt-1 italic">{{ log.notes }}</p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Notes -->
            <div v-if="request.notes">
              <div class="flex items-center gap-2 mb-3">
                <FileText class="w-5 h-5 text-muted-foreground" />
                <h3 class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em]">{{ t('maintenance.detail.notes', 'Notes') }}</h3>
              </div>
              <p class="text-muted-foreground whitespace-pre-wrap">{{ request.notes }}</p>
            </div>
          </div>
        </div>
        </div>
      </div>

      <!-- Not Found -->
      <div v-else class="text-center py-12">
        <AlertCircle class="w-16 h-16 text-muted-foreground mx-auto mb-4" />
        <h3 class="text-lg font-semibold text-foreground mb-2">{{ $t('maintenance.requestNotFound') }}</h3>
        <p class="text-muted-foreground mb-4">{{ $t('maintenance.requestNotFoundDescription') }}</p>
        <button
          @click="router.push({ name: 'maintenance-requests' })"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          {{ t('maintenance.actions.backToRequests', 'Back to Requests') }}
        </button>
      </div>
    </div>

    <!-- Cost Modal -->
    <div
      v-if="showCostModal"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4"
      @click.self="showCostModal = false"
    >
      <div class="bg-card border border-border rounded-xl p-6 max-w-md w-full">
        <h2 class="text-xl font-bold text-foreground mb-4">{{ t('maintenance.actions.addCostTitle', 'Add Maintenance Cost') }}</h2>

        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.costAmount', 'Cost Amount (XOF)') }}</label>
            <input
              v-model.number="newCost"
              type="number"
              min="0"
              step="0.01"
              :placeholder="t('maintenance.actions.enterCostAmount', 'Enter cost amount')"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.notesOptional', 'Notes (Optional)') }}</label>
            <textarea
              v-model="costNotes"
              rows="3"
              :placeholder="t('maintenance.actions.addNotesPlaceholder', 'Add any notes about the cost...')"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            ></textarea>
          </div>
        </div>

        <div class="flex gap-3 mt-6">
          <button
            @click="showCostModal = false"
            class="flex-1 px-4 py-2 rounded-lg border border-border hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.cancel', 'Cancel') }}
          </button>
          <button
            @click="addMaintenanceCost"
            :disabled="isUpdatingCost || !newCost || newCost <= 0"
            class="flex-1 px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            {{ isUpdatingCost ? t('maintenance.actions.adding', 'Adding...') : t('maintenance.detail.addCost', 'Add Cost') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Approve Modal -->
    <div
      v-if="showApproveModal"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4"
      @click.self="showApproveModal = false"
    >
      <div class="bg-card border border-border rounded-xl p-6 max-w-md w-full">
        <h2 class="text-xl font-bold text-foreground mb-4">{{ t('maintenance.actions.approveTitle', 'Approve Maintenance Request') }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.estimatedCost', 'Estimated Cost (XOF)') }} <span class="text-red-500">*</span></label>
            <input
              v-model.number="newCost"
              type="number"
              min="0"
              step="0.01"
              :placeholder="t('maintenance.actions.enterEstimatedCost', 'Enter estimated cost')"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.notesOptional', 'Notes (Optional)') }}</label>
            <textarea
              v-model="costNotes"
              rows="3"
              :placeholder="t('maintenance.actions.addNotesPlaceholder', 'Add any notes...')"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            ></textarea>
          </div>
        </div>
        <div class="flex gap-3 mt-6">
          <button
            @click="showApproveModal = false"
            class="flex-1 px-4 py-2 rounded-lg border border-border hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.cancel', 'Cancel') }}
          </button>
          <button
            @click="handleApprove"
            :disabled="isProcessing || !newCost || newCost <= 0"
            class="flex-1 px-4 py-2 rounded-md border border-green-500/60 bg-background text-foreground hover:bg-green-500/10 hover:border-green-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            {{ isProcessing ? t('maintenance.actions.approving', 'Approving...') : t('maintenance.actions.approve', 'Approve') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Reject Modal -->
    <div
      v-if="showRejectModal"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4"
      @click.self="showRejectModal = false"
    >
      <div class="bg-card border border-border rounded-xl p-6 max-w-md w-full">
        <h2 class="text-xl font-bold text-foreground mb-4">{{ t('maintenance.actions.rejectTitle', 'Reject Maintenance Request') }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.reason', 'Reason') }} <span class="text-red-500">*</span></label>
            <textarea
              v-model="rejectReason"
              rows="4"
              :placeholder="t('maintenance.actions.rejectReasonPlaceholder', 'Enter reason for rejection...')"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            ></textarea>
          </div>
        </div>
        <div class="flex gap-3 mt-6">
          <button
            @click="showRejectModal = false"
            class="flex-1 px-4 py-2 rounded-lg border border-border hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.cancel', 'Cancel') }}
          </button>
          <button
            @click="handleReject"
            :disabled="isProcessing || !rejectReason.trim()"
            class="flex-1 px-4 py-2 rounded-md border border-red-500/60 bg-background text-foreground hover:bg-red-500/10 hover:border-red-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            {{ isProcessing ? t('maintenance.actions.rejecting', 'Rejecting...') : t('maintenance.actions.reject', 'Reject') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Assign Modal -->
    <div
      v-if="showAssignModal"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4"
      @click.self="showAssignModal = false"
    >
      <div class="bg-card border border-border rounded-xl p-6 max-w-md w-full">
        <h2 class="text-xl font-bold text-foreground mb-4">{{ t('maintenance.actions.assignTitle', 'Assign Maintenance Request') }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.contractor', 'Contractor') }} <span class="text-red-500">*</span></label>
            <div v-if="contractorsLoading" class="w-full px-3 py-2 border border-border rounded-lg bg-slate-50 text-slate-400 text-sm">
              {{ t('common.loading', 'Loading...') }}
            </div>
            <select
              v-else-if="availableContractors.length > 0"
              v-model="assignContractorId"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            >
              <option value="" disabled>{{ t('maintenance.actions.selectContractor', 'Select a contractor') }}</option>
              <option v-for="c in availableContractors" :key="c.id" :value="c.id">
                {{ c.name }}{{ c.company ? ` — ${c.company}` : '' }}{{ c.specialization ? ` (${c.specialization})` : '' }}
              </option>
            </select>
            <div v-else class="space-y-2">
              <p class="text-xs text-slate-400">{{ t('maintenance.actions.noContractors', 'No contractors available. Enter ID manually.') }}</p>
              <input
                v-model="assignContractorId"
                type="text"
                :placeholder="t('maintenance.actions.contractorIdPlaceholder', 'Enter contractor ID')"
                class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
              />
            </div>
          </div>
          <div class="flex items-center gap-2">
            <input
              v-model="createWorkOrderOnAssign"
              type="checkbox"
              id="createWorkOrder"
              class="w-4 h-4 rounded border-border text-primary focus:ring-primary"
            />
            <label for="createWorkOrder" class="text-sm text-foreground cursor-pointer">
              {{ t('maintenance.actions.createWorkOrder', 'Create work order when assigning') }}
            </label>
          </div>
        </div>
        <div class="flex gap-3 mt-6">
          <button
            @click="showAssignModal = false"
            class="flex-1 px-4 py-2 rounded-lg border border-border hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.cancel', 'Cancel') }}
          </button>
          <button
            @click="handleAssign"
            :disabled="isProcessing || !assignContractorId"
            class="flex-1 px-4 py-2 rounded-md border border-primary-500/60 bg-background text-foreground hover:bg-primary-500/10 hover:border-primary-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            {{ isProcessing ? t('maintenance.actions.assigning', 'Assigning...') : t('maintenance.actions.assign', 'Assign') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Complete Modal -->
    <div
      v-if="showCompleteModal"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4"
      @click.self="showCompleteModal = false"
    >
      <div class="bg-card border border-border rounded-xl p-6 max-w-md w-full">
        <h2 class="text-xl font-bold text-foreground mb-4">{{ t('maintenance.actions.completeTitle', 'Complete Maintenance Request') }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.actualCost', 'Actual Cost (XOF)') }} {{ t('common.optional', '(Optional)') }}</label>
            <input
              v-model.number="completeActualCost"
              type="number"
              min="0"
              step="0.01"
              :placeholder="t('maintenance.actions.enterActualCost', 'Enter actual cost')"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.completionNotes', 'Completion Notes') }} <span class="text-red-500">*</span></label>
            <textarea
              v-model="completeNotes"
              rows="3"
              :placeholder="t('maintenance.actions.completionNotesPlaceholder', 'Add completion notes...')"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            ></textarea>
          </div>
        </div>
        <div class="flex gap-3 mt-6">
          <button
            @click="showCompleteModal = false"
            class="flex-1 px-4 py-2 rounded-lg border border-border hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.cancel', 'Cancel') }}
          </button>
          <button
            @click="handleComplete"
            :disabled="isProcessing || !completeNotes.trim()"
            class="flex-1 px-4 py-2 rounded-md border border-green-500/60 bg-background text-foreground hover:bg-green-500/10 hover:border-green-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            {{ isProcessing ? t('maintenance.actions.completing', 'Completing...') : t('maintenance.actions.complete', 'Complete') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Cancel Modal -->
    <div
      v-if="showCancelModal"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4"
      @click.self="showCancelModal = false"
    >
      <div class="bg-card border border-border rounded-xl p-6 max-w-md w-full">
        <h2 class="text-xl font-bold text-foreground mb-4">{{ t('maintenance.actions.cancelTitle', 'Cancel Maintenance Request') }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.reason', 'Reason') }} <span class="text-red-500">*</span></label>
            <textarea
              v-model="cancelReason"
              rows="4"
              :placeholder="t('maintenance.actions.cancelReasonPlaceholder', 'Enter reason for cancellation...')"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            ></textarea>
          </div>
        </div>
        <div class="flex gap-3 mt-6">
          <button
            @click="showCancelModal = false"
            class="flex-1 px-4 py-2 rounded-lg border border-border hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.cancel', 'Cancel') }}
          </button>
          <button
            @click="handleCancel"
            :disabled="isProcessing || !cancelReason.trim()"
            class="flex-1 px-4 py-2 rounded-md border border-red-500/60 bg-background text-foreground hover:bg-red-500/10 hover:border-red-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            {{ isProcessing ? t('maintenance.actions.cancelling', 'Cancelling...') : t('maintenance.actions.cancelRequest', 'Cancel Request') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Hold Modal -->
    <div
      v-if="showHoldModal"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4"
      @click.self="showHoldModal = false"
    >
      <div class="bg-card border border-border rounded-xl p-6 max-w-md w-full">
        <h2 class="text-xl font-bold text-foreground mb-4">{{ t('maintenance.actions.putOnHold', 'Put request on hold') }}</h2>
        <textarea
          v-model="holdReason"
          rows="4"
          :placeholder="t('maintenance.actions.holdReasonPlaceholder', 'Provide hold reason...')"
          class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
        ></textarea>
        <div class="flex gap-3 mt-6">
          <button @click="showHoldModal = false" class="flex-1 px-4 py-2 rounded-lg border border-border text-sm font-medium">{{ t('common.cancel', 'Cancel') }}</button>
          <button @click="handlePutOnHold" :disabled="isProcessing || !holdReason.trim()" class="flex-1 px-4 py-2 rounded-md border border-amber-500/60 bg-background text-foreground hover:bg-amber-500/10 disabled:opacity-50 text-sm font-medium">
            {{ isProcessing ? t('common.labels.loading', 'Loading...') : t('maintenance.actions.confirmHold', 'Confirm hold') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Follow-Up Modal -->
    <div
      v-if="showFollowUpModal"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4"
      @click.self="showFollowUpModal = false"
    >
      <div class="bg-card border border-border rounded-xl p-6 max-w-md w-full">
        <h2 class="text-xl font-bold text-foreground mb-2">{{ t('maintenance.actions.followUpTitle', 'Request Follow-Up') }}</h2>
        <p class="text-sm text-muted-foreground mb-4">{{ t('maintenance.actions.followUpDesc', 'This will reopen the request for additional work or inspection.') }}</p>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.reason', 'Reason') }} <span class="text-red-500">*</span></label>
            <textarea
              v-model="followUpReason"
              rows="3"
              :placeholder="t('maintenance.actions.followUpReasonPlaceholder', 'Why is follow-up needed?')"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            ></textarea>
          </div>
        </div>
        <div class="flex gap-3 mt-6">
          <button
            @click="showFollowUpModal = false"
            class="flex-1 px-4 py-2 rounded-lg border border-border hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.cancel', 'Cancel') }}
          </button>
          <button
            @click="handleRequireFollowUp"
            :disabled="isProcessing || !followUpReason.trim()"
            class="flex-1 px-4 py-2 rounded-lg border border-amber-500/60 bg-background text-foreground hover:bg-amber-500/10 hover:border-amber-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            {{ isProcessing ? t('common.labels.loading', 'Loading...') : t('maintenance.actions.requireFollowUp', 'Request follow-up') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Rating Modal -->
    <div
      v-if="showRatingModal"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50 p-4"
      @click.self="showRatingModal = false"
    >
      <div class="bg-card border border-border rounded-xl p-6 max-w-md w-full">
        <h2 class="text-xl font-bold text-foreground mb-4">{{ t('maintenance.actions.rateTitle', 'Rate Maintenance Service') }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.rating', 'Rating') }} <span class="text-red-500">*</span></label>
            <div class="flex gap-2">
              <button
                v-for="i in 5"
                :key="i"
                @click="satisfactionRating = i"
                :class="[
                  'w-10 h-10 rounded-md border-2 transition-colors',
                  satisfactionRating >= i
                    ? 'bg-yellow-500 border-yellow-500 text-white'
                    : 'bg-background border-border text-muted-foreground hover:border-yellow-300',
                ]"
              >
                <Star :class="['w-5 h-5', satisfactionRating >= i ? 'fill-current' : '']" />
              </button>
            </div>
          </div>
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">{{ t('maintenance.actions.feedbackOptional', 'Feedback (Optional)') }}</label>
            <textarea
              v-model="satisfactionFeedback"
              rows="4"
              :placeholder="t('maintenance.actions.feedbackPlaceholder', 'Share your feedback...')"
              class="w-full px-3 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
            ></textarea>
          </div>
        </div>
        <div class="flex gap-3 mt-6">
          <button
            @click="showRatingModal = false"
            class="flex-1 px-4 py-2 rounded-lg border border-border hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.cancel', 'Cancel') }}
          </button>
          <button
            @click="handleSetRating"
            :disabled="isProcessing || !satisfactionRating || satisfactionRating < 1 || satisfactionRating > 5"
            class="flex-1 px-4 py-2 rounded-md border border-yellow-500/60 bg-background text-foreground hover:bg-yellow-500/10 hover:border-yellow-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            {{ isProcessing ? t('maintenance.actions.submitting', 'Submitting...') : t('maintenance.actions.submitRating', 'Submit Rating') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
