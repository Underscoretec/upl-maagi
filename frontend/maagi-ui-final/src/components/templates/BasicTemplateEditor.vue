<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { Upload, Eye, EyeOff, Code } from 'lucide-vue-next'
import { safeTemplateUpdate, extractFontFamily, extractFontSize } from '@/utils/templateParser'
import VariablePicker from './VariablePicker.vue'

interface Props {
  modelValue: string
  documentType?: string
  defaultTemplate?: string
}

const props = withDefaults(defineProps<Props>(), {
  documentType: 'invoice',
  defaultTemplate: '',
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'update:html': [html: string]
  'update:css': [css: string]
}>()

// Form data
const colors = ref({
  primary: '#000000',
  secondary: '#333333',
  text: '#000000',
  background: '#ffffff',
})

const textContent = ref({
  companyName: '',
  documentTitle: 'FACTURE',
  statusStampText: 'SOLDÉE',
  serviceStampText: 'Service Recouvrement',
  signatureText: 'Signature',
  footerText: '',
  notes: '',
})

const images = ref({
  companyLogo: '',
  headerImage: '',
})

const fonts = ref({
  family: 'Arial',
  baseSize: 12,
  headingMultiplier: 2,
})

const sections = ref({
  showStatusStamp: true,
  showNotes: true,
  showFooter: true,
  showServiceStamp: true,
})

const statusStamp = ref({
  opacity: 0.7,
  fontSize: 48,
})

const currentTemplate = ref(props.defaultTemplate || props.modelValue || '')
const showPreview = ref(false)
const showVariablePicker = ref(false)

// Available font families
const fontFamilies = [
  'Arial',
  'Helvetica',
  'Times New Roman',
  'Courier New',
  'Georgia',
  'Verdana',
  'Tahoma',
  'Trebuchet MS',
]

// Initialize from template
onMounted(() => {
  if (props.defaultTemplate) {
    originalTemplate.value = props.defaultTemplate
    currentTemplate.value = props.defaultTemplate
    initializeFromTemplate(props.defaultTemplate)
  } else if (props.modelValue) {
    originalTemplate.value = props.modelValue
    currentTemplate.value = props.modelValue
    initializeFromTemplate(props.modelValue)
  }
})

watch(() => props.defaultTemplate, (newTemplate) => {
  if (newTemplate) {
    originalTemplate.value = newTemplate
    currentTemplate.value = newTemplate
    initializeFromTemplate(newTemplate)
    applyChanges()
  }
})

watch(() => props.modelValue, (newValue) => {
  if (newValue && newValue !== currentTemplate.value && !props.defaultTemplate) {
    currentTemplate.value = newValue
    initializeFromTemplate(newValue)
  }
}, { immediate: true })

// Initialize form values from template
const initializeFromTemplate = (template: string) => {
  // Extract font family
  fonts.value.family = extractFontFamily(template)
  fonts.value.baseSize = extractFontSize(template)

  // Try to extract colors from CSS (simplified - would need more sophisticated parsing)
  const colorMatches = template.match(/color:\s*([^;]+)/gi)
  if (colorMatches && colorMatches.length > 0) {
    const firstColor = colorMatches[0].replace(/color:\s*/i, '').trim()
    if (firstColor.startsWith('#')) {
      colors.value.text = firstColor
    }
  }

  // Extract logo URL if present
  const logoMatch = template.match(/logo_url[^"]*"([^"]+)"/i)
  if (logoMatch && logoMatch[1]) {
    images.value.companyLogo = logoMatch[1]
  }

  // Try to extract company name from template
  // Look for AGIRE Group or other company names
  const companyNameMatch = template.match(/(?:<div[^>]*>|{{data\.company\.name}}|<strong[^>]*>)\s*(AGIRE\s+Group|AGIRE\s+group|{{data\.company\.name}})(?:\s*<\/div>|<\/strong>)/i)
  if (companyNameMatch && companyNameMatch[1] && !companyNameMatch[1].includes('{{')) {
    textContent.value.companyName = companyNameMatch[1]
  }

  // Also check for company name in div with font-size 18px
  const companyDivMatch = template.match(/<div[^>]*style="[^"]*font-size:\s*18px[^"]*"[^>]*>([^<]+)<\/div>/i)
  if (companyDivMatch && companyDivMatch[1] && !companyDivMatch[1].includes('{{')) {
    textContent.value.companyName = companyDivMatch[1].trim()
  }

  // Extract status stamp text
  const statusStampMatch = template.match(/<div[^>]*class=["']status-stamp["'][^>]*>([^<]+)<\/div>/i)
  if (statusStampMatch && statusStampMatch[1]) {
    textContent.value.statusStampText = statusStampMatch[1].trim()
  }

  // Extract status stamp opacity and font size from CSS
  const statusStampCssMatch = template.match(/\.status-stamp\s*\{[^}]*opacity:\s*([^;]+)[^}]*font-size:\s*(\d+)px/i)
  if (statusStampCssMatch) {
    if (statusStampCssMatch[1]) {
      statusStamp.value.opacity = parseFloat(statusStampCssMatch[1].trim()) || 0.7
    }
    if (statusStampCssMatch[2]) {
      statusStamp.value.fontSize = parseInt(statusStampCssMatch[2], 10) || 48
    }
  }

  // Extract service stamp text
  const serviceStampMatch = template.match(/<div[^>]*style="[^"]*font-weight:\s*bold[^"]*"[^>]*>([^<]+)<\/div>/i)
  if (serviceStampMatch && serviceStampMatch[1] && !serviceStampMatch[1].includes('{{')) {
    textContent.value.serviceStampText = serviceStampMatch[1].trim()
  }

  // Extract signature text
  const signatureMatch = template.match(/(?:Signature|signature)[^<]*/i)
  if (signatureMatch) {
    const sigText = signatureMatch[0].trim()
    if (sigText && !sigText.includes('{{')) {
      textContent.value.signatureText = sigText
    }
  }
}

// Store original template to always start fresh
const originalTemplate = ref('')

// Apply changes to template
const applyChanges = () => {
  // Always start from the original template or default template
  const baseTemplate = originalTemplate.value || props.defaultTemplate || props.modelValue || currentTemplate.value
  if (!baseTemplate) return

  let updated = baseTemplate

  // Apply colors directly to CSS for better control
  const styleMatch = updated.match(/<style[^>]*>([\s\S]*?)<\/style>/i)
  if (styleMatch && styleMatch[1]) {
    let css = styleMatch[1]

    // Apply primary color to headings - replace existing or add
    if (css.match(/\.header-left\s+h1/i)) {
      css = css.replace(/(\.header-left\s+h1\s*\{[^}]*?)(color:\s*[^;]+)([^}]*\})/gi, `$1color: ${colors.value.primary};$3`)
      // If color property doesn't exist, add it
      if (!css.match(/\.header-left\s+h1[^}]*color:/i)) {
        css = css.replace(/(\.header-left\s+h1\s*\{)([^}]*)(\})/i, `$1$2\n  color: ${colors.value.primary};$3`)
      }
    } else {
      css += `\n.header-left h1 { color: ${colors.value.primary}; }\n`
    }

    // Apply text color to body
    if (css.match(/^body\s*\{/im)) {
      css = css.replace(/(body\s*\{[^}]*?)(color:\s*[^;]+)([^}]*\})/gi, `$1color: ${colors.value.text};$3`)
      if (!css.match(/body\s*\{[^}]*color:/i)) {
        css = css.replace(/(body\s*\{)([^}]*)(\})/i, `$1$2\n  color: ${colors.value.text};$3`)
      }
    } else {
      css += `\nbody { color: ${colors.value.text}; }\n`
    }

    // Apply background color
    if (css.match(/\.invoice-container\s*\{/i)) {
      css = css.replace(/(\.invoice-container\s*\{[^}]*?)(background:\s*[^;]+)([^}]*\})/gi, `$1background: ${colors.value.background};$3`)
      if (!css.match(/\.invoice-container\s*\{[^}]*background:/i)) {
        css = css.replace(/(\.invoice-container\s*\{)([^}]*)(\})/i, `$1$2\n  background: ${colors.value.background};$3`)
      }
    } else {
      css += `\n.invoice-container { background: ${colors.value.background}; }\n`
    }

    // Apply secondary color to header border
    if (css.match(/\.header\s*\{/i)) {
      if (css.match(/\.header\s*\{[^}]*border-bottom:/i)) {
        // Replace existing border-bottom color
        css = css.replace(/(\.header\s*\{[^}]*?)(border-bottom:\s*)([^;]+)([^}]*\})/gi, (match, before, prop, value, after) => {
          // Extract width and style, replace color
          const parts: string[] = value.trim().split(/\s+/)
          const width = parts.find((p) => /^\d+px$/.test(p)) || '2px'
          const style = parts.find((p) => /^(solid|dashed|dotted|double)$/i.test(p)) || 'solid'
          return `${before}${prop}${width} ${style} ${colors.value.secondary};${after}`
        })
      } else {
        // Add border-bottom
        css = css.replace(/(\.header\s*\{)([^}]*)(\})/i, `$1$2\n  border-bottom: 2px solid ${colors.value.secondary};$3`)
      }
    }

    // Apply secondary color to recipient-box border
    if (css.match(/\.recipient-box\s*\{/i)) {
      if (css.match(/\.recipient-box\s*\{[^}]*border:/i)) {
        css = css.replace(/(\.recipient-box\s*\{[^}]*?)(border:\s*)([^;]+)([^}]*\})/gi, (match, before, prop, value, after) => {
          const parts = value.trim().split(/\s+/)
          if (parts.length >= 2) {
            // border: width style -> add color
            return `${before}${prop}${parts[0]} ${parts[1]} ${colors.value.secondary};${after}`
          }
          return `${before}${prop}2px solid ${colors.value.secondary};${after}`
        })
      } else {
        css = css.replace(/(\.recipient-box\s*\{)([^}]*)(\})/i, `$1$2\n  border: 2px solid ${colors.value.secondary};$3`)
      }
    }

    updated = updated.replace(styleMatch[0], `<style>${css}</style>`)
  }

  // Apply text content directly to preserve Handlebars syntax
  // Apply document title (h1) - replace FACTURE or any text in h1
  if (textContent.value.documentTitle.trim()) {
    // First try to replace FACTURE specifically
    updated = updated.replace(/(<h1[^>]*>)[^<]*FACTURE[^<]*(<\/h1>)/i, `$1${textContent.value.documentTitle}$2`)
    // Then replace any h1 content in header-left
    updated = updated.replace(/(<h1[^>]*>)([^<]*)(<\/h1>)/i, (match, open, content, close) => {
      // Only replace if it's empty, contains FACTURE, or is a placeholder
      if (!content.trim() || content.includes('FACTURE') || content.match(/^\s*$/)) {
        return `${open}${textContent.value.documentTitle}${close}`
      }
      return match
    })
  }

  // Apply company name - replace Handlebars variable or existing text
  if (textContent.value.companyName.trim()) {
    const companyName = textContent.value.companyName

    // Replace Handlebars variable {{data.company.name}} anywhere it appears
    updated = updated.replace(/{{data\.company\.name}}/gi, companyName)

    // Replace in header-left div with font-size 18px (with or without Handlebars conditional)
    updated = updated.replace(
      /({{#if\s+data\.company\.name}})?\s*(<div[^>]*style="[^"]*font-size:\s*18px[^"]*"[^>]*>)\s*({{data\.company\.name}})?([^<]*?)(<\/div>)/gi,
      `$2${companyName}$5`
    )

    // Replace in divs with font-size 14px (for receipt templates)
    updated = updated.replace(
      /({{#if\s+data\.company\.name}})?\s*(<div[^>]*style="[^"]*font-size:\s*14px[^"]*"[^>]*>)\s*({{data\.company\.name}})?([^<]*?)(<\/div>)/gi,
      `$2${companyName}$5`
    )

    // Replace in service stamp area (margin-top: 20px)
    updated = updated.replace(
      /({{#if\s+data\.company\.name}})?\s*(<div[^>]*style="[^"]*margin-top:\s*20px[^"]*"[^>]*>)\s*({{data\.company\.name}})?([^<]*?)(<\/div>)/gi,
      `$2${companyName}$5`
    )

    // Replace in any div that contains company name (fallback)
    updated = updated.replace(
      /(<div[^>]*>)\s*({{data\.company\.name}})\s*(<\/div>)/gi,
      `$1${companyName}$3`
    )

    // Replace static text "AGIRE Group" or "AGIRE group" anywhere (case insensitive)
    updated = updated.replace(/AGIRE\s+Group/gi, companyName)
    updated = updated.replace(/AGIRE\s+group/gi, companyName)
    updated = updated.replace(/AGIRE\s+GROUP/gi, companyName)

    // Replace in logo div (e.g., <div class="logo"><strong>AGIRE Group</strong>...)
    updated = updated.replace(
      /(<div[^>]*class=["']logo["'][^>]*>[\s\S]*?<strong[^>]*>)\s*AGIRE[^<]*?\s*(<\/strong>)/gi,
      `$1${companyName}$2`
    )

    // Replace in logo alt attribute
    updated = updated.replace(/(<img[^>]*alt=")([^"]*)([^"]*company[^"]*)([^"]*")/gi, `$1${companyName}$4`)
    updated = updated.replace(/(<img[^>]*alt=")([^"]*AGIRE[^"]*)([^"]*")/gi, `$1${companyName}$3`)

    // Replace in any strong tags that might contain company name
    updated = updated.replace(/(<strong[^>]*>)\s*AGIRE[^<]*?\s*(<\/strong>)/gi, `$1${companyName}$2`)

    // Replace in footer/notes sections that mention company
    updated = updated.replace(/(généré[^<]*par[^<]*)(AGIRE[^<]*?)([^<]*système)/gi, `$1${companyName}$3`)
    updated = updated.replace(/(système[^<]*gestion[^<]*)(AGIRE[^<]*?)([^<]*)/gi, `$1${companyName}$3`)
  }

  // Apply footer text
  if (textContent.value.footerText.trim()) {
    // Find existing footer div and replace content
    if (updated.match(/<div[^>]*class=["']footer["']/i)) {
      updated = updated.replace(
        /(<div[^>]*class=["']footer["'][^>]*>)([\s\S]*?)(<\/div>)/i,
        `$1${textContent.value.footerText}$3`
      )
    } else {
      // Add footer before closing invoice-container div
      updated = updated.replace(
        /(\s*<\/div>\s*<\/body>)/i,
        `\n      <div class="footer">${textContent.value.footerText}</div>$1`
      )
    }
  }

  // Apply status stamp text, opacity, and size
  if (textContent.value.statusStampText.trim()) {
    // Replace in status-stamp div
    updated = updated.replace(
      /(<div[^>]*class=["']status-stamp["'][^>]*>)([^<]+)(<\/div>)/gi,
      `$1${textContent.value.statusStampText}$3`
    )
  }

  // Apply status stamp opacity and font size to CSS
  const styleMatchForStamp = updated.match(/<style[^>]*>([\s\S]*?)<\/style>/i)
  if (styleMatchForStamp && styleMatchForStamp[1]) {
    let css = styleMatchForStamp[1]

    // Update opacity
    if (css.match(/\.status-stamp\s*\{/i)) {
      // Replace existing opacity
      css = css.replace(
        /(\.status-stamp\s*\{[^}]*?)(opacity:\s*[^;]+)([^}]*\})/gi,
        `$1opacity: ${statusStamp.value.opacity};$3`
      )
      // If opacity doesn't exist, add it
      if (!css.match(/\.status-stamp[^}]*opacity:/i)) {
        css = css.replace(
          /(\.status-stamp\s*\{)([^}]*)(\})/i,
          `$1$2\n  opacity: ${statusStamp.value.opacity};$3`
        )
      }

      // Update font-size
      css = css.replace(
        /(\.status-stamp\s*\{[^}]*?)(font-size:\s*\d+px)([^}]*\})/gi,
        `$1font-size: ${statusStamp.value.fontSize}px;$3`
      )
      // If font-size doesn't exist, add it
      if (!css.match(/\.status-stamp[^}]*font-size:/i)) {
        css = css.replace(
          /(\.status-stamp\s*\{)([^}]*)(\})/i,
          `$1$2\n  font-size: ${statusStamp.value.fontSize}px;$3`
        )
      }
    }

    updated = updated.replace(styleMatchForStamp[0], `<style>${css}</style>`)
  }

  // Apply service stamp text
  if (textContent.value.serviceStampText.trim()) {
    // Replace in service stamp box (font-weight: bold)
    updated = updated.replace(
      /(<div[^>]*style="[^"]*font-weight:\s*bold[^"]*margin-bottom:\s*5px[^"]*"[^>]*>)([^<]+)(<\/div>)/gi,
      `$1${textContent.value.serviceStampText}$3`
    )
  }

  // Apply signature text
  if (textContent.value.signatureText.trim()) {
    // Replace signature text in service stamp area (within service-stamp-box)
    updated = updated.replace(
      /(<div[^>]*class=["']service-stamp-box["'][^>]*>[\s\S]*?<div[^>]*style="[^"]*border-top[^"]*"[^>]*>)([^<]*Signature[^<]*?)(<\/div>)/gi,
      `$1${textContent.value.signatureText}$3`
    )
    // Also handle if it's just "Signature" text in service stamp context
    updated = updated.replace(
      /(service-stamp[^>]*>[\s\S]*?border-top[^>]*>)\s*(Signature|signature)\s*(<\/div>)/gi,
      `$1${textContent.value.signatureText}$3`
    )
  }

  // Apply notes - replace in footer-note section
  if (textContent.value.notes.trim()) {
    // Replace existing notes section
    if (updated.match(/class=["']footer-note["']/i)) {
      updated = updated.replace(
        /({{#if\s+data\.notes}})?\s*(<div[^>]*class=["']footer-note["'][^>]*>[\s\S]*?<strong>NB:<\/strong>\s*)({{data\.notes}})?([^<]*?)(<\/div>)/gi,
        `$2${textContent.value.notes}$5`
      )
    } else {
      // Add notes section after amount-in-words
      updated = updated.replace(
        /(<div class="amount-in-words">[\s\S]*?<\/div>)/i,
        `$1\n      {{#if data.notes}}\n      <div class="footer-note">\n        <strong>NB:</strong> ${textContent.value.notes}\n      </div>\n      {{/if}}`
      )
    }
  }

  // Apply other updates using safeTemplateUpdate
  updated = safeTemplateUpdate(updated, {
    images: {
      'logo': images.value.companyLogo,
    },
    fontFamily: fonts.value.family,
    fontSize: fonts.value.baseSize,
  })

  // Apply font family
  updated = updated.replace(
    /font-family:\s*['"]?[^;'"]+['"]?/gi,
    `font-family: '${fonts.value.family}', sans-serif`
  )

  // Apply font size
  updated = updated.replace(
    /font-size:\s*\d+px/gi,
    `font-size: ${fonts.value.baseSize}px`
  )

  // Apply heading size
  const headingSize = fonts.value.baseSize * fonts.value.headingMultiplier
  updated = updated.replace(
    /\.header-left h1\s*\{[^}]*font-size:\s*\d+px/gi,
    `.header-left h1 { font-size: ${headingSize}px`
  )

  // Apply logo
  if (images.value.companyLogo) {
    updated = updated.replace(
      /<img[^>]*logo[^>]*src=["'][^"']*["']/gi,
      `<img src="${images.value.companyLogo}"`
    )
    updated = updated.replace(
      /{{#if\s+data\.company\.logo_url}}/gi,
      images.value.companyLogo ? '{{#if data.company.logo_url}}' : '{{#if false}}'
    )
  }

  // Apply section visibility
  // Status stamp visibility
  if (!sections.value.showStatusStamp) {
    // Hide status stamp by changing conditional to false
    updated = updated.replace(
      /{{#if\s+\(eq\s+data\.status\s+"paid"\)}}/gi,
      '{{#if false}}'
    )
  } else {
    // Show status stamp - restore conditional
    updated = updated.replace(
      /{{#if\s+false}}[\s\S]*?status-stamp[\s\S]*?{{#\/if}}/gi,
      (match) => {
        return match.replace(/{{#if\s+false}}/gi, '{{#if (eq data.status "paid")}}')
      }
    )
    // Also handle if it was just the conditional without the stamp yet
    updated = updated.replace(
      /{{#if\s+false}}\s*<div[^>]*class=["']status-stamp/gi,
      '{{#if (eq data.status "paid")}}<div class="status-stamp'
    )
  }

  // Also apply opacity-based hiding (if opacity is 0, hide via CSS)
  if (statusStamp.value.opacity === 0) {
    const styleMatchForOpacity = updated.match(/<style[^>]*>([\s\S]*?)<\/style>/i)
    if (styleMatchForOpacity && styleMatchForOpacity[1]) {
      let css = styleMatchForOpacity[1]
      // Add display: none if opacity is 0
      if (css.match(/\.status-stamp\s*\{/i)) {
        css = css.replace(
          /(\.status-stamp\s*\{[^}]*?)(\})/i,
          `$1\n  display: none;$2`
        )
      }
      updated = updated.replace(styleMatchForOpacity[0], `<style>${css}</style>`)
    }
  } else {
    // Remove display: none if opacity is not 0
    const styleMatchForOpacity = updated.match(/<style[^>]*>([\s\S]*?)<\/style>/i)
    if (styleMatchForOpacity && styleMatchForOpacity[1]) {
      let css = styleMatchForOpacity[1]
      css = css.replace(/\.status-stamp[^}]*display:\s*none[^}]*/gi, (match) => {
        return match.replace(/\s*display:\s*none;?/gi, '')
      })
      updated = updated.replace(styleMatchForOpacity[0], `<style>${css}</style>`)
    }
  }

  if (!sections.value.showNotes) {
    updated = updated.replace(
      /{{#if\s+data\.notes}}/gi,
      '{{#if false}}'
    )
  }

  currentTemplate.value = updated

  // Extract HTML and CSS
  const htmlMatch = updated.match(/<body[^>]*>([\s\S]*?)<\/body>/i)
  const cssMatch = updated.match(/<style[^>]*>([\s\S]*?)<\/style>/i)

  const html = (htmlMatch && htmlMatch[1]) ? htmlMatch[1] : ''
  const css = (cssMatch && cssMatch[1]) ? cssMatch[1] : ''

  emit('update:html', html)
  emit('update:css', css)
  emit('update:modelValue', updated)
}

// Watch for external modelValue changes
watch(() => props.modelValue, (newValue) => {
  if (newValue && newValue !== currentTemplate.value) {
    currentTemplate.value = newValue
  }
}, { immediate: true })

// Watch for changes and apply
watch([colors, textContent, images, fonts, sections, statusStamp], () => {
  applyChanges()
}, { deep: true })

// Handle image upload
const handleImageUpload = (e: Event, type: 'logo' | 'header') => {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (file) {
    const reader = new FileReader()
    reader.onload = (e) => {
      const result = e.target?.result as string
      if (type === 'logo') {
        images.value.companyLogo = result
      } else {
        images.value.headerImage = result
      }
    }
    reader.readAsDataURL(file)
  }
}

// Toggle preview
const togglePreview = () => {
  showPreview.value = !showPreview.value
}

// Handle variable insertion
const handleVariableInsert = (variable: string) => {
  // This would typically insert into a text editor
  // For now, we'll just emit it for parent component to handle
  emit('update:modelValue', currentTemplate.value + variable)
  showVariablePicker.value = false
}
</script>

<template>
  <div class="basic-template-editor">
    <div class="editor-header">
      <h3 class="text-sm font-semibold">Basic Mode - Simple Customization</h3>
      <div class="header-actions">
        <button @click="showVariablePicker = true" class="preview-toggle" title="Insert Variable">
          <Code class="h-4 w-4" />
          Variables
        </button>
        <button @click="togglePreview" class="preview-toggle">
          <Eye v-if="!showPreview" class="h-4 w-4" />
          <EyeOff v-else class="h-4 w-4" />
          {{ showPreview ? 'Hide' : 'Show' }} Preview
        </button>
      </div>
    </div>

    <div class="editor-content">
      <!-- Form Section -->
      <div class="form-section" :class="{ 'hidden': showPreview }">
        <!-- Colors Section -->
        <div class="form-group">
          <h4 class="form-section-title">Colors</h4>
          <div class="form-grid">
            <div class="form-item">
              <label class="form-label">Primary Color</label>
              <div class="color-input-group">
                <input
                  v-model="colors.primary"
                  type="color"
                  class="color-input"
                />
                <input
                  v-model="colors.primary"
                  type="text"
                  class="color-text-input"
                />
              </div>
              <p class="form-hint">Used for headings and accents</p>
            </div>

            <div class="form-item">
              <label class="form-label">Secondary Color</label>
              <div class="color-input-group">
                <input
                  v-model="colors.secondary"
                  type="color"
                  class="color-input"
                />
                <input
                  v-model="colors.secondary"
                  type="text"
                  class="color-text-input"
                />
              </div>
              <p class="form-hint">Used for borders and highlights</p>
            </div>

            <div class="form-item">
              <label class="form-label">Text Color</label>
              <div class="color-input-group">
                <input
                  v-model="colors.text"
                  type="color"
                  class="color-input"
                />
                <input
                  v-model="colors.text"
                  type="text"
                  class="color-text-input"
                />
              </div>
              <p class="form-hint">Main text color</p>
            </div>

            <div class="form-item">
              <label class="form-label">Background Color</label>
              <div class="color-input-group">
                <input
                  v-model="colors.background"
                  type="color"
                  class="color-input"
                />
                <input
                  v-model="colors.background"
                  type="text"
                  class="color-text-input"
                />
              </div>
              <p class="form-hint">Document background</p>
            </div>
          </div>
        </div>

        <!-- Text Content Section -->
        <div class="form-group">
          <h4 class="form-section-title">Text Content</h4>

          <!-- Primary details -->
          <div class="form-grid">
            <div class="form-item">
              <label class="form-label">Company Name</label>
              <input
                v-model="textContent.companyName"
                type="text"
                class="form-input"
                placeholder="Your Company Name"
              />
            </div>

            <div class="form-item">
              <label class="form-label">Document Title</label>
              <input
                v-model="textContent.documentTitle"
                type="text"
                class="form-input"
                placeholder="FACTURE"
              />
            </div>

            <div class="form-item">
              <label class="form-label">Status Stamp Text</label>
              <input
                v-model="textContent.statusStampText"
                type="text"
                class="form-input"
                placeholder="SOLDÉE"
              />
              <p class="form-hint">Text shown on paid invoices (e.g., SOLDÉE, PAID)</p>
            </div>

            <div class="form-item">
              <label class="form-label">Status Stamp Opacity</label>
              <input
                v-model.number="statusStamp.opacity"
                type="range"
                min="0"
                max="1"
                step="0.1"
                class="form-input"
              />
              <div class="flex items-center justify-between text-xs text-muted-foreground mt-1">
                <span>0 (Hidden)</span>
                <span class="font-semibold">{{ statusStamp.opacity }}</span>
                <span>1 (Fully Visible)</span>
              </div>
              <p class="form-hint">Adjust transparency of the status stamp</p>
            </div>

            <div class="form-item">
              <label class="form-label">Status Stamp Size (px)</label>
              <input
                v-model.number="statusStamp.fontSize"
                type="number"
                min="24"
                max="120"
                class="form-input"
              />
              <p class="form-hint">Font size of the status stamp text</p>
            </div>

            <div class="form-item">
              <label class="form-label">Service Stamp Text</label>
              <input
                v-model="textContent.serviceStampText"
                type="text"
                class="form-input"
                placeholder="Service Recouvrement"
              />
              <p class="form-hint">Service name in the stamp box</p>
            </div>

            <div class="form-item">
              <label class="form-label">Signature Text</label>
              <input
                v-model="textContent.signatureText"
                type="text"
                class="form-input"
                placeholder="Signature"
              />
              <p class="form-hint">Text below signature line</p>
            </div>
          </div>

          <!-- Footer / Notes -->
          <div class="form-grid">
            <div class="form-item">
              <label class="form-label">Footer Text</label>
              <textarea
                v-model="textContent.footerText"
                class="form-input"
                rows="2"
                placeholder="Footer information"
              ></textarea>
            </div>

            <div class="form-item">
              <label class="form-label">Notes/Terms</label>
              <textarea
                v-model="textContent.notes"
                class="form-input"
                rows="3"
                placeholder="Additional notes or terms"
              ></textarea>
            </div>
          </div>
        </div>

        <!-- Images/Logos Section -->
        <div class="form-group">
          <h4 class="form-section-title">Images & Logos</h4>
          <div class="form-grid">
            <div class="form-item">
              <label class="form-label">Company Logo</label>
              <div class="image-upload-area">
                <input
                  type="file"
                  accept="image/*"
                  @change="handleImageUpload($event, 'logo')"
                  class="file-input"
                  id="logo-upload"
                />
                <label for="logo-upload" class="upload-button">
                  <Upload class="h-4 w-4" />
                  Upload Logo
                </label>
                <input
                  v-model="images.companyLogo"
                  type="text"
                  class="form-input mt-2"
                  placeholder="Or enter image URL"
                />
                <div v-if="images.companyLogo" class="image-preview">
                  <img :src="images.companyLogo" alt="Logo preview" />
                </div>
              </div>
            </div>

            <div class="form-item">
              <label class="form-label">Header Image</label>
              <div class="image-upload-area">
                <input
                  type="file"
                  accept="image/*"
                  @change="handleImageUpload($event, 'header')"
                  class="file-input"
                  id="header-upload"
                />
                <label for="header-upload" class="upload-button">
                  <Upload class="h-4 w-4" />
                  Upload Image
                </label>
                <input
                  v-model="images.headerImage"
                  type="text"
                  class="form-input mt-2"
                  placeholder="Or enter image URL"
                />
                <div v-if="images.headerImage" class="image-preview">
                  <img :src="images.headerImage" alt="Header preview" />
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Fonts Section -->
        <div class="form-group">
          <h4 class="form-section-title">Fonts</h4>
          <div class="form-grid">
            <div class="form-item">
              <label class="form-label">Font Family</label>
              <select v-model="fonts.family" class="form-input">
                <option v-for="font in fontFamilies" :key="font" :value="font">
                  {{ font }}
                </option>
              </select>
            </div>

            <div class="form-item">
              <label class="form-label">Base Font Size (px)</label>
              <input
                v-model.number="fonts.baseSize"
                type="number"
                min="8"
                max="24"
                class="form-input"
              />
            </div>

            <div class="form-item">
              <label class="form-label">Heading Size Multiplier</label>
              <input
                v-model.number="fonts.headingMultiplier"
                type="number"
                min="1"
                max="3"
                step="0.1"
                class="form-input"
              />
              <p class="form-hint">Heading size = Base × Multiplier</p>
            </div>
          </div>
        </div>

        <!-- Sections Visibility -->
        <div class="form-group">
          <h4 class="form-section-title">Sections</h4>
          <div class="form-grid">
            <div class="form-item">
              <label class="checkbox-label">
                <input
                  v-model="sections.showStatusStamp"
                  type="checkbox"
                  class="checkbox-input"
                />
                <span>Show Status Stamp</span>
              </label>
            </div>

            <div class="form-item">
              <label class="checkbox-label">
                <input
                  v-model="sections.showNotes"
                  type="checkbox"
                  class="checkbox-input"
                />
                <span>Show Notes Section</span>
              </label>
            </div>

            <div class="form-item">
              <label class="checkbox-label">
                <input
                  v-model="sections.showFooter"
                  type="checkbox"
                  class="checkbox-input"
                />
                <span>Show Footer</span>
              </label>
            </div>

            <div class="form-item">
              <label class="checkbox-label">
                <input
                  v-model="sections.showServiceStamp"
                  type="checkbox"
                  class="checkbox-input"
                />
                <span>Show Service Stamp</span>
              </label>
            </div>
          </div>
        </div>
      </div>

      <!-- Preview Section -->
      <div class="preview-section" :class="{ 'hidden': !showPreview }">
        <div class="preview-container">
          <iframe
            :srcdoc="currentTemplate"
            class="preview-iframe"
            frameborder="0"
          ></iframe>
        </div>
      </div>
    </div>

    <!-- Variable Picker -->
    <VariablePicker
      v-model="showVariablePicker"
      :document-type="documentType"
      @insert="handleVariableInsert"
    />
  </div>
</template>

<style scoped>
.basic-template-editor {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
  background: #f5f5f5;
  overflow: hidden;
}

.editor-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.75rem 1rem;
  background: white;
  border-bottom: 1px solid hsl(var(--border));
  flex-shrink: 0;
}

.header-actions {
  display: flex;
  gap: 0.5rem;
}

.preview-toggle {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 1rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: white;
  cursor: pointer;
  font-size: 0.875rem;
}

.preview-toggle:hover {
  background: hsl(var(--accent));
}

.editor-content {
  flex: 1;
  overflow: auto;
  padding: 1rem;
}

.form-section {
  max-width: 1200px;
  margin: 0 auto;
}

.form-section.hidden {
  display: none;
}

.preview-section {
  height: 100%;
}

.preview-section.hidden {
  display: none;
}

.preview-container {
  height: 100%;
  background: white;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  overflow: hidden;
}

.preview-iframe {
  width: 100%;
  height: 100%;
  border: none;
}

.form-group {
  background: white;
  border: 1px solid hsl(var(--border));
  border-radius: 0.75rem;
  padding: 1.75rem;
  margin-bottom: 1.25rem;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.04);
}

.form-section-title {
  font-size: 1rem;
  font-weight: 700;
  margin-bottom: 1.25rem;
  color: hsl(var(--foreground));
}

.form-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 1.25rem 1rem;
}

.form-item {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  flex: 1 1 calc(50% - 0.5rem);
  min-width: 300px;
}

.form-label {
  font-size: 0.9rem;
  font-weight: 600;
  color: hsl(var(--foreground));
}

.form-input {
  width: 100%;
  padding: 0.6rem 0.65rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.5rem;
  font-size: 0.9rem;
  background: white;
}

.form-input:focus {
  outline: none;
  border-color: hsl(var(--primary));
  box-shadow: 0 0 0 3px hsl(var(--primary) / 0.15);
}

.form-input[type="range"] {
  padding: 0;
  height: 6px;
  background: linear-gradient(
    90deg,
    hsl(var(--primary)) 0%,
    hsl(var(--primary)) calc(var(--value, 0) * 100%),
    #d1d5db calc(var(--value, 0) * 100%),
    #d1d5db 100%
  );
  border: none;
  border-radius: 999px;
  appearance: none;
}

.form-input[type="range"]::-webkit-slider-thumb {
  appearance: none;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: hsl(var(--primary));
  border: 2px solid white;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.2);
  cursor: pointer;
  margin-top: -6px;
}

.form-input[type="range"]::-moz-range-thumb {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: hsl(var(--primary));
  border: 2px solid white;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.2);
  cursor: pointer;
}

.form-hint {
  font-size: 0.78rem;
  color: hsl(var(--muted-foreground));
  line-height: 1.4;
}

.color-input-group {
  display: flex;
  gap: 0.6rem;
  align-items: center;
}

.color-input {
  width: 60px;
  height: 42px;
  border: 1px solid hsl(var(--border));
  border-radius: 0.5rem;
  cursor: pointer;
}

.color-text-input {
  flex: 1;
  padding: 0.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.5rem;
  font-size: 0.9rem;
  font-family: monospace;
}

.image-upload-area {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.file-input {
  display: none;
}

.upload-button {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 1rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: hsl(var(--accent));
  cursor: pointer;
  font-size: 0.875rem;
  justify-content: center;
}

.upload-button:hover {
  background: hsl(var(--accent) / 0.8);
}

.image-preview {
  margin-top: 0.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  padding: 0.5rem;
  background: #f9f9f9;
}

.image-preview img {
  max-width: 200px;
  max-height: 100px;
  display: block;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
  font-size: 0.9rem;
  font-weight: 600;
  color: hsl(var(--foreground));
}

.checkbox-input {
  width: 1rem;
  height: 1rem;
  cursor: pointer;
}

.mt-2 {
  margin-top: 0.5rem;
}

.text-sm {
  font-size: 0.875rem;
}

.font-semibold {
  font-weight: 600;
}
</style>

