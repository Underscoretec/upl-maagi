<!--
  NavigationSection Component
  
  Individual navigation section component that integrates with SmartRoleWrapper
  for role-based visibility and adaptive behavior. Supports multiple layout modes
  and real-time badge notifications.
-->
<template>
  <SmartRoleWrapper
    component="div"
    :adaptive-classes="true"
    :adaptive-props="true"
    performance-mode="optimized"
    :requires-permissions="section.permissions"
    :requires-roles="section.requiredRoles"
    :requires-ui-profiles="section.requiredUIProfiles"
    class="navigation-section"
    @role-adapted="onRoleAdapted"
  >
    <div 
      class="nav-section-container"
      :class="{
        'section-active': isActive,
        'section-disabled': section.disabled,
        'layout-sidebar': layoutMode === 'sidebar',
        'layout-tabs': layoutMode === 'tabs',
        'layout-hamburger': layoutMode === 'hamburger'
      }"
    >
      <!-- Section Header/Button -->
      <button
        type="button"
        class="nav-section-button"
        :class="[
          sectionButtonClasses,
          { 'active': isActive, 'disabled': section.disabled }
        ]"
        :disabled="section.disabled"
        :aria-label="$t(section.ariaLabelKey || section.labelKey)"
        :aria-current="isActive ? 'page' : undefined"
        @click="handleSectionClick"
        @keydown="handleKeyDown"
      >
        <!-- Section Icon -->
        <div class="nav-section-icon" :class="{ 'icon-active': isActive }">
          <Icon 
            :name="section.icon" 
            :class="iconClasses"
            :aria-hidden="true"
          />
        </div>
        
        <!-- Section Label -->
        <span 
          class="nav-section-label"
          :class="{ 'label-active': isActive }"
        >
          {{ $t(section.labelKey) }}
        </span>
        
        <!-- Badge (if present) -->
        <SmartBadge
          v-if="section.badge && shouldShowBadge"
          :config="section.badge"
          class="nav-section-badge"
          @badge-clicked="onBadgeClick"
          @count-updated="onBadgeUpdate"
        />
        
        <!-- Dropdown Indicator (for expandable sections) -->
        <Icon
          v-if="section.expandable"
          name="chevron-down"
          class="nav-section-chevron"
          :class="{ 'chevron-expanded': isExpanded }"
          :aria-hidden="true"
        />
      </button>
      
      <!-- Expandable Content -->
      <div
        v-if="section.expandable"
        class="nav-section-content"
        :class="{ 'content-expanded': isExpanded }"
        :aria-hidden="!isExpanded"
      >
        <div class="nav-subsections">
          <NavigationSubsection
            v-for="subsection in visibleSubsections"
            :key="subsection.id"
            :subsection="subsection"
            :parent-section="section.id"
            :layout-mode="layoutMode"
            :is-active="activeSubsection === subsection.id"
            @navigate="onSubsectionNavigate"
          />
        </div>
      </div>
      
      <!-- Loading State -->
      <div
        v-if="section.loading"
        class="nav-section-loading"
        :aria-label="$t('common.loading')"
      >
        <div class="loading-spinner" />
      </div>
    </div>
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useRolePermissions } from '@/composables/useRolePermissions'
import SmartRoleWrapper from '@/components/SmartRoleWrapper.vue'
import SmartBadge from './SmartBadge.vue'
import NavigationSubsection from './NavigationSubsection.vue'
import Icon from '@/components/BaseIcon.vue'
import type { 
  NavigationSection as NavigationSectionType,
  NavigationSubsection as NavigationSubsectionType,
  RoleAdaptationConfig
} from '@/types/smartRoleWrapper'

// Props
interface NavigationSectionProps {
  section: NavigationSectionType
  isActive: boolean
  layoutMode: 'sidebar' | 'tabs' | 'hamburger'
  activeSubsection?: string
}

const props = defineProps<NavigationSectionProps>()

