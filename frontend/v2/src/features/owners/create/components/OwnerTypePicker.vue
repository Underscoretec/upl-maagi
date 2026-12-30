<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { useOwnerCategories } from '../../composables/useOwnerCategories'
import { CARD_TYPES } from '../wizard'

/**
 * The owner type (maagi-ui's OwnerTypeCards): the three usual types as cards,
 * the country's other types under "More types". A choice is only proposed:
 * the wizard applies it, after warning when typed details would be dropped.
 */
const props = defineProps<{ modelValue: string }>()
const emit = defineEmits<{ select: [type: string] }>()

const { t } = useI18n()
const categories = useOwnerCategories(() => props.modelValue)
const cards = computed(() =>
  categories.value.filter((type) => (CARD_TYPES as readonly string[]).includes(type)),
)
const more = computed(() =>
  categories.value.filter((type) => !(CARD_TYPES as readonly string[]).includes(type)),
)
const moreChosen = computed(() => more.value.includes(props.modelValue as never))

function propose(type: unknown) {
  if (typeof type === 'string' && type && type !== props.modelValue) emit('select', type)
}
</script>

<template>
  <div class="grid gap-3" data-testid="owner-type">
    <RadioGroup
      :model-value="moreChosen ? undefined : modelValue"
      :aria-label="t('owners.wizard.type.title')"
      class="grid gap-2 sm:grid-cols-3"
      @update:model-value="propose"
    >
      <Label
        v-for="type in cards"
        :key="type"
        class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 font-normal transition-colors hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-primary/5"
      >
        <RadioGroupItem :value="type" class="mt-0.5" :data-testid="`owner-type-${type}`" />
        <span class="grid gap-0.5">
          <span class="font-medium">{{ t(`owners.types.${type}`) }}</span>
          <span class="text-xs text-muted-foreground">{{ t(`owners.form.typeHints.${type}`) }}</span>
        </span>
      </Label>
    </RadioGroup>

    <DropdownMenu v-if="more.length">
      <DropdownMenuTrigger as-child>
        <Button type="button"
          variant="outline"
          class="w-fit"
          :class="moreChosen && 'border-primary bg-primary/5'"
          data-testid="owner-type-more"
        >
          {{ moreChosen ? t(`owners.types.${modelValue}`) : t('owners.wizard.type.more') }}
          <ChevronDown aria-hidden="true" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" class="w-80">
        <DropdownMenuLabel>{{ t('owners.wizard.type.moreLabel') }}</DropdownMenuLabel>
        <DropdownMenuRadioGroup :model-value="modelValue" @update:model-value="propose">
          <DropdownMenuRadioItem
            v-for="type in more"
            :key="type"
            :value="type"
            class="items-start"
            :data-testid="`owner-type-${type}`"
          >
            <span class="grid gap-0.5">
              <span>{{ t(`owners.types.${type}`) }}</span>
              <span class="text-xs text-muted-foreground">
                {{ t(`owners.form.typeHints.${type}`) }}
              </span>
            </span>
          </DropdownMenuRadioItem>
        </DropdownMenuRadioGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  </div>
</template>
