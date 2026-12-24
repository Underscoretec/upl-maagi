<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { brandPalette, DARK_PAGE, foregroundFor, LIGHT_PAGE, toHex } from '@/lib/brand'

/** A small piece of the app in light and in dark mode, in the chosen primary colour. */
const props = defineProps<{ primary: string }>()

const { t } = useI18n()

const screens = computed(() => {
  const palette = brandPalette(props.primary)
  if (!palette) return []
  return (
    [
      ['light', LIGHT_PAGE],
      ['dark', DARK_PAGE],
    ] as const
  ).map(([mode, page]) => ({
    mode,
    page: toHex(page),
    ink: foregroundFor(page),
    colors: palette[mode],
  }))
})
</script>

<template>
  <div class="grid gap-3">
    <figure v-for="screen in screens" :key="screen.mode" class="grid gap-1">
      <figcaption class="text-xs text-muted-foreground">
        {{ t(`settings.brand.preview.${screen.mode}`) }}
      </figcaption>
      <div
        class="grid grid-cols-[6rem_minmax(0,1fr)] overflow-hidden rounded-lg border text-xs shadow-sm"
        :style="{ backgroundColor: screen.page, color: screen.ink }"
      >
        <ul class="grid content-start gap-1 border-r p-2">
          <li
            class="truncate rounded-sm px-2 py-1 font-medium"
            :style="{
              backgroundColor: screen.colors.primary,
              color: screen.colors.primaryForeground,
            }"
          >
            {{ t('settings.brand.preview.menuHome') }}
          </li>
          <li class="truncate px-2 py-1 opacity-70">
            {{ t('settings.brand.preview.menuLeases') }}
          </li>
          <li class="truncate px-2 py-1 opacity-70">
            {{ t('settings.brand.preview.menuPayments') }}
          </li>
        </ul>
        <div class="grid content-center justify-items-start gap-2 p-3">
          <span
            class="rounded-full px-4 py-1.5 font-medium"
            :style="{
              backgroundColor: screen.colors.primary,
              color: screen.colors.primaryForeground,
            }"
          >
            {{ t('settings.brand.preview.button') }}
          </span>
          <span class="font-medium underline" :style="{ color: screen.colors.primaryAccent }">
            {{ t('settings.brand.preview.link') }}
          </span>
        </div>
      </div>
    </figure>
  </div>
</template>
