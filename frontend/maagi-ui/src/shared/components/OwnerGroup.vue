<template>
  <div class="owner-group border-b border-gray-100 last:border-b-0">
    <!-- Group Header -->
    <button
      @click="$emit('toggle')"
      class="w-full px-4 py-3 flex items-center justify-between hover:bg-gray-50 transition-colors"
    >
      <span 
        :class="[
          'text-sm font-medium',
          badgeColor === 'red' ? 'text-red-700' :
          badgeColor === 'yellow' ? 'text-yellow-700' :
          badgeColor === 'blue' ? 'text-blue-700' :
          'text-gray-700'
        ]"
      >
        {{ title }}
      </span>
      <ChevronRightIcon 
        :class="[
          'h-4 w-4 transition-transform text-gray-400',
          isExpanded ? 'transform rotate-90' : ''
        ]" 
      />
    </button>

    <!-- Group Content -->
    <Transition
      enter-active-class="transition-all duration-200 ease-out"
      enter-from-class="opacity-0 max-h-0"
      enter-to-class="opacity-100 max-h-96"
      leave-active-class="transition-all duration-200 ease-in"
      leave-from-class="opacity-100 max-h-96"
      leave-to-class="opacity-0 max-h-0"
    >
      <div v-show="isExpanded" class="overflow-hidden">
        <div class="max-h-64 overflow-y-auto">
          <div
            v-for="owner in owners"
            :key="owner.id"
            @click="$emit('select', owner)"
            class="px-6 py-2 hover:bg-gray-50 cursor-pointer border-l-2 border-transparent hover:border-primary-300 transition-all"
          >
            <div class="flex items-center justify-between">
              <div class="flex-1 min-w-0">
                <div class="flex items-center space-x-2">
                  <span class="font-medium text-gray-900 truncate">{{ titledPartyName(owner, t) }}</span>
                  <div class="flex items-center space-x-1 text-xs text-gray-500">
                    <span>{{ owner.propertyCount }}🏠</span>
                    <span>${{ formatCurrency(owner.monthlyRevenue) }}</span>
                    <span v-if="owner.alertCount > 0" class="text-red-500">🔔{{ owner.alertCount }}</span>
                  </div>
                </div>
                <div class="text-xs text-gray-500 truncate">
                  {{ owner.rentedCount }} {{ $t('ownerSelector.rented') }}, 
                  {{ owner.vacantCount }} {{ $t('ownerSelector.vacant') }} • 
                  {{ formatLastActivity(owner.lastActivity) }}
                </div>
              </div>
              
              <div class="flex items-center space-x-1">
                <!-- Status Badges -->
                <span v-if="owner.needsAttention" class="inline-flex items-center px-1.5 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800">
                  🚨
                </span>
                <span v-if="owner.isHighActivity" class="inline-flex items-center px-1.5 py-0.5 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800">
                  💰
                </span>
                <span v-if="owner.isNew" class="inline-flex items-center px-1.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                  📝
                </span>
                
                <!-- Favorite Button -->
                <button
                  @click.stop="$emit('toggleFavorite', owner)"
                  :class="[
                    'p-1 rounded-full transition-colors',
                    owner.isFavorite ? 'text-yellow-500 hover:text-yellow-600' : 'text-gray-300 hover:text-gray-400'
                  ]"
                  :title="owner.isFavorite ? $t('ownerSelector.removeFromFavorites') : $t('ownerSelector.addToFavorites')"
                >
                  <StarIcon :class="owner.isFavorite ? 'fill-current' : ''" class="h-3 w-3" />
                </button>
              </div>
            </div>
          </div>

          <!-- Empty State -->
          <div v-if="owners.length === 0" class="px-6 py-4 text-center text-gray-500 text-sm">
            {{ $t('ownerSelector.noOwnersFound') }}
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { useI18n } from 'vue-i18n'
import { ChevronRightIcon, StarIcon } from '@heroicons/vue/24/outline'

interface Owner {
  id: string
  name: string
  type: 'individual' | 'corporate'
  propertyCount: number
  monthlyRevenue: number
  alertCount: number
  issueCount: number
  rentedCount: number
  vacantCount: number
  lastActivity: Date
  isFavorite: boolean
  isRecent: boolean
  needsAttention: boolean
  isHighActivity: boolean
  isNew: boolean
}

defineProps<{
  title: string
  owners: Owner[]
  isExpanded: boolean
  badgeColor?: 'red' | 'yellow' | 'blue' | 'gray'
}>()

defineEmits<{
  toggle: []
  select: [owner: Owner]
  toggleFavorite: [owner: Owner]
}>()

const { t } = useI18n()

const formatCurrency = (amount: number) => {
  return new Intl.NumberFormat('en-US', {
    notation: 'compact',
    maximumFractionDigits: 1
  }).format(amount)
}

const formatLastActivity = (date: Date) => {
  const now = new Date()
  const diff = now.getTime() - new Date(date).getTime()
  const hours = Math.floor(diff / (1000 * 60 * 60))
  
  if (hours < 1) return t('ownerSelector.justNow', 'Just now')
  if (hours === 1) return `1 ${t('ownerSelector.hourAgo', 'hour ago')}`
  return `${hours} ${t('ownerSelector.hoursAgo')}`
}
</script>

<style scoped>
.max-h-0 {
  max-height: 0;
}

.max-h-96 {
  max-height: 24rem;
}

.max-h-64 {
  max-height: 16rem;
}
</style>