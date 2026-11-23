<template>
  <div
    :class="[
      'inline-flex items-center',
      sizeClasses[size],
      variantClasses,
      customClass
    ]"
  >
    <component 
      :is="iconComponent" 
      v-if="showIcon && iconComponent"
      :class="iconClasses[size]"
    />
    
    <span :class="['font-mono font-medium', fontSizeClasses[size]]">
      {{ formattedCode }}
    </span>
    
    <span v-if="showCopy" class="relative inline-flex items-center">
      <button
        @click="handleCopy"
        :class="['transition-colors', buttonClasses[size]]"
        :title="copied ? $t('property.codeCopied') : $t('property.copyCode')"
        type="button"
      >
        <ClipboardDocumentIcon
          v-if="!copied"
          :class="[iconClasses[size], 'text-gray-400 hover:text-gray-600']"
        />
        <ClipboardDocumentCheckIcon
          v-else
          :class="[iconClasses[size], 'text-green-600']"
        />
      </button>
      <Transition name="fade">
        <span
          v-if="copied"
          class="absolute left-full ml-1.5 whitespace-nowrap rounded bg-gray-800 px-2 py-0.5 text-xs text-white shadow"
        >
          {{ $t('property.codeCopied') }}
        </span>
      </Transition>
    </span>
    
    <button
      v-if="showQR"
      @click="$emit('show-qr')"
      :class="['transition-colors', buttonClasses[size]]"
      :title="$t('property.showQR')"
      type="button"
    >
      <QrCodeIcon :class="[iconClasses[size], 'text-gray-400 hover:text-gray-600']" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { 
  HashtagIcon, 
  IdentificationIcon,
  ClipboardDocumentIcon,
  ClipboardDocumentCheckIcon,
  QrCodeIcon
} from '@heroicons/vue/24/outline'

interface Props {
  code?: string
  size?: 'xs' | 'sm' | 'md' | 'lg'
  variant?: 'filled' | 'plain' | 'badge'
  icon?: 'hashtag' | 'identification' | 'none'
  showIcon?: boolean
  showCopy?: boolean
  showQR?: boolean
  customClass?: string
}

const props = withDefaults(defineProps<Props>(), {
  code: '',
  size: 'md',
  variant: 'plain',
  icon: 'hashtag',
  showIcon: true,
  showCopy: true,
  showQR: false,
  customClass: ''
})

const emit = defineEmits<{
  'copied': [code: string]
  'show-qr': []
}>()

const { t } = useI18n()
const copied = ref(false)

const formattedCode = computed(() => {
  // Ensure proper formatting - uppercase and trimmed
  return props.code?.toUpperCase().trim() || ''
})

const iconComponent = computed(() => {
  switch(props.icon) {
    case 'hashtag': return HashtagIcon
    case 'identification': return IdentificationIcon
    default: return null
  }
})

// Variant styling - badge matches owner code styling
const variantClasses = computed(() => {
  switch(props.variant) {
    case 'filled': return 'bg-primary-50 text-primary-700'
    case 'badge': return 'bg-primary-50 text-primary-700 hover:bg-primary-100 transition-colors cursor-pointer'
    default: return 'text-gray-700'
  }
})

// Size-based styling classes
const sizeClasses = {
  xs: 'px-2 py-0.5 rounded text-xs gap-1',
  sm: 'px-2.5 py-1 rounded-md text-sm gap-1.5',
  md: 'px-3 py-1.5 rounded-lg text-base gap-2',
  lg: 'px-4 py-2 rounded-lg text-lg gap-2'
}

const iconClasses = {
  xs: 'h-3 w-3',
  sm: 'h-4 w-4',
  md: 'h-5 w-5',
  lg: 'h-6 w-6'
}

const fontSizeClasses = {
  xs: 'text-xs',
  sm: 'text-sm',
  md: 'text-base',
  lg: 'text-lg font-semibold'
}

const buttonClasses = {
  xs: 'ml-1 p-0.5 rounded hover:bg-gray-100',
  sm: 'ml-1.5 p-1 rounded hover:bg-gray-100',
  md: 'ml-2 p-1 rounded hover:bg-gray-100',
  lg: 'ml-2 p-1.5 rounded hover:bg-gray-100'
}

async function handleCopy() {
  if (!props.code) return
  
  try {
    await navigator.clipboard.writeText(props.code)
    copied.value = true
    emit('copied', props.code)
    
    // Reset after 2 seconds
    setTimeout(() => {
      copied.value = false
    }, 2000)
  } catch (error) {
    console.error('Failed to copy property code:', error)
    // Could show a toast notification here
  }
}
</script>

<style scoped>
.fade-enter-active { transition: opacity 0.15s ease; }
.fade-leave-active { transition: opacity 0.3s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>