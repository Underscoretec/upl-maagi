<template>
  <div
    class="navigation-section"
    :class="sectionClasses"
    :data-testid="`navigation-section-${section.id}`"
  >
    <!-- Main Section Header -->
    <router-link
      v-if="section.route"
      :to="section.route"
      class="section-link"
      :class="linkClasses"
      @click="handleSectionClick"
      :aria-label="sectionAriaLabel"
    >
      <!-- Icon and Title Container -->
      <div class="section-main">
        <component
          :is="sectionIcon"
          class="section-icon"
          :class="iconClasses"
        />

        <span class="section-title">
          {{ $t(section.titleKey) }}
        </span>

        <!-- Badges Container -->
        <div class="badges-container">
          <NavigationBadge
            v-if="primaryBadge"
            :count="primaryBadge.count"
            :type="primaryBadge.type"
            :section="section.id"
            :threshold="primaryBadge.threshold"
            class="primary-badge"
          />

          <NavigationBadge
            v-if="section.badgeType && section.badgeType !== 'count'"
            :type="section.badgeType"
            :section="section.id"
            class="status-badge"
          />
        </div>
      </div>

      <!-- Quick Actions -->
      <QuickActionsDropdown
        v-if="hasQuickActions"
        :section="section.id"
        :actions="quickActions"
        @action-executed="handleQuickAction"
        class="quick-actions"
      />
    </router-link>

    <!-- Non-Clickable Section (for expandable sections) -->
    <div
      v-else
      class="section-header"
      :class="headerClasses"
      @click="handleSectionToggle"
      @keydown.enter="handleSectionToggle"
      @keydown.space.prevent="handleSectionToggle"
      tabindex="0"
      role="button"
      :aria-expanded="isExpanded"
      :aria-label="sectionAriaLabel"
    >
      <div class="section-main">
        <component
          :is="sectionIcon"
          class="section-icon"
          :class="iconClasses"
        />

        <span class="section-title">
          {{ $t(section.titleKey) }}
        </span>

        <div class="badges-container">
          <NavigationBadge
            v-if="primaryBadge"
            :count="primaryBadge.count"
            :type="primaryBadge.type"
            :section="section.id"
            :threshold="primaryBadge.threshold"
            class="primary-badge"
          />

          <NavigationBadge
            v-if="section.badgeType && section.badgeType !== 'count'"
            :type="section.badgeType"
            :section="section.id"
            class="status-badge"
          />
        </div>
      </div>

      <!-- Expansion Indicator -->
      <ChevronDownIcon
        v-if="hasSubsections"
        class="expansion-icon"
        :class="{ 'rotate-180': isExpanded }"
      />

      <!-- Quick Actions -->
      <QuickActionsDropdown
        v-if="hasQuickActions"
        :section="section.id"
        :actions="quickActions"
        @action-executed="handleQuickAction"
        class="quick-actions"
      />
    </div>

    <!-- Subsections -->
    <Transition
      enter-active-class="transition-all duration-300 ease-out"
      enter-from-class="opacity-0 max-h-0"
      enter-to-class="opacity-100 max-h-screen"
      leave-active-class="transition-all duration-200 ease-in"
      leave-from-class="opacity-100 max-h-screen"
      leave-to-class="opacity-0 max-h-0"
    >
      <div
        v-if="isExpanded && hasSubsections"
        class="subsections"
        role="group"
        :aria-label="$t('navigation.subsections', { section: $t(section.titleKey) })"
      >
        <router-link
          v-for="subsection in visibleSubsections"
          :key="subsection.id"
          :to="subsection.route"
          class="subsection-link"
          :class="subsectionClasses(subsection)"
          :data-testid="`subsection-${subsection.id}`"
        >
          <span class="subsection-title">
            {{ $t(subsection.titleKey) }}
          </span>

          <div class="subsection-badges">
            <NavigationBadge
              v-for="badgeId in subsection.badges"
              :key="badgeId"
              :count="getBadgeCount(badgeId)"
              type="count"
              :section="subsection.id"
              :threshold="0"
              class="subsection-badge"
            />
          </div>
        </router-link>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, useRoute } from 'vue-router'
import { ChevronDownIcon } from '@heroicons/vue/24/outline'
import NavigationBadge from './NavigationBadge.vue'
import QuickActionsDropdown from './QuickActionsDropdown.vue'
import { useBadgeCountStore } from '@/stores/badgeCountStore'
import { useNavigationStore } from '@/stores/navigationStore'
import { getQuickActionsForSection } from '@/config/quickActionsConfig'
import type { NavigationSection as NavigationSectionType } from '@/stores/navigationStore'

interface Props {
  section: NavigationSectionType
  badges?: Array<{ count: number; type: string; threshold?: number }>
  animate?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  badges: () => [],
  animate: true
})

const emit = defineEmits<{
  sectionClick: [section: NavigationSectionType]
  sectionToggle: [section: NavigationSectionType]
  quickAction: [action: any, section: NavigationSectionType]
  badgeUpdate: [section: NavigationSectionType, count: number]
}>()

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const badgeStore = useBadgeCountStore()
const navigationStore = useNavigationStore()

