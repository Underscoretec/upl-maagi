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
import { FormControl, FormDescription, FormField, FormItem, FormLabel } from '@/components/ui/form'
import { Textarea } from '@/components/ui/textarea'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { keepOpenOnToast, useToast } from '@/composables/useToast'
import { LOCALE_NAMES } from '@/i18n'
import { focusFirstError } from '@/lib/focusFirstError'
import { toTypedSchema } from '@/lib/zodSchema'
import { inviteStaff, teamKeys, type InviteResult } from '../api'
import { roleLabel } from '../display'
import { inviteErrorKey } from '../errors'
import {
  INVITE_STEPS,
  inviteFailureKey,
  inviteSchemas,
  parseEmails,
  splitEntries,
  type InviteForm,
  type InvitePerson,
} from '../invite'
import type { ApiRole } from '../types'
import InviteEmailsStep from './InviteEmailsStep.vue'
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
const people = computed<InvitePerson[]>(() => values.people ?? [])

const send = useMutation({ mutationFn: inviteStaff })
const errorKey = ref<string | null>(null)
/** The addresses the server refused, shown until tried again or closed. */
const failed = ref<InviteResult['failed']>([])
const confirmDiscard = ref(false)
/** An address being typed, not yet in the list. */
const draft = ref('')

watch(open, (isOpen) => {
  if (!isOpen) return
  stepIndex.value = 0
  errorKey.value = null
  failed.value = []
  draft.value = ''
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
  if (step.value === 'emails' && draft.value.trim()) {
    setEntries([...entries.value, draft.value])
    draft.value = ''
  }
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
const typed = () => [values.emails, values.message, draft.value].some((text) => text?.trim())
// Browser back or closing the tab would lose what was typed.
const leaving = useLeaveGuard(computed(() => open.value && typed() && !failed.value.length))

const fullName = (person: InvitePerson) =>
  `${person.firstName} ${person.lastName}`.trim() || t('team.inviteDialog.noName')
const languageName = (code: string) => LOCALE_NAMES[code as keyof typeof LOCALE_NAMES] ?? code
const roleName = (slug: string) =>
  roleLabel(t, te, props.roles.find((role) => role.slug === slug) ?? { slug })
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90dvh] grid-cols-1 overflow-y-auto overscroll-contain sm:max-w-xl"
      data-testid="invite-dialog"
      @interact-outside="keepOpenOnToast"
    >
      <DialogHeader>
        <DialogTitle>{{ t('team.inviteDialog.title') }}</DialogTitle>
        <DialogDescription class="sr-only">{{ t('team.inviteDialog.subtitle') }}</DialogDescription>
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

      <form
        v-else
        ref="form"
        class="flex min-w-0 flex-col gap-5 sm:min-h-128"
        novalidate
        @submit.prevent="next"
      >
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
          <InviteEmailsStep
            v-model:draft="draft"
            :entries="entries"
            :invalid="!!errorMessage"
            @change="setEntries"
          />
        </FormField>

        <template v-else-if="step === 'roles'">
          <Alert v-if="!roles.length" variant="destructive" role="alert">
            <CircleAlert />
            <AlertDescription>{{ t('team.inviteDialog.noRoles') }}</AlertDescription>
          </Alert>
          <InvitePeopleStep :people="people" :roles="props.roles" @remove="remove" />
        </template>

        <div v-else-if="step === 'message'" class="grid gap-4">
          <FormField v-slot="{ componentField }" name="message">
            <FormItem>
              <FormLabel>{{ t('team.inviteDialog.messageLabel') }}</FormLabel>
              <FormControl>
                <Textarea
                  rows="7"
                  maxlength="1000"
                  :placeholder="t('team.inviteDialog.messagePlaceholder')"
                  data-testid="invite-message"
                  v-bind="componentField"
                />
              </FormControl>
              <FormDescription class="text-right tabular-nums">
                {{ values.message?.length ?? 0 }} / 1000
              </FormDescription>
            </FormItem>
          </FormField>
          <div class="rounded-lg border border-warning/40 bg-warning/10 p-4 text-sm">
            <p>
              <span class="font-semibold">{{ t('team.inviteDialog.optional') }}</span>
              {{ t('team.inviteDialog.leaveBlank') }}
            </p>
            <p class="text-muted-foreground">{{ t('team.inviteDialog.messageHelp') }}</p>
          </div>
        </div>

        <div v-else class="grid gap-3" data-testid="invite-review">
          <div class="grid gap-1 rounded-lg border p-4">
            <p class="font-medium">{{ t('team.inviteDialog.readyTitle') }}</p>
            <p class="text-muted-foreground">{{ t('team.inviteDialog.ready', people.length) }}</p>
          </div>
          <ul class="grid max-h-60 gap-3 overflow-y-auto">
            <li
              v-for="person in people"
              :key="person.email"
              class="grid gap-1 rounded-lg border p-4"
            >
              <p class="font-medium break-words">{{ person.email }}</p>
              <p class="flex flex-wrap gap-x-2 text-muted-foreground">
                <span>{{ fullName(person) }}</span>
                <span aria-hidden="true">|</span>
                <span>{{ roleName(person.role) }}</span>
                <span aria-hidden="true">|</span>
                <span>{{ languageName(person.locale) }}</span>
              </p>
            </li>
          </ul>
          <div class="grid gap-1 rounded-lg border p-4">
            <p class="font-medium">{{ t('team.inviteDialog.customMessage') }}</p>
            <p
              class="max-h-32 overflow-y-auto break-words whitespace-pre-line text-muted-foreground"
            >
              {{ values.message?.trim() || t('team.inviteDialog.standardMessage') }}
            </p>
          </div>
        </div>

        <DialogFooter class="mt-auto border-t-0 bg-transparent">
          <Button
            v-if="stepIndex"
            type="button"
            variant="outline"
            shape="pill"
            class="sm:mr-auto"
            :disabled="send.isPending.value"
            data-testid="invite-back"
            @click="goTo(stepIndex - 1)"
          >
            {{ t('team.inviteDialog.back') }}
          </Button>
          <Button
            type="button"
            variant="outline"
            shape="pill"
            :disabled="send.isPending.value"
            data-testid="invite-cancel"
            @click="onOpenChange(false)"
          >
            {{ t('team.inviteDialog.cancel') }}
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
