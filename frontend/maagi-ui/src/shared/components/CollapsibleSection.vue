<template>
  <div class="space-y-1">
    <!-- Section Header -->
    <button
      @click="handleToggle"
      :title="sidebarCollapsed ? title : undefined"
      :class="[
        'w-full group flex items-center py-2 text-sm font-medium rounded-md text-gray-600 hover:bg-gray-50 hover:text-gray-900 transition-colors',
        sidebarCollapsed ? 'justify-center px-2' : 'px-2'
      ]"
    >
      <span v-if="icon" :class="sidebarCollapsed ? 'text-base' : 'mr-3 text-base'">{{ icon }}</span>
      <slot v-else name="icon" />
      <span v-show="!sidebarCollapsed" class="flex-1 text-left">{{ title }}</span>
      <ChevronRightIcon
        v-show="!sidebarCollapsed"
        :class="[
          'h-4 w-4 transition-transform text-gray-400',
          expanded ? 'transform rotate-90' : ''
        ]"
      />
    </button>

    <!-- Collapsible Content. When the sidebar is collapsed to an icon rail we
         always show the children (as icons) and drop the indent. -->
    <Transition
      enter-active-class="transition-all duration-200 ease-out"
      enter-from-class="opacity-0 max-h-0"
      enter-to-class="opacity-100 max-h-screen"
      leave-active-class="transition-all duration-200 ease-in"
      leave-from-class="opacity-100 max-h-screen"
      leave-to-class="opacity-0 max-h-0"
    >
      <div v-show="expanded && !sidebarCollapsed" class="overflow-hidden">
        <div class="ml-6 space-y-1">
          <slot />
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, inject, type Ref } from 'vue'
import { ChevronRightIcon } from '@heroicons/vue/24/outline'

// Provided by the sidebar shell; true when collapsed to an icon-only rail.
const sidebarCollapsed = inject<Ref<boolean>>('sidebarCollapsed', ref(false))
// Expands the sidebar back to full width (called when a section icon is clicked
// in the collapsed rail, so the user can reach its sub-items).
const expandSidebar = inject<() => void>('expandSidebar', () => {})

const props = withDefaults(defineProps<{
  title: string
  isExpanded?: boolean
  defaultOpen?: boolean
  icon?: string
}>(), {
  isExpanded: undefined,
  defaultOpen: false,
  icon: undefined,
})

const emit = defineEmits<{
  toggle: []
}>()

// Internal state for self-managed mode
const internalExpanded = ref(props.defaultOpen)

// If isExpanded is provided, use controlled mode; otherwise self-managed
const expanded = ref(props.isExpanded !== undefined ? props.isExpanded : internalExpanded.value)

watch(() => props.isExpanded, (val) => {
  if (val !== undefined) {
    expanded.value = val
  }
})

function handleToggle() {
  // In the collapsed icon rail, clicking a section expands the sidebar and
  // opens that section rather than toggling in place.
  if (sidebarCollapsed.value) {
    expandSidebar()
    expanded.value = true
    return
  }
  if (props.isExpanded !== undefined) {
    // Controlled mode - emit event for parent to handle
    emit('toggle')
  } else {
    // Self-managed mode
    expanded.value = !expanded.value
  }
}
</script>

<style scoped>
.max-h-0 {
  max-height: 0;
}

.max-h-screen {
  max-height: 100vh;
}
</style>
