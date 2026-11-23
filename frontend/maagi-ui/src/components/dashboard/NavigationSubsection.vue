<!--
  NavigationSubsection Component
  
  Sub-navigation item component for expandable navigation sections.
  Supports role-based permissions and adaptive styling.
-->
<template>
  <SmartRoleWrapper
    component="div"
    :adaptive-classes="true"
    performance-mode="optimized"
    :requires-permissions="subsection.permissions"
    :requires-roles="subsection.requiredRoles"
    class="navigation-subsection"
  >
    <button
      type="button"
      class="nav-subsection-button"
      :class="{
        'subsection-active': isActive,
        'subsection-disabled': subsection.disabled,
        [`layout-${layoutMode}`]: true
      }"
      :disabled="subsection.disabled"
      :aria-label="$t(subsection.ariaLabelKey || subsection.labelKey)"
      :aria-current="isActive ? 'page' : undefined"
      @click="handleSubsectionClick"
    >
      <!-- Subsection Icon -->
      <div 
        class="nav-subsection-icon"
        :class="{ 'icon-active': isActive }"
      >
        <Icon 
          :name="subsection.icon || 'circle'" 
          class="w-3 h-3"
          :aria-hidden="true"
        />
      </div>
      
      <!-- Subsection Label -->
      <span 
        class="nav-subsection-label"
        :class="{ 'label-active': isActive }"
      >
        {{ $t(subsection.labelKey) }}
      </span>
      
      <!-- Badge (if present) -->
      <SmartBadge
        v-if="subsection.badge"
        :config="subsection.badge"
        size="sm"
        class="nav-subsection-badge"
      />
    </button>
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import SmartRoleWrapper from '@/components/SmartRoleWrapper.vue'
import SmartBadge from './SmartBadge.vue'
import Icon from '@/components/BaseIcon.vue'
import type { NavigationSubsection as NavigationSubsectionType } from '@/types/smartRoleWrapper'

// Props
interface NavigationSubsectionProps {
  subsection: NavigationSubsectionType
  parentSection: string
  layoutMode: 'sidebar' | 'tabs' | 'hamburger'
  isActive: boolean
}

const props = defineProps<NavigationSubsectionProps>()

// Emits
interface NavigationSubsectionEmits {
  'navigate': [subsectionId: string]
}

const emit = defineEmits<NavigationSubsectionEmits>()

// Composables
const { t } = useRoleAwareI18n()

// Methods
const handleSubsectionClick = () => {
  if (props.subsection.disabled) return
  emit('navigate', props.subsection.id)
}
</script>

<style scoped>
.navigation-subsection {
  @apply w-full;
}

/* Base Subsection Button */
.nav-subsection-button {
  @apply relative flex items-center w-full text-left transition-all duration-200 ease-in-out;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1 focus:ring-inset;
  @apply disabled:opacity-50 disabled:cursor-not-allowed;
}

/* Sidebar Layout */
.nav-subsection-button.layout-sidebar {
  @apply px-4 py-2 text-sm rounded-md;
  @apply text-gray-600 hover:text-gray-900 hover:bg-gray-50;
}

.nav-subsection-button.layout-sidebar.subsection-active {
  @apply bg-blue-100 text-blue-800;
}

/* Hamburger Layout */
.nav-subsection-button.layout-hamburger {
  @apply px-6 py-3 text-sm;
  @apply text-gray-700 hover:text-gray-900 hover:bg-gray-100;
}

.nav-subsection-button.layout-hamburger.subsection-active {
  @apply bg-blue-50 text-blue-700;
}

/* Subsection Icon */
.nav-subsection-icon {
  @apply mr-3 flex-shrink-0 transition-colors duration-200;
  @apply text-gray-400;
}

.nav-subsection-icon.icon-active {
  @apply text-blue-500;
}

/* Subsection Label */
.nav-subsection-label {
  @apply flex-1 transition-colors duration-200;
}

.nav-subsection-label.label-active {
  @apply font-medium;
}

/* Badge */
.nav-subsection-badge {
  @apply ml-2 flex-shrink-0;
}

/* Disabled State */
.nav-subsection-button.subsection-disabled {
  @apply opacity-50 cursor-not-allowed;
}

.nav-subsection-button.subsection-disabled:hover {
  @apply bg-transparent text-current;
}

/* High Contrast Mode */
@media (prefers-contrast: high) {
  .nav-subsection-button {
    @apply border border-gray-600;
  }
  
  .subsection-active {
    @apply bg-black text-white border-white;
  }
}

/* Reduced Motion */
@media (prefers-reduced-motion: reduce) {
  .nav-subsection-button,
  .nav-subsection-icon,
  .nav-subsection-label {
    @apply transition-none;
  }
}
</style>