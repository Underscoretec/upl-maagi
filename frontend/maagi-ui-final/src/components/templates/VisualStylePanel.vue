<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import {
  Type,
  Palette,
  Layout,
  Square,
  Sparkles,
  Droplet,
  ChevronDown,
  ChevronUp,
  Move,
} from 'lucide-vue-next'
import type { TemplateStyleObject, WatermarkConfig, ElementStyles, TableStyles, GradientConfig } from '@/types/templateStyles'
import { defaultStyleObject } from '@/types/templateStyles'
import { generateCssFromStyleObject, generateWatermarkCss } from '@/utils/templateCssMerger'
import TemplatePresetManager from './TemplatePresetManager.vue'

const props = defineProps<{
  modelValue: string // Generated CSS
  defaultCss?: string // Default CSS from template
}>()

const emit = defineEmits<{
  'update:modelValue': [css: string]
  'update:watermark': [config: WatermarkConfig]
  'update:styles': [styles: Partial<TemplateStyleObject>]
}>()

const handlePresetApply = (preset: any) => {
  if (preset.styles) {
    styleObject.value = { ...styleObject.value, ...preset.styles }
  }
}

const handlePresetStylesUpdate = (styles: Partial<TemplateStyleObject>) => {
  styleObject.value = { ...styleObject.value, ...styles }
}

// Style object state
const styleObject = ref<Partial<TemplateStyleObject>>({
  typography: { ...defaultStyleObject.typography },
  colors: { ...defaultStyleObject.colors },
  layout: { ...defaultStyleObject.layout },
  spacing: { ...defaultStyleObject.spacing },
  borders: { ...defaultStyleObject.borders },
  effects: { ...defaultStyleObject.effects },
  watermark: { ...defaultStyleObject.watermark },
  elements: { ...defaultStyleObject.elements },
  table: { ...defaultStyleObject.table },
  gradient: defaultStyleObject.gradient ? { ...defaultStyleObject.gradient } : {
    enabled: false,
    type: 'linear' as const,
    direction: 'to right',
    colors: ['#ffffff', '#f3f4f6'],
    stops: [0, 100],
  },
})

const showPresetManager = ref(false)

// Collapsible sections
const expandedSections = ref<Set<string>>(new Set(['typography', 'colors']))

const toggleSection = (section: string) => {
  if (expandedSections.value.has(section)) {
    expandedSections.value.delete(section)
  } else {
    expandedSections.value.add(section)
  }
}

// Generate CSS from style object
const generateCss = () => {
  const css = generateCssFromStyleObject(styleObject.value)
  const watermarkCss = styleObject.value.watermark?.enabled
    ? generateWatermarkCss(styleObject.value.watermark)
    : ''
  const combinedCss = css + (watermarkCss ? '\n\n' + watermarkCss : '')
  emit('update:modelValue', combinedCss)

  // Emit watermark config separately for parent component (always emit, even if disabled)
  if (styleObject.value.watermark) {
    emit('update:watermark', styleObject.value.watermark)
  }
}

// Watch for changes and generate CSS
watch(
  () => styleObject.value,
  () => {
    generateCss()
  },
  { deep: true },
)

// Initialize from default CSS if provided
if (props.defaultCss) {
  // Parse default CSS to populate style object (simplified)
  // This would use parseCssToStyleObject in a real implementation
}

// Font families
const fontFamilies = [
  { value: 'Arial, Helvetica, sans-serif', label: 'Arial' },
  { value: "'Georgia', 'Times New Roman', serif", label: 'Georgia' },
  { value: "'Inter', 'Segoe UI', 'Roboto', sans-serif", label: 'Inter' },
  { value: "'Helvetica Neue', 'Arial', sans-serif", label: 'Helvetica Neue' },
  { value: "'Courier New', monospace", label: 'Courier New' },
]

// Font weights
const fontWeights = [
  { value: '300', label: 'Light' },
  { value: '400', label: 'Regular' },
  { value: '500', label: 'Medium' },
  { value: '600', label: 'Semi Bold' },
  { value: '700', label: 'Bold' },
]

// Font sizes
const fontSizes = [
  { value: '10px', label: '10px' },
  { value: '11px', label: '11px' },
  { value: '12px', label: '12px' },
  { value: '13px', label: '13px' },
  { value: '14px', label: '14px' },
  { value: '16px', label: '16px' },
  { value: '18px', label: '18px' },
  { value: '24px', label: '24px' },
]

