<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, Info, Plus } from '@lucide/vue'
import { useFieldArray, useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { DialogFooter } from '@/components/ui/dialog'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { conditionKeys } from '../condition'
import {
  checklistPayload,
  checklistSchema,
  checklistValues,
  copy,
  configureErrorKey,
  resetChecklist,
  saveChecklist,
  SECTIONS,
  type ChecklistEditor,
  type ChecklistValues,
  type Entry,
  type Meter,
  type Room,
  type Section,
} from '../configure'
import EntryFields from './EntryFields.vue'
import ReasonDialog from './ReasonDialog.vue'
import RoomFields from './RoomFields.vue'

/** Meters, condition scale and rooms; each section is inherited or the agency's own. */
const props = defineProps<{ editor: ChecklistEditor; close: () => void }>()
const emit = defineEmits<{ dirty: [value: boolean]; busy: [value: boolean]; saved: [] }>()

const { t, te } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const initial = checklistValues(props.editor)
const form = useForm<ChecklistValues>({
  initialValues: copy(initial),
  validationSchema: toTypedSchema(checklistSchema),
  // A folded or inherited section keeps its values.
  keepValuesOnUnmount: true,
})
const meters = useFieldArray<Meter>('meters')
const scale = useFieldArray<Entry>('scale')
const rooms = useFieldArray<Room>('rooms')
const lists = { meters, scale, rooms }

/** Compared as sent: opening a section and closing it again changes nothing. */
const before = JSON.stringify(checklistPayload(initial))
const dirty = computed(() => JSON.stringify(checklistPayload(form.values)) !== before)
watch(dirty, (value) => emit('dirty', value), { immediate: true })

const own = (section: Section) => !!form.values.custom?.[section]
const stored = (section: Section) => props.editor.override[section].length > 0
const hasOverride = SECTIONS.some(stored)

function toggle(section: Section) {
  // The rows are kept while inherited, so customising again brings back what was typed.
  form.setFieldValue(`custom.${section}`, !own(section))
}

/** Open rooms, by their row key; the first starts open. */
const opened = ref(new Set(rooms.fields.value.slice(0, 1).map((field) => field.key)))
function toggleRoom(key: string | number) {
  if (!opened.value.delete(key)) opened.value.add(key)
}
function addRoom() {
  rooms.push({ code: '', label: '', items: [{ code: '', label: '' }] })
  opened.value.add(rooms.fields.value[rooms.fields.value.length - 1]!.key)
}

const ROW_NAMES = { meters: 'meter', scale: 'level' } as const
const rowName = (section: 'meters' | 'scale', index: number) =>
  t(`moves.configure.${ROW_NAMES[section]}`, { number: index + 1 })

const GROUPS = {
  meters: 'moves.records.utilities',
  scale: 'moves.condition.conditions',
  rooms: 'moves.condition.areas',
} as const
/** The agency's words, else ours, else the code. */
const words = (group: string, row: Entry) =>
  row.label || (te(`${group}.${row.code}`) ? t(`${group}.${row.code}`) : row.code)
const inherited = (section: Section) =>
  props.editor.effective[section].map((row) => {
    const name = words(GROUPS[section], row)
    if ('unit' in row && row.unit) return `${name} · ${row.unit}`
    if ('items' in row) {
      return `${name}: ${(row as Room).items.map((i) => words('moves.condition.items', i)).join(', ')}`
    }
    return name
  })

/** What is waiting for a reason. */
const asking = ref<'save' | 'reset' | null>(null)
const mutation = useMutation({
  mutationFn: (reason: string) =>
    asking.value === 'reset' ? resetChecklist(reason) : saveChecklist(form.values, reason),
  onSuccess: () => {
    void queryClient.invalidateQueries({ queryKey: conditionKeys.template() })
    toast.success(t(`moves.configure.checklist.${asking.value === 'reset' ? 'reset' : 'saved'}`))
    asking.value = null
    emit('saved')
  },
  // A failure leaves the reason dialog open, so the reason is not typed again.
})
watch(mutation.isPending, (value) => emit('busy', value))

/** Once: the dialog's button is not locked until the next render. */
function confirm(reason: string) {
  if (!mutation.isPending.value) mutation.mutate(reason)
}
function ask(what: 'save' | 'reset') {
  mutation.reset()
  asking.value = what
}
const failure = computed(() =>
  mutation.error.value ? t(configureErrorKey(mutation.error.value, 'save')) : undefined,
)
const submit = form.handleSubmit(
  () => ask('save'),
  ({ errors }) => {
    // A problem in a folded room must be seen.
    rooms.fields.value.forEach((field, index) => {
      if (Object.keys(errors).some((path) => path.startsWith(`rooms[${index}]`))) {
        opened.value.add(field.key)
      }
    })
  },
)
</script>

<template>
  <form class="grid grid-cols-1 gap-4" novalidate data-testid="checklist-form" @submit="submit">
    <Alert class="border-primary/20 bg-primary/10 *:[svg]:text-primary">
      <Info />
      <AlertDescription>{{ t('moves.configure.checklist.inheritNote') }}</AlertDescription>
    </Alert>

    <div class="grid grid-cols-1 items-start gap-4 lg:grid-cols-2">
      <template v-for="column in [['meters', 'scale'], ['rooms']] as const" :key="column[0]">
        <div class="grid grid-cols-1 gap-4">
          <section
            v-for="section in column"
            :key="section"
            class="grid grid-cols-1 gap-3 rounded-xl border p-4"
            :aria-labelledby="`checklist-${section}`"
            :data-testid="`checklist-section-${section}`"
          >
            <header class="flex flex-wrap items-start justify-between gap-2">
              <div class="grid min-w-0 gap-0.5">
                <h3
                  :id="`checklist-${section}`"
                  class="flex flex-wrap items-center gap-2 text-sm font-semibold"
                >
                  {{ t(`moves.configure.sections.${section}.title`) }}
                  <Badge :variant="own(section) ? 'tag-success' : 'muted'">
                    {{ t(`moves.configure.${own(section) ? 'custom' : 'inherited'}`) }}
                  </Badge>
                </h3>
                <p class="text-xs text-muted-foreground">
                  {{ t(`moves.configure.sections.${section}.hint`) }}
                </p>
              </div>
              <Button
                type="button"
                variant="link"
                size="sm"
                class="h-auto p-0"
                :data-testid="`checklist-toggle-${section}`"
                @click="toggle(section)"
              >
                {{ t(`moves.configure.${own(section) ? 'useInherited' : 'customize'}`) }}
              </Button>
            </header>

            <template v-if="!own(section)">
              <p v-if="stored(section)" class="text-xs text-muted-foreground">
                {{ t('moves.configure.checklist.afterSave') }}
              </p>
              <ul v-else class="flex flex-wrap gap-1.5">
                <li v-for="(name, index) in inherited(section)" :key="index" class="max-w-full">
                  <Badge
                    variant="muted"
                    class="h-auto max-w-full whitespace-normal wrap-anywhere"
                    >{{ name }}</Badge
                  >
                </li>
              </ul>
            </template>

            <template v-else>
              <template v-if="section === 'rooms'">
                <RoomFields
                  v-for="(field, index) in rooms.fields.value"
                  :key="field.key"
                  :index="index"
                  :open="opened.has(field.key)"
                  @toggle="toggleRoom(field.key)"
                  @remove="rooms.remove(index)"
                />
              </template>
              <template v-else>
                <EntryFields
                  v-for="(field, index) in lists[section].fields.value"
                  :key="field.key"
                  :name="`${section}[${index}]`"
                  :row="rowName(section, index)"
                  :unit="section === 'meters'"
                  @remove="lists[section].remove(index)"
                />
              </template>
              <p
                v-if="!lists[section].fields.value.length"
                class="text-xs text-destructive"
                role="alert"
              >
                {{ t('moves.configure.validation.empty') }}
              </p>
              <Button
                type="button"
                variant="outline-primary"
                size="sm"
                shape="pill"
                class="justify-self-start"
                :data-testid="`checklist-add-${section}`"
                @click="
                  section === 'rooms'
                    ? addRoom()
                    : section === 'meters'
                      ? meters.push({ code: '', unit: '', label: '' })
                      : scale.push({ code: '', label: '' })
                "
              >
                <Plus aria-hidden="true" />{{ t(`moves.configure.sections.${section}.add`) }}
              </Button>
            </template>
          </section>
        </div>
      </template>
    </div>

    <Alert
      v-if="failure && !asking"
      variant="destructive"
      role="alert"
      data-testid="configure-error"
    >
      <CircleAlert />
      <AlertDescription>{{ failure }}</AlertDescription>
    </Alert>

    <DialogFooter class="sm:items-center sm:justify-between">
      <Button
        v-if="hasOverride"
        type="button"
        variant="link"
        size="sm"
        class="h-auto p-0 text-muted-foreground"
        :disabled="mutation.isPending.value"
        data-testid="configure-reset"
        @click="ask('reset')"
      >
        {{ t('moves.configure.checklist.resetAll') }}
      </Button>
      <p v-else class="text-center text-xs text-muted-foreground sm:text-left">
        {{ t('moves.configure.checklist.onlyCustom') }}
      </p>
      <div class="flex flex-col-reverse gap-2 sm:ml-auto sm:flex-row">
        <Button
          type="button"
          variant="outline"
          shape="pill"
          :disabled="mutation.isPending.value"
          data-testid="configure-cancel"
          @click="close()"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          shape="pill"
          :disabled="!dirty || mutation.isPending.value"
          data-testid="configure-save"
        >
          {{ t('moves.configure.save') }}
        </Button>
      </div>
    </DialogFooter>
  </form>

  <ReasonDialog
    v-if="asking"
    :title="t(`moves.configure.checklist.${asking === 'reset' ? 'resetAll' : 'saveTitle'}`)"
    :description="
      t(`moves.configure.checklist.${asking === 'reset' ? 'resetConfirm' : 'saveConfirm'}`)
    "
    :pending="mutation.isPending.value"
    :error="failure"
    @confirm="confirm"
    @cancel="asking = null"
  />
</template>
