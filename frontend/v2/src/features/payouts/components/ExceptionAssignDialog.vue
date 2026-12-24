<script setup lang="ts">
import { computed } from 'vue'
import { LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { toTypedSchema } from '@/lib/zodSchema'
import { exceptionAssignSchema, type ExceptionAssignValues } from '../schemas'
import type { TeamMember } from '../types'

/**
 * Reassign one or several items: to me, a team member, or back to the agency
 * queue. The panel closes it, sends the PATCHes (one per item) and says how
 * it went in a toast.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  count: number
  /** Who handles them now, when it is one person. */
  current: string | null
  members: readonly TeamMember[]
  me: string
  pending: boolean
}>()
const emit = defineEmits<{ submit: [assigneeId: string | null] }>()

const { t } = useI18n()

/** reka's Select has no empty value: the agency queue is a value of its own. */
const QUEUE = '__queue__'
const others = computed(() => props.members.filter((m) => m.id !== props.me))

const { handleSubmit } = useForm({
  validationSchema: toTypedSchema(exceptionAssignSchema),
  initialValues: { assignee: props.current || QUEUE },
})
const onOpenChange = (value: boolean) => {
  if (!props.pending) open.value = value
}
const onSubmit = handleSubmit(({ assignee }: ExceptionAssignValues) => {
  if (props.pending) return
  emit('submit', assignee === QUEUE ? null : assignee)
})
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-sm" data-testid="approvals-assign-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('payouts.approvals.assign.title', { count }, count) }}</DialogTitle>
        <DialogDescription>{{ t('payouts.approvals.assign.description') }}</DialogDescription>
      </DialogHeader>

      <form
        id="approvals-assign-form"
        class="grid gap-4"
        novalidate
        data-testid="approvals-assign-form"
        @submit="onSubmit"
      >
        <FormField v-slot="{ componentField }" name="assignee">
          <FormItem>
            <FormLabel>{{ t('payouts.approvals.table.assignee') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="approvals-assign-to">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem :value="QUEUE">{{ t('payouts.approvals.agencyQueue') }}</SelectItem>
                <SelectItem v-if="me" :value="me">{{ t('payouts.approvals.me') }}</SelectItem>
                <SelectItem v-for="m in others" :key="m.id" :value="m.id">
                  {{ m.name }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button
          variant="outline"
          shape="pill"
          class="px-5"
          :disabled="pending"
          @click="open = false"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="approvals-assign-form"
          shape="pill"
          class="px-5"
          :disabled="pending"
          data-testid="approvals-assign-save"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t('payouts.approvals.assign.save') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
