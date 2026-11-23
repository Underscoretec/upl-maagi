<template>
  <Suspense>
    <template #default>
      <NavigationSection
        :title="title"
        :icon="icon"
        :icon-color="iconColor"
        :section-id="sectionId"
        :badge="badge"
        :badge-color="badgeColor"
        :badge-priority="badgePriority"
        :auto-expand="autoExpand"
        :default-expanded="defaultExpanded"
        :force-collapsed="forceCollapsed"
        @toggle="$emit('toggle', $event)"
        @expanded="$emit('expanded')"
        @collapsed="$emit('collapsed')"
      >
        <slot />
      </NavigationSection>
    </template>
    
    <template #fallback>
      <div class="navigation-section-skeleton mb-4">
        <!-- Section Header Skeleton -->
        <div 
          class="w-full flex items-center justify-between p-3 text-left rounded-lg bg-gray-50 animate-pulse"
          role="status"
          :aria-label="$t('common.accessibility.loading')"
        >
          <div class="flex items-center flex-1">
            <!-- Icon Skeleton -->
            <div class="h-5 w-5 mr-3 bg-gray-300 rounded flex-shrink-0"></div>
            
            <!-- Title Skeleton -->
            <div class="h-4 bg-gray-300 rounded w-24"></div>
            
            <!-- Badge Skeleton -->
            <div 
              v-if="badge"
              class="h-4 w-4 bg-gray-300 rounded-full ml-2"
            ></div>
          </div>
          
          <!-- Chevron Skeleton -->
          <div class="h-4 w-4 bg-gray-300 rounded"></div>
        </div>
      </div>
    </template>
  </Suspense>
</template>

<script setup lang="ts">
import { defineAsyncComponent } from 'vue'
import { useI18n } from 'vue-i18n'

// Lazy load the NavigationSection component
const NavigationSection = defineAsyncComponent(() => 
  import('./NavigationSection.vue')
)

interface Props {
  title: string
  icon: any
  iconColor?: string
  sectionId: string
  badge?: string | number | null
  badgeColor?: 'red' | 'yellow' | 'blue' | 'green' | 'purple' | 'orange'
  badgePriority?: 'urgent' | 'high' | 'medium' | 'low'
  autoExpand?: boolean
  defaultExpanded?: boolean
  forceCollapsed?: boolean
}

interface Emits {
  (event: 'toggle', expanded: boolean): void
  (event: 'expanded'): void
  (event: 'collapsed'): void
}

const props = withDefaults(defineProps<Props>(), {
  iconColor: 'text-gray-600',
  badgeColor: 'blue',
  badgePriority: 'medium',
  autoExpand: false,
  defaultExpanded: false,
  forceCollapsed: false
})

const emit = defineEmits<Emits>()
const { t } = useI18n()
</script>

<style scoped>
.navigation-section-skeleton {
  /* Ensure skeleton matches component dimensions */
}

/* Skeleton animation */
@keyframes skeleton-pulse {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: 0.5;
  }
}

.animate-pulse {
  animation: skeleton-pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
}
</style>