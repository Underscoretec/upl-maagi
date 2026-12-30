<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { getOwnerGroup, ownerKeys } from '../../api'
import OwnerGroupMembers from './OwnerGroupMembers.vue'

/** One group, from the right: what it is, its members, and its actions in the footer. */
const props = defineProps<{ groupId: string; canEdit: boolean }>()
const emit = defineEmits<{ close: []; edit: []; archive: [] }>()
const { t } = useI18n()
const g = (key: string) => t(`owners.groups.${key}`)

const { data: group, isPending, isError, refetch } = useQuery({
  queryKey: computed(() => ownerKeys.group(props.groupId)),
  queryFn: ({ signal }) => getOwnerGroup(props.groupId, signal),
})
const editable = computed(() => props.canEdit && !!group.value && !group.value.is_system)
</script>

<template>
  <Sheet :open="true" @update:open="(open) => !open && emit('close')">
    <SheetContent class="flex w-full flex-col sm:max-w-xl" data-testid="group-sheet">
      <SheetHeader>
        <SheetTitle class="flex flex-wrap items-center gap-2">
          {{ group?.name ?? g('loading') }}
          <Badge v-if="group" variant="outline">{{ g(`types.${group.group_type}`) }}</Badge>
          <Badge v-if="group?.is_system" variant="secondary">{{ g('system') }}</Badge>
        </SheetTitle>
        <SheetDescription>{{ group?.description || g('noDescription') }}</SheetDescription>
      </SheetHeader>

      <div class="grid flex-1 content-start gap-5 overflow-y-auto px-4 pb-4">
        <div v-if="isPending" class="grid gap-2">
          <Skeleton class="h-10 rounded-lg" />
          <Skeleton class="h-32 rounded-lg" />
        </div>
        <Alert v-else-if="isError" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ g('errors.loadOne') }}
            <Button variant="outline" size="sm" @click="refetch()">{{ t('common.retry') }}</Button>
          </AlertDescription>
        </Alert>
        <OwnerGroupMembers v-else-if="group" :group="group" :can-edit="canEdit" />
      </div>

      <SheetFooter class="flex-row justify-end gap-2 border-t">
        <Button
          v-if="editable"
          type="button"
          variant="outline"
          class="text-destructive"
          data-testid="group-archive"
          @click="emit('archive')"
        >
          {{ g('archive') }}
        </Button>
        <Button v-if="editable" type="button" variant="outline" data-testid="group-edit" @click="emit('edit')">
          {{ g('edit') }}
        </Button>
        <Button type="button" @click="emit('close')">{{ g('close') }}</Button>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>
