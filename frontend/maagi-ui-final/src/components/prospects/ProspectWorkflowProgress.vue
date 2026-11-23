<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { CheckCircle, Circle, Clock, XCircle } from 'lucide-vue-next'

interface Props {
  currentStatus: string
  hasVisitScheduled?: boolean
  hasVisitCompleted?: boolean
  hasApplicationSubmitted?: boolean
  hasInterviewScheduled?: boolean
  hasInterviewCompleted?: boolean
  isApproved?: boolean
  hasLeaseCreated?: boolean
  hasPaymentReceived?: boolean
  isConvertedToRenter?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  hasVisitScheduled: false,
  hasVisitCompleted: false,
  hasApplicationSubmitted: false,
  hasInterviewScheduled: false,
  hasInterviewCompleted: false,
  isApproved: false,
  hasLeaseCreated: false,
  hasPaymentReceived: false,
  isConvertedToRenter: false,
})

const { t } = useTranslation()

interface WorkflowStep {
  id: string
  label: string
  status: 'completed' | 'current' | 'pending' | 'skipped'
}

const workflowSteps = computed<WorkflowStep[]>(() => {
  const steps: WorkflowStep[] = [
    {
      id: 'prospect_created',
      label: t('prospects.workflow.prospectCreated', 'Prospect Created'),
      status: 'completed',
    },
    {
      id: 'visit_scheduled',
      label: t('prospects.workflow.visitScheduled', 'Visit Scheduled'),
      status: props.hasVisitScheduled ? 'completed' : props.hasVisitCompleted ? 'completed' : 'pending',
    },
    {
      id: 'visit_completed',
      label: t('prospects.workflow.visitCompleted', 'Visit Completed'),
      status: props.hasVisitCompleted ? 'completed' : props.hasVisitScheduled ? 'current' : 'pending',
    },
    {
      id: 'application_submitted',
      label: t('prospects.workflow.applicationSubmitted', 'Application Submitted'),
      status: props.hasApplicationSubmitted ? 'completed' : (props.hasVisitCompleted && !props.hasApplicationSubmitted) ? 'current' : 'pending',
    },
    {
      id: 'interview_scheduled',
      label: t('prospects.workflow.interviewScheduled', 'Interview Scheduled'),
      status: props.hasInterviewScheduled ? 'completed' : props.hasInterviewCompleted ? 'completed' : (props.hasApplicationSubmitted && !props.hasInterviewScheduled) ? 'current' : 'pending',
    },
    {
      id: 'interview_completed',
      label: t('prospects.workflow.interviewCompleted', 'Interview Completed'),
      status: props.hasInterviewCompleted ? 'completed' : props.hasInterviewScheduled ? 'current' : 'pending',
    },
    {
      id: 'approved',
      label: t('prospects.workflow.approved', 'Approved'),
      status: props.isApproved ? 'completed' : (props.hasInterviewCompleted && !props.isApproved && props.currentStatus !== 'rejected') ? 'current' : props.currentStatus === 'rejected' ? 'skipped' : 'pending',
    },
    {
      id: 'lease_created',
      label: t('prospects.workflow.leaseCreated', 'Lease Created'),
      status: props.hasLeaseCreated ? 'completed' : (props.isApproved && !props.hasLeaseCreated) ? 'current' : 'pending',
    },
    {
      id: 'payment_received',
      label: t('prospects.workflow.paymentReceived', 'Payment Received'),
      status: props.hasPaymentReceived ? 'completed' : (props.hasLeaseCreated && !props.hasPaymentReceived) ? 'current' : 'pending',
    },
    {
      id: 'converted_to_renter',
      label: t('prospects.workflow.convertedToRenter', 'Converted to Renter'),
      status: props.isConvertedToRenter ? 'completed' : (props.hasPaymentReceived && !props.isConvertedToRenter) ? 'current' : 'pending',
    },
    {
      id: 'delivery_scheduled',
      label: t('prospects.workflow.deliveryScheduled', 'Delivery Scheduled'),
      status: props.isConvertedToRenter ? 'completed' : 'pending',
    },
    {
      id: 'pre_delivery_visit',
      label: t('prospects.workflow.preDeliveryVisit', 'Pre-Delivery Visit'),
      status: 'pending', // TODO: Add prop for this
    },
    {
      id: 'utilities_transitioned',
      label: t('prospects.workflow.utilitiesTransitioned', 'Utilities Transitioned'),
      status: 'pending', // TODO: Add prop for this
    },
  ]

  return steps
})

const getStepIcon = (status: WorkflowStep['status']) => {
  if (status === 'completed') return CheckCircle
  if (status === 'current') return Clock
  if (status === 'skipped') return XCircle
  return Circle
}

const getStepClass = (status: WorkflowStep['status']) => {
  if (status === 'completed') {
    return 'text-primary-500 bg-primary-50 dark:bg-primary-700/20 border-primary-200 dark:border-primary-800'
  }
  if (status === 'current') {
    return 'text-primary-500 bg-primary-50 dark:bg-primary-700/20 border-primary-200 dark:border-primary-800 animate-pulse'
  }
  if (status === 'skipped') {
    return 'text-red-500 bg-red-50 dark:bg-red-900/20 border-red-200 dark:border-red-800'
  }
  return 'text-muted-foreground bg-muted border-border'
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center gap-2 mb-4">
      <Clock class="w-5 h-5 text-muted-foreground" />
      <h3 class="font-semibold text-foreground">
        {{ t('prospects.workflow.title', 'Workflow Progress') }}
      </h3>
    </div>

    <div class="relative">
      <!-- Progress line -->
      <div class="absolute left-4 top-0 bottom-0 w-0.5 bg-border"></div>

      <div class="space-y-4">
        <div
          v-for="step in workflowSteps"
          :key="step.id"
          class="relative flex gap-4 items-start"
        >
          <!-- Step icon -->
          <div
            :class="[
              'shrink-0 w-8 h-8 rounded-full flex items-center justify-center border-2 border-background transition-all',
              getStepClass(step.status),
            ]"
          >
            <component :is="getStepIcon(step.status)" class="w-4 h-4" />
          </div>

          <!-- Step label -->
          <div class="flex-1 pt-1">
            <p
              :class="[
                'text-sm font-medium transition-colors',
                step.status === 'completed' ? 'text-primary dark:text-primary-400' :
                step.status === 'current' ? 'text-primary dark:text-primary-400' :
                step.status === 'skipped' ? 'text-red-600 dark:text-red-400' :
                'text-muted-foreground',
              ]"
            >
              {{ step.label }}
            </p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

