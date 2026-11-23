<script setup lang="ts">
import { ref } from 'vue'
import { X } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { useTranslation } from 'i18next-vue'

export type ImportType = 'owners-only' | 'owners-properties' | 'owners-renters'

defineProps<{
  isOpen: boolean
}>()

const emit = defineEmits<{
  close: []
  select: [type: ImportType]
}>()

const { t } = useTranslation()

const importOptions = [
  {
    id: 'owners-only' as ImportType,
    titleKey: 'owners.bulkImport.types.ownersOnly.title',
    titleFallback: 'Owners Only',
    descKey: 'owners.bulkImport.types.ownersOnly.description',
    descFallback: 'Import property owners without properties or renters',
    icon: 'mdi:account-tie',
    color: 'border-primary-500',
    iconColor: 'text-primary',
  },
  {
    id: 'owners-properties' as ImportType,
    titleKey: 'owners.bulkImport.types.ownersProperties.title',
    titleFallback: 'Owners & Properties',
    descKey: 'owners.bulkImport.types.ownersProperties.description',
    descFallback: 'Import owners together with their properties in one file',
    icon: 'mdi:domain',
    color: 'border-primary-500',
    iconColor: 'text-primary',
  },
  {
    id: 'owners-renters' as ImportType,
    titleKey: 'owners.bulkImport.types.ownersRenters.title',
    titleFallback: 'Owners & Renters',
    descKey: 'owners.bulkImport.types.ownersRenters.description',
    descFallback: 'Import owners together with renter prospects in one file',
    icon: 'mdi:account-group',
    color: 'border-amber-500',
    iconColor: 'text-amber-600',
  },
]

const handleSelect = (type: ImportType) => {
  emit('select', type)
}

const handleClose = () => {
  emit('close')
}
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
    @click.self="handleClose"
  >
    <div
      class="bg-white rounded-xl shadow-xl w-full max-w-lg overflow-hidden flex flex-col transform transition-all"
    >
      <!-- Header -->
      <div class="flex items-center justify-between px-6 pt-6 pb-2">
        <h2 class="text-xl font-bold text-zinc-900">
          {{ t('owners.bulkImport.selectType', 'Select Import Type') }}
        </h2>
        <button
          @click="handleClose"
          class="text-zinc-400 hover:text-zinc-500 transition-colors p-1 rounded-full hover:bg-zinc-100"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Content -->
      <div class="p-6 pt-2">
        <p class="text-sm text-zinc-500 mb-6">
          {{ t('owners.bulkImport.selectTypeDescription', 'Choose the type of import you want to perform. Each option has a different template format.') }}
        </p>

        <div class="space-y-3">
          <button
            v-for="option in importOptions"
            :key="option.id"
            @click="handleSelect(option.id)"
            :class="[
              'w-full group relative flex items-center gap-4 p-4 rounded-xl border transition-all duration-200 text-left',
              'hover:border-primary-200 hover:bg-primary-50/30',
              'bg-white border-zinc-200'
            ]"
          >
            <div
              :class="[
                'flex-shrink-0 w-10 h-10 rounded-full flex items-center justify-center transition-colors',
                'bg-zinc-50 group-hover:bg-white',
                option.iconColor
              ]"
            >
              <Icon :icon="option.icon" :size="20" />
            </div>

            <div class="flex-1">
              <h3 class="text-base font-semibold text-zinc-900 group-hover:text-primary-700 transition-colors">
                {{ t(option.titleKey, option.titleFallback) }}
              </h3>
              <p class="text-xs text-zinc-500 mt-0.5">
                {{ t(option.descKey, option.descFallback) }}
              </p>
            </div>

            <!-- Radio-like indicator (optional visual cue) -->
            <div class="w-4 h-4 rounded-full border-2 border-zinc-300 group-hover:border-primary-500 group-hover:bg-primary-500 transition-colors ml-2"></div>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
