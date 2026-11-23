/**
 * Template preset management utilities
 * Handles saving, loading, and managing template style presets
 */

import type { PresetStyle, TemplateStyleObject } from '@/types/templateStyles'
import { defaultStyleObject } from '@/types/templateStyles'

const PRESET_STORAGE_KEY = 'maagi_template_presets'
const MAX_PRESETS = 50

/**
 * Get all saved presets from localStorage
 */
export function getPresets(): PresetStyle[] {
  try {
    const stored = localStorage.getItem(PRESET_STORAGE_KEY)
    if (!stored) return []
    const presets = JSON.parse(stored) as PresetStyle[]
    return Array.isArray(presets) ? presets : []
  } catch (error) {
    console.error('Failed to load presets:', error)
    return []
  }
}

/**
 * Save a preset to localStorage
 */
export function savePreset(preset: Omit<PresetStyle, 'id' | 'createdAt' | 'updatedAt'>): PresetStyle {
  const presets = getPresets()
  
  // Check if preset with same name exists
  const existingIndex = presets.findIndex(p => p.name === preset.name)
  
  const existingPreset = existingIndex >= 0 ? presets[existingIndex] : undefined
  const newPreset: PresetStyle = {
    ...preset,
    id: existingPreset?.id || generatePresetId(),
    createdAt: existingPreset?.createdAt || new Date().toISOString(),
    updatedAt: new Date().toISOString(),
  }

  if (existingIndex >= 0) {
    // Update existing preset
    presets[existingIndex] = newPreset
  } else {
    // Add new preset
    if (presets.length >= MAX_PRESETS) {
      // Remove oldest preset
      presets.shift()
    }
    presets.push(newPreset)
  }

  try {
    localStorage.setItem(PRESET_STORAGE_KEY, JSON.stringify(presets))
  } catch (error) {
    console.error('Failed to save preset:', error)
    throw new Error('Failed to save preset. Storage may be full.')
  }

  return newPreset
}

/**
 * Delete a preset by ID
 */
export function deletePreset(id: string): boolean {
  const presets = getPresets()
  const index = presets.findIndex(p => p.id === id)
  
  if (index === -1) return false

  presets.splice(index, 1)
  
  try {
    localStorage.setItem(PRESET_STORAGE_KEY, JSON.stringify(presets))
    return true
  } catch (error) {
    console.error('Failed to delete preset:', error)
    return false
  }
}

/**
 * Get a preset by ID
 */
export function getPresetById(id: string): PresetStyle | null {
  const presets = getPresets()
  return presets.find(p => p.id === id) || null
}

/**
 * Get a preset by name
 */
export function getPresetByName(name: string): PresetStyle | null {
  const presets = getPresets()
  return presets.find(p => p.name === name) || null
}

/**
 * Generate a unique preset ID
 */
function generatePresetId(): string {
  return `preset_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
}

/**
 * Create a preset from a style object
 */
export function createPresetFromStyles(
  name: string,
  styles: Partial<TemplateStyleObject>,
  description?: string
): PresetStyle {
  return savePreset({
    name,
    description,
    styles,
  })
}

/**
 * Apply a preset to a style object
 */
export function applyPreset(
  preset: PresetStyle,
  currentStyles: Partial<TemplateStyleObject>
): Partial<TemplateStyleObject> {
  // Deep merge preset styles with current styles
  return deepMerge(currentStyles, preset.styles)
}

/**
 * Deep merge two objects
 */
function deepMerge(target: any, source: any): any {
  const output = { ...target }
  
  if (isObject(target) && isObject(source)) {
    Object.keys(source).forEach(key => {
      if (isObject(source[key])) {
        if (!(key in target)) {
          Object.assign(output, { [key]: source[key] })
        } else {
          output[key] = deepMerge(target[key], source[key])
        }
      } else {
        Object.assign(output, { [key]: source[key] })
      }
    })
  }
  
  return output
}

function isObject(item: any): boolean {
  return item && typeof item === 'object' && !Array.isArray(item)
}

/**
 * Export presets as JSON
 */
export function exportPresets(): string {
  const presets = getPresets()
  return JSON.stringify(presets, null, 2)
}

/**
 * Import presets from JSON
 */
export function importPresets(json: string): { success: number; errors: string[] } {
  try {
    const imported = JSON.parse(json) as PresetStyle[]
    
    if (!Array.isArray(imported)) {
      throw new Error('Invalid preset format')
    }

    const presets = getPresets()
    const errors: string[] = []
    let success = 0

    imported.forEach((preset) => {
      try {
        // Validate preset structure
        if (!preset.name || !preset.styles) {
          errors.push(`Invalid preset: ${preset.name || 'unnamed'}`)
          return
        }

        // Check for duplicate names
        const existing = presets.find(p => p.name === preset.name)
        if (existing) {
          // Update existing
          const index = presets.findIndex(p => p.id === existing.id)
          presets[index] = {
            ...preset,
            id: existing.id,
            createdAt: existing.createdAt || new Date().toISOString(),
            updatedAt: new Date().toISOString(),
          }
        } else {
          // Add new
          presets.push({
            ...preset,
            id: preset.id || generatePresetId(),
            createdAt: preset.createdAt || new Date().toISOString(),
            updatedAt: new Date().toISOString(),
          })
        }
        success++
      } catch (error) {
        errors.push(`Failed to import preset: ${preset.name || 'unnamed'}`)
      }
    })

    // Limit to MAX_PRESETS
    if (presets.length > MAX_PRESETS) {
      presets.splice(MAX_PRESETS)
    }

    localStorage.setItem(PRESET_STORAGE_KEY, JSON.stringify(presets))

    return { success, errors }
  } catch (error) {
    throw new Error(`Failed to import presets: ${error}`)
  }
}

/**
 * Get default/built-in presets
 */
export function getDefaultPresets(): PresetStyle[] {
  return [
    {
      id: 'default',
      name: 'Default',
      description: 'Default template style',
      styles: defaultStyleObject,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    },
    {
      id: 'professional',
      name: 'Professional',
      description: 'Clean and professional style',
      styles: {
        ...defaultStyleObject,
        typography: {
          ...defaultStyleObject.typography,
          fontFamily: "'Inter', 'Segoe UI', 'Roboto', sans-serif",
          fontSize: '13px',
        },
        colors: {
          ...defaultStyleObject.colors,
          heading: '#60A5FA',
          accent: '#60A5FA',
        },
      },
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    },
    {
      id: 'classic',
      name: 'Classic',
      description: 'Traditional formal style',
      styles: {
        ...defaultStyleObject,
        typography: {
          ...defaultStyleObject.typography,
          fontFamily: "'Georgia', 'Times New Roman', serif",
          fontSize: '12px',
        },
        colors: {
          ...defaultStyleObject.colors,
          text: '#000000',
          background: '#ffffff',
        },
      },
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    },
  ]
}