// Emits
interface NavigationSectionEmits {
  'navigate': [sectionId: string]
  'badge-update': [sectionId: string, count: number]
  'subsection-navigate': [sectionId: string, subsectionId: string]
  'section-expanded': [sectionId: string, expanded: boolean]
}

const emit = defineEmits<NavigationSectionEmits>()

// Composables
const { t } = useRoleAwareI18n()
const { hasPermission, hasAnyRole } = useRolePermissions()

// Reactive state
const isExpanded = ref(false)

// Computed properties
const sectionButtonClasses = computed(() => {
  const baseClasses = ['nav-btn-base']
  
  if (props.layoutMode === 'sidebar') {
    baseClasses.push('nav-btn-sidebar')
  } else if (props.layoutMode === 'tabs') {
    baseClasses.push('nav-btn-tabs')
  } else {
    baseClasses.push('nav-btn-hamburger')
  }
  
  if (props.isActive) {
    baseClasses.push('nav-btn-active')
  }
  
  if (props.section.priority === 'high') {
    baseClasses.push('nav-btn-priority')
  }
  
  return baseClasses
})

const iconClasses = computed(() => {
  const classes = ['w-5 h-5']
  
  if (props.layoutMode === 'tabs') {
    classes.push('w-4 h-4')
  } else if (props.layoutMode === 'hamburger') {
    classes.push('w-6 h-6')
  }
  
  return classes
})

const shouldShowBadge = computed(() => {
  if (!props.section.badge) return false
  
  // Hide badges in tabs mode if count is 0
  if (props.layoutMode === 'tabs' && props.section.badge.count === 0) {
    return false
  }
  
  return true
})

const visibleSubsections = computed(() => {
  if (!props.section.subsections) return []
  
  return props.section.subsections.filter(subsection => {
    // Check permissions for subsection visibility
    if (subsection.permissions?.length) {
      return subsection.permissions.some(permission => hasPermission(permission))
    }
    
    if (subsection.requiredRoles?.length) {
      return hasAnyRole(subsection.requiredRoles)
    }
    
    return true
  })
})

// Methods
const handleSectionClick = () => {
  if (props.section.disabled) return
  
  // Handle expandable sections
  if (props.section.expandable) {
    isExpanded.value = !isExpanded.value
    emit('section-expanded', props.section.id, isExpanded.value)
  }
  
  // Always emit navigate event
  emit('navigate', props.section.id)
}

const handleKeyDown = (event: KeyboardEvent) => {
  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    handleSectionClick()
  }
  
  if (event.key === 'ArrowRight' && props.section.expandable && !isExpanded.value) {
    isExpanded.value = true
    emit('section-expanded', props.section.id, true)
  }
  
  if (event.key === 'ArrowLeft' && props.section.expandable && isExpanded.value) {
    isExpanded.value = false
    emit('section-expanded', props.section.id, false)
  }
}

const onBadgeClick = (badgeId: string) => {
  // Handle badge-specific actions
  console.log(`Badge clicked for section ${props.section.id}:`, badgeId)
}

const onBadgeUpdate = (count: number) => {
  emit('badge-update', props.section.id, count)
}

const onSubsectionNavigate = (subsectionId: string) => {
  emit('subsection-navigate', props.section.id, subsectionId)
}

const onRoleAdapted = (config: RoleAdaptationConfig) => {
  console.log(`NavigationSection ${props.section.id} adapted for role:`, config.roleContext.primaryRole.slug)
}

// Watch for active state changes to handle expansion
watch(() => props.isActive, (newActive) => {
  if (newActive && props.section.expandable && props.section.autoExpand) {
    isExpanded.value = true
  }
})

// Watch for section changes to reset expansion state
watch(() => props.section.id, () => {
  isExpanded.value = false
})
</script>

<style scoped>
.navigation-section {
  @apply relative;
}

/* Section Container */
.nav-section-container {
  @apply relative w-full;
}

.nav-section-container.section-disabled {
  @apply opacity-50 pointer-events-none;
}

/* Base Button Styles */
.nav-section-button {
  @apply relative flex items-center w-full text-left transition-all duration-200 ease-in-out;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1;
  @apply disabled:opacity-50 disabled:cursor-not-allowed;
}

