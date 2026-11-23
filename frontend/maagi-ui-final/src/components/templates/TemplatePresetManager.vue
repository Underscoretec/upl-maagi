<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Save, Download, Upload, Trash2, Check, X } from 'lucide-vue-next'
import type { PresetStyle, TemplateStyleObject } from '@/types/templateStyles'
import {
  getPresets,
  savePreset,
  deletePreset,
  exportPresets,
  importPresets,
  getDefaultPresets,
  createPresetFromStyles,
} from '@/utils/templatePresets'

const props = defineProps<{
  currentStyles: Partial<TemplateStyleObject>
}>()

const emit = defineEmits<{
  'apply': [preset: PresetStyle]
  'update:styles': [styles: Partial<TemplateStyleObject>]
}>()

const presets = ref<PresetStyle[]>([])
const showSaveDialog = ref(false)
const newPresetName = ref('')
const newPresetDescription = ref('')
const showImportDialog = ref(false)
const importJson = ref('')

onMounted(() => {
  loadPresets()
})

const loadPresets = () => {
  const saved = getPresets()
  const defaults = getDefaultPresets()
  presets.value = [...defaults, ...saved]
}

const handleSave = () => {
  if (!newPresetName.value.trim()) return

  try {
    const preset = createPresetFromStyles(
      newPresetName.value.trim(),
      props.currentStyles,
      newPresetDescription.value.trim() || undefined
    )
    loadPresets()
    showSaveDialog.value = false
    newPresetName.value = ''
    newPresetDescription.value = ''
  } catch (error) {
    console.error('Failed to save preset:', error)
    alert('Failed to save preset. Please try again.')
  }
}

const handleDelete = (id: string) => {
  if (!confirm('Are you sure you want to delete this preset?')) return

  if (deletePreset(id)) {
    loadPresets()
  }
}

const handleApply = (preset: PresetStyle) => {
  emit('apply', preset)
  emit('update:styles', preset.styles)
}

const handleExport = () => {
  const json = exportPresets()
  const blob = new Blob([json], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `template-presets-${new Date().toISOString().split('T')[0]}.json`
  a.click()
  URL.revokeObjectURL(url)
}

const handleImport = () => {
  try {
    const result = importPresets(importJson.value)
    loadPresets()
    showImportDialog.value = false
    importJson.value = ''
    alert(`Imported ${result.success} preset(s)${result.errors.length > 0 ? ` with ${result.errors.length} error(s)` : ''}`)
  } catch (error) {
    alert(`Failed to import presets: ${error}`)
  }
}

const filteredPresets = computed(() => {
  return presets.value.filter(p => !p.id.startsWith('default') || p.id === 'default')
})
</script>

<template>
  <div class="preset-manager">
    <div class="preset-header">
      <h3 class="preset-title">Style Presets</h3>
      <div class="preset-actions">
        <button @click="showSaveDialog = true" class="action-btn save-btn">
          <Save class="h-4 w-4" />
          Save Current
        </button>
        <button @click="handleExport" class="action-btn">
          <Download class="h-4 w-4" />
          Export
        </button>
        <button @click="showImportDialog = true" class="action-btn">
          <Upload class="h-4 w-4" />
          Import
        </button>
      </div>
    </div>

    <div class="presets-list">
      <div
        v-for="preset in filteredPresets"
        :key="preset.id"
        class="preset-item"
      >
        <div class="preset-info">
          <h4 class="preset-name">{{ preset.name }}</h4>
          <p v-if="preset.description" class="preset-description">
            {{ preset.description }}
          </p>
          <p v-if="preset.updatedAt" class="preset-date">
            Updated: {{ new Date(preset.updatedAt).toLocaleDateString() }}
          </p>
        </div>
        <div class="preset-item-actions">
          <button
            @click="handleApply(preset)"
            class="preset-btn apply-btn"
          >
            Apply
          </button>
          <button
            v-if="!preset.id.startsWith('default')"
            @click="handleDelete(preset.id)"
            class="preset-btn delete-btn"
          >
            <Trash2 class="h-4 w-4" />
          </button>
        </div>
      </div>

      <div v-if="filteredPresets.length === 0" class="empty-state">
        <p>No presets saved yet. Save your current styles to create a preset.</p>
      </div>
    </div>

    <!-- Save Dialog -->
    <div v-if="showSaveDialog" class="dialog-overlay" @click.self="showSaveDialog = false">
      <div class="dialog" @click.stop>
        <div class="dialog-header">
          <h3>Save Preset</h3>
          <button @click="showSaveDialog = false" class="dialog-close">
            <X class="h-4 w-4" />
          </button>
        </div>
        <div class="dialog-content">
          <div class="form-group">
            <label>Preset Name</label>
            <input
              v-model="newPresetName"
              type="text"
              placeholder="My Custom Style"
              class="form-input"
            />
          </div>
          <div class="form-group">
            <label>Description (optional)</label>
            <textarea
              v-model="newPresetDescription"
              placeholder="A brief description of this preset..."
              class="form-input"
              rows="3"
            ></textarea>
          </div>
        </div>
        <div class="dialog-footer">
          <button @click="showSaveDialog = false" class="btn-secondary">
            Cancel
          </button>
          <button @click="handleSave" class="btn-primary" :disabled="!newPresetName.trim()">
            <Check class="h-4 w-4" />
            Save
          </button>
        </div>
      </div>
    </div>

    <!-- Import Dialog -->
    <div v-if="showImportDialog" class="dialog-overlay" @click.self="showImportDialog = false">
      <div class="dialog" @click.stop>
        <div class="dialog-header">
          <h3>Import Presets</h3>
          <button @click="showImportDialog = false" class="dialog-close">
            <X class="h-4 w-4" />
          </button>
        </div>
        <div class="dialog-content">
          <div class="form-group">
            <label>Paste JSON preset data</label>
            <textarea
              v-model="importJson"
              placeholder="Paste preset JSON here..."
              class="form-input"
              rows="10"
            ></textarea>
          </div>
        </div>
        <div class="dialog-footer">
          <button @click="showImportDialog = false" class="btn-secondary">
            Cancel
          </button>
          <button @click="handleImport" class="btn-primary" :disabled="!importJson.trim()">
            <Upload class="h-4 w-4" />
            Import
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.preset-manager {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.preset-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 1rem;
  border-bottom: 1px solid hsl(var(--border));
}

.preset-title {
  font-size: 1rem;
  font-weight: 600;
  color: hsl(var(--foreground));
}

.preset-actions {
  display: flex;
  gap: 0.5rem;
}

.action-btn {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 0.75rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: hsl(var(--background));
  color: hsl(var(--foreground));
  font-size: 0.875rem;
  cursor: pointer;
  transition: all 0.2s;
}

.action-btn:hover {
  background: hsl(var(--accent));
}

.save-btn {
  background: hsl(var(--primary));
  color: hsl(var(--primary-foreground));
  border-color: hsl(var(--primary));
}

.save-btn:hover {
  background: hsl(var(--primary) / 0.9);
}

.presets-list {
  flex: 1;
  overflow-y: auto;
  padding: 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.preset-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 1rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: hsl(var(--card));
  gap: 1rem;
}

.preset-info {
  flex: 1;
}

.preset-name {
  font-size: 0.875rem;
  font-weight: 600;
  color: hsl(var(--foreground));
  margin-bottom: 0.25rem;
}

.preset-description {
  font-size: 0.75rem;
  color: hsl(var(--muted-foreground));
  margin-bottom: 0.25rem;
}

.preset-date {
  font-size: 0.75rem;
  color: hsl(var(--muted-foreground));
}

.preset-item-actions {
  display: flex;
  gap: 0.5rem;
}

.preset-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0.5rem 0.75rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: hsl(var(--background));
  color: hsl(var(--foreground));
  font-size: 0.875rem;
  cursor: pointer;
  transition: all 0.2s;
}

