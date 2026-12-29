<!--
  TaxFileDeclarations — a tax file's property declarations (property tax redesign P1.3): each with its status and
  deadline, and adding one: the annual declaration when the campaign has not created it, an initial one (a new
  acquisition) or a supplementary one (a change under CGI article 177, with its trigger from the country pack). The
  owner's approval is off by default; the agent chooses it here.
-->
<template>
  <DsCard :title="t('tax.declarations.onFile.title')" padding="none" data-testid="tax-file-declarations">
    <template v-if="canManage && !adding && open" #actions>
      <DsButton size="sm" variant="secondary" data-testid="tax-file-declaration-add" @click="startAdding">
        <template #icon><PlusIcon class="h-4 w-4" /></template>
        {{ t('tax.declarations.onFile.add') }}
      </DsButton>
    </template>

    <p v-if="!items.length && !adding" class="px-5 py-4 text-small text-secondary-500">{{ t('tax.declarations.onFile.none') }}</p>
    <ul v-else-if="items.length" class="divide-y divide-line text-small">
      <li v-for="d in items" :key="d.id" class="flex flex-wrap items-center justify-between gap-2 px-5 py-3">
        <router-link :to="{ name: 'property-tax-property-declaration', params: { id: d.id } }" class="font-medium text-primary-700 hover:underline" :data-testid="`tax-file-declaration-${d.id}`">
          {{ capitalize(t(`tax.declarations.kind.${d.kind}`)) }}
        </router-link>
        <span class="flex items-center gap-3">
          <span v-if="d.statutory_due_date" class="tabular-nums" :class="d.deadline_state === 'legally_overdue' ? 'font-medium text-danger-700' : 'text-secondary-700'">{{ formatCalendarDate(d.statutory_due_date) }}</span>
          <DsBadge :tone="statusTone(d.status)" size="sm">{{ t(`tax.declarations.status.${d.status}`) }}</DsBadge>
        </span>
      </li>
    </ul>

    <form v-if="adding" class="space-y-4 border-t border-line p-5" data-testid="tax-file-declaration-form" @submit.prevent="save">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <DsField v-slot="{ id }" :label="t('tax.declarations.onFile.kind')">
          <SelectMenu :id="id" v-model="form.kind" :options="kindOptions" data-testid="tax-file-declaration-kind" />
        </DsField>
        <DsField v-if="form.kind === 'supplementary'" v-slot="{ id }" :label="t('tax.declarations.trigger')" required>
          <SelectMenu :id="id" v-model="form.trigger" :options="triggerOptions" :placeholder="t('tax.declarations.onFile.chooseTrigger')" data-testid="tax-file-declaration-trigger" />
        </DsField>
        <DsField v-if="form.kind !== 'annual'" :label="t('tax.declarations.onFile.effective')">
          <DsInput v-model="form.effective_date" type="date" />
        </DsField>
        <DsField v-if="form.kind === 'supplementary'" :label="t('tax.declarations.onFile.discovered')">
          <DsInput v-model="form.discovery_date" type="date" />
        </DsField>
      </div>
      <DsField v-if="form.kind === 'supplementary'" v-slot="{ id }" :label="t('tax.declarations.onFile.whatChanged')">
        <textarea :id="id" v-model="form.trigger_note" rows="2" class="w-full rounded-lg border-line text-body text-ink focus:border-primary-500 focus:ring-primary-500/30" />
      </DsField>
      <label class="flex items-center gap-2 text-small text-secondary-700">
        <input v-model="form.requires_owner_approval" type="checkbox" class="h-5 w-5 rounded border-line-strong text-primary-600 focus:ring-primary-500" data-testid="tax-file-declaration-approval" />
        {{ t('tax.declarations.ownerApprovalToggle') }}
      </label>
      <div class="flex gap-2">
        <DsButton type="submit" size="sm" :loading="saving" :disabled="form.kind === 'supplementary' && !form.trigger" data-testid="tax-file-declaration-save">{{ t('tax.declarations.onFile.create') }}</DsButton>
        <DsButton size="sm" variant="ghost" @click="adding = false">{{ t('common.cancel') }}</DsButton>
      </div>
    </form>
  </DsCard>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { PlusIcon } from '@heroicons/vue/20/solid'
import { DsBadge, DsButton, DsCard, DsField, DsInput } from '@/shared/components/ds'
import SelectMenu, { type SelectMenuOption } from '@/shared/components/ui/SelectMenu.vue'
import { createDeclaration, listDeclarations, type Declaration, type DeclarationKind } from '@/services/propertyDeclarationApi'
import { useToast } from '@/composables/useToast'
import { formatCalendarDate } from '@/utils/date'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { useSupplementaryTriggers } from '../composables/useSupplementaryTriggers'
import { taxApiError } from '../utils/taxApiError'
import { capitalize, statusTone } from '../utils/declarations'

const props = defineProps<{ dossierId: string; fiscalYear: number; open: boolean }>()

const { t, te } = useI18n()
const router = useRouter()
const toast = useToast()
const { canManageTax: canManage } = useTaxPermissions()
const { triggers, load: loadTriggers } = useSupplementaryTriggers()

const KINDS: DeclarationKind[] = ['supplementary', 'initial', 'annual']
const items = ref<Declaration[]>([])
const kindOptions = computed<SelectMenuOption[]>(() => KINDS.map((k) => ({ value: k, label: capitalize(t(`tax.declarations.kind.${k}`)) })))
const triggerOptions = computed<SelectMenuOption[]>(() => triggers.value.map((tr) => ({ value: tr.code, label: tr.label })))
const adding = ref(false)
const saving = ref(false)
const form = reactive({ kind: 'supplementary' as DeclarationKind, trigger: '', trigger_note: '', effective_date: '', discovery_date: '', requires_owner_approval: false })

async function load(): Promise<void> {
  try {
    items.value = (await listDeclarations({ dossier_id: props.dossierId })).declarations
  } catch {
    items.value = []
  }
}

function startAdding(): void {
  Object.assign(form, { kind: 'supplementary', trigger: '', trigger_note: '', effective_date: '', discovery_date: '', requires_owner_approval: false })
  adding.value = true
  if (!triggers.value.length) void loadTriggers(props.fiscalYear)
}

async function save(): Promise<void> {
  saving.value = true
  try {
    const d = await createDeclaration({
      dossier_id: props.dossierId,
      kind: form.kind,
      requires_owner_approval: form.requires_owner_approval,
      trigger: form.kind === 'supplementary' ? form.trigger : undefined,
      trigger_note: form.kind === 'supplementary' ? form.trigger_note : undefined,
      effective_date: form.kind !== 'annual' ? form.effective_date || undefined : undefined,
      discovery_date: form.kind === 'supplementary' ? form.discovery_date || undefined : undefined
    })
    adding.value = false
    await router.push({ name: 'property-tax-property-declaration', params: { id: d.id } })
  } catch (err) {
    const { code } = taxApiError(err)
    const key = code ? `tax.declarations.errors.${code.replace(/\./g, '_')}` : ''
    toast.error(key && te(key) ? t(key) : t('tax.declarations.actionError'))
  } finally {
    saving.value = false
  }
}

watch(() => props.dossierId, () => void load())
onMounted(load)
</script>
