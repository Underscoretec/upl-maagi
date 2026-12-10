<!--
  AgencyPropertiesSection - Example Phase 4 Component with Enhanced i18n

  This component demonstrates the proper use of the useRoleAwareI18n composable
  for Phase 4 Properties section with role-aware translations.
-->
<template>
  <div class="agency-properties-section">
    <!-- Section Header with Role-Aware Title -->
    <header class="section-header">
      <div class="header-content">
        <h2 class="section-title">
          {{ tr('properties.title') }}
        </h2>
        <p class="section-subtitle">
          {{ tr('properties.subtitle') }}
        </p>
      </div>

      <!-- Quick Actions with Role-Aware Labels -->
      <div class="header-actions">
        <button
          v-for="action in availableActions"
          :key="action.id"
          type="button"
          class="action-button"
          :class="action.variant"
          @click="handleAction(action.id)"
        >
          <Icon :name="action.icon" class="action-icon" />
          <span>{{ tr(`properties.actions.${action.id}`) }}</span>
        </button>
      </div>
    </header>

    <!-- Property Workflow Status -->
    <section class="workflow-status" v-if="showWorkflow">
      <h3 class="workflow-title">
        {{ tr('properties.workflow.title') }}
      </h3>

      <div class="workflow-stages">
        <div
          v-for="stage in workflowStages"
          :key="stage.id"
          class="workflow-stage"
          :class="{
            'stage-active': stage.status === 'inProgress',
            'stage-completed': stage.status === 'completed',
            'stage-pending': stage.status === 'pending'
          }"
        >
          <div class="stage-header">
            <div class="stage-icon">
              <Icon :name="getStageIcon(stage.status)" />
            </div>
            <div class="stage-info">
              <h4 class="stage-name">
                {{ tr(`properties.workflow.stages.${stage.id}`) }}
              </h4>
              <span class="stage-status">
                {{ tr(`properties.workflow.status.${stage.status}`) }}
              </span>
            </div>
          </div>

          <div class="stage-actions" v-if="stage.availableActions?.length">
            <button
              v-for="actionId in stage.availableActions"
              :key="actionId"
              type="button"
              class="stage-action-btn"
              @click="handleWorkflowAction(stage.id, actionId)"
            >
              {{ tr(`properties.workflow.actions.${actionId}`) }}
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- Property Assignments -->
    <section class="property-assignments" v-if="showAssignments">
      <div class="assignments-header">
        <h3 class="assignments-title">
          {{ tr('properties.assignments.title') }}
        </h3>
        <button
          type="button"
          class="add-assignment-btn"
          @click="handleAction('assign')"
        >
          <Icon name="plus" class="btn-icon" />
          {{ tr('properties.assignments.actions.assign') }}
        </button>
      </div>

      <div class="assignments-grid">
        <div
          v-for="assignment in propertyAssignments"
          :key="assignment.id"
          class="assignment-card"
        >
          <div class="assignment-header">
            <div class="assignment-type">
              {{ tr(`properties.assignments.types.${assignment.type}`) }}
            </div>
            <div class="assignment-status" :class="`status-${assignment.status}`">
              {{ tr(`properties.assignments.status.${assignment.status}`) }}
            </div>
          </div>

          <div class="assignment-details">
            <div class="property-info">
              <h4 class="property-address">{{ assignment.property.address }}</h4>
              <span class="property-type">
                {{ tr(`properties.types.${assignment.property.type}`) }}
              </span>
            </div>

            <div class="agent-info">
              <span class="agent-role">
                {{ tr(`properties.assignments.roles.${assignment.role}`) }}
              </span>
              <span class="agent-name">{{ assignment.agent.name }}</span>
            </div>
          </div>

          <div class="assignment-actions">
            <button
              v-for="actionId in getAssignmentActions(assignment.status)"
              :key="actionId"
              type="button"
              class="assignment-action-btn"
              @click="handleAssignmentAction(assignment.id, actionId)"
            >
              {{ tr(`properties.assignments.actions.${actionId}`) }}
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- Vacancy Management -->
    <section class="vacancy-management" v-if="showVacancy">
      <h3 class="vacancy-title">
        {{ tr('properties.vacancy.title') }}
      </h3>

      <div class="vacancy-properties">
        <div
          v-for="property in vacantProperties"
          :key="property.id"
          class="vacant-property-card"
        >
          <div class="property-header">
            <h4 class="property-address">{{ property.address }}</h4>
            <div class="vacancy-status" :class="`vacancy-${property.vacancyStatus}`">
              {{ tr(`properties.vacancy.status.${property.vacancyStatus}`) }}
            </div>
          </div>

          <div class="vacancy-timeline">
            <div
              v-for="(date, timelineKey) in property.timeline"
              :key="timelineKey"
              class="timeline-item"
              v-if="date"
            >
              <span class="timeline-label">
                {{ tr(`properties.vacancy.timeline.${timelineKey}`) }}
              </span>
              <span class="timeline-date">{{ formatDate(date) }}</span>
            </div>
          </div>

          <div class="vacancy-tasks">
            <h5 class="tasks-title">{{ tr('common.tasks') }}</h5>
            <div class="task-list">
              <div
                v-for="task in property.tasks"
                :key="task.id"
                class="task-item"
                :class="{ 'task-completed': task.completed }"
              >
                <Icon
                  :name="task.completed ? 'check-circle' : 'circle'"
                  class="task-icon"
                />
                <span class="task-name">
                  {{ tr(`properties.vacancy.tasks.${task.type}`) }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Properties Data Table with Filters -->
    <section class="properties-table">
      <div class="table-controls">
        <div class="search-control">
          <Icon name="search" class="search-icon" />
          <input
            v-model="searchQuery"
            type="search"
            class="search-input"
            :placeholder="tr('properties.placeholders.search')"
            @input="handleSearch"
          />
        </div>

        <div class="filter-controls">
          <select
            v-model="selectedFilter"
            class="filter-select"
            @change="handleFilterChange"
          >
            <option value="">{{ tr('properties.placeholders.filterBy') }}</option>
            <option
              v-for="filterOption in filterOptions"
              :key="filterOption.value"
              :value="filterOption.value"
            >
              {{ tr(`properties.filters.${filterOption.value}`) }}
            </option>
          </select>
        </div>
      </div>

      <!-- Properties Table -->
      <div class="properties-grid">
        <div
          v-for="property in filteredProperties"
          :key="property.id"
          class="property-card"
        >
          <div class="property-image">
            <img
              :src="property.primaryImage || '/images/property-placeholder.jpg'"
              :alt="tr('properties.basic.property') + ' ' + property.address"
              class="property-img"
            />
            <div class="property-status" :class="`status-${property.status}`">
              {{ tr(`properties.status.${property.status}`) }}
            </div>
          </div>

          <div class="property-content">
            <div class="property-header">
              <h4 class="property-address">{{ property.address }}</h4>
              <div class="property-type">
                {{ tr(`properties.types.${property.type}`) }}
              </div>
            </div>

            <div class="property-details">
              <div class="detail-item">
                <span class="detail-label">{{ tr('properties.basic.bedrooms') }}</span>
                <span class="detail-value">{{ property.bedrooms }}</span>
              </div>
              <div class="detail-item">
                <span class="detail-label">{{ tr('properties.basic.bathrooms') }}</span>
                <span class="detail-value">{{ property.bathrooms }}</span>
              </div>
              <div class="detail-item">
                <span class="detail-label">{{ tr('properties.basic.area') }}</span>
                <span class="detail-value">{{ property.area }} sq ft</span>
              </div>
              <div class="detail-item">
                <span class="detail-label">{{ tr('properties.basic.monthlyRent') }}</span>
                <span class="detail-value">${{ property.monthlyRent }}</span>
              </div>
            </div>

            <div class="property-actions">
              <button
                v-for="actionId in getPropertyActions(property)"
                :key="actionId"
                type="button"
                class="property-action-btn"
                @click="handlePropertyAction(property.id, actionId)"
              >
                {{ tr(`properties.actions.${actionId}`) }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useUserContext } from '@/composables/useUserContext'
import { useNotificationToast } from '@/composables/useNotificationToast'
import Icon from '@/components/BaseIcon.vue'
import { formatCalendarDate } from '@/utils/date'

// Props
interface AgencyPropertiesSectionProps {
  showWorkflow?: boolean
  showAssignments?: boolean
  showVacancy?: boolean
  properties?: Property[]
  mode?: 'overview' | 'detailed' | 'compact'
}

const props = withDefaults(defineProps<AgencyPropertiesSectionProps>(), {
  showWorkflow: true,
  showAssignments: true,
  showVacancy: true,
  properties: () => [],
  mode: 'overview'
})

// Emits
interface AgencyPropertiesSectionEmits {
  'action-performed': [actionId: string, context: any]
  'property-selected': [propertyId: string]
  'workflow-updated': [stageId: string, actionId: string]
  'assignment-changed': [assignmentId: string, actionId: string]
}

const emit = defineEmits<AgencyPropertiesSectionEmits>()

// Enhanced i18n composable with role-aware translations
const { tr, trd, hasTranslation, currentContext } = useRoleAwareI18n({
  fallbackToDefault: true,
  enableContextualFallback: true,
  logMissingKeys: import.meta.env.DEV
})

// Other composables
const { userContext } = useUserContext()
const { showToast } = useNotificationToast()

// Reactive state
const searchQuery = ref('')
const selectedFilter = ref('')
const loading = ref(false)

// Demo data for properties
const mockProperties = ref<Property[]>([
  {
    id: '1',
    address: '123 Main St, Montreal QC',
    type: 'apartment',
    status: 'available',
    bedrooms: 2,
    bathrooms: 1,
    area: 850,
    monthlyRent: 1500,
    primaryImage: null
  },
  {
    id: '2',
    address: '456 Oak Ave, Quebec City QC',
    type: 'house',
    status: 'occupied',
    bedrooms: 3,
    bathrooms: 2,
    area: 1200,
    monthlyRent: 2200,
    primaryImage: null
  }
])

// Computed properties
const filteredProperties = computed(() => {
  let filtered = props.properties.length > 0 ? props.properties : mockProperties.value

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(property =>
      matchesSearch(property.address, query) ||
      matchesSearch(tr(`properties.types.${property.type}`), query)
    )
  }

  if (selectedFilter.value) {
    filtered = filtered.filter(property => {
      switch (selectedFilter.value) {
        case 'available':
          return property.status === 'available'
        case 'occupied':
          return property.status === 'occupied'
        case 'maintenance':
          return property.status === 'maintenance'
        default:
          return true
      }
    })
  }

  return filtered
})

