<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { MoreVertical } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import type { Component } from 'vue'

export interface ActionItem {
  id: string
  label: string
  /** Vue component or Iconify string (e.g. 'mdi:eye') */
  icon?: Component | string
  onClick: () => void
  variant?: 'default' | 'destructive'
  disabled?: boolean
}

interface Props {
  actions: ActionItem[]
  align?: 'left' | 'right'
}

const props = withDefaults(defineProps<Props>(), {
  align: 'right',
})

const isOpen = ref(false)
const menuRef = ref<HTMLElement>()
const buttonRef = ref<HTMLElement>()
const menuPosition = ref({ top: 0, left: 0, right: 0 })

const filteredActions = computed(() => props.actions.filter((action) => !action.disabled))

const updateMenuPosition = () => {
  if (buttonRef.value) {
    const rect = buttonRef.value.getBoundingClientRect()
    const scrollY = window.scrollY || window.pageYOffset
    const scrollX = window.scrollX || window.pageXOffset

    if (props.align === 'right') {
      menuPosition.value = {
        top: rect.bottom + scrollY + 4,
        right: window.innerWidth - rect.right - scrollX,
        left: 0,
      }
    } else {
      menuPosition.value = {
        top: rect.bottom + scrollY + 4,
        left: rect.left + scrollX,
        right: 0,
      }
    }
  }
}

const toggleMenu = async () => {
  isOpen.value = !isOpen.value
  if (isOpen.value) {
    await nextTick()
    updateMenuPosition()
  }
}

const closeMenu = () => {
  isOpen.value = false
}

const handleActionClick = (action: ActionItem) => {
  if (action.disabled) return
  action.onClick()
  closeMenu()
}

// Close menu when clicking outside
const handleClickOutside = (event: MouseEvent) => {
  if (
    menuRef.value &&
    buttonRef.value &&
    !menuRef.value.contains(event.target as Node) &&
    !buttonRef.value.contains(event.target as Node)
  ) {
    closeMenu()
  }
}

// Update position on scroll and resize
const handleScroll = () => {
  if (isOpen.value) {
    updateMenuPosition()
  }
}

const handleResize = () => {
  if (isOpen.value) {
    updateMenuPosition()
  }
}

watch(isOpen, (open) => {
  if (open) {
    updateMenuPosition()
    window.addEventListener('scroll', handleScroll, true)
    window.addEventListener('resize', handleResize)
  } else {
    window.removeEventListener('scroll', handleScroll, true)
    window.removeEventListener('resize', handleResize)
  }
})

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
  window.removeEventListener('scroll', handleScroll, true)
  window.removeEventListener('resize', handleResize)
})
</script>

<template>
  <div class="relative inline-block">
    <!-- Three Dots Button -->
    <button
      ref="buttonRef"
      @click.stop="toggleMenu"
      class="p-1.5 text-muted-foreground hover:text-foreground hover:bg-accent rounded-md transition-all duration-200 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:ring-offset-1"
      :aria-label="'Actions menu'"
      :aria-expanded="isOpen"
    >
      <MoreVertical class="h-4 w-4" />
    </button>

    <!-- Dropdown Menu - Teleported outside container -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition-all duration-200 ease-out"
        enter-from-class="opacity-0 scale-95 translate-y-[-8px]"
        enter-to-class="opacity-100 scale-100 translate-y-0"
        leave-active-class="transition-all duration-150 ease-in"
        leave-from-class="opacity-100 scale-100 translate-y-0"
        leave-to-class="opacity-0 scale-95 translate-y-[-8px]"
      >
        <div
          v-if="isOpen && filteredActions.length > 0"
          ref="menuRef"
          :class="[
            'fixed z-[9999] min-w-[180px] rounded-lg border border-border bg-card shadow-lg py-1',
          ]"
          :style="{
            top: `${menuPosition.top}px`,
            ...(align === 'right' ? { right: `${menuPosition.right}px` } : { left: `${menuPosition.left}px` }),
          }"
          @click.stop
        >
          <button
            v-for="action in filteredActions"
            :key="action.id"
            @click="handleActionClick(action)"
            :disabled="action.disabled"
            :class="[
              'w-full flex items-center gap-2.5 px-3 py-2 text-sm font-medium transition-colors duration-150',
              'hover:bg-accent focus:bg-accent focus:outline-none',
              action.variant === 'destructive'
                ? 'text-destructive hover:text-destructive'
                : 'text-foreground',
              action.disabled ? 'opacity-50 cursor-not-allowed' : 'cursor-pointer',
            ]"
          >
            <component
              v-if="action.icon && typeof action.icon !== 'string'"
              :is="action.icon"
              class="h-4 w-4 shrink-0"
            />
            <Icon
              v-else-if="action.icon && typeof action.icon === 'string'"
              :icon="action.icon"
              :size="16"
              class="shrink-0"
            />
            <span class="flex-1 text-left">{{ action.label }}</span>
          </button>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<style scoped>
/* Additional animation styles */
</style>