// Get icon component dynamically (this would need proper icon mapping)
const sectionIcon = computed(() => {
  // This is a simplified approach - in practice you'd have a proper icon mapping
  const iconMap: Record<string, string> = {
    'property-owners': 'UsersIcon',
    'properties': 'BuildingOfficeIcon',
    'renter-management': 'UserGroupIcon',
    'sales-management': 'ChartBarIcon',
    'operations': 'CogIcon'
  }
  return iconMap[props.section.id] || 'HomeIcon'
})

// Computed properties
const isActive = computed(() => {
  return props.section.isActive || route.name === props.section.route?.name
})

const isExpanded = computed(() => {
  return navigationStore.isExpanded(props.section.id)
})

const hasSubsections = computed(() => {
  return props.section.subsections && props.section.subsections.length > 0
})

const visibleSubsections = computed(() => {
  return props.section.subsections?.filter(subsection =>
    !subsection.requiresPermission // Add permission check here
  ) || []
})

const hasQuickActions = computed(() => {
  return quickActions.value.length > 0
})

const quickActions = computed(() => {
  return getQuickActionsForSection(props.section.id)
})

const primaryBadge = computed(() => {
  const sectionCounts = badgeStore.getCountForSection(props.section.id)

  if (sectionCounts.total > 0) {
    return {
      count: sectionCounts.total,
      type: 'count' as const,
      threshold: 0
    }
  }

  return null
})

const sectionAriaLabel = computed(() => {
  const baseLabel = t(props.section.titleKey)
  const badgeInfo = primaryBadge.value
    ? t('navigation.badges.pending', { count: primaryBadge.value.count })
    : ''

  return `${baseLabel} ${badgeInfo}`.trim()
})

// Style classes
const sectionClasses = computed(() => [
  'transition-all duration-200',
  {
    'is-active': isActive.value,
    'is-expanded': isExpanded.value,
    'has-subsections': hasSubsections.value,
    'animate-section': props.animate
  }
])

const linkClasses = computed(() => [
  'flex items-center justify-between',
  'px-3 py-2 rounded-lg',
  'text-sm font-medium',
  'transition-colors duration-200',
  'hover:bg-gray-100 dark:hover:bg-gray-800',
  'focus:bg-gray-100 dark:focus:bg-gray-800',
  'focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2',
  {
    'bg-blue-50 text-blue-700 dark:bg-blue-900 dark:text-blue-100': isActive.value,
    'text-gray-700 dark:text-gray-200': !isActive.value
  }
])

const headerClasses = computed(() => [
  'flex items-center justify-between',
  'px-3 py-2 rounded-lg cursor-pointer',
  'text-sm font-medium',
  'transition-colors duration-200',
  'hover:bg-gray-100 dark:hover:bg-gray-800',
  'focus:bg-gray-100 dark:focus:bg-gray-800',
  'focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2',
  {
    'bg-blue-50 text-blue-700 dark:bg-blue-900 dark:text-blue-100': isExpanded.value,
    'text-gray-700 dark:text-gray-200': !isExpanded.value
  }
])

const iconClasses = computed(() => [
  'h-5 w-5 mr-3 flex-shrink-0',
  'transition-colors duration-200',
  {
    'text-blue-600 dark:text-blue-400': isActive.value || isExpanded.value,
    'text-gray-400 dark:text-gray-500': !isActive.value && !isExpanded.value
  }
])

const subsectionClasses = (subsection: any) => [
  'flex items-center justify-between',
  'ml-8 px-3 py-1.5 rounded-md',
  'text-xs font-medium',
  'transition-colors duration-200',
  'hover:bg-gray-50 dark:hover:bg-gray-700',
  'focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2',
  {
    'bg-blue-50 text-blue-600 dark:bg-blue-900 dark:text-blue-300': subsection.isActive,
    'text-gray-600 dark:text-gray-300': !subsection.isActive
  }
]

// Methods
const handleSectionClick = () => {
  navigationStore.setActiveSection(props.section.id)
  emit('sectionClick', props.section)
}

const handleSectionToggle = () => {
  navigationStore.toggleSectionExpansion(props.section.id)
  emit('sectionToggle', props.section)
}

const handleQuickAction = (action: any) => {
  emit('quickAction', action, props.section)
}

const getBadgeCount = (badgeId: string) => {
  // Map badge IDs to actual counts from the store
  const badgeMap: Record<string, keyof typeof badgeStore.counts> = {
    'new-clients': 'newClients',
    'pending-applications': 'pendingApplications',
    'hot-leads': 'hotLeads',
    'staff-alerts': 'staffAlerts'
  }

  const countKey = badgeMap[badgeId]
  return countKey ? badgeStore.counts[countKey] : 0
}
</script>

<style scoped>
.navigation-section {
  @apply mb-1;
}

.section-main {
  @apply flex items-center flex-1 min-w-0;
}

.section-title {
  @apply truncate flex-1;
}

.badges-container {
  @apply flex items-center gap-1 ml-2;
}

.quick-actions {
  @apply ml-2 flex-shrink-0;
}

.expansion-icon {
  @apply h-4 w-4 text-gray-400 transition-transform duration-200;
}

.subsections {
  @apply overflow-hidden;
}

.subsection-badges {
  @apply flex items-center gap-1;
}

.animate-section {
  animation: fadeInSlide 0.3s ease-out;
}

@keyframes fadeInSlide {
  from {
    opacity: 0;
    transform: translateX(-10px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}
</style>