<script setup lang="ts">
/**
 * Wraps a form field (e.g. select/dropdown) that is populated from an API list.
 * When the user has been denied access (backend returned 403 for the permission),
 * shows a locked placeholder instead of the field so the UI is clear: "no access" not "empty list".
 */
import { computed } from 'vue'
import { Lock } from 'lucide-vue-next'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useTranslation } from 'i18next-vue'

const props = withDefaults(
  defineProps<{
    /** Permission slug (e.g. 'properties:read', 'renters:read'). When denied, shows locked state. */
    permission: string
    /** Label for the field (e.g. 'Property', 'Renter'). */
    label?: string
    /** Resource name for message: "You don't have access to the [resource] list". Defaults to permission prefix (e.g. 'properties'). */
    resourceLabel?: string
    /** When true and denied, show "Ask your manager to set it up" (for required form fields). */
    requiredField?: boolean
    /** When requiredField and denied, optional i18n key for context (e.g. 'common.askManagerToScheduleVisit'). */
    askManagerContextKey?: string
  }>(),
  { label: '', resourceLabel: undefined, requiredField: false, askManagerContextKey: undefined }
)

const { isDenied } = useRolePermissions()
const { t } = useTranslation()

const message = computed(() => {
  if (props.requiredField && props.askManagerContextKey) {
    return t(props.askManagerContextKey)
  }
  if (props.requiredField) {
    return t('common.askManagerToSetUp', 'You don\'t have access to this. Ask your manager to set it up.')
  }
  const resource = props.resourceLabel ?? props.permission.replace(/:.*$/, '')
  const friendly = resource.replace(/_/g, ' ')
  return t('common.noAccessToList', 'You don\'t have access to the {{resource}} list', { resource: friendly })
})
</script>

<template>
  <div class="space-y-2">
    <label v-if="label" class="block text-sm font-medium text-[#0F172A]">{{ label }}</label>
    <div
      v-if="isDenied(permission)"
      class="flex items-center gap-2 rounded-lg border border-[#E2E8F0] bg-[#F8FAFC] px-3 py-2.5 text-sm text-[#64748B] min-h-[42px]"
    >
      <Lock class="h-4 w-4 shrink-0 text-[#94A3B8]" aria-hidden />
      <span>{{ message }}</span>
    </div>
    <slot v-else />
  </div>
</template>
