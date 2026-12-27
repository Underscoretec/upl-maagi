<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api'
import { getPreferences, notificationKeys, resetPreferences, savePreferences } from '../api'
import { notificationErrorKey } from '../errors'
import PreferencesForm from './PreferencesForm.vue'

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const toast = useToast()
const client = useQueryClient()

const query = useQuery({
  queryKey: notificationKeys.preferences(),
  queryFn: ({ signal }) => getPreferences(signal),
  enabled: open,
  staleTime: 0,
  // Never show last time's choices while the current ones load.
  gcTime: 0,
})

/** 404: the server has none for this user yet; restoring defaults creates them. */
const notSet = computed(() => isApiError(query.error.value) && query.error.value.status === 404)
const hasSwitches = computed(() => Object.keys(query.data.value?.values ?? {}).length > 0)

/** Changes when the form must start again from the server's values. */
const version = shallowRef(0)
const dirty = shallowRef(false)
const errorKey = shallowRef<string | null>(null)
const confirming = shallowRef<'discard' | 'reset' | null>(null)

watch(open, () => {
  dirty.value = false
  errorKey.value = null
  confirming.value = null
})

const save = useMutation({
  mutationFn: (values: Record<string, boolean>) =>
    savePreferences({ ...query.data.value?.fields, ...values }),
  onSuccess: () => {
    toast.success(t('notifications.preferences.saved'))
    open.value = false
  },
  onError: (error) => (errorKey.value = notificationErrorKey(error, 'save')),
})

const reset = useMutation({
  mutationFn: resetPreferences,
  onSuccess: async () => {
    await client.resetQueries({ queryKey: notificationKeys.preferences() })
    version.value += 1
    dirty.value = false
    toast.success(t('notifications.preferences.resetDone'))
  },
  onError: (error) => (errorKey.value = notificationErrorKey(error, 'save')),
  onSettled: () => (confirming.value = null),
})

const pending = computed(() => save.isPending.value || reset.isPending.value)

function onSave(values: Record<string, boolean>) {
  errorKey.value = null
  if (!pending.value) save.mutate(values)
}

function onOpenChange(value: boolean) {
  if (!value && pending.value) return
  if (!value && dirty.value) {
    confirming.value = 'discard'
    return
  }
  open.value = value
}

function confirm() {
  if (confirming.value === 'reset') {
    errorKey.value = null
    reset.mutate()
  } else {
    open.value = false
  }
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[calc(100svh-2rem)] overflow-y-auto sm:max-w-md"
      data-testid="preferences-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t('notifications.preferences.title') }}</DialogTitle>
        <DialogDescription>{{ t('notifications.preferences.description') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <div v-if="query.isPending.value" class="grid gap-3" aria-busy="true">
        <span class="sr-only" role="status">{{ t('common.loading') }}</span>
        <Skeleton v-for="n in 4" :key="n" class="h-6 w-full" />
      </div>
      <div v-else-if="notSet" class="grid justify-items-start gap-3 text-sm">
        <p>{{ t('notifications.preferences.notSet') }}</p>
        <Button
          variant="outline"
          :disabled="pending"
          data-testid="preferences-create"
          @click="reset.mutate()"
        >
          {{ t('notifications.preferences.reset') }}
        </Button>
      </div>
      <div v-else-if="query.isError.value" class="grid justify-items-start gap-3 text-sm">
        <p role="alert">{{ t('notifications.preferences.loadFailed') }}</p>
        <Button variant="outline" data-testid="preferences-retry" @click="query.refetch()">
          {{ t('common.retry') }}
        </Button>
      </div>
      <p v-else-if="!hasSwitches" class="text-sm text-muted-foreground">
        {{ t('notifications.preferences.none') }}
      </p>
      <PreferencesForm
        v-else-if="query.data.value"
        :key="version"
        :values="query.data.value.values"
        :pending="pending"
        @save="onSave"
        @reset="confirming = 'reset'"
        @update:dirty="dirty = $event"
      />
    </DialogContent>
  </Dialog>

  <ConfirmActionDialog
    :open="confirming !== null"
    :title="
      t(confirming === 'reset' ? 'notifications.preferences.resetTitle' : 'common.leaveGuard.title')
    "
    :description="
      t(
        confirming === 'reset'
          ? 'notifications.preferences.resetDescription'
          : 'notifications.preferences.discardDescription',
      )
    "
    :confirm-label="
      t(
        confirming === 'reset'
          ? 'notifications.preferences.reset'
          : 'notifications.preferences.discard',
      )
    "
    :pending="reset.isPending.value"
    destructive
    @confirm="confirm"
    @cancel="confirming = null"
  />
</template>
