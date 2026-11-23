<template>
  <div class="navigation-section mb-4">
    <!-- Section Header -->
    <button
      @click="toggleExpansion"
      class="w-full flex items-center justify-between p-3 text-left rounded-lg hover:bg-gray-50 transition-colors group focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
      :class="[
        expanded ? 'bg-gray-50' : '',
        urgentSection ? 'ring-2 ring-red-200 bg-red-50' : '',
        prioritySection ? 'ring-1 ring-blue-200 bg-blue-50' : ''
      ]"
      :aria-expanded="expanded"
      :aria-controls="`section-${sectionId}`"
      :aria-labelledby="`section-header-${sectionId}`"
      role="button"
      tabindex="0"
      @keydown.enter="toggleExpansion"
      @keydown.space.prevent="toggleExpansion"
    >
      <div class="flex items-center flex-1">
        <!-- Icon with dynamic coloring -->
        <component 
          :is="icon" 
          class="h-5 w-5 mr-3 flex-shrink-0"
          :class="iconColor"
        />
        
        <!-- Title -->
        <span 
          :id="`section-header-${sectionId}`"
          class="text-sm font-medium text-gray-900"
        >
          {{ title }}
        </span>
        
        <!-- Badge -->
        <SmartBadge 
          v-if="badge"
          :content="badge"
          :color="badgeColor"
          :priority="badgePriority"
          class="ml-2"
        />
      </div>
      
      <!-- Expansion Indicator -->
      <ChevronDownIcon 
        class="h-4 w-4 text-gray-400 transition-transform duration-200"
        :class="{ 'rotate-180': expanded }"
        :aria-hidden="true"
      />
    </button>
    
    <!-- Section Content -->
    <Transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="transform scale-95 opacity-0"
      enter-to-class="transform scale-100 opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="transform scale-100 opacity-100"
      leave-to-class="transform scale-95 opacity-0"
    >
      <div
        v-if="expanded"
        :id="`section-${sectionId}`"
        class="ml-8 mt-2 space-y-1"
        role="region"
        :aria-labelledby="`section-header-${sectionId}`"
        aria-live="polite"
      >
        <slot />
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { ChevronDownIcon } from '@heroicons/vue/24/outline'
import SmartBadge from './SmartBadge.vue'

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

// Local state
const expanded = ref(props.defaultExpanded)

// Computed properties
const urgentSection = computed(() => props.badgePriority === 'urgent')
const prioritySection = computed(() => props.badgePriority === 'high')

// Methods
const toggleExpansion = () => {
  if (props.forceCollapsed) return
  
  expanded.value = !expanded.value
  emit('toggle', expanded.value)
  
  if (expanded.value) {
    emit('expanded')
  } else {
    emit('collapsed')
  }
}

const setExpanded = (value: boolean) => {
  if (props.forceCollapsed && value) return
  
  expanded.value = value
  emit('toggle', expanded.value)
}

// Watch for auto-expansion
watch(() => props.autoExpand, (newValue) => {
  if (newValue && !props.forceCollapsed) {
    setExpanded(true)
  }
})

// Watch for force collapsed
watch(() => props.forceCollapsed, (newValue) => {
  if (newValue) {
    setExpanded(false)
  }
})

// Auto-expand on mount if specified
onMounted(() => {
  if (props.autoExpand && !props.forceCollapsed) {
    setExpanded(true)
  }
})

// Expose methods for parent components
defineExpose({
  setExpanded,
  toggleExpansion,
  isExpanded: computed(() => expanded.value)
})
</script>

<style scoped>
.navigation-section {
  /* Custom styles for the navigation section */
}

/* Urgent section styling */
.ring-2.ring-red-200 {
  animation: pulse-red 2s infinite;
}

@keyframes pulse-red {
  0%, 100% {
    box-shadow: 0 0 0 2px rgba(239, 68, 68, 0.2);
  }
  50% {
    box-shadow: 0 0 0 4px rgba(239, 68, 68, 0.1);
  }
}

/* Priority section styling */
.ring-1.ring-blue-200 {
  border-left: 4px solid #3b82f6;
}
</style>