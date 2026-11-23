<script setup lang="ts">
import { computed } from 'vue'
import { Lock } from 'lucide-vue-next'
import { useTranslation } from 'i18next-vue'
import { useRolePermissions } from '@/composables/useRolePermissions'

const props = withDefaults(
  defineProps<{
    /** Permission slug (e.g. 'owners:read'). Overlay shows when backend returned 403 for this permission. */
    permission?: string
    /** Show overlay when any of these permissions are denied (e.g. for sections using multiple APIs). */
    anyDenied?: string[]
    /** Optional custom message. Defaults to "You don't have access to this resource". */
    message?: string
    /** Minimum height of overlay (e.g. 'min-h-[200px]' for cards). Default min-h-[60vh] for full page. */
    minHeight?: string
    /** 'hero' = subtle overlay for dashboard hero (dark blue, small lock, no heavy blur). */
    variant?: 'default' | 'hero'
  }>(),
  { minHeight: 'min-h-[60vh]', variant: 'default' }
)

const { t } = useTranslation()
const { isDenied } = useRolePermissions()

const showOverlay = computed(() => {
  const list = Array.isArray(props.anyDenied) ? props.anyDenied : props.anyDenied ? [props.anyDenied] : []
  if (list.length) {
    return list.some((p) => isDenied(p))
  }
  return props.permission ? isDenied(props.permission) : false
})
</script>

<template>
  <div
    v-if="showOverlay"
    class="absolute inset-0 flex flex-col items-center justify-center gap-2 z-10 rounded-lg"
    :class="[
      minHeight,
      variant === 'hero'
        ? 'bg-[var(--maagi-deep)]/90 backdrop-blur-sm'
        : 'bg-muted/80 backdrop-blur-[2px]',
    ]"
  >
    <Lock
      :class="[
        'text-center',
        variant === 'hero' ? 'h-6 w-6 text-white/70' : 'h-10 w-10 text-muted-foreground',
      ]"
    />
    <span
      :class="[
        'text-center px-3',
        variant === 'hero'
          ? 'text-xs font-medium text-white/80'
          : 'text-sm font-medium text-muted-foreground',
      ]"
    >
      {{ message ?? t('features.dashboard.noAccess', 'You don\'t have access to this resource') }}
    </span>
  </div>
</template>
