<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import PhoneInput from '@/components/PhoneInput.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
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
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { keepOpenOnToast, useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { focusFirstError } from '@/lib/focusFirstError'
import { toTypedSchema } from '@/lib/zodSchema'
import { teamKeys, updateMember } from '../api'
import { roleLabel, statusLabel } from '../display'
import { EDITABLE_STATUSES, editMemberSchema, memberChanges, sameSet } from '../edit'
import type { EditMemberForm } from '../edit'
import { memberErrorKey } from '../errors'
import type { ApiRole, MemberChanges, TeamMember } from '../types'

/** Edit a member's name, phone, roles and status. The email cannot change. */
const member = defineModel<TeamMember | null>('member', { required: true })
const props = defineProps<{
  roles: ApiRole[]
  /** May change roles (roles:assign). */
  canAssignRoles: boolean
  /** Why status and roles are locked: "self", "lastOwner", or not locked. */
  lock?: 'self' | 'lastOwner' | null
}>()

const { t, te } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()

/** Kept while the dialog closes, so its content does not blank out. */
const target = ref<TeamMember | null>(null)
const rolesEditable = computed(() => props.canAssignRoles && !props.lock && props.roles.length > 0)
/** Held roles that are not on offer (above the signed-in user's level): kept. */
const kept = computed(() =>
  (target.value?.account?.roles ?? []).filter(
    (held) => !props.roles.some((role) => role.id === held.id),
  ),
)
const statuses = computed(() => {
  const current = target.value?.status
  const offered: string[] = [...EDITABLE_STATUSES]
  return current && !offered.includes(current) ? [current, ...offered] : offered
})

const { handleSubmit, meta, isSubmitting, resetForm } = useForm<EditMemberForm>({
  validationSchema: computed(() =>
    toTypedSchema(
      editMemberSchema(
        target.value?.account?.phone ?? '',
        rolesEditable.value && !kept.value.length,
      ),
    ),
  ),
  keepValuesOnUnmount: true,
})

const save = useMutation({
  mutationFn: (input: { id: string; changes: MemberChanges }) =>
    updateMember(input.id, input.changes),
})
const errorKey = ref<string | null>(null)
const confirmDiscard = ref(false)

watch(
  member,
  (value) => {
    if (!value?.account) return
    target.value = value
    errorKey.value = null
    const { firstName, lastName, phone, roles } = value.account
    resetForm({
      values: {
        firstName,
        lastName,
        phone,
        status: value.status,
        roleIds: roles
          .map((role) => role.id)
          .filter((id) => props.roles.some((role) => role.id === id)),
      },
    })
  },
  { immediate: true },
)

const submit = handleSubmit(
  async (values) => {
    const current = target.value
    if (!current || save.isPending.value) return
    errorKey.value = null
    const keptIds = kept.value.map((role) => role.id)
    const form = rolesEditable.value
      ? values
      : { ...values, roleIds: (current.account?.roles ?? []).map((role) => role.id) }
    const changes = memberChanges(current, form, keptIds)
    if (props.lock) delete changes.status
    if (!Object.keys(changes).length) {
      member.value = null
      return
    }
    try {
      const saved = await save.mutateAsync({ id: current.id, changes })
      toast.success(t('team.edit.done', { email: current.email }))
      // The server only logs a role it could not remove: check what it kept.
      const roleIds = (saved?.roles ?? []).map((role) => role.id)
      if (changes.role_ids && !sameSet(changes.role_ids, roleIds))
        toast.warning(t('team.edit.rolesPartly'))
      if (current.id === auth.user?.id)
        auth.updateUser({ fullName: `${form.firstName.trim()} ${form.lastName.trim()}` })
      member.value = null
    } catch (error) {
      errorKey.value = memberErrorKey(error)
    }
    // Also after a failure: part of the change may have been saved.
    void queryClient.invalidateQueries({ queryKey: teamKeys.all })
  },
  () => focusFirstError(form.value),
)

const form = ref<HTMLFormElement | null>(null)
const leaving = useLeaveGuard(computed(() => !!member.value && meta.value.dirty))

function onOpenChange(value: boolean) {
  if (value || isSubmitting.value) return
  if (meta.value.dirty) confirmDiscard.value = true
  else member.value = null
}

function discard() {
  confirmDiscard.value = false
  member.value = null
}

function toggled(ids: string[], id: string, on: boolean) {
  return on ? [...ids, id] : ids.filter((other) => other !== id)
}
</script>

<template>
  <Dialog :open="!!member" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90dvh] grid-cols-1 overflow-y-auto overscroll-contain sm:max-w-lg"
      data-testid="edit-member-dialog"
      @interact-outside="keepOpenOnToast"
    >
      <DialogHeader>
        <DialogTitle>{{ t('team.edit.title') }}</DialogTitle>
        <DialogDescription>{{ t('team.edit.subtitle') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="edit-member-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form ref="form" class="grid min-w-0 gap-4" novalidate @submit="submit">
        <div class="grid gap-1.5">
          <Label for="edit-member-email">{{ t('team.edit.email') }}</Label>
          <Input id="edit-member-email" type="email" :model-value="target?.email" disabled />
          <p class="text-xs text-muted-foreground">{{ t('team.edit.emailReadOnly') }}</p>
        </div>

        <div class="grid items-start gap-3 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="firstName">
            <FormItem>
              <FormLabel>{{ t('team.edit.firstName') }}</FormLabel>
              <FormControl>
                <Input autocomplete="off" data-testid="edit-first-name" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="lastName">
            <FormItem>
              <FormLabel>{{ t('team.edit.lastName') }}</FormLabel>
              <FormControl>
                <Input autocomplete="off" data-testid="edit-last-name" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField v-slot="{ componentField }" name="phone">
          <FormItem>
            <FormLabel>{{ t('team.edit.phone') }}</FormLabel>
            <FormControl>
              <PhoneInput v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ value, handleChange }" name="roleIds">
          <FormItem>
            <fieldset class="grid gap-2" :disabled="!rolesEditable">
              <legend class="mb-2 text-sm font-medium">{{ t('team.edit.roles') }}</legend>
              <div v-if="kept.length" class="flex flex-wrap gap-1">
                <Badge v-for="role in kept" :key="role.id" variant="muted">
                  {{ roleLabel(t, te, role) }}
                </Badge>
              </div>
              <div class="grid gap-2 sm:grid-cols-2">
                <Label
                  v-for="role in roles"
                  :key="role.id"
                  class="flex items-center gap-2 font-normal"
                >
                  <Checkbox
                    :model-value="(value ?? []).includes(role.id)"
                    :disabled="!rolesEditable"
                    :data-testid="`edit-role-${role.slug}`"
                    @update:model-value="handleChange(toggled(value ?? [], role.id, !!$event))"
                  />
                  {{ roleLabel(t, te, role) }}
                </Label>
              </div>
            </fieldset>
            <p v-if="kept.length" class="text-xs text-muted-foreground">
              {{ t('team.edit.keptRoles') }}
            </p>
            <p v-if="!canAssignRoles" class="text-xs text-muted-foreground">
              {{ t('team.edit.noRolePermission') }}
            </p>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="status">
          <FormItem>
            <FormLabel>{{ t('team.edit.status') }}</FormLabel>
            <FormControl>
              <NativeSelect
                class="w-full"
                :disabled="!!lock"
                data-testid="edit-status"
                v-bind="componentField"
              >
                <NativeSelectOption v-for="status in statuses" :key="status" :value="status">
                  {{ statusLabel(t, te, status) }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
            <FormDescription v-if="lock">{{ t(`team.edit.lock.${lock}`) }}</FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            shape="pill"
            :disabled="isSubmitting"
            data-testid="edit-cancel"
            @click="onOpenChange(false)"
          >
            {{ t('team.edit.cancel') }}
          </Button>
          <Button type="submit" shape="pill" :disabled="isSubmitting" data-testid="edit-save">
            <LoaderCircle v-if="isSubmitting" class="animate-spin" />
            {{ t(isSubmitting ? 'team.edit.saving' : 'team.edit.save') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>

  <ConfirmLeaveDialog :open="leaving.open.value" @stay="leaving.stay" @leave="leaving.leave" />

  <ConfirmActionDialog
    :open="confirmDiscard"
    :title="t('common.leaveGuard.title')"
    :description="t('common.leaveGuard.description')"
    :confirm-label="t('team.edit.discard')"
    destructive
    @confirm="discard"
    @cancel="confirmDiscard = false"
  />
</template>
