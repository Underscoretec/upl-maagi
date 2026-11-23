<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ChevronDown } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { useTranslation } from 'i18next-vue'
import type { ImportType } from './ImportTypeSelectionModal.vue'

const props = withDefaults(
  defineProps<{
    buttonClass?: string
    disabled?: boolean
  }>(),
  { disabled: false }
)

const emit = defineEmits<{
  select: [type: ImportType]
}>()

const { t } = useTranslation()
const isOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)

const importOptions = computed(() => [
  {
    id: 'owners-only' as ImportType,
    title: t('owners.bulkImport.types.ownersOnly.title', 'Owners Only'),
    description: t('owners.bulkImport.types.ownersOnly.description', 'Import property owners without properties or renters'),
    icon: 'mdi:account-tie',
    iconColor: 'text-primary',
  },
  {
    id: 'owners-properties' as ImportType,
    title: t('owners.bulkImport.types.ownersProperties.title', 'Owners & Properties'),
    description: t('owners.bulkImport.types.ownersProperties.description', 'Import owners together with their properties in one file'),
    icon: 'mdi:domain',
    iconColor: 'text-primary',
  },
  {
    id: 'owners-renters' as ImportType,
    title: t('owners.bulkImport.types.ownersRenters.title', 'Owners & Renters'),
    description: t('owners.bulkImport.types.ownersRenters.description', 'Import owners together with renter prospects in one file'),
    icon: 'mdi:account-group',
    iconColor: 'text-amber-600',
  },
])

const handleSelect = (type: ImportType) => {
  emit('select', type)
  isOpen.value = false
}

const toggleDropdown = () => {
  if (props.disabled) return
  isOpen.value = !isOpen.value
}

const handleClickOutside = (event: MouseEvent) => {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<template>
  <div ref="dropdownRef" class="relative inline-block">
    <button
      type="button"
      :disabled="props.disabled"
      @click="toggleDropdown"
      :class="[
        'inline-flex items-center gap-2 px-4 py-2 rounded-2xl border border-zinc-200 bg-white text-sm font-medium text-zinc-700 hover:bg-zinc-50 hover:border-zinc-300 transition-colors disabled:opacity-50 disabled:pointer-events-none',
        props.buttonClass,
      ]"
    >
      <Icon icon="mdi:upload" :size="16" />
      <span class="hidden sm:inline">{{ t('owners.actions.import', 'Import') }}</span>
      <ChevronDown class="w-4 h-4" :class="{ 'rotate-180': isOpen }" />
    </button>

    <Transition
      enter-active-class="transition ease-out duration-100"
      enter-from-class="transform opacity-0 scale-95"
      enter-to-class="transform opacity-100 scale-100"
      leave-active-class="transition ease-in duration-75"
      leave-from-class="transform opacity-100 scale-100"
      leave-to-class="transform opacity-0 scale-95"
    >
      <div
        v-if="isOpen"
        class="absolute right-0 mt-2 w-80 rounded-xl bg-white border border-zinc-200 shadow-lg z-50 overflow-hidden"
      >
        <div class="p-2">
          <div class="px-3 py-2 text-xs font-semibold text-zinc-500 uppercase tracking-wider">
            {{ t('owners.bulkImport.selectType', 'Select Import Type') }}
          </div>
          <div class="space-y-1">
            <button
              v-for="option in importOptions"
              :key="option.id"
              @click="handleSelect(option.id)"
              class="w-full group flex items-start gap-3 p-3 rounded-2xl hover:bg-zinc-50 transition-colors text-left"
            >
              <div
                :class="[
                  'flex-shrink-0 w-9 h-9 rounded-2xl flex items-center justify-center bg-zinc-50 group-hover:bg-white transition-colors',
                  option.iconColor,
                ]"
              >
                <Icon :icon="option.icon" :size="20" />
              </div>
              <div class="flex-1 min-w-0">
                <h3 class="text-sm font-semibold text-zinc-900 group-hover:text-primary-700 transition-colors">
                  {{ option.title }}
                </h3>
                <p class="text-xs text-zinc-500 mt-0.5 line-clamp-2">
                  {{ option.description }}
                </p>
              </div>
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>
