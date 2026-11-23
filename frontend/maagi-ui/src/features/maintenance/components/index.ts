// Action components
export { default as ApproveRejectModal } from './actions/ApproveRejectModal.vue'
export { default as AssignContractorModal } from './actions/AssignContractorModal.vue'
export { default as CompleteRequestModal } from './actions/CompleteRequestModal.vue'

// Request components
export { default as RequestFilters } from './requests/RequestFilters.vue'
export { default as RequestStatusTimeline } from './requests/RequestStatusTimeline.vue'

// Dashboard components
export { default as MaintenanceKPICards } from './dashboard/MaintenanceKPICards.vue'
export { default as MaintenanceCharts } from './dashboard/MaintenanceCharts.vue'
export { default as RecentActivityFeed } from './dashboard/RecentActivityFeed.vue'
export { default as EmergencyRequestsPanel } from './dashboard/EmergencyRequestsPanel.vue'

// Re-export types
export type { TimelineEvent } from './requests/RequestStatusTimeline.vue'
export type {
  CategoryDataItem,
  StatusDataItem,
  PriorityDataItem,
  WeeklyTrendItem
} from './dashboard/MaintenanceCharts.vue'
