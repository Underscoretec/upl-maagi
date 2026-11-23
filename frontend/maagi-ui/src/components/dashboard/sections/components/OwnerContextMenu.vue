<template>
  <teleport to="body">
    <div
      v-if="show"
      class="fixed inset-0 z-50"
      @click="$emit('close')"
    >
      <div
        :style="{ top: position.y + 'px', left: position.x + 'px' }"
        class="absolute bg-white rounded-lg shadow-lg border border-gray-200 py-2 min-w-48"
        @click.stop
      >
        <button
          @click="$emit('action', 'view')"
          class="w-full px-4 py-2 text-left text-sm text-gray-700 hover:bg-gray-100 flex items-center space-x-2"
        >
          <EyeIcon class="h-4 w-4" />
          <span>{{ t('common.actions.view') }}</span>
        </button>
        
        <button
          @click="$emit('action', 'edit')"
          class="w-full px-4 py-2 text-left text-sm text-gray-700 hover:bg-gray-100 flex items-center space-x-2"
        >
          <PencilIcon class="h-4 w-4" />
          <span>{{ t('common.actions.edit') }}</span>
        </button>
        
        <hr class="my-1 border-gray-200" />
        
        <button
          @click="$emit('action', 'properties')"
          class="w-full px-4 py-2 text-left text-sm text-gray-700 hover:bg-gray-100 flex items-center space-x-2"
        >
          <BuildingOfficeIcon class="h-4 w-4" />
          <span>{{ t('propertyOwners.actions.viewProperties') }}</span>
        </button>
        
        <button
          @click="$emit('action', 'financial')"
          class="w-full px-4 py-2 text-left text-sm text-gray-700 hover:bg-gray-100 flex items-center space-x-2"
        >
          <BanknotesIcon class="h-4 w-4" />
          <span>{{ t('propertyOwners.actions.viewFinancial') }}</span>
        </button>
        
        <button
          @click="$emit('action', 'documents')"
          class="w-full px-4 py-2 text-left text-sm text-gray-700 hover:bg-gray-100 flex items-center space-x-2"
        >
          <DocumentTextIcon class="h-4 w-4" />
          <span>{{ t('common.actions.documents') }}</span>
        </button>

        <button
          @click="$emit('action', 'generate_statement')"
          class="w-full px-4 py-2 text-left text-sm text-gray-700 hover:bg-gray-100 flex items-center space-x-2"
        >
          <DocumentArrowDownIcon class="h-4 w-4" />
          <span>{{ t('documents.templates.generate.generateStatement') }}</span>
        </button>

        <hr class="my-1 border-gray-200" />
        
        <button
          @click="$emit('action', 'contact')"
          class="w-full px-4 py-2 text-left text-sm text-gray-700 hover:bg-gray-100 flex items-center space-x-2"
        >
          <EnvelopeIcon class="h-4 w-4" />
          <span>{{ t('common.actions.contact') }}</span>
        </button>
        
        <button
          v-if="owner?.status === 'active'"
          @click="$emit('action', 'suspend')"
          class="w-full px-4 py-2 text-left text-sm text-red-700 hover:bg-red-50 flex items-center space-x-2"
        >
          <NoSymbolIcon class="h-4 w-4" />
          <span>{{ t('common.actions.suspend') }}</span>
        </button>
        
        <button
          v-else-if="owner?.status === 'suspended'"
          @click="$emit('action', 'reactivate')"
          class="w-full px-4 py-2 text-left text-sm text-green-700 hover:bg-green-50 flex items-center space-x-2"
        >
          <CheckCircleIcon class="h-4 w-4" />
          <span>{{ t('common.actions.reactivate') }}</span>
        </button>
      </div>
    </div>
  </teleport>
</template>

<script setup lang="ts">
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import type { OwnerSelectorItem } from '@/types/owner'
import {
  EyeIcon,
  PencilIcon,
  BuildingOfficeIcon,
  BanknotesIcon,
  DocumentTextIcon,
  DocumentArrowDownIcon,
  EnvelopeIcon,
  NoSymbolIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'

interface Props {
  owner: OwnerSelectorItem | null
  position: { x: number; y: number }
  show: boolean
}

defineProps<Props>()

const emit = defineEmits<{
  close: []
  action: [action: string]
}>()

const { t } = useRoleAwareI18n()
</script>