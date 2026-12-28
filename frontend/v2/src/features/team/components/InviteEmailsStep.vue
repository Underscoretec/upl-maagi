<script setup lang="ts">
import { computed } from 'vue'
import { X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import {
  FormControl,
  FormDescription,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { initialsOf } from '@/lib/initials'
import { isEmail, parseEmails, splitEntries } from '../invite'

/**
 * Step 1: one box to type or paste addresses into, and a row for each. Sits
 * inside the `emails` FormField; `draft` is what is typed but not yet added.
 */
const props = defineProps<{ entries: string[]; invalid: boolean }>()
const emit = defineEmits<{ change: [entries: string[]] }>()
const draft = defineModel<string>('draft', { required: true })

const { t } = useI18n()

const parsed = computed(() => parseEmails(props.entries.join('\n')))
const initials = (entry: string) => initialsOf(entry.split('@')[0]!.replace(/[._+-]+/g, ' '))

function add(text: string) {
  draft.value = ''
  const added = splitEntries(text)
  if (added.length) emit('change', [...props.entries, ...added])
}

/** A comma, semicolon or space ends an address. */
function onInput(value: string | number) {
  draft.value = String(value)
  if (/[\s,;]$/.test(draft.value)) add(draft.value)
}

/** Read from the clipboard: a text input would glue pasted lines together. */
function onPaste(event: ClipboardEvent) {
  const text = event.clipboardData?.getData('text') ?? ''
  if (!/[\s,;]/.test(text.trim())) return
  event.preventDefault()
  add(`${draft.value} ${text}`)
}

/** Enter adds what is typed; with nothing typed it moves to the next step. */
function onEnter(event: KeyboardEvent) {
  if (!draft.value.trim()) return
  event.preventDefault()
  add(draft.value)
}
</script>

<template>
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
      <Input
        class="h-11"
        type="text"
        inputmode="email"
        autocomplete="off"
        spellcheck="false"
        :model-value="draft"
        :placeholder="t('team.inviteDialog.emailsPlaceholder')"
        data-testid="invite-emails"
        @update:model-value="onInput"
        @paste="onPaste"
        @keydown.enter="onEnter"
        @blur="add(($event.target as HTMLInputElement).value)"
      />
    </FormControl>
    <FormMessage />
    <p v-if="parsed.rejected.length" class="text-sm text-destructive">
      {{ t('team.inviteDialog.rejected', parsed.rejected.length) }}
    </p>
    <FormDescription v-if="!invalid && !parsed.rejected.length">
      {{ t('team.inviteDialog.emailsHelp') }}
    </FormDescription>

    <ul v-if="entries.length" class="grid max-h-64 gap-1 overflow-y-auto">
      <li
        v-for="entry in entries"
        :key="entry"
        class="flex min-w-0 items-center gap-3 py-1.5"
        data-testid="invite-chip"
      >
        <Avatar aria-hidden="true">
          <AvatarFallback :class="!isEmail(entry) && 'bg-destructive/10 text-destructive'">
            {{ isEmail(entry) ? initials(entry) : '!' }}
          </AvatarFallback>
        </Avatar>
        <span class="grid min-w-0 flex-1">
          <span data-slot="email" class="truncate text-sm" :title="entry">{{ entry }}</span>
          <span v-if="!isEmail(entry)" class="text-xs text-destructive">
            {{ t('team.inviteDialog.notEmail') }}
          </span>
        </span>
        <Button
          type="button"
          variant="outline"
          size="icon"
          :aria-label="t('team.inviteDialog.remove', { email: entry })"
          @click="
            emit(
              'change',
              entries.filter((other) => other !== entry),
            )
          "
        >
          <X />
        </Button>
      </li>
    </ul>
  </FormItem>
</template>
