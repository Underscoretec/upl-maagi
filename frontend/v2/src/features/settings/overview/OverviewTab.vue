<script setup lang="ts">
import { computed } from 'vue'
import { Building2, ChevronRight, CircleAlert, Lock, Palette, Pencil, Workflow } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import { countryByIso, countryName } from '@/lib/countries'

/** The settings landing page: one card per section, and what is known about the agency. */
const { t, locale } = useI18n()

// One card per tab; a new section is added here and to the tabs.
const AREAS = [
  { name: 'brand', icon: Palette },
  { name: 'workflows', icon: Workflow },
] as const

const agency = useCurrentAgency()

// The country's name in the reader's language; a code the app has no name for stays a code.
const country = computed(() => {
  const code = agency.data.value?.country?.toUpperCase()
  const known = countryByIso(code)
  return {
    name: known ? countryName(known, locale.value) : (code ?? ''),
    flag: known?.flag,
  }
})

/** A language named in itself ("Français"), as in the old app. */
function languageName(code: string) {
  try {
    const name = new Intl.DisplayNames([code], { type: 'language' }).of(code) ?? code
    return name.charAt(0).toLocaleUpperCase(code) + name.slice(1)
  } catch {
    return code // not a language tag
  }
}

const defaults = computed(() => {
  const data = agency.data.value
  const language = data?.localization?.primary_language
  return [
    { key: 'currency', value: data?.currency || data?.localization?.currency },
    { key: 'timezone', value: data?.localization?.timezone },
    { key: 'language', value: language && languageName(language) },
  ]
})
</script>

<template>
  <div class="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_20rem]">
    <!-- Three across, as in the old app: later sections take the free places. -->
    <ul class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      <li v-for="{ name, icon } in AREAS" :key="name" class="flex">
        <RouterLink
          :to="{ query: { tab: name } }"
          class="group flex min-h-56 w-full flex-col rounded-xl border bg-card p-6 shadow-sm transition-[border-color,box-shadow] outline-none hover:border-primary/40 hover:shadow-md focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
          :data-testid="`settings-area-${name}`"
        >
          <span
            class="mb-5 flex size-12 items-center justify-center rounded-xl bg-primary/10 text-primary"
          >
            <component :is="icon" class="size-5" aria-hidden="true" />
          </span>
          <span class="text-base font-semibold">{{ t(`settings.tabs.${name}`) }}</span>
          <span class="mt-2 flex-1 text-sm leading-relaxed text-muted-foreground">
            {{ t(`settings.overview.areas.${name}`) }}
          </span>
          <ChevronRight
            class="mt-4 size-4 self-end text-muted-foreground/60 transition-[translate,color] group-hover:translate-x-0.5 group-hover:text-primary motion-reduce:transition-none"
            aria-hidden="true"
          />
        </RouterLink>
      </li>
    </ul>

    <aside class="grid gap-4">
      <Alert v-if="agency.isError.value && !agency.data.value" variant="destructive" role="alert">
        <CircleAlert aria-hidden="true" />
        <AlertDescription class="grid justify-items-start gap-2">
          {{ t('settings.overview.loadError') }}
          <Button type="button" variant="outline" size="sm" @click="agency.refetch()">
            {{ t('settings.overview.retry') }}
          </Button>
        </AlertDescription>
      </Alert>

      <template v-else-if="agency.isPending.value">
        <Skeleton class="h-44" />
        <Skeleton class="h-60" />
      </template>

      <template v-else>
        <Card data-testid="overview-agency">
          <CardHeader>
            <CardTitle class="flex items-center gap-2">
              <Building2 class="size-5 text-primary" aria-hidden="true" />
              <h2>{{ t('settings.overview.agency.title') }}</h2>
            </CardTitle>
          </CardHeader>
          <CardContent class="grid gap-4">
            <div class="grid gap-1">
              <p class="text-sm font-semibold break-words">{{ agency.data.value?.name || '—' }}</p>
              <CardDescription>{{ t('settings.overview.agency.summary') }}</CardDescription>
            </div>
            <Button as-child variant="outline" class="min-h-11 sm:min-h-9">
              <RouterLink :to="{ query: { tab: 'brand' } }">
                <Pencil aria-hidden="true" />
                {{ t('settings.overview.agency.edit') }}
              </RouterLink>
            </Button>
          </CardContent>
        </Card>

        <Card data-testid="overview-country">
          <CardHeader>
            <CardTitle class="flex items-center gap-2">
              <span v-if="country.flag" aria-hidden="true">{{ country.flag }}</span>
              <h2>
                {{ t('settings.overview.country.title')
                }}<template v-if="country.name"> · {{ country.name }}</template>
              </h2>
            </CardTitle>
          </CardHeader>
          <CardContent>
            <dl class="divide-y text-sm">
              <div v-for="row in defaults" :key="row.key" class="flex justify-between gap-3 py-2.5">
                <dt class="text-muted-foreground">
                  {{ t(`settings.overview.country.${row.key}`) }}
                </dt>
                <dd class="text-right font-semibold break-all">{{ row.value || '—' }}</dd>
              </div>
              <div class="flex items-center justify-between gap-3 py-2.5">
                <dt class="text-muted-foreground">
                  {{ t('settings.overview.country.regulatory') }}
                </dt>
                <dd>
                  <Badge variant="secondary">
                    <Lock aria-hidden="true" />
                    {{ t('settings.overview.country.locked') }}
                  </Badge>
                </dd>
              </div>
            </dl>
          </CardContent>
        </Card>
      </template>
    </aside>
  </div>
</template>
