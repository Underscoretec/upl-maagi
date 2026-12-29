<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { cn } from '@/lib/utils'
import { toTypedSchema } from '@/lib/zodSchema'
import { useDocumentBrand } from '../composables/useDocumentBrand'
import { generateTemplate } from '../design/generate'
import { PRESETS, type DocSpec, type Preset } from '../design/spec'
import { newTemplateSchema } from '../schemas'
import TemplateThumbnail from './TemplateThumbnail.vue'

/**
 * A new design for a kind of document: one of four starting looks, and a
 * name. Everything can be changed in the designer afterwards. Mounted only
 * while asked.
 */
const props = defineProps<{
  spec: DocSpec
  kindId: string
  kindName: string
  pending: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ submit: [values: { name: string; preset: Preset }]; cancel: [] }>()

const { t } = useI18n()
const { brand } = useDocumentBrand()

const { handleSubmit, submitCount, values } = useForm({
  validationSchema: toTypedSchema(newTemplateSchema),
  initialValues: { preset: 'modern' as Preset, name: props.kindName },
})
const validateLive = computed(() => submitCount.value > 0)
const onSubmit = handleSubmit((v) => emit('submit', { name: v.name, preset: v.preset }))

/** One page per look, made the way the designer will make it. */
const looks = computed(() =>
  PRESETS.map((preset) => ({
    preset,
    html: generateTemplate(props.spec.start(preset), {
      spec: props.spec,
      brand: brand.value ?? undefined,
    }),
  })),
)

function onOpenChange(open: boolean) {
  if (!open && !props.pending) emit('cancel')
}
</script>

<template>
  <Dialog open @update:open="onOpenChange">
    <DialogContent class="sm:max-w-3xl" data-testid="new-template-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('templates.new.title', { kind: kindName }) }}</DialogTitle>
        <DialogDescription>{{ t('templates.new.description') }}</DialogDescription>
      </DialogHeader>

      <form id="new-template-form" class="grid gap-5" novalidate @submit="onSubmit">
        <Alert v-if="errorKey" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <FormField v-slot="{ componentField }" name="preset">
          <FormItem>
            <FormLabel id="new-template-look">{{ t('templates.new.look') }}</FormLabel>
            <FormControl>
              <RadioGroup
                v-bind="componentField"
                class="grid grid-cols-2 gap-3 sm:grid-cols-4"
                aria-labelledby="new-template-look"
              >
                <label
                  v-for="look in looks"
                  :key="look.preset"
                  :class="
                    cn(
                      'grid cursor-pointer gap-2 rounded-lg border p-2 transition-colors hover:bg-muted/50',
                      values.preset === look.preset && 'border-primary bg-primary/10',
                    )
                  "
                >
                  <TemplateThumbnail
                    :html="look.html"
                    :kind-id="kindId"
                    :title="t(`templates.presets.${look.preset}.name`)"
                    class="pointer-events-none"
                  />
                  <span class="flex items-start gap-2">
                    <RadioGroupItem
                      :value="look.preset"
                      class="mt-0.5"
                      :data-testid="`new-template-preset-${look.preset}`"
                    />
                    <span class="grid gap-0.5">
                      <span class="text-sm font-medium">{{
                        t(`templates.presets.${look.preset}.name`)
                      }}</span>
                      <span class="text-xs text-muted-foreground">{{
                        t(`templates.presets.${look.preset}.hint`)
                      }}</span>
                    </span>
                  </span>
                </label>
              </RadioGroup>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="name" :validate-on-model-update="validateLive">
          <FormItem>
            <FormLabel
              >{{ t('templates.fieldsForm.name')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <Input
                maxlength="120"
                autocomplete="off"
                data-testid="new-template-name"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="emit('cancel')">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="new-template-form"
          shape="pill"
          :disabled="pending"
          data-testid="new-template-submit"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t('templates.new.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
