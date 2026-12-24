<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import type { z } from 'zod'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import ProgressSteps from '@/components/ProgressSteps.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import {
  TagsInput,
  TagsInputInput,
  TagsInputItem,
  TagsInputItemDelete,
  TagsInputItemText,
} from '@/components/ui/tags-input'
import { Textarea } from '@/components/ui/textarea'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { keepOpenOnToast, useToast } from '@/composables/useToast'
import { focusFirstError } from '@/lib/focusFirstError'
import { toTypedSchema } from '@/lib/zodSchema'
import { inviteStaff, teamKeys, type InviteResult } from '../api'
import { roleLabel } from '../display'
import { inviteErrorKey } from '../errors'
import {
  INVITE_STEPS,
  inviteFailureKey,
  inviteSchemas,
  isEmail,
  parseEmails,
  splitEntries,
  type InviteForm,
  type InvitePerson,
} from '../invite'
import type { ApiRole } from '../types'
import InvitePeopleStep from './InvitePeopleStep.vue'

/** Invite staff in four steps: addresses, roles, message, review. */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ roles: ApiRole[] }>()

const { t, te } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const stepIndex = ref(0)
const step = computed(() => INVITE_STEPS[stepIndex.value]!)
const steps = computed(() =>
  INVITE_STEPS.map((id) => ({ id, label: t(`team.inviteDialog.steps.${id}`) })),
)

const empty = (): InviteForm => ({ emails: '', message: '', people: [] })
const { values, validate, setFieldValue, resetForm, setErrors } = useForm<InviteForm>({
  // Each step's schema checks its own part of the form.
  validationSchema: computed(() =>
    toTypedSchema(inviteSchemas[step.value] as unknown as z.ZodType<unknown, InviteForm>),
  ),
  initialValues: empty(),
  // A step's fields unmount when the next one shows.
  keepValuesOnUnmount: true,
})

const parsed = computed(() => parseEmails(values.emails ?? ''))
const entries = computed(() => [...new Set(splitEntries(values.emails ?? ''))])
const setEntries = (list: string[]) =>
  setFieldValue('emails', [...new Set(list.flatMap(splitEntries))].join('\n'))
/** A click on the box's empty space goes to the typing field. */
function focusEntry(event: MouseEvent) {
  if (event.target === event.currentTarget)
    (event.currentTarget as HTMLElement).querySelector('input')?.focus()
}
const people = computed<InvitePerson[]>(() => values.people ?? [])

const send = useMutation({ mutationFn: inviteStaff })
const errorKey = ref<string | null>(null)
/** The addresses the server refused, shown until tried again or closed. */
const failed = ref<InviteResult['failed']>([])
const confirmDiscard = ref(false)

watch(open, (isOpen) => {
  if (!isOpen) return
  stepIndex.value = 0
  errorKey.value = null
  failed.value = []
  resetForm({ values: empty() })
})

/** One row per address, keeping what was already chosen for it. */
function preparePeople() {
  const chosen = new Map(people.value.map((person) => [person.email, person]))
  setFieldValue(
    'people',
    parsed.value.valid.map(
      (email) =>
        chosen.get(email) ?? { email, firstName: '', lastName: '', role: '', locale: 'en' },
    ),
    false,
  )
}

function goTo(index: number) {
  stepIndex.value = index
  errorKey.value = null
  setErrors({})
}

async function next() {
  const { valid } = await validate()
  if (!valid) return focusFirstError(form.value)
  if (step.value === 'emails') preparePeople()
  goTo(stepIndex.value + 1)
}

/** Keeps the typed addresses in step, so going back does not bring one back. */
function keep(left: InvitePerson[]) {
  setFieldValue('people', left, false)
  setFieldValue('emails', left.map((person) => person.email).join('\n'), false)
}

const remove = (index: number) => keep(people.value.filter((_, n) => n !== index))

async function submit() {
  if (send.isPending.value || !people.value.length) return
  errorKey.value = null
  let result: InviteResult
  try {
    result = await send.mutateAsync(people.value)
  } catch (error) {
    errorKey.value = inviteErrorKey(error)
    return
  }
  const sent = result.successful
  if (sent.length === 1) toast.success(t('team.inviteDialog.sentOne', { email: sent[0]!.target }))
  else if (sent.length > 1) toast.success(t('team.inviteDialog.sentMany', sent.length))
  if (result.unsent.length)
    toast.warning(t('team.inviteDialog.unsent', { list: result.unsent.join(', ') }))
  void queryClient.invalidateQueries({ queryKey: teamKeys.all })
  if (result.failed.length) failed.value = result.failed
  else open.value = false
}

