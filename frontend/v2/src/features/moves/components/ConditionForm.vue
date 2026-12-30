<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { Camera, CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { moveKeys } from '../api'
import {
  conditionErrorKey,
  fileFits,
  NOTES_MAX,
  PHOTO_TYPES,
  reportRows,
  reportSchema,
  saveReport,
  uploadMoveFile,
} from '../condition'
import type { ConditionItem, ConditionReport, InspectionTemplate, ReportKind } from '../types'
import MovePhoto from './MovePhoto.vue'

/**
 * One report's checklist, room by room. Read-only unless `editable`. A photo is
 * saved with the report as soon as it is added, as the old page did.
 */
const props = defineProps<{
  moveId: string
  kind: ReportKind
  template: InspectionTemplate
  report?: ConditionReport
  editable: boolean
}>()
const emit = defineEmits<{ dirty: [value: boolean] }>()

const { t, te } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

type Values = { items: ConditionItem[] }
const saved = () => ({ items: reportRows(props.template, props.report) })
const form = useForm<Values>({
  initialValues: saved(),
  validationSchema: toTypedSchema(reportSchema),
})
watch(
  () => form.meta.value.dirty,
  (value) => emit('dirty', value),
)
// What the server holds replaces the form only when nothing is waiting to be saved.
watch(
  () => [props.report, props.template],
  () => {
    if (!form.meta.value.dirty) form.resetForm({ values: saved() })
  },
)

/** The agency's words, else ours, else the code. */
function words(group: 'areas' | 'items' | 'conditions', key: string, label = '') {
  return te(`moves.condition.${group}.${key}`) ? t(`moves.condition.${group}.${key}`) : label || key
}
const rooms = computed(() => {
  const rows = form.values.items ?? []
  const names = [...new Set(rows.map((row) => row.area))]
  return names.map((area) => {
    const room = props.template.rooms.find((entry) => entry.key === area)
    return {
      area,
      name: words('areas', area, room?.label),
      rows: rows.flatMap((row, index) =>
        row.area === area
          ? [
              {
                row,
                index,
                name: words('items', row.item, room?.items.find((i) => i.key === row.item)?.label),
              },
            ]
          : [],
      ),
    }
  })
})
const rating = (code: string) =>
  words('conditions', code, props.template.conditions.find((c) => c.key === code)?.label)

const mutation = useMutation({
  mutationFn: (values: Values) => saveReport(props.moveId, props.kind, values.items),
  onSuccess: (_, values) => {
    form.resetForm({ values })
    void queryClient.invalidateQueries({ queryKey: moveKeys.detail(props.moveId) })
    toast.success(t('moves.condition.saved'))
  },
})
const submit = form.handleSubmit((values) => {
  if (!mutation.isPending.value) mutation.mutate(values)
})

const uploading = ref<number | null>(null)
const photoError = ref('')
async function addPhoto(index: number, event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || uploading.value !== null || mutation.isPending.value) return
  photoError.value = ''
  if (!fileFits(file, PHOTO_TYPES)) {
    photoError.value = t('moves.condition.errors.photo')
    return
  }
  uploading.value = index
  try {
    const id = await uploadMoveFile(props.moveId, file, true)
    form.setFieldValue(
      `items[${index}].photos` as 'items',
      [...form.values.items![index]!.photos, id] as never,
    )
    await submit()
  } catch (error) {
    photoError.value = t(conditionErrorKey(error))
  } finally {
    uploading.value = null
  }
}
const busy = computed(() => mutation.isPending.value || uploading.value !== null)
const errorText = computed(
  () =>
    photoError.value || (mutation.error.value ? t(conditionErrorKey(mutation.error.value)) : ''),
)
</script>

<template>
  <form class="grid gap-4" novalidate :data-testid="`condition-form-${kind}`" @submit="submit">
    <fieldset v-for="room in rooms" :key="room.area" class="grid gap-2 rounded-xl border p-3">
      <legend class="px-1 text-xs font-medium tracking-wide text-muted-foreground uppercase">
        {{ room.name }}
      </legend>
      <div
        v-for="{ row, index, name } in room.rows"
        :key="row.item"
        class="grid gap-2 border-b pb-2 text-sm last:border-b-0 last:pb-0 sm:grid-cols-[minmax(0,1fr)_8rem]"
        :data-testid="`condition-row-${kind}-${room.area}-${row.item}`"
      >
        <span class="self-center wrap-anywhere">{{ name }}</span>
        <FormField v-slot="{ value, handleChange }" :name="`items[${index}].condition`">
          <FormItem>
            <FormControl>
              <NativeSelect
                class="w-full"
                :model-value="value"
                :disabled="!editable"
                :aria-label="t('moves.condition.conditionOf', { item: `${room.name} · ${name}` })"
                @update:model-value="handleChange"
              >
                <NativeSelectOption value="">—</NativeSelectOption>
                <NativeSelectOption
                  v-for="entry in template.conditions"
                  :key="entry.key"
                  :value="entry.key"
                >
                  {{ rating(entry.key) }}
                </NativeSelectOption>
                <!-- A saved rating the scale no longer has stays readable. -->
                <NativeSelectOption
                  v-if="value && !template.conditions.some((c) => c.key === value)"
                  :value="value"
                >
                  {{ rating(value) }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" :name="`items[${index}].notes`">
          <FormItem class="sm:col-span-2">
            <FormControl>
              <Input
                v-bind="componentField"
                :disabled="!editable"
                :maxlength="NOTES_MAX"
                :placeholder="t('moves.condition.notes')"
                :aria-label="t('moves.condition.notesOf', { item: `${room.name} · ${name}` })"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <div
          v-if="row.photos.length || editable"
          class="flex flex-wrap items-center gap-2 sm:col-span-2"
        >
          <MovePhoto v-for="id in row.photos" :id="id" :key="id" :label="name" />
          <Button
            v-if="editable"
            variant="outline"
            size="sm"
            as="label"
            :class="busy && 'pointer-events-none opacity-50'"
          >
            <LoaderCircle v-if="uploading === index" class="animate-spin" aria-hidden="true" />
            <Camera v-else aria-hidden="true" />
            {{ t('moves.condition.addPhoto') }}
            <Input
              type="file"
              class="sr-only"
              :accept="PHOTO_TYPES.join(',')"
              :disabled="busy"
              :aria-label="t('moves.condition.addPhotoOf', { item: `${room.name} · ${name}` })"
              :data-testid="`condition-photo-${kind}-${room.area}-${row.item}`"
              @change="addPhoto(index, $event)"
            />
          </Button>
        </div>
      </div>
    </fieldset>

    <Alert v-if="errorText" variant="destructive" role="alert" data-testid="condition-error">
      <CircleAlert />
      <AlertDescription>{{ errorText }}</AlertDescription>
    </Alert>

    <Button
      v-if="editable"
      type="submit"
      shape="pill"
      size="sm"
      class="justify-self-start"
      :disabled="busy"
      :data-testid="`condition-save-${kind}`"
    >
      <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
      {{ t('moves.condition.save') }}
    </Button>
    <p v-else class="text-xs text-muted-foreground">{{ t('moves.condition.locked') }}</p>
  </form>
</template>
