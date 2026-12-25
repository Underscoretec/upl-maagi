<script setup lang="ts">
import { computed } from 'vue'
import { CalendarClock } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useAuthStore } from '@/features/auth/store'

/**
 * Temporary landing page for every workspace: proves sign-in, routing by
 * profile and the session work. Each workspace replaces it with its dashboard.
 */
const props = defineProps<{ workspace: 'admin' | 'agency' | 'owner' | 'renter' | 'vendor' }>()

const { t } = useI18n()
const auth = useAuthStore()

const details = computed(() =>
  [
    { label: 'workspace.email', value: auth.user?.email },
    { label: 'workspace.role', value: auth.user?.role?.name },
    { label: 'workspace.agency', value: auth.user?.agencyName },
  ].filter((row) => row.value),
)
</script>

<template>
  <div class="mx-auto grid w-full max-w-3xl gap-6 p-4 sm:p-6">
    <div>
      <p class="text-sm text-muted-foreground">{{ t(`workspace.names.${props.workspace}`) }}</p>
      <h1 class="text-2xl font-semibold tracking-tight" data-testid="workspace-welcome">
        {{ t('workspace.welcome', { name: auth.user?.fullName ?? '' }) }}
      </h1>
    </div>

    <!-- Platform admin has no menu: its pages are linked from here. -->
    <Button
      v-if="props.workspace === 'admin'"
      variant="outline"
      shape="pill"
      class="justify-self-start"
      as-child
    >
      <RouterLink :to="{ name: 'admin.schedules' }" data-testid="admin-schedules-link">
        <CalendarClock />
        {{ t('agency.nav.pages.schedules') }}
      </RouterLink>
    </Button>

    <Card>
      <CardHeader>
        <CardTitle>{{ t(`workspace.names.${props.workspace}`) }}</CardTitle>
        <CardDescription>{{ t('workspace.placeholder') }}</CardDescription>
      </CardHeader>
      <CardContent>
        <dl class="grid gap-3 text-sm sm:grid-cols-[max-content_1fr] sm:gap-x-6">
          <template v-for="row in details" :key="row.label">
            <dt class="text-muted-foreground">{{ t(row.label) }}</dt>
            <dd class="font-medium break-words">{{ row.value }}</dd>
          </template>
        </dl>
      </CardContent>
    </Card>
  </div>
</template>
