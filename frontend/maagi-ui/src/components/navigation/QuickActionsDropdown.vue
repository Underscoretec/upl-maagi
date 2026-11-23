<template>
  <div class="relative" ref="dropdownRef">
    <button
      @click="toggleDropdown"
      @keydown.escape="closeDropdown"
      @keydown.enter="toggleDropdown"
      @keydown.space.prevent="toggleDropdown"
      :aria-label="$t('navigation.quickActionsMenu.toggle')"
      :aria-expanded="isOpen"
      :aria-haspopup="true"
      class="quick-actions-trigger"
      :data-testid="`quick-actions-trigger-${section}`"
    >
      <EllipsisHorizontalIcon class="h-5 w-5" />
    </button>

    <Transition
      enter-active-class="transition ease-out duration-200"
      enter-from-class="transform opacity-0 scale-95"
      enter-to-class="transform opacity-100 scale-100"
      leave-active-class="transition ease-in duration-150"
      leave-from-class="transform opacity-100 scale-100"
      leave-to-class="transform opacity-0 scale-95"
    >
      <div
        v-if="isOpen"
        class="quick-actions-menu"
        role="menu"
        :aria-labelledby="`quick-actions-trigger-${section}`"
        :data-testid="`quick-actions-menu-${section}`"
      >
        <button
          v-for="(action, index) in contextualActions"
          :key="action.id"
          @click="executeAction(action)"
          @keydown.enter="executeAction(action)"
          @keydown.space.prevent="executeAction(action)"
          @keydown.arrow-down="focusNextAction(index)"
          @keydown.arrow-up="focusPreviousAction(index)"
          @keydown.escape="closeDropdown"
          class="quick-action-item"
          role="menuitem"
          :data-testid="`quick-action-${action.id}`"
          ref="actionRefs"
        >
          <component :is="action.icon" class="h-4 w-4" />
          <span>{{ $t(action.labelKey) }}</span>
          <kbd v-if="action.shortcut" class="action-shortcut">{{ action.shortcut }}</kbd>
        </button>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { useUserContext } from '@/composables/useUserContext'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { EllipsisHorizontalIcon } from '@heroicons/vue/24/outline'
import { quickActionsMap } from '@/config/quickActionsConfig'

interface QuickAction {
  id: string
  icon: string
  labelKey: string
  action: string
  requiresPermission?: string
  shortcut?: string
  href?: string
}

interface Props {
  section: string
  actions?: QuickAction[]
}

const props = defineProps<Props>()

const emit = defineEmits<{
  actionExecuted: [action: QuickAction]
}>()

const { t } = useI18n()
const { hasPermission } = useRolePermissions()

const isOpen = ref(false)
const dropdownRef = ref<HTMLElement>()
const actionRefs = ref<HTMLElement[]>([])

const contextualActions = computed(() => {
  const actions = props.actions || quickActionsMap[props.section] || []
  return actions.filter(action =>
    !action.requiresPermission || hasPermission(action.requiresPermission)
  )
})

const toggleDropdown = () => {
  isOpen.value = !isOpen.value
  if (isOpen.value) {
    nextTick(() => {
      focusFirstAction()
    })
  }
}

const closeDropdown = () => {
  isOpen.value = false
}

const executeAction = (action: QuickAction) => {
  emit('actionExecuted', action)

  if (action.href) {
    window.location.href = action.href
  }

  closeDropdown()
}

const focusFirstAction = () => {
  if (actionRefs.value && actionRefs.value[0]) {
    actionRefs.value[0].focus()
  }
}

const focusNextAction = (currentIndex: number) => {
  const nextIndex = (currentIndex + 1) % contextualActions.value.length
  if (actionRefs.value && actionRefs.value[nextIndex]) {
    actionRefs.value[nextIndex].focus()
  }
}

const focusPreviousAction = (currentIndex: number) => {
  const prevIndex = currentIndex === 0
    ? contextualActions.value.length - 1
    : currentIndex - 1
  if (actionRefs.value && actionRefs.value[prevIndex]) {
    actionRefs.value[prevIndex].focus()
  }
}

const handleClickOutside = (event: Event) => {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    closeDropdown()
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.quick-actions-trigger {
  @apply inline-flex items-center justify-center;
  @apply w-8 h-8 p-1;
  @apply text-gray-500 hover:text-gray-700;
  @apply dark:text-gray-400 dark:hover:text-gray-200;
  @apply rounded-md hover:bg-gray-100 dark:hover:bg-gray-800;
  @apply transition-colors duration-200;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2;
}

.quick-actions-menu {
  @apply absolute right-0 top-full mt-2 z-50;
  @apply min-w-[12rem] py-1;
  @apply bg-white dark:bg-gray-800;
  @apply border border-gray-200 dark:border-gray-700;
  @apply rounded-md shadow-lg;
  @apply ring-1 ring-black ring-opacity-5;
  @apply focus:outline-none;
}

.quick-action-item {
  @apply flex items-center w-full px-3 py-2;
  @apply text-sm text-gray-700 dark:text-gray-200;
  @apply hover:bg-gray-100 dark:hover:bg-gray-700;
  @apply focus:bg-gray-100 dark:focus:bg-gray-700;
  @apply focus:outline-none focus:ring-0;
  @apply transition-colors duration-150;
  @apply gap-3;
}

.action-shortcut {
  @apply ml-auto px-1.5 py-0.5;
  @apply text-xs text-gray-400 dark:text-gray-500;
  @apply bg-gray-100 dark:bg-gray-700;
  @apply rounded border border-gray-300 dark:border-gray-600;
  @apply font-mono;
}
</style>