/** Back to the roles, with only the refused addresses. */
function retryFailed() {
  const refused = new Set(failed.value.map((row) => row.target.toLowerCase()))
  keep(people.value.filter((person) => refused.has(person.email)))
  failed.value = []
  goTo(INVITE_STEPS.indexOf('roles'))
}

function onOpenChange(value: boolean) {
  if (value || send.isPending.value) return
  if (typed() && !failed.value.length) confirmDiscard.value = true
  else open.value = false
}

function discard() {
  confirmDiscard.value = false
  open.value = false
}

const form = ref<HTMLFormElement | null>(null)
const typed = () => !!(values.emails?.trim() || values.message?.trim())
// Browser back or closing the tab would lose what was typed.
const leaving = useLeaveGuard(computed(() => open.value && typed() && !failed.value.length))

const fullName = (person: InvitePerson) =>
  `${person.firstName} ${person.lastName}`.trim() || t('team.inviteDialog.noName')
const roleName = (slug: string) =>
  roleLabel(t, te, props.roles.find((role) => role.slug === slug) ?? { slug })
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90dvh] grid-cols-1 overflow-y-auto overscroll-contain sm:max-w-2xl"
      data-testid="invite-dialog"
      @interact-outside="keepOpenOnToast"
    >
      <DialogHeader>
        <DialogTitle>{{ t('team.inviteDialog.title') }}</DialogTitle>
        <DialogDescription>{{ t('team.inviteDialog.subtitle') }}</DialogDescription>
      </DialogHeader>

      <template v-if="failed.length">
        <Alert variant="destructive" role="alert" data-testid="invite-failed">
          <CircleAlert />
          <AlertTitle>{{ t('team.inviteDialog.failedTitle', failed.length) }}</AlertTitle>
          <AlertDescription>
            <ul class="grid gap-1">
              <li v-for="row in failed" :key="row.target" class="break-words">
                <span class="font-medium">{{ row.target }}</span
                >: {{ t(inviteFailureKey(row.error)) }}
              </li>
            </ul>
          </AlertDescription>
        </Alert>
        <DialogFooter>
          <Button variant="outline" shape="pill" data-testid="invite-close" @click="open = false">
            {{ t('team.inviteDialog.close') }}
          </Button>
          <Button shape="pill" data-testid="invite-retry" @click="retryFailed">
            {{ t('team.inviteDialog.retry') }}
          </Button>
        </DialogFooter>
      </template>

      <form v-else ref="form" class="grid min-w-0 gap-4" novalidate @submit.prevent="next">
        <ProgressSteps
          :label="t('team.inviteDialog.progress')"
          :current="stepIndex"
          :steps="steps"
        />

        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="invite-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <FormField v-if="step === 'emails'" v-slot="{ errorMessage }" name="emails">
          <FormItem>
            <div class="flex items-baseline justify-between gap-3">
              <FormLabel class="data-[error=true]:text-foreground">
                {{ t('team.inviteDialog.emailsLabel') }}
              </FormLabel>
              <span class="text-xs text-muted-foreground tabular-nums" role="status">
                <template v-if="parsed.valid.length">
                  {{ t('team.inviteDialog.found', parsed.valid.length) }}
                </template>
              </span>
            </div>
            <FormControl>
              <!-- One chip per address: Enter, a comma, a space or a paste adds them. -->
              <TagsInput
                :model-value="entries"
                :delimiter="/[\s,;]+/"
                add-on-paste
                add-on-blur
                add-on-tab
                class="max-h-48 min-h-24 cursor-text content-start items-start gap-1.5 overflow-y-auto p-2"
                @update:model-value="setEntries($event.map(String))"
                @click="focusEntry"
              >
                <TagsInputItem
                  v-for="entry in entries"
                  :key="entry"
                  :value="entry"
                  class="h-7 max-w-full gap-1 pl-2"
                  :class="!isEmail(entry) && 'bg-destructive/10 text-destructive'"
                  data-testid="invite-chip"
                >
                  <CircleAlert
                    v-if="!isEmail(entry)"
                    class="size-3.5 shrink-0"
                    aria-hidden="true"
                  />
                  <TagsInputItemText class="truncate px-0" />
                  <TagsInputItemDelete
                    class="rounded-sm p-0.5 hover:bg-foreground/10"
                    :aria-label="t('team.inviteDialog.remove', { email: entry })"
                  />
                </TagsInputItem>
                <TagsInputInput
                  class="h-7 min-w-48"
                  type="text"
                  inputmode="email"
                  spellcheck="false"
                  :aria-invalid="!!errorMessage"
                  :placeholder="entries.length ? '' : t('team.inviteDialog.emailsPlaceholder')"
                  data-testid="invite-emails"
                />
              </TagsInput>
            </FormControl>
            <FormMessage />
            <p v-if="parsed.rejected.length" class="text-sm text-destructive">
              {{ t('team.inviteDialog.rejected', parsed.rejected.length) }}
            </p>
            <FormDescription v-if="!errorMessage && !parsed.rejected.length">
              {{ t('team.inviteDialog.emailsHelp') }}
            </FormDescription>
          </FormItem>
        </FormField>

        <template v-else-if="step === 'roles'">
          <Alert v-if="!roles.length" variant="destructive" role="alert">
            <CircleAlert />
            <AlertDescription>{{ t('team.inviteDialog.noRoles') }}</AlertDescription>
          </Alert>
          <InvitePeopleStep :people="people" :roles="props.roles" @remove="remove" />
        </template>

        <FormField v-else-if="step === 'message'" v-slot="{ componentField }" name="message">
          <FormItem>
            <FormLabel>{{ t('team.inviteDialog.messageLabel') }}</FormLabel>
            <FormControl>
              <Textarea
                rows="5"
                maxlength="1000"
                :placeholder="t('team.inviteDialog.messagePlaceholder')"
                data-testid="invite-message"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription>{{ t('team.inviteDialog.messageHelp') }}</FormDescription>
          </FormItem>
        </FormField>

        <div v-else class="grid gap-3" data-testid="invite-review">
          <p class="text-sm font-medium">{{ t('team.inviteDialog.ready', people.length) }}</p>
          <ul class="grid divide-y rounded-lg border">
            <li v-for="person in people" :key="person.email" class="grid gap-0.5 p-3 text-sm">
              <span class="font-medium break-words">{{ person.email }}</span>
              <span class="text-muted-foreground">
                {{ fullName(person) }} • {{ roleName(person.role) }} •
                {{ person.locale.toUpperCase() }}
              </span>
            </li>
          </ul>
          <div v-if="values.message?.trim()" class="rounded-lg bg-muted/50 p-3 text-sm">
            <p class="text-xs font-medium">{{ t('team.inviteDialog.customMessage') }}</p>
            <p class="break-words whitespace-pre-line">{{ values.message }}</p>
          </div>
        </div>

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            shape="pill"
            :disabled="send.isPending.value"
            data-testid="invite-back"
            @click="stepIndex ? goTo(stepIndex - 1) : onOpenChange(false)"
          >
            {{ t(stepIndex ? 'team.inviteDialog.back' : 'team.inviteDialog.cancel') }}
          </Button>
          <!-- Keyed: the click on "Next" must not land on the button that replaces it. -->
          <Button
            v-if="step !== 'review'"
            key="next"
            type="submit"
            shape="pill"
            :disabled="step === 'roles' && !roles.length"
            data-testid="invite-next"
          >
            {{ t('team.inviteDialog.next') }}
          </Button>
          <Button
            v-else
            key="send"
            type="button"
            shape="pill"
            :disabled="send.isPending.value"
            data-testid="invite-send"
            @click="submit"
          >
            <LoaderCircle v-if="send.isPending.value" class="animate-spin" />
            {{ t(send.isPending.value ? 'team.inviteDialog.sending' : 'team.inviteDialog.send') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>

  <ConfirmLeaveDialog :open="leaving.open.value" @stay="leaving.stay" @leave="leaving.leave" />

  <ConfirmActionDialog
    :open="confirmDiscard"
    :title="t('team.inviteDialog.discard.title')"
    :description="t('team.inviteDialog.discard.description')"
    :confirm-label="t('team.inviteDialog.discard.confirm')"
    destructive
    @confirm="discard"
    @cancel="confirmDiscard = false"
  />
</template>
