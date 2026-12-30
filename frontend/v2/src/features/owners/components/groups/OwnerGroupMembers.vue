<script setup lang="ts">
import { computed, ref } from 'vue'
import { X } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import SearchPicker from '@/components/SearchPicker.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { useServerSearch } from '@/composables/useServerSearch'
import { useToast } from '@/composables/useToast'
import { addOwnerGroupMembers, listOwners, ownerKeys, removeOwnerGroupMember } from '../../api'
import { ownerDisplayName } from '../../display'
import type { ApiOwner, OwnerGroup } from '../../types'

/** A group's members: add owners (picked, then added together) and remove them. */
const props = defineProps<{ group: OwnerGroup; canEdit: boolean }>()
const { t, te } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const g = (key: string, params?: Record<string, unknown>, n?: number) =>
  t(`owners.groups.${key}`, params ?? {}, n ?? 1)

const members = computed(() => props.group.members ?? [])
const memberIds = computed(() => new Set(members.value.map((m) => m.owner_id)))
const label = (key: string, value?: string) =>
  value && te(`${key}.${value}`) ? t(`${key}.${value}`) : (value ?? '')

// ---- Add -------------------------------------------------------------------------------
const { term, open, query, items } = useServerSearch(
  (search) => [...ownerKeys.all, 'group-picker', search] as const,
  async (search, signal) => (await listOwners({ page: 1, search }, signal)).items,
)
const staged = ref<ApiOwner[]>([])
const options = computed(() =>
  items.value
    .filter((owner) => !memberIds.value.has(owner.id) && !staged.value.some((s) => s.id === owner.id))
    .map((owner) => ({ id: owner.id, label: ownerDisplayName(owner), hint: owner.owner_code ?? owner.email })),
)
function stage(id: string) {
  const owner = items.value.find((o) => o.id === id)
  if (owner) staged.value = [...staged.value, owner]
  term.value = ''
}
const adding = ref(false)
async function addStaged() {
  if (!staged.value.length) return
  adding.value = true
  try {
    await addOwnerGroupMembers(props.group.id, staged.value.map((o) => o.id))
    toast.success(g('membersAdded', { n: staged.value.length }, staged.value.length))
    staged.value = []
    await queryClient.invalidateQueries({ queryKey: ownerKeys.groups() })
  } catch {
    toast.error(g('errors.addFailed'))
  } finally {
    adding.value = false
  }
}

// ---- Remove ---------------------------------------------------------------------------
const removing = ref<string | null>(null)
async function remove(ownerId: string, name: string) {
  removing.value = ownerId
  try {
    await removeOwnerGroupMember(props.group.id, ownerId)
    toast.success(g('memberRemoved', { name }))
    await queryClient.invalidateQueries({ queryKey: ownerKeys.groups() })
  } catch {
    toast.error(g('errors.removeFailed', { name }))
  } finally {
    removing.value = null
  }
}
const memberName = (m: OwnerGroup['members'] extends (infer M)[] | null | undefined ? M : never) =>
  [m.owner_salutation ? label('owners.salutations', m.owner_salutation) : '', m.owner_name || m.owner_email || '']
    .filter(Boolean)
    .join(' ')
</script>

<template>
  <section v-if="canEdit && !group.is_system" class="grid gap-3" data-testid="group-add-members">
    <h3 class="text-sm font-medium">{{ g('addMembers') }}</h3>
    <SearchPicker
      v-model:term="term"
      v-model:open="open"
      selected=""
      :label="g('addMembers')"
      :placeholder="g('searchOwners')"
      :options="options"
      :loading="query.isPending.value"
      :failed="query.isError.value"
      data-testid="group-owner-picker"
      @choose="stage"
      @retry="query.refetch()"
    />
    <div v-if="staged.length" class="flex flex-wrap items-center gap-2" data-testid="group-staged">
      <Badge v-for="owner in staged" :key="owner.id" variant="outline" class="gap-1 pr-1">
        {{ ownerDisplayName(owner) }}
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          class="size-5"
          :aria-label="g('unstage', { name: ownerDisplayName(owner) })"
          @click="staged = staged.filter((s) => s.id !== owner.id)"
        >
          <X />
        </Button>
      </Badge>
      <Button type="button" size="sm" :disabled="adding" data-testid="group-add-staged" @click="addStaged">
        <Spinner v-if="adding" />
        {{ g('addCount', { n: staged.length }, staged.length) }}
      </Button>
    </div>
  </section>

  <section class="grid gap-2">
    <h3 class="text-sm font-medium">{{ g('membersTitle', { n: members.length }) }}</h3>
    <p v-if="!members.length" class="rounded-lg border border-dashed p-4 text-sm text-muted-foreground">
      {{ g('noMembers') }}
    </p>
    <ul v-else class="divide-y rounded-lg border" data-testid="group-members">
      <li v-for="member in members" :key="member.id" class="flex items-center justify-between gap-3 px-3 py-2.5">
        <div class="grid min-w-0">
          <RouterLink
            :to="{ name: 'agency.owners.detail', params: { id: member.owner_id } }"
            class="truncate text-sm font-medium hover:underline"
          >
            {{ memberName(member) }}
          </RouterLink>
          <span class="truncate text-xs text-muted-foreground">
            {{ [label('owners.types', member.owner_type), member.owner_email].filter(Boolean).join(' · ') }}
          </span>
        </div>
        <Button
          v-if="canEdit && !group.is_system"
          type="button"
          variant="outline"
          size="sm"
          :disabled="removing === member.owner_id"
          :aria-label="g('remove', { name: memberName(member) })"
          data-testid="group-member-remove"
          @click="remove(member.owner_id, memberName(member))"
        >
          <Spinner v-if="removing === member.owner_id" />
          {{ g('removeShort') }}
        </Button>
      </li>
    </ul>
  </section>
</template>