// Available actions based on user role and context
const availableActions = computed(() => {
  const actions = []

  // Role-based action availability
  if (userContext.value.hasPermission?.('properties', 'create')) {
    actions.push({
      id: 'create',
      icon: 'plus',
      variant: 'primary'
    })
  }

  if (userContext.value.hasPermission?.('properties', 'assign')) {
    actions.push({
      id: 'assign',
      icon: 'user-plus',
      variant: 'secondary'
    })
  }

  actions.push({
    id: 'reports',
    icon: 'file-text',
    variant: 'outline'
  })

  return actions
})

const filterOptions = computed(() => [
  { value: 'all', label: 'all' },
  { value: 'available', label: 'available' },
  { value: 'occupied', label: 'occupied' },
  { value: 'maintenance', label: 'maintenance' },
  { value: 'myProperties', label: 'myProperties' },
  { value: 'myAssignments', label: 'myAssignments' }
])

// Mock data for workflow stages
const workflowStages = ref([
  {
    id: 'acquisition',
    status: 'completed',
    availableActions: []
  },
  {
    id: 'preparation',
    status: 'inProgress',
    availableActions: ['continue', 'review']
  },
  {
    id: 'marketing',
    status: 'pending',
    availableActions: ['start']
  }
])

// Mock property assignments
const propertyAssignments = ref([
  {
    id: '1',
    type: 'rental',
    status: 'active',
    role: 'propertyManager',
    property: {
      address: '123 Main St',
      type: 'apartment'
    },
    agent: {
      name: 'John Doe'
    }
  }
])

