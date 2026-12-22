<script setup lang="ts">
import { BadgeCheck } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import AppLogo from '@/components/AppLogo.vue'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'

const { t } = useI18n()

const points = ['portfolio', 'leasing', 'finance'] as const
const year = new Date().getFullYear()
</script>

<!--
  Sign-in, password reset, invitations: two columns on wide screens. Left, what
  MAAGI is; right, the page's form on the plain background (no card). On small
  screens only the form shows, under the logo.
-->
<template>
  <div class="grid min-h-svh lg:grid-cols-2">
    <aside
      class="relative hidden overflow-hidden bg-primary text-primary-foreground lg:flex lg:flex-col lg:justify-between lg:p-10"
      data-testid="auth-aside"
    >
      <!-- Decoration only: soft rings in the corner. -->
      <div aria-hidden="true" class="pointer-events-none absolute inset-0">
        <div
          class="absolute -top-24 -right-24 size-96 rounded-full border border-primary-foreground/10"
        />
        <div
          class="absolute -top-8 -right-8 size-64 rounded-full border border-primary-foreground/10"
        />
        <div
          class="absolute -bottom-32 -left-32 size-[28rem] rounded-full bg-primary-foreground/5"
        />
      </div>

      <AppLogo class="relative [&>span]:bg-primary-foreground [&>span]:text-primary" />

      <div class="relative grid max-w-md gap-8">
        <div class="grid gap-3">
          <p class="text-sm font-medium text-primary-foreground/70">
            {{ t('auth.aside.eyebrow') }}
          </p>
          <h2 class="text-3xl leading-tight font-semibold tracking-tight text-balance">
            {{ t('auth.aside.title') }}
          </h2>
          <p class="text-primary-foreground/80">{{ t('auth.aside.lead') }}</p>
        </div>
        <ul class="grid gap-4">
          <li v-for="point in points" :key="point" class="flex gap-3">
            <BadgeCheck
              class="mt-0.5 size-5 shrink-0 text-primary-foreground/80"
              aria-hidden="true"
            />
            <span class="grid gap-0.5">
              <span class="font-medium">{{ t(`auth.aside.points.${point}.title`) }}</span>
              <span class="text-sm text-primary-foreground/70">
                {{ t(`auth.aside.points.${point}.body`) }}
              </span>
            </span>
          </li>
        </ul>
      </div>

      <p class="relative text-xs text-primary-foreground/60">
        {{ t('auth.aside.copyright', { year }) }}
      </p>
    </aside>

    <div class="flex min-h-svh flex-col bg-background">
      <header class="flex h-14 items-center justify-between gap-2 px-4 sm:px-6">
        <!-- The aside shows the logo on wide screens. -->
        <AppLogo class="lg:invisible" />
        <div class="flex items-center gap-1">
          <LanguageSwitcher />
          <ThemeToggle />
        </div>
      </header>
      <main class="flex flex-1 items-center justify-center px-4 pt-6 pb-14 sm:px-6">
        <div class="w-full max-w-sm">
          <RouterView />
        </div>
      </main>
    </div>
  </div>
</template>