// Border styles
const borderStyles = [
  { value: 'none', label: 'None' },
  { value: 'solid', label: 'Solid' },
  { value: 'dashed', label: 'Dashed' },
  { value: 'dotted', label: 'Dotted' },
  { value: 'double', label: 'Double' },
]

// Watermark positions
const watermarkPositions = [
  { value: 'center', label: 'Center' },
  { value: 'diagonal', label: 'Diagonal' },
  { value: 'top-right', label: 'Top Right' },
  { value: 'top-left', label: 'Top Left' },
  { value: 'bottom-right', label: 'Bottom Right' },
  { value: 'bottom-left', label: 'Bottom Left' },
]
</script>

<template>
  <div class="visual-style-panel">
    <div class="panel-header">
      <h3 class="text-sm font-semibold text-foreground">Style Settings</h3>
      <p class="text-xs text-muted-foreground">Customize your template appearance</p>
    </div>

    <div class="style-sections">
      <!-- Typography Section -->
      <div class="style-section">
        <button
          @click="toggleSection('typography')"
          class="section-header"
        >
          <Type class="h-4 w-4" />
          <span>Typography</span>
          <ChevronDown
            v-if="expandedSections.has('typography')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('typography')" class="section-content">
          <div class="form-group">
            <label>Font Family</label>
            <select
              v-model="styleObject.typography!.fontFamily"
              class="form-input"
            >
              <option
                v-for="font in fontFamilies"
                :key="font.value"
                :value="font.value"
              >
                {{ font.label }}
              </option>
            </select>
          </div>
          <div class="form-group">
            <label>Font Size</label>
            <select
              v-model="styleObject.typography!.fontSize"
              class="form-input"
            >
              <option
                v-for="size in fontSizes"
                :key="size.value"
                :value="size.value"
              >
                {{ size.label }}
              </option>
            </select>
          </div>
          <div class="form-group">
            <label>Font Weight</label>
            <select
              v-model="styleObject.typography!.fontWeight"
              class="form-input"
            >
              <option
                v-for="weight in fontWeights"
                :key="weight.value"
                :value="weight.value"
              >
                {{ weight.label }}
              </option>
            </select>
          </div>
          <div class="form-group">
            <label>Line Height</label>
            <input
              v-model="styleObject.typography!.lineHeight"
              type="text"
              class="form-input"
              placeholder="1.4"
            />
          </div>
          <div class="form-group">
            <label>Text Align</label>
            <select
              v-model="styleObject.typography!.textAlign"
              class="form-input"
            >
              <option value="left">Left</option>
              <option value="center">Center</option>
              <option value="right">Right</option>
              <option value="justify">Justify</option>
            </select>
          </div>
        </div>
      </div>

      <!-- Colors Section -->
      <div class="style-section">
        <button
          @click="toggleSection('colors')"
          class="section-header"
        >
          <Palette class="h-4 w-4" />
          <span>Colors</span>
          <ChevronDown
            v-if="expandedSections.has('colors')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('colors')" class="section-content">
          <div class="form-group">
            <label>Text Color</label>
            <div class="color-input-group">
              <input
                v-model="styleObject.colors!.text"
                type="color"
                class="color-picker"
              />
              <input
                v-model="styleObject.colors!.text"
                type="text"
                class="form-input color-text"
                placeholder="#000000"
              />
            </div>
          </div>
          <div class="form-group">
            <label>Background Color</label>
            <div class="color-input-group">
              <input
                v-model="styleObject.colors!.background"
                type="color"
                class="color-picker"
              />
              <input
                v-model="styleObject.colors!.background"
                type="text"
                class="form-input color-text"
                placeholder="#ffffff"
              />
            </div>
          </div>
          <div class="form-group">
            <label>Link Color</label>
            <div class="color-input-group">
              <input
                v-model="styleObject.colors!.link"
                type="color"
                class="color-picker"
              />
              <input
                v-model="styleObject.colors!.link"
                type="text"
                class="form-input color-text"
                placeholder="#0066cc"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Layout Section -->
      <div class="style-section">
        <button
          @click="toggleSection('layout')"
          class="section-header"
        >
          <Layout class="h-4 w-4" />
          <span>Layout</span>
          <ChevronDown
            v-if="expandedSections.has('layout')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('layout')" class="section-content">
          <div class="form-group">
            <label>Width</label>
            <input
              v-model="styleObject.layout!.width"
              type="text"
              class="form-input"
              placeholder="100%"
            />
          </div>
          <div class="form-group">
            <label>Height</label>
            <input
              v-model="styleObject.layout!.height"
              type="text"
              class="form-input"
              placeholder="auto"
            />
          </div>
          <div class="form-group">
            <label>Display</label>
            <select
              v-model="styleObject.layout!.display"
              class="form-input"
            >
              <option value="block">Block</option>
              <option value="flex">Flex</option>
              <option value="grid">Grid</option>
              <option value="inline">Inline</option>
              <option value="inline-block">Inline Block</option>
            </select>
          </div>
        </div>
      </div>

      <!-- Spacing Section -->
      <div class="style-section">
        <button
          @click="toggleSection('spacing')"
          class="section-header"
        >
          <Move class="h-4 w-4" />
          <span>Spacing</span>
          <ChevronDown
            v-if="expandedSections.has('spacing')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('spacing')" class="section-content">
          <div class="form-group">
            <label>Margin (Top, Right, Bottom, Left)</label>
            <div class="spacing-inputs">
              <input
                v-model="styleObject.spacing!.margin.top"
                type="text"
                class="form-input spacing-input"
                placeholder="0"
              />
              <input
                v-model="styleObject.spacing!.margin.right"
                type="text"
                class="form-input spacing-input"
                placeholder="0"
              />
              <input
                v-model="styleObject.spacing!.margin.bottom"
                type="text"
                class="form-input spacing-input"
                placeholder="0"
              />
              <input
                v-model="styleObject.spacing!.margin.left"
                type="text"
                class="form-input spacing-input"
                placeholder="0"
              />
            </div>
          </div>
          <div class="form-group">
            <label>Padding (Top, Right, Bottom, Left)</label>
            <div class="spacing-inputs">
              <input
                v-model="styleObject.spacing!.padding.top"
                type="text"
                class="form-input spacing-input"
                placeholder="0"
              />
              <input
                v-model="styleObject.spacing!.padding.right"
                type="text"
                class="form-input spacing-input"
                placeholder="0"
              />
              <input
                v-model="styleObject.spacing!.padding.bottom"
                type="text"
                class="form-input spacing-input"
                placeholder="0"
              />
              <input
                v-model="styleObject.spacing!.padding.left"
                type="text"
                class="form-input spacing-input"
                placeholder="0"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Borders Section -->
      <div class="style-section">
        <button
          @click="toggleSection('borders')"
          class="section-header"
        >
          <Square class="h-4 w-4" />
          <span>Borders</span>
          <ChevronDown
            v-if="expandedSections.has('borders')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('borders')" class="section-content">
          <div class="form-group">
            <label>Border Width</label>
            <input
              v-model="styleObject.borders!.width"
              type="text"
              class="form-input"
              placeholder="0"
            />
          </div>
          <div class="form-group">
            <label>Border Style</label>
            <select
              v-model="styleObject.borders!.style"
              class="form-input"
            >
              <option
                v-for="style in borderStyles"
                :key="style.value"
                :value="style.value"
              >
                {{ style.label }}
              </option>
            </select>
          </div>
          <div class="form-group">
            <label>Border Color</label>
            <div class="color-input-group">
              <input
                v-model="styleObject.borders!.color"
                type="color"
                class="color-picker"
              />
              <input
                v-model="styleObject.borders!.color"
                type="text"
                class="form-input color-text"
                placeholder="#000000"
              />
            </div>
          </div>
          <div class="form-group">
            <label>Border Radius</label>
            <input
              v-model="styleObject.borders!.radius"
              type="text"
              class="form-input"
              placeholder="0"
            />
          </div>
        </div>
      </div>

      <!-- Effects Section -->
      <div class="style-section">
        <button
          @click="toggleSection('effects')"
          class="section-header"
        >
          <Sparkles class="h-4 w-4" />
          <span>Effects</span>
          <ChevronDown
            v-if="expandedSections.has('effects')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('effects')" class="section-content">
          <div class="form-group">
            <label>Box Shadow</label>
            <input
              v-model="styleObject.effects!.boxShadow"
              type="text"
              class="form-input"
              placeholder="none or 0 2px 4px rgba(0,0,0,0.1)"
            />
          </div>
          <div class="form-group">
            <label>Opacity</label>
            <input
              v-model.number="styleObject.effects!.opacity"
              type="range"
              min="0"
              max="1"
              step="0.1"
              class="form-range"
            />
            <div class="range-value">{{ styleObject.effects!.opacity }}</div>
          </div>
        </div>
      </div>

      <!-- Element-Specific Styles Section -->
      <div class="style-section">
        <button
          @click="toggleSection('elements')"
          class="section-header"
        >
          <Type class="h-4 w-4" />
          <span>Element Styles</span>
          <ChevronDown
            v-if="expandedSections.has('elements')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('elements')" class="section-content">
          <div class="form-group">
            <label>Heading 1 (h1)</label>
            <div class="element-style-controls">
              <input
                v-model="(styleObject.elements!.h1 || {}).color"
                type="color"
                class="color-picker"
                placeholder="Color"
              />
              <input
                v-model="(styleObject.elements!.h1 || {}).fontSize"
                type="text"
                class="form-input"
                placeholder="Font size"
              />
            </div>
          </div>
          <div class="form-group">
            <label>Heading 2 (h2)</label>
            <div class="element-style-controls">
              <input
                v-model="(styleObject.elements!.h2 || {}).color"
                type="color"
                class="color-picker"
              />
              <input
                v-model="(styleObject.elements!.h2 || {}).fontSize"
                type="text"
                class="form-input"
                placeholder="Font size"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Table Styles Section -->
      <div class="style-section">
        <button
          @click="toggleSection('table')"
          class="section-header"
        >
          <Square class="h-4 w-4" />
          <span>Table Styles</span>
          <ChevronDown
            v-if="expandedSections.has('table')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('table')" class="section-content">
          <div class="form-group">
            <label>Header Background</label>
            <div class="color-input-group">
              <input
                v-model="styleObject.table!.headerBackground"
                type="color"
                class="color-picker"
              />
              <input
                v-model="styleObject.table!.headerBackground"
                type="text"
                class="form-input color-text"
              />
            </div>
          </div>
          <div class="form-group">
            <label>Header Text Color</label>
            <div class="color-input-group">
              <input
                v-model="styleObject.table!.headerColor"
                type="color"
                class="color-picker"
              />
              <input
                v-model="styleObject.table!.headerColor"
                type="text"
                class="form-input color-text"
              />
            </div>
          </div>
          <div class="form-group">
            <label class="checkbox-label">
              <input
                v-model="styleObject.table!.alternatingRows"
                type="checkbox"
                class="form-checkbox"
              />
              <span>Alternating Row Colors</span>
            </label>
          </div>
          <div v-if="styleObject.table!.alternatingRows" class="form-group">
            <label>Alternating Row Color</label>
            <div class="color-input-group">
              <input
                v-model="styleObject.table!.alternatingRowColor"
                type="color"
                class="color-picker"
              />
              <input
                v-model="styleObject.table!.alternatingRowColor"
                type="text"
                class="form-input color-text"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Gradient Section -->
      <div class="style-section">
        <button
          @click="toggleSection('gradient')"
          class="section-header"
        >
          <Sparkles class="h-4 w-4" />
          <span>Gradient</span>
          <ChevronDown
            v-if="expandedSections.has('gradient')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('gradient')" class="section-content">
          <div class="form-group">
            <label class="checkbox-label">
              <input
                v-model="styleObject.gradient!.enabled"
                type="checkbox"
                class="form-checkbox"
              />
              <span>Enable Gradient</span>
            </label>
          </div>
          <template v-if="styleObject.gradient!.enabled">
            <div class="form-group">
              <label>Gradient Type</label>
              <select v-model="styleObject.gradient!.type" class="form-input">
                <option value="linear">Linear</option>
                <option value="radial">Radial</option>
              </select>
            </div>
            <div class="form-group">
              <label>Direction</label>
              <input
                v-model="styleObject.gradient!.direction"
                type="text"
                class="form-input"
                placeholder="to right, 45deg, circle"
              />
            </div>
          </template>
        </div>
      </div>

      <!-- Presets Section -->
      <div class="style-section">
        <button
          @click="toggleSection('presets')"
          class="section-header"
        >
          <Sparkles class="h-4 w-4" />
          <span>Presets</span>
          <ChevronDown
            v-if="expandedSections.has('presets')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('presets')" class="section-content">
          <TemplatePresetManager
            :current-styles="styleObject"
            @apply="handlePresetApply"
            @update:styles="handlePresetStylesUpdate"
          />
        </div>
      </div>

      <!-- Watermark Section -->
      <div class="style-section">
        <button
          @click="toggleSection('watermark')"
          class="section-header"
        >
          <Droplet class="h-4 w-4" />
          <span>Watermark</span>
          <ChevronDown
            v-if="expandedSections.has('watermark')"
            class="h-4 w-4 ml-auto"
          />
          <ChevronUp v-else class="h-4 w-4 ml-auto" />
        </button>
        <div v-if="expandedSections.has('watermark')" class="section-content">
          <div class="form-group">
            <label class="checkbox-label">
              <input
                v-model="styleObject.watermark!.enabled"
                type="checkbox"
                class="form-checkbox"
              />
              <span>Enable Watermark</span>
            </label>
          </div>
          <template v-if="styleObject.watermark!.enabled">
            <div class="form-group">
              <label>Watermark Text</label>
              <input
                v-model="styleObject.watermark!.text"
                type="text"
                class="form-input"
                placeholder="DRAFT"
              />
            </div>
            <div class="form-group">
              <label>Position</label>
              <select
                v-model="styleObject.watermark!.position"
                class="form-input"
              >
                <option
                  v-for="pos in watermarkPositions"
                  :key="pos.value"
                  :value="pos.value"
                >
                  {{ pos.label }}
                </option>
              </select>
            </div>
            <div class="form-group">
              <label>Opacity</label>
              <input
                v-model.number="styleObject.watermark!.opacity"
                type="range"
                min="0"
                max="1"
                step="0.1"
                class="form-range"
              />
              <div class="range-value">{{ styleObject.watermark!.opacity }}</div>
            </div>
            <div class="form-group">
              <label>Color</label>
              <div class="color-input-group">
                <input
                  v-model="styleObject.watermark!.color"
                  type="color"
                  class="color-picker"
                />
                <input
                  v-model="styleObject.watermark!.color"
                  type="text"
                  class="form-input color-text"
                  placeholder="#999999"
                />
              </div>
            </div>
            <div class="form-group">
              <label>Font Size</label>
              <input
                v-model="styleObject.watermark!.fontSize"
                type="text"
                class="form-input"
                placeholder="48px"
              />
            </div>
            <div
              v-if="styleObject.watermark!.position === 'diagonal'"
              class="form-group"
            >
              <label>Rotation (degrees)</label>
              <input
                v-model.number="styleObject.watermark!.rotation"
                type="number"
                class="form-input"
                placeholder="-45"
              />
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.visual-style-panel {
  height: 100%;
  display: flex;
  flex-direction: column;
  background: hsl(var(--card));
}

