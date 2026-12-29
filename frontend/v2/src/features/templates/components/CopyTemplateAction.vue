<script setup lang="ts">
import { shallowRef } from 'vue'
import { Copy } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { Button } from '@/components/ui/button'
import { useToast } from '@/composables/useToast'
import { cloneTemplate, templateKeys, type ApiTemplate } from '../api'
import { templateErrorKey } from '../errors'
import TemplateNameDialog from './TemplateNameDialog.vue'

/**
 * "Make my own copy" of a platform template (they are read only), then open
 * the copy in the editor.
 */
defineOptions({ inheritAttrs: false })
const props = defineProps<{
  template: ApiTemplate
  kindName: string
  variant?: 'default' | 'outline'
}>()

const { t, locale } = useI18n()
const router = useRouter()
const toast = useToast()
const queryClient = useQueryClient()

const asking = shallowRef(false)
const errorKey = shallowRef<string | null>(null)
const copy = useMutation({
  mutationFn: (name: string) => cloneTemplate(props.template.id, name),
  onSettled: () => queryClient.invalidateQueries({ queryKey: templateKeys.all }),
})

async function submit(name: string) {
  errorKey.value = null
  try {
    const created = await copy.mutateAsync(name)
    asking.value = false
    toast.success(t('templates.copy.done'))
    void router.push({
      name: 'agency.settings.template',
      params: { locale: locale.value, id: created.template_id },
    })
  } catch (error) {
    errorKey.value = templateErrorKey(error)
  }
}

function openAsk() {
  errorKey.value = null
  asking.value = true
}
</script>

<template>
  <Button
    v-bind="$attrs"
    :variant="variant ?? 'default'"
    size="sm"
    shape="pill"
    :data-testid="`template-copy-${template.id}`"
    @click="openAsk"
  >
    <Copy aria-hidden="true" />
    {{ t('templates.copy.action') }}
  </Button>
  <TemplateNameDialog
    v-if="asking"
    :title="t('templates.copy.title')"
    :description="t('templates.copy.description')"
    :submit-label="t('templates.copy.submit')"
    :initial-name="t('templates.copy.defaultName', { kind: kindName })"
    :pending="copy.isPending.value"
    :error-key="errorKey"
    @submit="submit"
    @cancel="asking = false"
  />
</template>
