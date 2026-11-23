<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { FileText, Check, Filter, X, Eye } from 'lucide-vue-next'
import type { TemplateVariant } from '@/data/templateVariants'
import { getThumbnailData } from '@/data/templateVariants'
import TemplatePreview from '@/components/templates/TemplatePreview.vue'

const { t } = useTranslation()

// Helper functions to translate template variant names and descriptions
const getTranslatedTemplateName = (variant: TemplateVariant): string => {
  const key = `templates.variants.${variant.category}.${variant.styleVariant || variant.id}.name`
  return t(key, variant.name)
}

const getTranslatedTemplateDescription = (variant: TemplateVariant): string => {
  const key = `templates.variants.${variant.category}.${variant.styleVariant || variant.id}.description`
  return t(key, variant.description)
}

const props = withDefaults(
  defineProps<{
    documentType: string
    variants: TemplateVariant[]
    selectedTemplateId?: string | null
    /** Full Handlebars context for live preview (e.g. { data, branding }) */
    previewContext?: Record<string, unknown>
  }>(),
  { previewContext: undefined }
)

const emit = defineEmits<{
  select: [variant: TemplateVariant]
}>()

// Filter state
const selectedIndustry = ref<string | null>(null)
const selectedLayout = ref<string | null>(null)

// Get all unique industries and layouts
const industries = computed(() => {
  const unique = new Set<string>()
  props.variants
    .filter((v) => v.category === props.documentType && v.industry)
    .forEach((v) => unique.add(v.industry!))
  return Array.from(unique).sort()
})

const layouts = computed(() => {
  const unique = new Set<string>()
  props.variants
    .filter((v) => v.category === props.documentType && v.layout)
    .forEach((v) => unique.add(v.layout!))
  return Array.from(unique).sort()
})

// Filter variants by document type, industry, and layout
const filteredVariants = computed(() => {
  let filtered = props.variants.filter((v) => v.category === props.documentType)

  if (selectedIndustry.value) {
    filtered = filtered.filter((v) => v.industry === selectedIndustry.value)
  }

  if (selectedLayout.value) {
    filtered = filtered.filter((v) => v.layout === selectedLayout.value)
  }

  return filtered
})

// Group variants by industry
const groupedByIndustry = computed(() => {
  const groups: Record<string, TemplateVariant[]> = {}

  filteredVariants.value.forEach((variant) => {
    const industry = variant.industry || 'other'
    if (!groups[industry]) {
      groups[industry] = []
    }
    groups[industry].push(variant)
  })

  return groups
})

/** Variant currently shown in the preview panel (clicking a card sets this and emits select) */
const previewVariant = ref<TemplateVariant | null>(null)

const selectTemplate = (variant: TemplateVariant) => {
  previewVariant.value = variant
  emit('select', variant)
}

// When selectedTemplateId changes from parent, sync preview variant
watch(
  () => props.selectedTemplateId,
  (id) => {
    if (!id) {
      previewVariant.value = null
      return
    }
    const v = props.variants.find((x) => x.id === id && x.category === props.documentType)
    if (v) previewVariant.value = v
  },
  { immediate: true }
)

const clearFilters = () => {
  selectedIndustry.value = null
  selectedLayout.value = null
}

const hasActiveFilters = computed(() => {
  return selectedIndustry.value !== null || selectedLayout.value !== null
})
</script>