.panel-header {
  padding: 1rem;
  border-bottom: 1px solid hsl(var(--border));
}

.style-sections {
  flex: 1;
  overflow-y: auto;
  padding: 0.5rem;
}

.style-section {
  margin-bottom: 0.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.5rem;
  overflow: hidden;
  background: hsl(var(--card));
}

.section-header {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.75rem 1rem;
  background: hsl(var(--muted) / 0.5);
  border: none;
  cursor: pointer;
  transition: background 0.2s;
  text-align: left;
  font-weight: 500;
  color: hsl(var(--foreground));
}

.section-header:hover {
  background: hsl(var(--muted));
}

.section-content {
  padding: 1rem;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.form-group label {
  font-size: 0.875rem;
  font-weight: 500;
  color: hsl(var(--foreground));
}

.form-input {
  padding: 0.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: hsl(var(--background));
  color: hsl(var(--foreground));
  font-size: 0.875rem;
}

.form-input:focus {
  outline: none;
  border-color: hsl(var(--primary));
  ring: 2px;
  ring-color: hsl(var(--primary) / 0.2);
}

.color-input-group {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}

.color-picker {
  width: 3rem;
  height: 2.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  cursor: pointer;
  padding: 0;
}

.color-text {
  flex: 1;
}

.spacing-inputs {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 0.5rem;
}

.spacing-input {
  width: 100%;
}

.form-range {
  width: 100%;
  height: 0.5rem;
  border-radius: 0.25rem;
  background: hsl(var(--muted));
  outline: none;
  -webkit-appearance: none;
}

.form-range::-webkit-slider-thumb {
  -webkit-appearance: none;
  appearance: none;
  width: 1rem;
  height: 1rem;
  border-radius: 50%;
  background: hsl(var(--primary));
  cursor: pointer;
}

.form-range::-moz-range-thumb {
  width: 1rem;
  height: 1rem;
  border-radius: 50%;
  background: hsl(var(--primary));
  cursor: pointer;
  border: none;
}

.range-value {
  font-size: 0.875rem;
  color: hsl(var(--muted-foreground));
  text-align: center;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}

.form-checkbox {
  width: 1rem;
  height: 1rem;
  cursor: pointer;
}

.element-style-controls {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}

.element-style-controls .form-input {
  flex: 1;
}
</style>

