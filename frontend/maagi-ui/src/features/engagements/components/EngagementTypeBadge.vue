<template>
  <span
    :class="[
      'inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium',
      typeClasses
    ]"
  >
    <component
      v-if="showIcon"
      :is="typeIcon"
      class="h-3.5 w-3.5"
    />
    {{ typeLabel }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  HomeIcon,
  CurrencyDollarIcon,
  DocumentTextIcon
} from '@heroicons/vue/24/outline'
import type { EngagementType } from '@/types/engagement'

const props = withDefaults(defineProps<{
  type: EngagementType
  showIcon?: boolean
}>(), {
  showIcon: true
})

const { t } = useI18n()

const typeConfig: Record<EngagementType, {
  classes: string
  icon: typeof HomeIcon
}> = {
  rental: {
    classes: 'bg-blue-100 text-blue-800',
    icon: HomeIcon
  },
  sales: {
    classes: 'bg-purple-100 text-purple-800',
    icon: CurrencyDollarIcon
  },
  tax: {
    classes: 'bg-amber-100 text-amber-800',
    icon: DocumentTextIcon
  }
}

const typeClasses = computed(() => {
  const config = typeConfig[props.type]
  return config?.classes || 'bg-gray-100 text-gray-700'
})

const typeIcon = computed(() => {
  const config = typeConfig[props.type]
  return config?.icon || DocumentTextIcon
})

const typeLabel = computed(() => {
  return t(`engagements.types.${props.type}`)
})
</script>