<template>
  <div class="template-gallery gallery-with-preview">
    <!-- Left: list of variants -->
    <div class="gallery-left">
      <div class="gallery-header">
        <div>
          <h3 class="text-lg font-semibold text-foreground">{{ t('templates.gallery.chooseTemplate', 'Choose a Template') }}</h3>
          <p class="text-sm text-muted-foreground">
            {{ t('templates.gallery.selectVariant', 'Select a template variant to get started. You can customize it later.') }}
          </p>
        </div>
      </div>

      <!-- Filters -->
    <div v-if="industries.length > 0 || layouts.length > 0" class="filters-section">
      <div class="flex items-center gap-2 mb-4">
        <Filter class="h-4 w-4 text-muted-foreground" />
        <span class="text-sm font-medium text-foreground">{{ t('templates.gallery.filters', 'Filters') }}:</span>
        <button
          v-if="hasActiveFilters"
          @click="clearFilters"
          class="text-xs text-primary hover:underline flex items-center gap-1"
        >
          <X class="h-3 w-3" />
          {{ t('templates.gallery.clearFilters', 'Clear filters') }}
        </button>
      </div>

      <div class="flex flex-wrap gap-3">
        <div v-if="industries.length > 0" class="filter-group">
          <label class="text-xs text-muted-foreground mb-1 block">{{ t('templates.gallery.industry', 'Industry') }}</label>
          <select
            v-model="selectedIndustry"
            class="px-3 py-1.5 text-sm border border-border rounded-lg bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-primary"
          >
            <option :value="null">{{ t('templates.gallery.allIndustries', 'All Industries') }}</option>
            <option v-for="industry in industries" :key="industry" :value="industry">
              {{ industry.split('-').map(w => w.charAt(0).toUpperCase() + w.slice(1)).join(' ') }}
            </option>
          </select>
        </div>

        <div v-if="layouts.length > 0" class="filter-group">
          <label class="text-xs text-muted-foreground mb-1 block">{{ t('templates.gallery.layout', 'Layout') }}</label>
          <select
            v-model="selectedLayout"
            class="px-3 py-1.5 text-sm border border-border rounded-lg bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-primary"
          >
            <option :value="null">{{ t('templates.gallery.allLayouts', 'All Layouts') }}</option>
            <option v-for="layout in layouts" :key="layout" :value="layout">
              {{ layout.split('-').map(w => w.charAt(0).toUpperCase() + w.slice(1)).join(' ') }}
            </option>
          </select>
        </div>
      </div>
    </div>

    <div class="gallery-left-content">
    <div v-if="filteredVariants.length === 0" class="text-center py-12">
      <FileText class="h-12 w-12 mx-auto mb-4 opacity-50 text-muted-foreground" />
      <p class="text-muted-foreground">{{ hasActiveFilters ? t('templates.gallery.noTemplatesMatching', 'No templates available matching your filters') : t('templates.gallery.noTemplates', 'No templates available') }}</p>
      <button
        v-if="hasActiveFilters"
        @click="clearFilters"
        class="mt-2 text-sm text-primary hover:underline"
      >
        {{ t('templates.gallery.clearFiltersToSeeAll', 'Clear filters to see all templates') }}
      </button>
    </div>

    <!-- Grouped by Industry (if industries exist) -->
    <template v-else-if="industries.length > 0">
      <div v-for="(variants, industry) in groupedByIndustry" :key="industry" class="industry-group mb-8">
        <h4 class="text-md font-semibold text-foreground mb-4 capitalize">
          {{ industry.split('-').map(w => w.charAt(0).toUpperCase() + w.slice(1)).join(' ') }}
        </h4>
        <div class="gallery-grid">
          <div
            v-for="variant in variants"
            :key="variant.id"
            @click="selectTemplate(variant)"
            :class="[
              'template-card',
              selectedTemplateId === variant.id ? 'selected' : '',
            ]"
          >
            <!-- CSS-based thumbnail -->
            <div
              class="thumbnail"
              :style="{
                background: `linear-gradient(135deg, ${getThumbnailData(variant).background} 0%, ${getThumbnailData(variant).secondary} 100%)`,
                borderColor: getThumbnailData(variant).primary,
              }"
            >
              <div
                class="thumbnail-preview"
                :style="{
                  color: getThumbnailData(variant).primary,
                  borderColor: getThumbnailData(variant).primary,
                }"
              >
                <FileText class="h-8 w-8" />
                <div
                  class="thumbnail-accent"
                  :style="{ backgroundColor: getThumbnailData(variant).primary }"
                ></div>
              </div>
            </div>

            <!-- Template info -->
            <div class="template-info">
              <div class="template-name">{{ getTranslatedTemplateName(variant) }}</div>
              <div class="template-description">{{ getTranslatedTemplateDescription(variant) }}</div>
              <div class="template-meta">
                <span v-if="variant.industry" class="template-badge badge-industry">
                  {{ variant.industry.split('-').map(w => w.charAt(0).toUpperCase() + w.slice(1)).join(' ') }}
                </span>
                <span v-if="variant.layout" class="template-badge badge-layout">
                  {{ variant.layout.split('-').map(w => w.charAt(0).toUpperCase() + w.slice(1)).join(' ') }}
                </span>
                <span v-else-if="variant.styleVariant" class="template-badge" :class="`badge-${variant.styleVariant}`">
                  {{ variant.styleVariant }}
                </span>
              </div>
            </div>

            <!-- Selected indicator -->
            <div v-if="selectedTemplateId === variant.id" class="selected-indicator">
              <Check class="h-5 w-5" />
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Fallback: Simple grid (if no industries) -->
    <div v-else class="gallery-grid">
      <div
        v-for="variant in filteredVariants"
        :key="variant.id"
        @click="selectTemplate(variant)"
        :class="[
          'template-card',
          selectedTemplateId === variant.id ? 'selected' : '',
        ]"
      >
        <!-- CSS-based thumbnail -->
        <div
          class="thumbnail"
          :style="{
            background: `linear-gradient(135deg, ${getThumbnailData(variant).background} 0%, ${getThumbnailData(variant).secondary} 100%)`,
            borderColor: getThumbnailData(variant).primary,
          }"
        >
          <div
            class="thumbnail-preview"
            :style="{
              color: getThumbnailData(variant).primary,
              borderColor: getThumbnailData(variant).primary,
            }"
          >
            <FileText class="h-8 w-8" />
            <div
              class="thumbnail-accent"
              :style="{ backgroundColor: getThumbnailData(variant).primary }"
            ></div>
          </div>
        </div>

        <!-- Template info -->
        <div class="template-info">
          <div class="template-name">{{ getTranslatedTemplateName(variant) }}</div>
          <div class="template-description">{{ getTranslatedTemplateDescription(variant) }}</div>
          <div class="template-meta">
            <span v-if="variant.industry" class="template-badge badge-industry">
              {{ variant.industry.split('-').map(w => w.charAt(0).toUpperCase() + w.slice(1)).join(' ') }}
            </span>
            <span v-if="variant.layout" class="template-badge badge-layout">
              {{ variant.layout.split('-').map(w => w.charAt(0).toUpperCase() + w.slice(1)).join(' ') }}
            </span>
            <span v-else-if="variant.styleVariant" class="template-badge" :class="`badge-${variant.styleVariant}`">
              {{ variant.styleVariant }}
            </span>
          </div>
        </div>

        <!-- Selected indicator -->
        <div v-if="selectedTemplateId === variant.id" class="selected-indicator">
          <Check class="h-5 w-5" />
        </div>
      </div>
    </div>
    </div>
    </div>
    <!-- Right: live preview -->
    <div class="gallery-preview-panel">
      <div class="gallery-preview-header">
        <Eye class="h-5 w-5 text-muted-foreground" />
        <span class="font-medium text-foreground">{{ t('templates.gallery.preview', 'Preview') }}</span>
      </div>
      <div v-if="previewVariant" class="gallery-preview-content">
        <TemplatePreview
          :template-html="previewVariant.template"
          :template-context="previewContext"
          :show-refresh="false"
          class="gallery-preview-iframe"
        />
      </div>
      <div v-else class="gallery-preview-placeholder">
        <FileText class="h-16 w-16 text-muted-foreground/50 mb-4" />
        <p class="text-sm text-muted-foreground">{{ t('templates.gallery.clickToPreview', 'Click a template to see how it will look') }}</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.template-gallery {
  padding: 0;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.gallery-with-preview {
  flex-direction: row;
  gap: 0;
  min-height: 60vh;
  flex: 1;
  min-height: 0;
}

.gallery-left {
  flex: 0 0 420px;
  min-width: 320px;
  max-height: 100%;
  overflow-y: auto;
  padding: 1rem 1.25rem;
  border-right: 1px solid hsl(var(--border));
}

.gallery-preview-panel {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: hsl(var(--muted) / 0.3);
}

.gallery-preview-header {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.75rem 1rem;
  border-bottom: 1px solid hsl(var(--border));
  background: hsl(var(--card));
}

.gallery-preview-content {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 1rem;
}

.gallery-preview-content :deep(.template-preview-root),
.gallery-preview-content :deep([class*="shadow"]) {
  min-height: 100%;
}

.gallery-preview-iframe {
  width: 100%;
  min-height: 600px;
  border: 1px solid hsl(var(--border));
  border-radius: 0.5rem;
  background: white;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}

.gallery-preview-placeholder {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 2rem;
  text-align: center;
}

.gallery-header {
  margin-bottom: 1rem;
}

.gallery-header h3 {
  margin-bottom: 0.5rem;
}

.gallery-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 1.25rem;
}

