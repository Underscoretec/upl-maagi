<template>
  <div class="flex min-w-0 items-center" :class="size === 'sm' ? 'gap-2.5' : 'gap-3'" data-testid="owner-identity">
    <span
      class="flex flex-none select-none items-center justify-center rounded-full font-semibold"
      :class="size === 'sm' ? 'h-9 w-9 text-xs' : 'h-11 w-11 text-sm'"
      :style="colors"
      aria-hidden="true"
      data-testid="owner-avatar"
    >
      <template v-if="initials">{{ initials }}</template>
      <component :is="isPerson ? UserIcon : BuildingOffice2Icon" v-else :class="size === 'sm' ? 'h-4 w-4' : 'h-5 w-5'" />
    </span>
    <span class="min-w-0">
      <button
        v-if="clickable"
        type="button"
        class="block max-w-full break-words text-left font-semibold text-gray-900 hover:text-primary-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
        :class="size === 'sm' ? 'text-sm' : 'text-base'"
        data-testid="owner-name"
        :aria-label="t('ownerDirectory.row.openQuickView', { name })"
        @click.stop="emit('select')"
      >
        {{ name }}
      </button>
      <span
        v-else
        class="block break-words font-semibold text-gray-900"
        :class="size === 'sm' ? 'text-sm' : 'text-base'"
        data-testid="owner-name"
      >
        {{ name }}
      </span>
      <button
        v-if="showReference && reference"
        type="button"
        class="mt-0.5 inline-flex max-w-full cursor-pointer items-center gap-1 whitespace-nowrap rounded-md bg-primary-50 font-mono text-primary-700 transition-colors hover:bg-primary-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
        :class="size === 'sm' ? 'px-2 py-0.5 text-xs' : 'px-3 py-1 text-sm'"
        :title="copied ? t('ownerDirectory.row.copied') : t('ownerDirectory.row.copyReference', { reference })"
        :aria-label="t('ownerDirectory.row.copyReference', { reference })"
        data-testid="owner-reference"
        @click.stop="copyReference"
      >
        {{ reference }}
        <ClipboardDocumentIcon v-if="!copied" class="h-3.5 w-3.5 flex-none" aria-hidden="true" />
        <span v-else class="font-sans text-green-700" role="status" data-testid="owner-reference-copied">{{ t('ownerDirectory.row.copied') }}</span>
      </button>
    </span>
  </div>
</template>

<script setup lang="ts">
/**
 * One owner, the same way everywhere: avatar (stable colour from the id, initials from the display
 * name, a type icon when no letters remain), display name and reference. Rules in
 * src/shared/utils/ownerIdentity.ts; the prefixes and legal forms come from the country pack.
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { BuildingOffice2Icon, ClipboardDocumentIcon, UserIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { useOwnerIdentityPacks } from '@/composables/useOwnerIdentityPacks'
import { isNaturalPersonCategory } from '@/utils/partyCategory'
import {
  ownerAvatarColors,
  initialsSource,
  ownerDisplayName,
  ownerInitials,
  type OwnerNameInput,
} from '@/shared/utils/ownerIdentity'

export interface OwnerIdentityInput extends OwnerNameInput {
  owner_code?: string | null
  ownerCode?: string | null
  owner_type?: string | null
  ownerType?: string | null
}

const props = withDefaults(
  defineProps<{
    owner: OwnerIdentityInput
    size?: 'sm' | 'md'
    showReference?: boolean
    /** Renders the name as a button that emits `select`. */
    clickable?: boolean
  }>(),
  { size: 'md', showReference: true, clickable: false },
)
const emit = defineEmits<{ (e: 'select'): void }>()

const { t } = useI18n()
const packs = useOwnerIdentityPacks()
const toast = useToast()
const copied = ref(false)
let copiedTimer: ReturnType<typeof setTimeout> | null = null

/** Copies the owner's reference; the tooltip turns to "Copied" for a moment and a toast confirms. */
async function copyReference() {
  try {
    await navigator.clipboard.writeText(reference.value)
    copied.value = true
    toast.success(t('common.copiedToClipboard'))
    if (copiedTimer) clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => (copied.value = false), 1500)
  } catch {
    toast.error(t('common.copyFailed'))
  }
}

const name = computed(() => ownerDisplayName(props.owner) || '—')
const initials = computed(() => ownerInitials(initialsSource(props.owner, packs.value.prefixes), packs.value.legalForms))
const reference = computed(() => props.owner.owner_code ?? props.owner.ownerCode ?? '')
const colors = computed(() => ownerAvatarColors(props.owner.id))
const isPerson = computed(() => isNaturalPersonCategory(props.owner.owner_type ?? props.owner.ownerType))
</script>
