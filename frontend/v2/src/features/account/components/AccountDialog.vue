<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAuthStore } from '@/features/auth/store'
import { formatDateTime } from '@/lib/format'
import { initialsOf } from '@/lib/initials'
import { accountKeys, getProfile } from '../api'
import AccountPreferences from './AccountPreferences.vue'
import AccountProfileForm from './AccountProfileForm.vue'

/**
 * Account settings, opened from the avatar menu: who you are (name, phone,
 * email, role, agency), and your preferences (language, theme).
 *
 * Changing the password is not offered yet: PUT /users/:id/password answers a
 * wrong current password with 401, which the API client takes for an expired
 * session and signs the person out. It comes once the backend answers 4xx
 * with a code. Until then "Forgot password?" on the sign-in page resets it.
 */
const open = defineModel<boolean>('open', { required: true })

const { t, locale } = useI18n()
const auth = useAuthStore()

const tab = ref('profile')
const profileDirty = ref(false)
const confirmingDiscard = ref(false)

const profile = useQuery({
  queryKey: accountKeys.profile,
  queryFn: ({ signal }) => getProfile(signal),
  enabled: open,
  // Always fresh when the dialog opens: someone else may have changed it.
  staleTime: 0,
})

// Each opening starts on the first tab, with nothing pending.
watch(open, (value) => {
  if (value) {
    tab.value = 'profile'
    profileDirty.value = false
  }
})

/** Closing with unsaved changes asks first. */
function onOpenChange(value: boolean) {
  if (!value && profileDirty.value) {
    confirmingDiscard.value = true
    return
  }
  open.value = value
}

function discardAndClose() {
  confirmingDiscard.value = false
  profileDirty.value = false
  open.value = false
}

const user = computed(() => auth.user)
const lastSignIn = computed(() =>
  profile.data.value?.last_login_at
    ? formatDateTime(profile.data.value.last_login_at, locale.value)
    : '',
)
const memberSince = computed(() =>
  profile.data.value?.created_at ? formatDateTime(profile.data.value.created_at, locale.value) : '',
)

const details = computed(() =>
  [
    { key: 'email', value: profile.data.value?.email ?? user.value?.email ?? '' },
    { key: 'role', value: user.value?.role?.name ?? '' },
    { key: 'agency', value: user.value?.agencyName ?? '' },
    { key: 'lastSignIn', value: lastSignIn.value },
    { key: 'memberSince', value: memberSince.value },
  ].filter((row) => row.value !== ''),
)
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[calc(100svh-2rem)] overflow-y-auto sm:max-w-lg"
      data-testid="account-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t('account.title') }}</DialogTitle>
        <DialogDescription>{{ t('account.description') }}</DialogDescription>
      </DialogHeader>

      <!-- Who is signed in. -->
      <div class="flex items-center gap-3 rounded-lg border bg-muted/40 p-3">
        <Avatar class="size-10 after:border-0" aria-hidden="true">
          <AvatarFallback class="bg-primary text-sm font-medium text-primary-foreground">
            {{ initialsOf(user?.fullName) }}
          </AvatarFallback>
        </Avatar>
        <div class="grid min-w-0 leading-tight">
          <span class="truncate font-medium" data-testid="account-name">{{ user?.fullName }}</span>
          <span class="truncate text-xs text-muted-foreground">{{ user?.email }}</span>
          <span
            v-if="user?.role?.name || user?.agencyName"
            class="truncate text-xs text-muted-foreground"
          >
            {{ [user?.role?.name, user?.agencyName].filter(Boolean).join(' · ') }}
          </span>
        </div>
      </div>

      <Tabs v-model="tab" class="grid gap-4">
        <TabsList class="w-full">
          <TabsTrigger value="profile" data-testid="account-tab-profile">
            {{ t('account.tabs.profile') }}
          </TabsTrigger>
          <TabsTrigger value="account" data-testid="account-tab-account">
            {{ t('account.tabs.account') }}
          </TabsTrigger>
          <TabsTrigger value="preferences" data-testid="account-tab-preferences">
            {{ t('account.tabs.preferences') }}
          </TabsTrigger>
        </TabsList>

        <!-- Kept mounted: switching tabs must not drop unsaved edits. -->
        <TabsContent value="profile" force-mount class="data-[state=inactive]:hidden">
          <div v-if="profile.isPending.value" class="grid gap-3" aria-busy="true">
            <span class="sr-only" role="status">{{ t('common.loading') }}</span>
            <Skeleton class="h-8 w-full" />
            <Skeleton class="h-8 w-full" />
            <Skeleton class="h-8 w-full" />
          </div>
          <div
            v-else-if="profile.isError.value"
            class="grid gap-3"
            data-testid="account-load-error"
          >
            <Alert variant="destructive" role="alert">
              <CircleAlert />
              <AlertDescription>{{ t('account.errors.loadFailed') }}</AlertDescription>
            </Alert>
            <Button type="button" variant="outline" @click="profile.refetch()">
              {{ t('common.retry') }}
            </Button>
          </div>
          <AccountProfileForm
            v-else-if="profile.data.value"
            :key="profile.data.value.id"
            :profile="profile.data.value"
            @update:dirty="profileDirty = $event"
          />
        </TabsContent>

        <TabsContent value="account">
          <dl class="grid gap-3 text-sm" data-testid="account-details">
            <div
              v-for="row in details"
              :key="row.key"
              class="grid gap-0.5 border-b pb-3 last:border-b-0 last:pb-0 sm:grid-cols-3 sm:gap-4"
            >
              <dt class="text-muted-foreground">{{ t(`account.details.${row.key}`) }}</dt>
              <dd class="font-medium break-words sm:col-span-2">{{ row.value }}</dd>
            </div>
          </dl>
          <p class="mt-4 text-sm text-muted-foreground">{{ t('account.details.managedBy') }}</p>
        </TabsContent>

        <TabsContent value="preferences">
          <AccountPreferences />
        </TabsContent>
      </Tabs>
    </DialogContent>
  </Dialog>

  <ConfirmActionDialog
    :open="confirmingDiscard"
    :title="t('common.leaveGuard.title')"
    :description="t('account.discardDescription')"
    :confirm-label="t('account.discard')"
    destructive
    @confirm="discardAndClose"
    @cancel="confirmingDiscard = false"
  />
</template>
