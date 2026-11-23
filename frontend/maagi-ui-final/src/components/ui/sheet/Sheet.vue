<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  open?: boolean
  direction?: 'top' | 'right' | 'bottom' | 'left'
  /** Width of the sheet: default (max-w-lg) or half (~50vw) */
  size?: 'default' | 'half'
}

const props = withDefaults(defineProps<Props>(), {
  open: false,
  direction: 'right',
  size: 'default',
})

const emit = defineEmits<{
  'update:open': [value: boolean]
}>()

const widthClasses = computed(() =>
  props.size === 'half' ? 'w-full sm:max-w-[85vw] md:max-w-[60vw] lg:max-w-[50vw]' : 'w-full sm:max-w-lg',
)

const directionClasses = computed(() => {
  const baseClasses = 'fixed z-[60] bg-white shadow-lg transition-all duration-300'

  if (props.direction === 'right') {
    return `${baseClasses} inset-y-0 right-0 h-full border-l ${widthClasses.value} ${
      props.open ? 'translate-x-0' : 'translate-x-full'
    }`
  } else if (props.direction === 'left') {
    return `${baseClasses} inset-y-0 left-0 h-full border-r ${widthClasses.value} ${
      props.open ? 'translate-x-0' : '-translate-x-full'
    }`
  } else if (props.direction === 'top') {
    return `${baseClasses} inset-x-0 top-0 border-b sm:max-w-lg ${
      props.open ? 'translate-y-0' : '-translate-y-full'
    }`
  } else {
    return `${baseClasses} inset-x-0 bottom-0 border-t sm:max-w-lg ${
      props.open ? 'translate-y-0' : 'translate-y-full'
    }`
  }
})
</script>

<template>
  <!-- Overlay -->
  <Transition name="fade">
    <div
      v-if="open"
      class="fixed inset-0 bg-zinc-900/30 backdrop-blur-sm z-[60]"
      @click="emit('update:open', false)"
    ></div>
  </Transition>

  <!-- Drawer -->
  <Transition :name="`slide-${direction}`">
    <div v-if="open" :class="directionClasses">
      <slot />
    </div>
  </Transition>
</template>

<style scoped>
.slide-right-enter-active,
.slide-right-leave-active {
  transition: transform 0.3s ease;
}

.slide-right-enter-from {
  transform: translateX(100%);
}

.slide-right-leave-to {
  transform: translateX(100%);
}

.slide-left-enter-active,
.slide-left-leave-active {
  transition: transform 0.3s ease;
}

.slide-left-enter-from {
  transform: translateX(-100%);
}

.slide-left-leave-to {
  transform: translateX(-100%);
}

.slide-top-enter-active,
.slide-top-leave-active {
  transition: transform 0.3s ease;
}

.slide-top-enter-from {
  transform: translateY(-100%);
}

.slide-top-leave-to {
  transform: translateY(-100%);
}

.slide-bottom-enter-active,
.slide-bottom-leave-active {
  transition: transform 0.3s ease;
}

.slide-bottom-enter-from {
  transform: translateY(100%);
}

.slide-bottom-leave-to {
  transform: translateY(100%);
}
</style>
