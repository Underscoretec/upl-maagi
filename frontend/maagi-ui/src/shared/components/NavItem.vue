<template>
  <router-link
    :to="to"
    class="group flex items-center px-2 py-2 text-sm font-medium rounded-md ml-2"
    :class="[currentRouteName === routeName ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
  >
    <component 
      v-if="iconComponent" 
      :is="iconComponent" 
      class="mr-3 h-4 w-4 flex-shrink-0" 
    />
    <span v-else-if="emoji" class="mr-3 text-sm">{{ emoji }}</span>
    {{ label }}
    <span v-if="badge" :class="badgeClasses">{{ badge }}</span>
  </router-link>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import type { RouteLocationRaw } from 'vue-router'
import {
  UsersIcon,
  ShieldCheckIcon,
  ChartBarIcon,
  ClipboardDocumentListIcon,
  HeartIcon,
  CpuChipIcon,
  HomeIcon,
  BuildingOfficeIcon,
  CurrencyDollarIcon,
  DocumentTextIcon,
  UserPlusIcon,
  ChatBubbleLeftIcon,
  BellIcon,
  ListBulletIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  DocumentIcon,
  ScaleIcon,
  DocumentChartBarIcon,
  CalculatorIcon,
  BanknotesIcon,
  Cog6ToothIcon,
  RectangleStackIcon,
  DocumentDuplicateIcon,
  BoltIcon,
  AdjustmentsHorizontalIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'

const props = defineProps<{
  to: RouteLocationRaw
  routeName: string
  label: string
  icon?: string
  emoji?: string
  badge?: string | number
  badgeColor?: 'red' | 'yellow' | 'blue' | 'green' | 'gray'
}>()

const route = useRoute()
const currentRouteName = computed(() => route.name as string)

const iconComponent = computed(() => {
  if (!props.icon) return null

  const iconMap = {
    UsersIcon,
    ShieldCheckIcon,
    ChartBarIcon,
    ClipboardDocumentListIcon,
    HeartIcon,
    CpuChipIcon,
    HomeIcon,
    BuildingOfficeIcon,
    CurrencyDollarIcon,
    DocumentTextIcon,
    UserPlusIcon,
    ChatBubbleLeftIcon,
    BellIcon,
    ListBulletIcon,
    PlusIcon,
    MagnifyingGlassIcon,
    DocumentIcon,
    ScaleIcon,
    DocumentChartBarIcon,
    CalculatorIcon,
    BanknotesIcon,
    Cog6ToothIcon,
    RectangleStackIcon,
    DocumentDuplicateIcon,
    BoltIcon,
    AdjustmentsHorizontalIcon,
    ClockIcon
  }

  return iconMap[props.icon as keyof typeof iconMap]
})

const badgeClasses = computed(() => {
  const baseClasses = 'ml-auto inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium'
  
  switch (props.badgeColor) {
    case 'red':
      return `${baseClasses} bg-red-100 text-red-800`
    case 'yellow':
      return `${baseClasses} bg-yellow-100 text-yellow-800`
    case 'blue':
      return `${baseClasses} bg-blue-100 text-blue-800`
    case 'green':
      return `${baseClasses} bg-green-100 text-green-800`
    default:
      return `${baseClasses} bg-gray-100 text-gray-800`
  }
})
</script>