.preset-btn:hover {
  background: hsl(var(--accent));
}

.apply-btn {
  background: hsl(var(--primary));
  color: hsl(var(--primary-foreground));
  border-color: hsl(var(--primary));
}

.apply-btn:hover {
  background: hsl(var(--primary) / 0.9);
}

.delete-btn {
  color: hsl(var(--destructive));
  border-color: hsl(var(--destructive));
}

.delete-btn:hover {
  background: hsl(var(--destructive));
  color: hsl(var(--destructive-foreground));
}

.empty-state {
  text-align: center;
  padding: 2rem;
  color: hsl(var(--muted-foreground));
}

.dialog-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.dialog {
  background: white;
  border-radius: 0.5rem;
  box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1);
  width: 90%;
  max-width: 500px;
  display: flex;
  flex-direction: column;
  max-height: 80vh;
}

.dialog-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 1rem 1.5rem;
  border-bottom: 1px solid hsl(var(--border));
}

.dialog-header h3 {
  font-size: 1.125rem;
  font-weight: 600;
  color: hsl(var(--foreground));
}

.dialog-close {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0.25rem;
  border: none;
  background: transparent;
  cursor: pointer;
  color: hsl(var(--muted-foreground));
  border-radius: 0.25rem;
}

.dialog-close:hover {
  background: hsl(var(--accent));
  color: hsl(var(--foreground));
}

.dialog-content {
  flex: 1;
  overflow-y: auto;
  padding: 1.5rem;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  font-size: 0.875rem;
  font-weight: 500;
  color: hsl(var(--foreground));
  margin-bottom: 0.5rem;
}

.form-input {
  width: 100%;
  padding: 0.5rem 0.75rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  font-size: 0.875rem;
  font-family: inherit;
}

.form-input:focus {
  outline: none;
  border-color: hsl(var(--primary));
  ring: 2px;
  ring-color: hsl(var(--primary) / 0.2);
}

.dialog-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 0.5rem;
  padding: 1rem 1.5rem;
  border-top: 1px solid hsl(var(--border));
}

.btn-secondary {
  padding: 0.5rem 1rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: hsl(var(--background));
  color: hsl(var(--foreground));
  font-size: 0.875rem;
  cursor: pointer;
}

.btn-secondary:hover {
  background: hsl(var(--accent));
}

.btn-primary {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 1rem;
  border: 1px solid hsl(var(--primary));
  border-radius: 0.375rem;
  background: hsl(var(--primary));
  color: hsl(var(--primary-foreground));
  font-size: 0.875rem;
  cursor: pointer;
}

.btn-primary:hover:not(:disabled) {
  background: hsl(var(--primary) / 0.9);
}

.btn-primary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
