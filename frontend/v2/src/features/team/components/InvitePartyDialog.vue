<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormField } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { keepOpenOnToast, useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { teamKeys, type InviteResult } from '../api'
import { inviteErrorKey, teamErrorKey } from '../errors'
import { inviteFailureKey } from '../invite'
import { inviteParties, listInvitees, partyKeys, type InvitableParty } from '../parties'

/** Pick owners or renters who have no account, and invite them. */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  party: InvitableParty
  /** Emails whose invitation is already waiting, in lower case. */
  waiting: ReadonlySet<string>
}>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const eligible = useQuery({
  queryKey: partyKeys.eligible(props.party),
  queryFn: ({ signal }) => listInvitees(props.party, props.waiting, signal),
  enabled: open,
  // Read again each time: someone may have joined since.
  staleTime: 0,
  gcTime: 0,
})

const { handleSubmit, values, setFieldValue, resetForm } = useForm({
  validationSchema: toTypedSchema(z.object({ ids: z.array(z.string()).min(1) })),
  initialValues: { ids: [] as string[] },
})
const selected = computed(() => values.ids ?? [])

const search = ref('')
const fold = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()
const visible = computed(() => {
  const wanted = fold(search.value.trim())
  return (eligible.data.value ?? []).filter(
    (row) => !wanted || fold(`${row.name} ${row.email}`).includes(wanted),
  )
})
const allVisible = computed(
  () => visible.value.length > 0 && visible.value.every((r) => selected.value.includes(r.id)),
)

function selectAll(on: boolean) {
  const ids = visible.value.map((row) => row.id)
  setFieldValue(
    'ids',
    on
      ? [...new Set([...selected.value, ...ids])]
      : selected.value.filter((id) => !ids.includes(id)),
  )
}
const toggle = (id: string, on: boolean) =>
  setFieldValue(
    'ids',
    on ? [...selected.value, id] : selected.value.filter((other) => other !== id),
  )

const send = useMutation({
  mutationFn: (rows: { id: string; name: string; email: string }[]) =>
    inviteParties(props.party, rows),
})
const errorKey = ref<string | null>(null)
/** Who was refused, by name: the server names a renter only by id. */
const failed = ref<{ name: string; reason: string }[]>([])

watch(open, (isOpen) => {
  if (!isOpen) return
  search.value = ''
  errorKey.value = null
  failed.value = []
  resetForm()
})

const submit = handleSubmit(async ({ ids }) => {
  if (send.isPending.value) return
  errorKey.value = null
  const rows = (eligible.data.value ?? []).filter((row) => ids.includes(row.id))
  let result: InviteResult
  try {
    result = await send.mutateAsync(rows)
  } catch (error) {
    errorKey.value = inviteErrorKey(error)
    return
  }
  if (result.successful.length)
    toast.success(t('team.inviteDialog.sentMany', result.successful.length))
  void queryClient.invalidateQueries({ queryKey: teamKeys.all })
  if (!result.failed.length) {
    open.value = false
    return
  }
  failed.value = result.failed.map(({ target, error }) => {
    const row = rows.find((r) => r.id === target || r.email.toLowerCase() === target.toLowerCase())
    return { name: row?.name ?? target, reason: error }
  })
})

function onOpenChange(value: boolean) {
  if (!value && !send.isPending.value) open.value = false
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90dvh] grid-cols-1 overflow-y-auto overscroll-contain sm:max-w-lg"
      data-testid="invite-party-dialog"
      @interact-outside="keepOpenOnToast"
    >
      <DialogHeader>
        <DialogTitle>{{ t(`team.party.invite.${party}`) }}</DialogTitle>
        <DialogDescription>{{ t('team.party.selector.subtitle') }}</DialogDescription>
      </DialogHeader>

      <template v-if="failed.length">
        <Alert variant="destructive" role="alert" data-testid="invite-party-failed">
          <CircleAlert />
          <AlertTitle>{{ t('team.inviteDialog.failedTitle', failed.length) }}</AlertTitle>
          <AlertDescription>
            <ul class="grid gap-1">
              <li v-for="row in failed" :key="row.name" class="break-words">
                <span class="font-medium">{{ row.name }}</span
                >: {{ t(inviteFailureKey(row.reason)) }}
              </li>
            </ul>
          </AlertDescription>
        </Alert>
        <DialogFooter>
          <Button shape="pill" @click="open = false">{{ t('team.inviteDialog.close') }}</Button>
        </DialogFooter>
      </template>

      <form v-else class="grid min-w-0 gap-3" novalidate @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>
        <Alert v-if="eligible.isError.value" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            <span>{{ t(teamErrorKey(eligible.error.value)) }}</span>
            <Button type="button" variant="outline" size="sm" @click="eligible.refetch()">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>

        <Input
          v-model="search"
          type="search"
          name="search"
          autocomplete="off"
          :aria-label="t('team.filters.search')"
          :placeholder="t('team.filters.searchPlaceholder')"
          data-testid="party-search"
        />

        <div v-if="eligible.isPending.value" class="grid gap-2" aria-busy="true">
          <Skeleton v-for="n in 4" :key="n" class="h-10 w-full" />
        </div>
        <p
          v-else-if="eligible.data.value && !visible.length"
          class="py-6 text-center text-sm text-muted-foreground"
        >
          {{ t('team.party.selector.empty') }}
        </p>
        <FormField v-else-if="eligible.data.value" name="ids">
          <Label class="flex items-center gap-2 px-3 font-normal">
            <Checkbox
              :model-value="allVisible"
              data-testid="party-select-all"
              @update:model-value="selectAll(!!$event)"
            />
            {{ t('team.party.selector.selectAll') }}
          </Label>
          <ul class="grid max-h-72 divide-y overflow-y-auto overscroll-contain rounded-lg border">
            <li v-for="row in visible" :key="row.id">
              <Label class="flex cursor-pointer items-center gap-3 p-3 font-normal">
                <Checkbox
                  :model-value="selected.includes(row.id)"
                  data-testid="party-option"
                  @update:model-value="toggle(row.id, !!$event)"
                />
                <span class="grid min-w-0">
                  <span class="truncate font-medium">{{ row.name }}</span>
                  <span class="truncate text-xs text-muted-foreground">{{ row.email }}</span>
                </span>
              </Label>
            </li>
          </ul>
        </FormField>

        <p class="text-sm text-muted-foreground" role="status">
          {{ t('team.party.selector.selected', { count: selected.length }) }}
        </p>
        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            shape="pill"
            :disabled="send.isPending.value"
            @click="onOpenChange(false)"
          >
            {{ t('team.inviteDialog.cancel') }}
          </Button>
          <Button
            type="submit"
            shape="pill"
            :disabled="send.isPending.value || !selected.length"
            data-testid="party-send"
          >
            <LoaderCircle v-if="send.isPending.value" class="animate-spin" />
            {{ t(send.isPending.value ? 'team.inviteDialog.sending' : 'team.inviteDialog.send') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
