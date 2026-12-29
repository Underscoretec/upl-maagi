<template>
  <div class="min-w-0" data-testid="owner-contact-cell">
    <template v-if="line.kind !== 'none'">
      <p class="break-words text-sm font-medium text-gray-900">{{ withSalutation(line.salutation, line.name, t) }}</p>
      <p class="flex items-center gap-1 break-words text-xs" :class="line.phone ? 'text-gray-600' : 'text-gray-400'">
        <PhoneIcon class="h-3.5 w-3.5 flex-none" aria-hidden="true" />
        <span data-testid="contact-phone">{{ line.phone ?? t('ownerDirectory.row.phoneUnavailable') }}</span>
      </p>
    </template>
    <template v-else>
      <p class="text-sm text-gray-700">{{ t('ownerDirectory.row.noContact') }}</p>
      <p class="flex items-center gap-1 text-xs text-gray-400"><PhoneIcon class="h-3.5 w-3.5 flex-none" aria-hidden="true" />{{ t('ownerDirectory.row.phoneUnavailable') }}</p>
    </template>
  </div>
</template>

<script setup lang="ts">
/** The primary contact: name and phone, "No primary contact" or "Phone unavailable". */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PhoneIcon } from '@heroicons/vue/24/outline'
import { withSalutation } from '@/utils/salutation'
import { primaryContactOf, type DirectoryOwner } from '../../utils/ownerDirectory'

const props = defineProps<{ owner: DirectoryOwner }>()
const { t } = useI18n()
const line = computed(() => primaryContactOf(props.owner))
</script>
