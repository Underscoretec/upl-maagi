<script setup lang="ts">
import { computed, type Component } from 'vue'
import {
  Accessibility,
  Archive,
  ArrowDownToLine,
  ArrowUpDown,
  Droplet,
  Fence,
  Flame,
  Fuel,
  Info,
  PawPrint,
  ShieldCheck,
  Snowflake,
  Sofa,
  Sun,
  Thermometer,
  Trash2,
  Trees,
  Triangle,
  Tv,
  Waves,
  Wifi,
  Zap,
} from '@lucide/vue'
import { useSubmitCount } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Checkbox } from '@/components/ui/checkbox'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { MAX_PHOTOS, type PickedPhoto } from '../photos'
import { FEATURE_GROUPS, type FeatureKey } from '../schema'
import PhotoPicker from './PhotoPicker.vue'

/** Step 3: what the property has, and its photos (uploaded after it is created). */
const photos = defineModel<PickedPhoto[]>('photos', { required: true })

const { t } = useI18n()
const submitCount = useSubmitCount()
const live = computed(() => submitCount.value > 0)

const ICONS: Record<FeatureKey, Component> = {
  furnished: Sofa,
  has_air_conditioning: Snowflake,
  has_central_heating: Thermometer,
  has_fireplace: Flame,
  has_storage: Archive,
  basement: ArrowDownToLine,
  attic: Triangle,
  has_garden: Trees,
  has_pool: Waves,
  has_balcony: Fence,
  has_terrace: Sun,
  has_elevator: ArrowUpDown,
  has_security: ShieldCheck,
  pet_friendly: PawPrint,
  accessible_design: Accessibility,
  electricity: Zap,
  water: Droplet,
  gas: Fuel,
  internet: Wifi,
  cable_tv: Tv,
  waste_collection: Trash2,
}

const groups = Object.entries(FEATURE_GROUPS) as [string, readonly FeatureKey[]][]

function toggle(list: string[], key: string, on: boolean) {
  return on ? [...new Set([...list, key])] : list.filter((item) => item !== key)
}
</script>

<template>
  <div class="grid items-start gap-5 lg:grid-cols-2">
    <section class="grid gap-6 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10">
      <header class="grid gap-1">
        <h2 class="text-base font-medium">{{ t('properties.create.features.title') }}</h2>
        <p class="text-sm text-muted-foreground">
          {{ t('properties.create.features.description') }}
        </p>
      </header>

      <FormField v-slot="{ value: selected, handleChange: setFeatures }" name="features">
        <div
          v-for="[group, keys] in groups"
          :key="group"
          class="grid gap-3"
          role="group"
          :aria-labelledby="`features-${group}`"
        >
          <div class="grid gap-0.5">
            <h3 :id="`features-${group}`" class="text-sm font-medium">
              {{ t(`properties.create.features.groups.${group}`) }}
            </h3>
            <p class="text-xs text-muted-foreground">
              {{ t(`properties.create.features.groupHints.${group}`) }}
            </p>
          </div>
          <div class="grid grid-cols-2 gap-2 sm:grid-cols-3">
            <label
              v-for="key in keys"
              :key="key"
              class="flex cursor-pointer items-center gap-2 rounded-sm border px-2.5 py-2 text-sm transition-colors hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5"
            >
              <component :is="ICONS[key]" class="size-4 shrink-0 text-primary" aria-hidden="true" />
              <span class="min-w-0 flex-1 truncate">
                {{ t(`properties.create.features.items.${key}`) }}
              </span>
              <Checkbox
                :model-value="(selected as string[]).includes(key)"
                :data-testid="`feature-${key}`"
                @update:model-value="(on) => setFeatures(toggle(selected as string[], key, !!on))"
              />
            </label>
          </div>
        </div>
      </FormField>
    </section>

    <section class="grid gap-4 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10">
      <header class="grid gap-1">
        <h2 class="text-base font-medium">{{ t('properties.create.photos.title') }}</h2>
        <p class="text-sm text-muted-foreground">
          {{ t('properties.create.photos.description', { max: MAX_PHOTOS }) }}
        </p>
      </header>

      <FormField
        v-slot="{ componentField }"
        name="virtual_tour_url"
        :validate-on-model-update="live"
      >
        <FormItem>
          <FormLabel>{{ t('properties.create.fields.virtualTour') }}</FormLabel>
          <FormControl>
            <Input
              type="url"
              inputmode="url"
              autocomplete="off"
              autocapitalize="off"
              spellcheck="false"
              :placeholder="t('properties.create.placeholders.virtualTour')"
              v-bind="componentField"
            />
          </FormControl>
          <FormDescription>{{ t('properties.create.hints.virtualTour') }}</FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>

      <div class="flex gap-3 rounded-lg border border-warning/30 bg-warning/10 p-3 text-sm">
        <Info class="mt-0.5 size-4 shrink-0 text-warning" aria-hidden="true" />
        <div class="grid gap-0.5">
          <p class="font-medium">{{ t('properties.create.photos.noteTitle') }}</p>
          <p class="text-muted-foreground">{{ t('properties.create.photos.note') }}</p>
        </div>
      </div>

      <PhotoPicker v-model="photos" />
    </section>
  </div>
</template>