// Mock vacant properties
const vacantProperties = ref([
  {
    id: '1',
    address: '789 Elm St',
    vacancyStatus: 'preparing',
    timeline: {
      vacatedDate: '2024-01-15',
      prepStartDate: '2024-01-20',
      marketReadyDate: null,
      firstShowingDate: null
    },
    tasks: [
      { id: '1', type: 'inspection', completed: true },
      { id: '2', type: 'cleaning', completed: false },
      { id: '3', type: 'repairs', completed: false }
    ]
  }
])

// Methods
const handleAction = (actionId: string) => {
  console.log(`Performing action: ${actionId}`)

  // Show contextual success message
  const actionLabel = tr(`properties.actions.${actionId}`)
  showToast(
    tr('properties.messages.success.created', { action: actionLabel }),
    'success'
  )

  emit('action-performed', actionId, { context: currentContext.value })
}

const handleWorkflowAction = (stageId: string, actionId: string) => {
  console.log(`Workflow action: ${actionId} for stage: ${stageId}`)

  // Update stage status based on action
  const stage = workflowStages.value.find(s => s.id === stageId)
  if (stage && actionId === 'start') {
    stage.status = 'inProgress'
  } else if (stage && actionId === 'complete') {
    stage.status = 'completed'
  }

  emit('workflow-updated', stageId, actionId)
}

