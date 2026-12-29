<template>
  <div>
    <div class="grid grid-cols-2 gap-3 sm:grid-cols-4" role="radiogroup" :aria-label="t('owner.create.wizard.type.title')">
      <button
        v-for="card in split.cards"
        :key="card.value"
        type="button"
        role="radio"
        :aria-checked="modelValue === card.value"
        class="flex min-h-[3.5rem] items-center justify-center gap-2 rounded-lg border px-3 py-2 text-center text-sm leading-tight font-medium transition focus:outline-none focus:ring-2 focus:ring-primary-500"
        :class="cardClass(modelValue === card.value)"
        :data-testid="`owner-type-card-${card.value}`"
        @click="emit('select', card.value)"
      >
        <component :is="iconFor(card.value)" class="h-5 w-5 flex-none" aria-hidden="true" />
        <span>{{ card.label }}</span>
        <CheckCircleIcon v-if="modelValue === card.value" class="h-5 w-5 flex-none text-primary-600" aria-hidden="true" />
      </button>

      <div v-if="split.more.length" ref="moreRoot" class="relative">
        <button
          type="button"
          class="flex min-h-[3.5rem] w-full items-center justify-center gap-2 rounded-lg border px-3 py-2 text-center text-sm leading-tight font-medium transition focus:outline-none focus:ring-2 focus:ring-primary-500"
          :class="cardClass(moreSelected || menuOpen)"
          :aria-haspopup="'menu'"
          :aria-expanded="menuOpen"
          data-testid="owner-type-more"
          @click="menuOpen = !menuOpen"
          @keydown.esc.stop="closeMenu"
        >
          <component :is="moreSelected ? iconFor(modelValue) : Squares2X2Icon" class="h-5 w-5 flex-none" aria-hidden="true" />
          <span data-testid="owner-type-more-label">{{ moreLabel }}</span>
          <CheckCircleIcon v-if="moreSelected" class="h-5 w-5 flex-none text-primary-600" aria-hidden="true" />
          <ChevronDownIcon v-else class="h-4 w-4 flex-none transition" :class="menuOpen ? 'rotate-180' : ''" aria-hidden="true" />
        </button>

        <ul
          v-if="menuOpen"
          role="menu"
          class="absolute right-0 z-30 mt-2 w-64 max-w-[85vw] rounded-lg border border-gray-200 bg-white py-1 shadow-lg"
          :aria-label="t('owner.create.wizard.type.moreMenuLabel')"
          data-testid="owner-type-menu"
        >
          <li v-for="opt in split.more" :key="opt.value" role="none">
            <button
              type="button"
              role="menuitem"
              class="flex w-full items-center gap-2 px-3 py-2 text-left text-sm hover:bg-primary-50 focus:bg-primary-50 focus:outline-none"
              :class="opt.value === modelValue ? 'font-semibold text-primary-700' : 'text-gray-800'"
              :data-testid="`owner-type-menu-item-${opt.value}`"
              @click="chooseFromMenu(opt.value)"
              @keydown.esc.stop="closeMenu"
            >
              <component :is="iconFor(opt.value)" class="h-4 w-4 flex-none text-gray-500" aria-hidden="true" />
              {{ opt.label }}
            </button>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BuildingLibraryIcon,
  BuildingOffice2Icon,
  BuildingStorefrontIcon,
  CheckCircleIcon,
  ChevronDownIcon,
  RectangleStackIcon,
  Squares2X2Icon,
  UserGroupIcon,
  UserIcon,
} from '@heroicons/vue/24/outline'
import type { PartyCategoryOption } from '@/composables/usePartyCategories'
import { splitCategoryOptions } from '../../utils/ownerTypeCards'

const props = defineProps<{
  modelValue: string
  /** The country pack's categories (non-hidden), in pack order. */
  options: PartyCategoryOption[]
}>()
// A choice is asked of the parent, which may confirm before discarding details.
const emit = defineEmits<{ (e: 'select', value: string): void }>()

const { t } = useI18n()
const menuOpen = ref(false)
const moreRoot = ref<HTMLElement | null>(null)

const split = computed(() => splitCategoryOptions(props.options))
const moreSelected = computed(() => split.value.more.some((o) => o.value === props.modelValue))
const moreLabel = computed(
  () => split.value.more.find((o) => o.value === props.modelValue)?.label ?? t('owner.create.wizard.type.moreTypes'),
)

function cardClass(active: boolean): string {
  return active
    ? 'border-primary-600 bg-primary-50 text-primary-800 ring-1 ring-primary-600'
    : 'border-gray-300 bg-white text-gray-700 hover:border-gray-400 hover:bg-gray-50'
}

function iconFor(code: string) {
  switch (code) {
    case 'individual':
      return UserIcon
    case 'individual_enterprise':
      return BuildingStorefrontIcon
    case 'company':
      return BuildingOffice2Icon
    case 'nonprofit':
      return UserGroupIcon
    case 'public_body':
      return BuildingLibraryIcon
    case 'succession':
      return RectangleStackIcon
    default:
      return Squares2X2Icon
  }
}

function closeMenu() {
  menuOpen.value = false
}

function chooseFromMenu(value: string) {
  menuOpen.value = false
  if (value !== props.modelValue) emit('select', value)
}

function onDocumentPointer(event: MouseEvent) {
  if (menuOpen.value && moreRoot.value && !moreRoot.value.contains(event.target as Node)) closeMenu()
}

function onDocumentKey(event: KeyboardEvent) {
  if (menuOpen.value && event.key === 'Escape') closeMenu()
}

onMounted(() => {
  document.addEventListener('mousedown', onDocumentPointer)
  document.addEventListener('keydown', onDocumentKey)
})
onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocumentPointer)
  document.removeEventListener('keydown', onDocumentKey)
})
</script>
