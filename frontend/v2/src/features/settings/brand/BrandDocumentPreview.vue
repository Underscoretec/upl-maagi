<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'

import { useAuthStore } from '@/features/auth/store'
import { foregroundFor, LIGHT_PAGE, parseHex, toHex } from '@/lib/brand'
import { formatMoney } from '@/lib/format'
import type { BrandValues } from './schema'

/** A sample rent receipt carrying what is being typed. */
const props = defineProps<{ values: BrandValues; logo: string; stamp: string }>()

/** Links that did not load: the initial stands in for the logo, the stamp is left out. */
const broken = shallowRef(new Set<string>())
const fail = (src: string) => (broken.value = new Set([...broken.value, src]))

const { t, locale } = useI18n()
const auth = useAuthStore()

const name = computed(() => props.values.company_name?.trim() || auth.user?.agencyName || '')
const contacts = computed(() =>
  [props.values.company_phone, props.values.company_email, props.values.company_website]
    .map((value) => value?.trim())
    .filter(Boolean),
)

const hex = (value: string, fallback = 'transparent') => {
  const rgb = parseHex(value)
  return rgb ? toHex(rgb) : fallback
}

// Paper stays white with dark ink in both themes, as a printed document does.
const paper = toHex(LIGHT_PAGE)
const ink = foregroundFor(LIGHT_PAGE)
const onPrimary = computed(() => {
  const rgb = parseHex(props.values.primary_color)
  return rgb ? foregroundFor(rgb) : ink
})

const lines = [
  { key: 'rent', amount: 250000 },
  { key: 'charges', amount: 15000 },
] as const
const money = (amount: number) => formatMoney({ amount, currency: 'XOF' }, locale.value)
</script>

<template>
  <div
    class="overflow-hidden rounded-lg border text-xs shadow-lg wrap-anywhere"
    :style="{ backgroundColor: paper, color: ink }"
  >
    <div class="h-2" :style="{ backgroundColor: hex(values.primary_color) }" />
    <div class="grid gap-4 p-4">
      <div class="flex items-start gap-3">
        <img
          v-if="logo && !broken.has(logo)"
          :src="logo"
          alt=""
          class="max-h-12 max-w-20 shrink-0 object-contain"
          data-testid="brand-preview-logo"
          @error="fail(logo)"
        />
        <span
          v-else
          class="flex size-10 shrink-0 items-center justify-center rounded-md text-base font-semibold uppercase"
          :style="{ backgroundColor: hex(values.primary_color), color: onPrimary }"
          aria-hidden="true"
        >
          {{ name.charAt(0) }}
        </span>
        <div class="min-w-0">
          <p class="text-base font-semibold text-balance">{{ name }}</p>
          <p v-if="values.company_tagline?.trim()" class="opacity-70">
            {{ values.company_tagline.trim() }}
          </p>
          <p v-if="values.company_address?.trim()" class="whitespace-pre-line">
            {{ values.company_address.trim() }}
          </p>
        </div>
      </div>

      <div
        class="flex items-baseline justify-between gap-2 border-b-2 pb-1"
        :style="{ borderColor: hex(values.accent_color) }"
      >
        <p class="text-sm font-semibold" :style="{ color: hex(values.secondary_color, ink) }">
          {{ t('settings.brand.preview.receipt') }}
        </p>
        <p class="opacity-70">N° 2026-001</p>
      </div>

      <dl class="grid gap-2">
        <div v-for="line in lines" :key="line.key" class="flex justify-between gap-2">
          <dt>{{ t(`settings.brand.preview.${line.key}`) }}</dt>
          <dd class="tabular-nums">{{ money(line.amount) }}</dd>
        </div>
        <div
          class="flex justify-between gap-2 border-t pt-2 text-sm font-semibold"
          :style="{ color: hex(values.secondary_color, ink) }"
        >
          <dt>{{ t('settings.brand.preview.total') }}</dt>
          <dd class="tabular-nums">{{ money(265000) }}</dd>
        </div>
      </dl>

      <img
        v-if="stamp && !broken.has(stamp)"
        :src="stamp"
        alt=""
        class="size-16 justify-self-end object-contain"
        data-testid="brand-preview-stamp"
        @error="fail(stamp)"
      />

      <div
        v-if="contacts.length || values.tax_id?.trim()"
        class="grid gap-0.5 border-t pt-2 text-center opacity-70"
      >
        <p v-if="contacts.length">{{ contacts.join(' | ') }}</p>
        <p v-if="values.tax_id?.trim()">
          {{ t('settings.brand.fields.tax_id') }}: {{ values.tax_id.trim() }}
        </p>
      </div>
    </div>
  </div>
</template>