const handleAssignmentAction = (assignmentId: string, actionId: string) => {
  console.log(`Assignment action: ${actionId} for assignment: ${assignmentId}`)
  emit('assignment-changed', assignmentId, actionId)
}

const handlePropertyAction = (propertyId: string, actionId: string) => {
  console.log(`Property action: ${actionId} for property: ${propertyId}`)

  if (actionId === 'view') {
    emit('property-selected', propertyId)
  }
}

const handleSearch = () => {
  // Search is reactive via computed property
  console.log(`Searching for: ${searchQuery.value}`)
}

const handleFilterChange = () => {
  // Filter is reactive via computed property
  console.log(`Filter changed to: ${selectedFilter.value}`)
}

const getStageIcon = (status: string): string => {
  const icons = {
    completed: 'check-circle',
    inProgress: 'clock',
    pending: 'circle',
    onHold: 'pause-circle',
    cancelled: 'x-circle'
  }
  return icons[status] || 'circle'
}

const getAssignmentActions = (status: string): string[] => {
  const actions = {
    active: ['reassign', 'complete'],
    pending: ['approve', 'reject'],
    completed: ['extend'],
    cancelled: ['reassign']
  }
  return actions[status] || []
}

const getPropertyActions = (property: Property): string[] => {
  const baseActions = ['view', 'edit']

  if (property.status === 'available') {
    baseActions.push('list')
  }
  if (property.status === 'maintenance') {
    baseActions.push('maintenance')
  }

  return baseActions
}

const formatDate = (date: string): string => {
  return formatCalendarDate(date)
}

// Types
interface Property {
  id: string
  address: string
  type: string
  status: string
  bedrooms: number
  bathrooms: number
  area: number
  monthlyRent: number
  primaryImage: string | null
}

// Lifecycle
onMounted(() => {
  console.log('AgencyPropertiesSection mounted with context:', currentContext.value)

  // Demonstrate translation debugging in development
  if (import.meta.env.DEV) {
    console.log('Available translation keys for properties.title:')
    console.log(tr.getTranslationKeys?.('properties.title'))

    const titleResult = tr.trd?.('properties.title')
    if (titleResult) {
      console.log('Translation result:', titleResult)
    }
  }
})
</script>

<style scoped>
.agency-properties-section {
  @apply space-y-8;
}

/* Section Header */
.section-header {
  @apply flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 mb-8;
}

.header-content {
  @apply flex-1;
}

.section-title {
  @apply text-3xl font-bold text-gray-900 mb-2;
}

.section-subtitle {
  @apply text-gray-600 text-lg;
}

.header-actions {
  @apply flex flex-wrap gap-3;
}

