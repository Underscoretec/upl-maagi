<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import FormFieldControl from '@/components/FormFieldControl.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Spinner } from '@/components/ui/spinner'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { addOwnerGroupMembers, getOwnerGroup, listOwnerGroups, ownerKeys } from '../../api'

/**
 * "Add to group" for the ticked owners (maagi-ui's OwnerGroupDialog): owners
 * already in the group are skipped. Mounted only while open.
 */
const props = defineProps<{ ownerIds: string[] }>()
const emit = defineEmits<{ close: []; done: [] }>()
const { t } = useI18n()
const g = (key: string, params?: Record<string, unknown>, n?: number) =>
  t(`owners.groups.${key}`, params ?? {}, n ?? 1)
const toast = useToast()
const queryClient = useQueryClient()

const { data: groups, isPending } = useQuery({
  queryKey: ownerKeys.groups(),
  queryFn: ({ signal }) => listOwnerGroups(signal),
})
const options = computed(() =>
  (groups.value ?? []).filter((group) => !group.is_system).map((group) => ({ value: group.id, label: group.name })),
)

const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(
    z.object({ group_id: z.string().min(1, { error: 'owners.groups.errors.groupRequired' }) }),
  ),
  initialValues: { group_id: '' },
})
const failed = ref(false)
const submit = handleSubmit(async ({ group_id }) => {
  failed.value = false
  const group = groups.value?.find((item) => item.id === group_id)
  try {
    // The server would refuse an owner already in the group: leave those out.
    let members = new Set<string>()
    try {
      members = new Set(((await getOwnerGroup(group_id)).members ?? []).map((m) => m.owner_id))
    } catch {
      /* the add below still runs */
    }
    const todo = props.ownerIds.filter((id) => !members.has(id))
    // The server quietly skips owners already in the group: its count is the truth.
    const added = todo.length
      ? ((await addOwnerGroupMembers(group_id, todo)).added_count ?? todo.length)
      : 0
    const skipped = props.ownerIds.length - added
    const name = group?.name ?? ''
    if (added) toast.success(g('addedTo', { n: added, name }, added))
    if (skipped) toast.warning(g('alreadyIn', { n: skipped, name }, skipped))
    await queryClient.invalidateQueries({ queryKey: ownerKeys.groups() })
    emit('done')
  } catch {
    failed.value = true
  }
})
</script>

<template>
  <Dialog :open="true" @update:open="!isSubmitting && emit('close')">
    <DialogContent class="sm:max-w-md" data-testid="add-to-group-dialog">
      <DialogHeader>
        <DialogTitle>{{ g('addToGroup') }}</DialogTitle>
        <DialogDescription>{{ g('addToGroupHint', { n: ownerIds.length }, ownerIds.length) }}</DialogDescription>
      </DialogHeader>
      <form id="add-to-group-form" class="grid gap-4" novalidate @submit="submit">
        <Alert v-if="failed" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ g('errors.addFailed') }}</AlertDescription>
        </Alert>
        <p v-if="!isPending && !options.length" class="text-sm text-muted-foreground" data-testid="add-to-group-none">
          {{ g('noGroupsYet') }}
        </p>
        <FormFieldControl v-else name="group_id" :label="g('group')" :options="options" required />
      </form>
      <DialogFooter>
        <Button type="button" variant="outline" :disabled="isSubmitting" @click="emit('close')">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="add-to-group-form"
          :disabled="isSubmitting || !options.length"
          data-testid="add-to-group-save"
        >
          <Spinner v-if="isSubmitting" />
          {{ g('add') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