/* Sidebar Layout */
.layout-sidebar .nav-btn-sidebar {
  @apply px-4 py-3 text-sm font-medium rounded-lg;
  @apply text-gray-700 hover:text-gray-900 hover:bg-gray-100;
}

.layout-sidebar .nav-btn-sidebar.nav-btn-active {
  @apply bg-blue-50 text-blue-700 border-r-2 border-blue-700;
}

.layout-sidebar .nav-btn-sidebar.nav-btn-priority {
  @apply border-l-2 border-blue-500;
}

/* Tabs Layout */
.layout-tabs .nav-btn-tabs {
  @apply px-6 py-3 text-sm font-medium border-b-2 border-transparent;
  @apply text-gray-600 hover:text-gray-900 hover:border-gray-300;
  @apply whitespace-nowrap;
}

.layout-tabs .nav-btn-tabs.nav-btn-active {
  @apply text-blue-600 border-blue-600;
}

/* Hamburger Layout */
.layout-hamburger .nav-btn-hamburger {
  @apply px-4 py-4 text-base font-medium border-b border-gray-100;
  @apply text-gray-800 hover:bg-gray-50;
}

.layout-hamburger .nav-btn-hamburger.nav-btn-active {
  @apply bg-blue-50 text-blue-700 border-l-4 border-blue-600;
}

/* Section Icon */
.nav-section-icon {
  @apply mr-3 flex-shrink-0 transition-colors duration-200;
}

.nav-section-icon.icon-active {
  @apply text-blue-600;
}

.layout-tabs .nav-section-icon {
  @apply mr-2;
}

.layout-hamburger .nav-section-icon {
  @apply mr-4;
}

/* Section Label */
.nav-section-label {
  @apply flex-1 transition-colors duration-200;
}

.nav-section-label.label-active {
  @apply font-semibold;
}

.layout-tabs .nav-section-label {
  @apply text-sm;
}

/* Badge */
.nav-section-badge {
  @apply ml-2 flex-shrink-0;
}

/* Chevron */
.nav-section-chevron {
  @apply ml-2 w-4 h-4 text-gray-400 transition-transform duration-200;
}

.nav-section-chevron.chevron-expanded {
  @apply transform rotate-180;
}

/* Expandable Content */
.nav-section-content {
  @apply overflow-hidden transition-all duration-300 ease-in-out;
  max-height: 0;
}

.nav-section-content.content-expanded {
  max-height: 1000px;
}

.nav-subsections {
  @apply py-2;
}

.layout-sidebar .nav-subsections {
  @apply pl-8;
}

.layout-hamburger .nav-subsections {
  @apply pl-12 bg-gray-50;
}

/* Loading State */
.nav-section-loading {
  @apply absolute inset-0 flex items-center justify-center bg-white bg-opacity-75;
}

.loading-spinner {
  @apply w-4 h-4 border-2 border-blue-600 border-t-transparent rounded-full animate-spin;
}

/* Responsive Adjustments */
@media (max-width: 768px) {
  .layout-hamburger .nav-btn-hamburger {
    @apply px-6 py-5 text-lg;
  }
  
  .nav-section-icon {
    @apply mr-4;
  }
}

/* High Contrast Mode */
@media (prefers-contrast: high) {
  .nav-section-button {
    @apply border border-gray-800;
  }
  
  .nav-btn-active {
    @apply bg-black text-white;
  }
}

/* Reduced Motion */
@media (prefers-reduced-motion: reduce) {
  .nav-section-button,
  .nav-section-icon,
  .nav-section-label,
  .nav-section-chevron,
  .nav-section-content {
    @apply transition-none;
  }
}

/* Focus Management */
.nav-section-container:focus-within {
  @apply ring-2 ring-blue-500 ring-opacity-50 rounded-lg;
}

/* Print Styles */
@media print {
  .nav-section-badge,
  .nav-section-chevron,
  .nav-section-loading {
    @apply hidden;
  }
}
</style>