.template-card {
  position: relative;
  border: 2px solid hsl(var(--border));
  border-radius: 0.5rem;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.2s ease;
  background: hsl(var(--card));
}

.template-card:hover {
  border-color: hsl(var(--primary));
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.template-card.selected {
  border-color: hsl(var(--primary));
  box-shadow: 0 0 0 3px rgba(var(--primary-rgb), 0.1);
}

.thumbnail {
  height: 180px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-bottom: 2px solid;
  position: relative;
  overflow: hidden;
}

.thumbnail-preview {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.75rem;
  padding: 1.5rem;
  border: 2px dashed;
  border-radius: 0.5rem;
  background: rgba(255, 255, 255, 0.9);
}

.thumbnail-accent {
  width: 60px;
  height: 4px;
  border-radius: 2px;
}

.template-info {
  padding: 1rem;
}

.template-name {
  font-weight: 600;
  font-size: 0.95rem;
  color: hsl(var(--foreground));
  margin-bottom: 0.5rem;
}

.template-description {
  font-size: 0.8rem;
  color: hsl(var(--muted-foreground));
  margin-bottom: 0.75rem;
  line-height: 1.4;
}

.template-badge {
  display: inline-block;
  padding: 0.25rem 0.75rem;
  border-radius: 9999px;
  font-size: 0.75rem;
  font-weight: 500;
  text-transform: capitalize;
}

.badge-modern {
  background-color: rgba(20, 184, 166, 0.1);
  color: #2563EB;
}

.badge-classic {
  background-color: rgba(0, 0, 0, 0.1);
  color: #000000;
}

.badge-minimal {
  background-color: rgba(51, 51, 51, 0.1);
  color: #333333;
}

.badge-industry {
  background: #e0f2fe;
  color: #0369a1;
}

.badge-layout {
  background: #f3e8ff;
  color: #7c3aed;
}

.filters-section {
  margin-bottom: 1.5rem;
  padding: 1rem;
  background: hsl(var(--card));
  border: 1px solid hsl(var(--border));
  border-radius: 8px;
}

.filter-group {
  min-width: 150px;
}

.industry-group {
  margin-bottom: 2rem;
}

.template-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 4px;
}

.selected-indicator {
  position: absolute;
  top: 0.75rem;
  right: 0.75rem;
  width: 2rem;
  height: 2rem;
  border-radius: 50%;
  background: hsl(var(--primary));
  color: hsl(var(--primary-foreground));
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
}
</style>

