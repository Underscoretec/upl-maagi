<script setup lang="ts">
import { ref } from 'vue'
import { Eye, EyeOff } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

/**
 * A password field with a show/hide button. Use it inside FormControl like
 * Input: id, name, aria-* and autocomplete go to the <input>, not the wrapper.
 */
defineOptions({ inheritAttrs: false })

const model = defineModel<string>()
const { t } = useI18n()
const visible = ref(false)
</script>

<template>
  <div class="relative">
    <Input
      v-bind="$attrs"
      v-model="model"
      :type="visible ? 'text' : 'password'"
      autocapitalize="off"
      spellcheck="false"
      class="pr-10"
    />
    <Button
      type="button"
      variant="ghost"
      size="icon"
      class="absolute inset-y-0 right-0 h-full text-muted-foreground"
      :aria-label="t(visible ? 'auth.login.hidePassword' : 'auth.login.showPassword')"
      :aria-pressed="visible"
      @click="visible = !visible"
    >
      <EyeOff v-if="visible" />
      <Eye v-else />
    </Button>
  </div>
</template>
