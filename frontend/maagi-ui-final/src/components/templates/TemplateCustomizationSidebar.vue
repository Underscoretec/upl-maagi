<template>
  <div class="w-[380px] shrink-0 bg-zinc-50 border-r border-zinc-200 overflow-y-auto">
    <div class="p-6 space-y-6">
      <!-- Header -->
      <div>
        <h2 class="text-lg font-semibold text-zinc-900">Customize Template</h2>
        <p class="text-sm text-zinc-500 mt-1">Personalize your document template</p>
      </div>

      <!-- Template Name -->
      <div>
        <label class="block text-sm font-medium text-zinc-700 mb-1.5">Template Name</label>
        <input
          v-model="customization.templateName.value"
          type="text"
          class="w-full h-11 rounded-2xl border border-zinc-200 px-4 text-sm focus:border-primary focus:ring-2 focus:ring-primary/20 outline-none"
          placeholder="My Invoice Template"
        />
      </div>

      <!-- Company Name -->
      <div>
        <label class="block text-sm font-medium text-zinc-700 mb-1.5">Company Name</label>
        <input
          v-model="customization.companyName.value"
          type="text"
          class="w-full h-11 rounded-2xl border border-zinc-200 px-4 text-sm focus:border-primary focus:ring-2 focus:ring-primary/20 outline-none"
          placeholder="Your Company Name"
        />
      </div>

      <!-- Logo Upload -->
      <div>
        <label class="block text-sm font-medium text-zinc-700 mb-1.5">Company Logo</label>
        <div class="flex items-center gap-3">
          <div
            v-if="customization.logoUrl.value"
            class="w-12 h-12 rounded-xl border border-zinc-200 overflow-hidden bg-white flex items-center justify-center"
          >
            <img
              :src="customization.logoUrl.value"
              class="max-w-full max-h-full object-contain"
            />
          </div>
          <label
            class="flex-1 flex items-center justify-center gap-2 h-11 rounded-2xl border border-dashed border-zinc-300 text-sm text-zinc-500 cursor-pointer hover:border-primary hover:text-primary transition-colors"
          >
            <Upload class="w-4 h-4" />
            <span>{{ customization.logoUrl.value ? 'Change Logo' : 'Upload Logo' }}</span>
            <input type="file" accept="image/*" class="hidden" @change="handleLogoUpload" />
          </label>
        </div>
      </div>

      <!-- Divider -->
      <div class="border-t border-zinc-200" />

      <!-- Primary Color -->
      <div>
        <label class="block text-sm font-medium text-zinc-700 mb-1.5">Primary Color</label>
        <div class="flex items-center gap-3">
          <input
            type="color"
            v-model="customization.primaryColor.value"
            class="w-11 h-11 rounded-xl border border-zinc-200 cursor-pointer p-1"
          />
          <input
            type="text"
            v-model="customization.primaryColor.value"
            class="flex-1 h-11 rounded-2xl border border-zinc-200 px-4 text-sm font-mono focus:border-primary focus:ring-2 focus:ring-primary/20 outline-none"
            placeholder="#0d2c25"
          />
        </div>
      </div>

      <!-- Font Family -->
      <div>
        <label class="block text-sm font-medium text-zinc-700 mb-1.5">Font Family</label>
        <select
          v-model="customization.fontFamily.value"
          class="w-full h-11 rounded-2xl border border-zinc-200 px-4 text-sm focus:border-primary focus:ring-2 focus:ring-primary/20 outline-none bg-white"
        >
          <option
            v-for="font in fontFamilies"
            :key="font"
            :value="font"
            :style="{ fontFamily: font }"
          >
            {{ font }}
          </option>
        </select>
      </div>

      <!-- Section Toggles (if variant has toggleable sections) -->
      <template v-if="variant.toggleableSections?.length">
        <div class="border-t border-zinc-200" />
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-3">Sections</label>
          <div class="space-y-3">
            <label
              v-for="section in variant.toggleableSections"
              :key="section.id"
              class="flex items-center justify-between"
            >
              <span class="text-sm text-zinc-600">{{ t(section.labelKey, section.id) }}</span>
              <button
                type="button"
                @click="
                  customization.sectionToggles.value[section.id] =
                    !customization.sectionToggles.value[section.id]
                "
                class="relative inline-flex h-6 w-11 shrink-0 rounded-full transition-colors"
                :class="
                  customization.sectionToggles.value[section.id] ? 'bg-primary' : 'bg-zinc-300'
                "
              >
                <span
                  class="inline-block h-5 w-5 rounded-full bg-white shadow-sm transition-transform"
                  :class="
                    customization.sectionToggles.value[section.id]
                      ? 'translate-x-5'
                      : 'translate-x-0.5'
                  "
                  style="margin-top: 2px"
                />
              </button>
            </label>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Upload } from 'lucide-vue-next'
import { useTranslation } from 'i18next-vue'
import type { ToggleableSection } from '@/composables/useTemplateCustomization'
import type { Ref } from 'vue'

export interface TemplateVariantWithSections {
  id: string
  name: string
  category: string
  template: string
  description: string
  styleVariant?: string
  industry?: string
  layout?: string
  previewImage?: string
  toggleableSections?: ToggleableSection[]
}

export interface TemplateCustomizationReturn {
  templateName: Ref<string>
  companyName: Ref<string>
  primaryColor: Ref<string>
  fontFamily: Ref<string>
  logoUrl: Ref<string>
  sectionToggles: Ref<Record<string, boolean>>
  customizedHtml: Readonly<Ref<string>>
  initFromBrand: (brand: {
    company_name?: string
    primary_color?: string
    logo_url?: string
    font_family?: string
  }) => void
  initFromVariant: (variantName: string) => void
}

const props = defineProps<{
  variant: TemplateVariantWithSections
  customization: TemplateCustomizationReturn
}>()

const { t } = useTranslation()

const fontFamilies = [
  'Inter',
  'Arial',
  'Helvetica',
  'Times New Roman',
  'Georgia',
  'Verdana',
  'Courier New',
  'Trebuchet MS',
]

function handleLogoUpload(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  const reader = new FileReader()
  reader.onload = (e) => {
    const result = e.target?.result
    if (typeof result === 'string') {
      props.customization.logoUrl.value = result
    }
  }
  reader.readAsDataURL(file)
}
</script>
