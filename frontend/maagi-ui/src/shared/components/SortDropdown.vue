<template>
  <div class="relative">
    <button
      @click="isOpen = !isOpen"
      class="px-3 py-2 text-xs font-medium bg-gray-100 text-gray-600 hover:bg-gray-200 rounded-md transition-colors flex items-center space-x-1"
    >
      <span>📊 {{ $t('ownerSelector.sort') }}</span>
      <ChevronDownIcon class="h-3 w-3" />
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
        v-show="isOpen"
        class="absolute right-0 z-10 mt-2 w-48 bg-white rounded-md shadow-lg border border-gray-200"
        @click.stop
      >
        <div class="py-1">
          <button
            v-for="option in sortOptions"
            :key="option.value"
            @click="selectOption(option.value)"
            :class="[
              'w-full text-left px-4 py-2 text-sm transition-colors',
              modelValue === option.value 
                ? 'bg-primary-50 text-primary-700 font-medium' 
                : 'text-gray-700 hover:bg-gray-50'
            ]"
          >
            <div class="flex items-center justify-between">
              <span>{{ option.label }}</span>
              <span v-if="modelValue === option.value" class="text-primary-600">✓</span>
            </div>
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronDownIcon } from '@heroicons/vue/24/outline'

const props = defineProps<{
  modelValue: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t } = useI18n()
const isOpen = ref(false)

const sortOptions = computed(() => [
  { value: 'name', label: t('common.name', 'Name') },
  { value: 'properties', label: t('ownerSelector.properties') },
  { value: 'revenue', label: t('ownerSelector.monthlyRevenue') },
  { value: 'activity', label: t('ownerSelector.lastActivity') }
])

const selectOption = (value: string) => {
  emit('update:modelValue', value)
  isOpen.value = false
}

const handleClickOutside = (event: Event) => {
  const target = event.target as Element
  if (!target.closest('.relative')) {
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