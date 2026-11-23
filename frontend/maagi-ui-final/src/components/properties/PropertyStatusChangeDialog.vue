<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
  DialogDescription,
} from '@/components/ui/dialog'
import Button from '@/components/ui/Button.vue'
import { propertyApi } from '@/services/propertyApi'
import { toast } from '@/utils/toast'
import { friendlyApiError } from '@/utils/apiErrors'

const STATUS_OPTIONS = [
  { value: 'available', labelKey: 'features.properties.status.available' },
  { value: 'partially_rented', labelKey: 'features.properties.status.partiallyRented' },
  { value: 'rented', labelKey: 'features.properties.status.rented' },
  { value: 'maintenance', labelKey: 'features.properties.status.maintenance' },
  { value: 'under_construction', labelKey: 'features.properties.status.underConstruction' },
  { value: 'inactive', labelKey: 'features.properties.status.inactive' },
  { value: 'sold', labelKey: 'features.properties.status.sold' },
  { value: 'draft', labelKey: 'features.properties.status.draft' },
] as const

const props = defineProps<{
  open: boolean
  propertyId: string
  propertyTitle?: string
  currentStatus?: string
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  saved: []
}>()

const { t } = useTranslation()
const selectedStatus = ref('')
const reason = ref('')
const isSaving = ref(false)

watch(
  () => [props.open, props.currentStatus] as const,
  ([open, current]) => {
    if (open) {
      selectedStatus.value = (current || 'available').toLowerCase()
      reason.value = ''
    }
  },
  { immediate: true },
)

async function submit() {
  if (!selectedStatus.value) return
  isSaving.value = true
  try {
    await propertyApi.changePropertyStatus(
      props.propertyId,
      selectedStatus.value,
      reason.value.trim() || undefined,
    )
    toast.success(t('features.properties.statusChange.success', 'Status updated'))
    emit('update:open', false)
    emit('saved')
  } catch (e: unknown) {
    // Route through friendlyApiError so backend codes like `status_unchanged`
    // resolve to localised messages (errors.api.statusUnchanged) instead of
    // surfacing the raw English `details` string.
    toast.error(friendlyApiError(e))
  } finally {
    isSaving.value = false
  }
}

function close() {
  emit('update:open', false)
}

const descriptionText = computed(() =>
  props.propertyTitle
    ? t('features.properties.statusChange.descriptionWithTitle', 'Set the status for "{{title}}".', { title: props.propertyTitle })
    : t('features.properties.statusChange.description', 'Set the status for this property.'),
)
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>{{ t('features.properties.statusChange.title', 'Change property status') }}</DialogTitle>
        <DialogDescription>
          {{ descriptionText }}
        </DialogDescription>
      </DialogHeader>
      <form class="space-y-4" @submit.prevent="submit">
        <div>
          <label class="mb-1 block text-sm font-medium text-zinc-900">
            {{ t('features.properties.statusChange.newStatus', 'New status') }}
          </label>
          <select
            v-model="selectedStatus"
            class="w-full rounded-lg border border-zinc-200 px-3 py-2 text-sm focus:border-primary focus:ring-2 focus:ring-primary/20"
          >
            <option
              v-for="opt in STATUS_OPTIONS"
              :key="opt.value"
              :value="opt.value"
            >
              {{ t(opt.labelKey, opt.value) }}
            </option>
          </select>
        </div>
        <div>
          <label class="mb-1 block text-sm font-medium text-zinc-900">
            {{ t('features.properties.statusChange.reason', 'Reason') }}
            <span class="text-zinc-400 font-normal">({{ t('common.optional', 'optional') }})</span>
          </label>
          <input
            v-model="reason"
            type="text"
            class="w-full rounded-lg border border-zinc-200 px-3 py-2 text-sm focus:border-primary focus:ring-2 focus:ring-primary/20"
            :placeholder="t('features.properties.statusChange.reasonPlaceholder', 'e.g. Under renovation')"
          />
        </div>
        <DialogFooter class="gap-2 sm:gap-0">
          <Button type="button" variant="ghost" @click="close">
            {{ t('common.buttons.cancel') }}
          </Button>
          <Button type="submit" :disabled="isSaving">
            {{ isSaving ? t('common.saving', 'Saving...') : t('features.properties.statusChange.submit', 'Update status') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
