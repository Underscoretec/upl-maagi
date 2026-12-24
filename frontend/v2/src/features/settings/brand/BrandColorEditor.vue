<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { Check, Pipette } from '@lucide/vue'
import {
  ColorAreaArea,
  ColorAreaRoot,
  ColorAreaThumb,
  ColorSliderRoot,
  ColorSliderThumb,
  ColorSliderTrack,
  colorToString,
  normalizeColor,
  type Color,
} from 'reka-ui'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { parseHex, toHex } from '@/lib/brand'
import { PRESET_COLORS } from './presets'

/** Changes one colour: shade and hue, ready-made colours, or one taken from the screen. */
const props = defineProps<{ modelValue?: string; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const { t } = useI18n()

/** The typed code as "#rrggbb", or null while it is not a colour yet. */
const hex = computed(() => {
  const rgb = parseHex(props.modelValue)
  return rgb ? toHex(rgb) : null
})

// The picker works on a colour object, which keeps the hue of a grey or white
// (a hex code loses it, and the hue slider would jump back).
const color = shallowRef<Color>(normalizeColor(hex.value ?? '#000000'))
watch(hex, (next) => {
  if (next && next !== colorToString(color.value, 'hex').toLowerCase()) {
    color.value = normalizeColor(next)
  }
})

function pick(next: Color) {
  color.value = next
  emit('update:modelValue', colorToString(next, 'hex').toLowerCase())
}

/** Chrome and Edge only: the button is not shown where the browser cannot do it. */
type EyeDropperApi = new () => { open: () => Promise<{ sRGBHex: string }> }
const EyeDropper = (window as { EyeDropper?: EyeDropperApi }).EyeDropper

async function pickFromScreen() {
  if (!EyeDropper) return
  try {
    const { sRGBHex } = await new EyeDropper().open()
    const rgb = parseHex(sRGBHex)
    if (rgb) emit('update:modelValue', toHex(rgb))
  } catch {
    // Cancelled with Escape: keep the colour.
  }
}

const thumb =
  'block size-5 cursor-grab rounded-full border-2 border-background shadow-md ring-1 ring-border outline-none focus-visible:ring-3 focus-visible:ring-ring'
</script>

<template>
  <div class="grid content-start gap-4">
    <ColorAreaRoot
      v-slot="{ style }"
      :model-value="color"
      :disabled="disabled"
      color-space="hsb"
      x-channel="saturation"
      y-channel="brightness"
      @update:color="pick"
    >
      <ColorAreaArea class="relative h-44 w-full cursor-crosshair rounded-lg" :style="style">
        <ColorAreaThumb :class="thumb" :aria-label="t('settings.brand.colors.shade')" />
      </ColorAreaArea>
    </ColorAreaRoot>

    <ColorSliderRoot
      :model-value="color"
      :disabled="disabled"
      channel="hue"
      color-space="hsb"
      class="relative flex h-6 w-full touch-none items-center select-none"
      @update:color="pick"
    >
      <ColorSliderTrack class="relative h-3 grow rounded-full" />
      <ColorSliderThumb :class="thumb" :aria-label="t('settings.brand.colors.hue')" />
    </ColorSliderRoot>

    <div
      class="grid grid-cols-6 gap-2"
      role="group"
      :aria-label="t('settings.brand.colors.presets')"
    >
      <Button
        v-for="preset in PRESET_COLORS"
        :key="preset"
        type="button"
        variant="outline"
        class="aspect-square h-auto w-full rounded-full p-0"
        :style="{ backgroundColor: preset }"
        :aria-label="t('settings.brand.colors.use_preset', { code: preset })"
        :aria-pressed="hex === preset"
        :data-testid="`brand-preset-${preset.slice(1)}`"
        @click="emit('update:modelValue', preset)"
      >
        <!-- The tick marks the choice without relying on colour. -->
        <span v-if="hex === preset" class="rounded-full bg-background p-0.5">
          <Check class="size-3 text-foreground" aria-hidden="true" />
        </span>
      </Button>
    </div>

    <Button
      v-if="EyeDropper"
      type="button"
      variant="outline"
      size="sm"
      data-testid="brand-eyedropper"
      @click="pickFromScreen"
    >
      <Pipette aria-hidden="true" />{{ t('settings.brand.colors.fromScreen') }}
    </Button>
  </div>
</template>
