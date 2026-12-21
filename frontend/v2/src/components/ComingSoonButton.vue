<script setup lang="ts">
import type { ButtonVariants } from '@/components/ui/button'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'

/**
 * A button for something the design shows but the API cannot do yet. It is
 * disabled, and a tooltip says why. The wrapper takes the focus and the
 * hover, because a disabled button receives neither (so keyboard users get
 * the tooltip too). Swap it for a real Button when the API exists.
 */
withDefaults(
  defineProps<{
    variant?: ButtonVariants['variant']
    size?: ButtonVariants['size']
  }>(),
  { variant: 'outline', size: 'sm' },
)

const { t } = useI18n()
</script>

<template>
  <TooltipProvider>
    <Tooltip>
      <TooltipTrigger as-child>
        <span
          class="inline-flex rounded-(--radius-button) outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          tabindex="0"
          :aria-label="t('common.comingSoon')"
        >
          <Button :variant="variant" :size="size" disabled aria-disabled="true" shape="pill">
            <slot />
          </Button>
        </span>
      </TooltipTrigger>
      <TooltipContent>{{ t('common.comingSoon') }}</TooltipContent>
    </Tooltip>
  </TooltipProvider>
</template>