.action-button {
  @apply inline-flex items-center px-4 py-2 rounded-lg font-medium transition-colors;
  @apply focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.action-button.primary {
  @apply bg-blue-600 text-white hover:bg-blue-700 focus:ring-blue-500;
}

.action-button.secondary {
  @apply bg-gray-200 text-gray-700 hover:bg-gray-300 focus:ring-gray-500;
}

.action-button.outline {
  @apply border border-gray-300 text-gray-700 hover:bg-gray-50 focus:ring-gray-500;
}

.action-icon {
  @apply w-5 h-5 mr-2;
}

/* Workflow Status */
.workflow-status {
  @apply bg-white rounded-lg border border-gray-200 p-6;
}

.workflow-title {
  @apply text-xl font-semibold text-gray-900 mb-6;
}

.workflow-stages {
  @apply space-y-4;
}

.workflow-stage {
  @apply border border-gray-200 rounded-lg p-4 transition-colors;
}

.workflow-stage.stage-active {
  @apply border-blue-500 bg-blue-50;
}

.workflow-stage.stage-completed {
  @apply border-green-500 bg-green-50;
}

.stage-header {
  @apply flex items-center gap-4;
}

.stage-icon {
  @apply w-10 h-10 rounded-full flex items-center justify-center;
  @apply bg-gray-100 text-gray-600;
}

.stage-active .stage-icon {
  @apply bg-blue-100 text-blue-600;
}

.stage-completed .stage-icon {
  @apply bg-green-100 text-green-600;
}

.stage-name {
  @apply font-medium text-gray-900;
}

.stage-status {
  @apply text-sm text-gray-600;
}

.stage-actions {
  @apply mt-4 flex gap-2;
}

.stage-action-btn {
  @apply px-3 py-1.5 text-sm font-medium rounded-md;
  @apply bg-gray-100 text-gray-700 hover:bg-gray-200;
  @apply transition-colors;
}

/* Property Assignments */
.property-assignments {
  @apply bg-white rounded-lg border border-gray-200 p-6;
}

.assignments-header {
  @apply flex items-center justify-between mb-6;
}

.assignments-title {
  @apply text-xl font-semibold text-gray-900;
}

.add-assignment-btn {
  @apply inline-flex items-center px-4 py-2 bg-blue-600 text-white;
  @apply font-medium rounded-lg hover:bg-blue-700 transition-colors;
}

.btn-icon {
  @apply w-5 h-5 mr-2;
}

.assignments-grid {
  @apply grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6;
}

.assignment-card {
  @apply border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow;
}

.assignment-header {
  @apply flex items-center justify-between mb-3;
}

.assignment-type {
  @apply text-sm font-medium text-gray-600;
}

.assignment-status {
  @apply px-2 py-1 text-xs font-medium rounded-full;
}

.status-active {
  @apply bg-green-100 text-green-800;
}

.status-pending {
  @apply bg-yellow-100 text-yellow-800;
}

.status-completed {
  @apply bg-gray-100 text-gray-800;
}

/* Vacancy Management */
.vacancy-management {
  @apply bg-white rounded-lg border border-gray-200 p-6;
}

.vacancy-title {
  @apply text-xl font-semibold text-gray-900 mb-6;
}

.vacancy-properties {
  @apply space-y-6;
}

.vacant-property-card {
  @apply border border-gray-200 rounded-lg p-4;
}

.vacancy-timeline {
  @apply grid grid-cols-2 md:grid-cols-4 gap-4 mt-4;
}

.timeline-item {
  @apply text-sm;
}

.timeline-label {
  @apply block font-medium text-gray-600;
}

.timeline-date {
  @apply block text-gray-900;
}

/* Properties Table */
.properties-table {
  @apply bg-white rounded-lg border border-gray-200 p-6;
}

.table-controls {
  @apply flex flex-col sm:flex-row gap-4 mb-6;
}

.search-control {
  @apply relative flex-1;
}

.search-icon {
  @apply absolute left-3 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-400;
}

.search-input {
  @apply w-full pl-10 pr-4 py-2 border border-gray-300 rounded-lg;
  @apply focus:ring-2 focus:ring-blue-500 focus:border-blue-500;
}

.filter-controls {
  @apply flex gap-2;
}

.filter-select {
  @apply px-4 py-2 border border-gray-300 rounded-lg bg-white;
  @apply focus:ring-2 focus:ring-blue-500 focus:border-blue-500;
}

/* Properties Grid */
.properties-grid {
  @apply grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6;
}

.property-card {
  @apply border border-gray-200 rounded-lg overflow-hidden hover:shadow-lg transition-shadow;
}

.property-image {
  @apply relative;
}

.property-img {
  @apply w-full h-48 object-cover;
}

.property-status {
  @apply absolute top-2 right-2 px-2 py-1 text-xs font-medium rounded-full;
}

.status-available {
  @apply bg-green-100 text-green-800;
}

.status-occupied {
  @apply bg-blue-100 text-blue-800;
}

.status-maintenance {
  @apply bg-yellow-100 text-yellow-800;
}

.property-content {
  @apply p-4;
}

.property-header {
  @apply mb-3;
}

.property-address {
  @apply font-semibold text-gray-900;
}

.property-type {
  @apply text-sm text-gray-600;
}

.property-details {
  @apply grid grid-cols-2 gap-3 mb-4;
}

.detail-item {
  @apply flex flex-col;
}

.detail-label {
  @apply text-xs text-gray-600;
}

.detail-value {
  @apply font-medium text-gray-900;
}

.property-actions {
  @apply flex gap-2;
}

.property-action-btn {
  @apply px-3 py-1.5 text-sm font-medium rounded-md;
  @apply bg-gray-100 text-gray-700 hover:bg-gray-200;
  @apply transition-colors;
}

/* Responsive adjustments */
@media (max-width: 768px) {
  .section-header {
    @apply flex-col items-stretch;
  }

  .header-actions {
    @apply flex-col;
  }

  .action-button {
    @apply justify-center;
  }

  .assignments-grid,
  .properties-grid {
    @apply grid-cols-1;
  }
}
</style>