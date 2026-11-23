/**
 * CSS generation and merging utilities for template editor
 * Handles CSS extraction, generation from style objects, and merging into HTML
 */

import type { TemplateStyleObject, WatermarkConfig } from '@/types/templateStyles'

/**
 * Extract CSS from HTML template
 */
export function extractCssFromHtml(html: string): string {
  if (!html || !html.trim()) return ''

  // Match <style> tags (with or without attributes)
  const styleMatch = html.match(/<style[^>]*>([\s\S]*?)<\/style>/i)
  if (styleMatch && styleMatch[1]) {
    return styleMatch[1].trim()
  }

  return ''
}

/**
 * Generate CSS from style object
 */
export function generateCssFromStyleObject(styleObj: Partial<TemplateStyleObject>): string {
  const cssRules: string[] = []

  // Typography
  if (styleObj.typography) {
    const typo = styleObj.typography
    cssRules.push(`body {`)
    if (typo.fontFamily) cssRules.push(`  font-family: ${typo.fontFamily};`)
    if (typo.fontSize) cssRules.push(`  font-size: ${typo.fontSize};`)
    if (typo.fontWeight) cssRules.push(`  font-weight: ${typo.fontWeight};`)
    if (typo.lineHeight) cssRules.push(`  line-height: ${typo.lineHeight};`)
    if (typo.textAlign) cssRules.push(`  text-align: ${typo.textAlign};`)
    if (typo.letterSpacing) cssRules.push(`  letter-spacing: ${typo.letterSpacing};`)
    if (typo.wordSpacing) cssRules.push(`  word-spacing: ${typo.wordSpacing};`)
    if (typo.textTransform) cssRules.push(`  text-transform: ${typo.textTransform};`)
    if (typo.textDecoration) cssRules.push(`  text-decoration: ${typo.textDecoration};`)
    cssRules.push(`}`)
  }

  // Colors
  if (styleObj.colors) {
    const colors = styleObj.colors
    if (colors.text) {
      cssRules.push(`body { color: ${colors.text}; }`)
    }
    if (colors.background) {
      cssRules.push(`body { background-color: ${colors.background}; }`)
    }
    if (colors.link) {
      cssRules.push(`a { color: ${colors.link}; }`)
    }
    if (colors.heading) {
      cssRules.push(`h1, h2, h3, h4, h5, h6 { color: ${colors.heading}; }`)
    }
    if (colors.border) {
      cssRules.push(`.template-container { border-color: ${colors.border}; }`)
    }
    if (colors.accent) {
      cssRules.push(`.accent { color: ${colors.accent}; }`)
    }
  }

  // Layout
  if (styleObj.layout) {
    const layout = styleObj.layout
    cssRules.push(`.template-container {`)
    if (layout.width) cssRules.push(`  width: ${layout.width};`)
    if (layout.height) cssRules.push(`  height: ${layout.height};`)
    if (layout.display) cssRules.push(`  display: ${layout.display};`)
    if (layout.flexDirection) cssRules.push(`  flex-direction: ${layout.flexDirection};`)
    if (layout.justifyContent) cssRules.push(`  justify-content: ${layout.justifyContent};`)
    if (layout.alignItems) cssRules.push(`  align-items: ${layout.alignItems};`)
    cssRules.push(`}`)
  }

  // Spacing
  if (styleObj.spacing) {
    const spacing = styleObj.spacing
    if (spacing.margin) {
      const m = spacing.margin
      cssRules.push(`.template-container { margin: ${m.top} ${m.right} ${m.bottom} ${m.left}; }`)
    }
    if (spacing.padding) {
      const p = spacing.padding
      cssRules.push(`.template-container { padding: ${p.top} ${p.right} ${p.bottom} ${p.left}; }`)
    }
  }

  // Borders
  if (styleObj.borders) {
    const borders = styleObj.borders
    if (borders.width && borders.style !== 'none') {
      cssRules.push(
        `.template-container { border: ${borders.width} ${borders.style} ${borders.color}; }`,
      )
    }
    if (borders.radius) {
      cssRules.push(`.template-container { border-radius: ${borders.radius}; }`)
    }
  }

  // Effects
  if (styleObj.effects) {
    const effects = styleObj.effects
    if (effects.boxShadow && effects.boxShadow !== 'none') {
      cssRules.push(`.template-container { box-shadow: ${effects.boxShadow}; }`)
    }
    if (effects.opacity !== undefined && effects.opacity !== 1) {
      cssRules.push(`.template-container { opacity: ${effects.opacity}; }`)
    }
  }

  // Element-specific styles
  if (styleObj.elements) {
    const elements = styleObj.elements
    if (elements.h1) {
      cssRules.push(`h1 {`)
      Object.entries(elements.h1).forEach(([key, value]) => {
        if (value) {
          const cssProp = key.replace(/([A-Z])/g, '-$1').toLowerCase()
          cssRules.push(`  ${cssProp}: ${value};`)
        }
      })
      cssRules.push(`}`)
    }
    if (elements.h2) {
      cssRules.push(`h2 {`)
      Object.entries(elements.h2).forEach(([key, value]) => {
        if (value) {
          const cssProp = key.replace(/([A-Z])/g, '-$1').toLowerCase()
          cssRules.push(`  ${cssProp}: ${value};`)
        }
      })
      cssRules.push(`}`)
    }
    if (elements.h3) {
      cssRules.push(`h3 {`)
      Object.entries(elements.h3).forEach(([key, value]) => {
        if (value) {
          const cssProp = key.replace(/([A-Z])/g, '-$1').toLowerCase()
          cssRules.push(`  ${cssProp}: ${value};`)
        }
      })
      cssRules.push(`}`)
    }
    if (elements.p) {
      cssRules.push(`p {`)
      Object.entries(elements.p).forEach(([key, value]) => {
        if (value) {
          const cssProp = key.replace(/([A-Z])/g, '-$1').toLowerCase()
          cssRules.push(`  ${cssProp}: ${value};`)
        }
      })
      cssRules.push(`}`)
    }
    if (elements.a) {
      cssRules.push(`a {`)
      Object.entries(elements.a).forEach(([key, value]) => {
        if (value) {
          const cssProp = key.replace(/([A-Z])/g, '-$1').toLowerCase()
          cssRules.push(`  ${cssProp}: ${value};`)
        }
      })
      cssRules.push(`}`)
    }
  }

  // Table styles
  if (styleObj.table) {
    const table = styleObj.table
    cssRules.push(`table {`)
    if (table.borderColor) cssRules.push(`  border-color: ${table.borderColor};`)
    if (table.borderWidth) cssRules.push(`  border-width: ${table.borderWidth};`)
    if (table.borderStyle) cssRules.push(`  border-style: ${table.borderStyle};`)
    cssRules.push(`}`)

    if (table.headerBackground || table.headerColor) {
      cssRules.push(`thead th {`)
      if (table.headerBackground) cssRules.push(`  background-color: ${table.headerBackground};`)
      if (table.headerColor) cssRules.push(`  color: ${table.headerColor};`)
      if (table.cellPadding) cssRules.push(`  padding: ${table.cellPadding};`)
      cssRules.push(`}`)
    }

    if (table.cellPadding) {
      cssRules.push(`td { padding: ${table.cellPadding}; }`)
    }

    if (table.alternatingRows && table.alternatingRowColor) {
      cssRules.push(`tbody tr:nth-child(even) { background-color: ${table.alternatingRowColor}; }`)
    }
  }

  // Gradient
  if (styleObj.gradient && styleObj.gradient.enabled) {
    const grad = styleObj.gradient
    let gradientValue = ''

    if (grad.type === 'linear') {
      const direction = grad.direction || 'to right'
      const colors = grad.colors.join(', ')
      gradientValue = `linear-gradient(${direction}, ${colors})`
    } else if (grad.type === 'radial') {
      const direction = grad.direction || 'circle'
      const colors = grad.colors.join(', ')
      gradientValue = `radial-gradient(${direction}, ${colors})`
    }

    if (gradientValue) {
      cssRules.push(`.template-container { background: ${gradientValue}; }`)
    }
  }

  // Responsive styles
  if (styleObj.responsive && styleObj.responsive.enabled && styleObj.responsive.breakpoints) {
    styleObj.responsive.breakpoints.forEach((breakpoint) => {
      cssRules.push(`@media (max-width: ${breakpoint.maxWidth}) {`)
      // Generate CSS for breakpoint styles (avoid recursion by only including specific properties)
      if (breakpoint.styles.typography) {
        const typo = breakpoint.styles.typography
        cssRules.push(`  body {`)
        if (typo.fontSize) cssRules.push(`    font-size: ${typo.fontSize};`)
        if (typo.fontFamily) cssRules.push(`    font-family: ${typo.fontFamily};`)
        cssRules.push(`  }`)
      }
      if (breakpoint.styles.colors) {
        const colors = breakpoint.styles.colors
        if (colors.text) cssRules.push(`  body { color: ${colors.text}; }`)
        if (colors.background) cssRules.push(`  body { background-color: ${colors.background}; }`)
      }
      cssRules.push(`}`)
    })
  }

  return cssRules.join('\n')
}

/**
 * Generate watermark CSS
 */
export function generateWatermarkCss(watermark: WatermarkConfig): string {
  if (!watermark.enabled) return ''

  const cssRules: string[] = []
  cssRules.push(`.template-watermark {`)
  cssRules.push(`  position: absolute;`)
  cssRules.push(`  z-index: 1000;`)
  cssRules.push(`  pointer-events: none;`)
  cssRules.push(`  color: ${watermark.color};`)
  cssRules.push(`  font-size: ${watermark.fontSize};`)
  cssRules.push(`  opacity: ${watermark.opacity};`)
  cssRules.push(`  font-weight: bold;`)

  // Position based on watermark position
  switch (watermark.position) {
    case 'center':
      cssRules.push(`  top: 50%;`)
      cssRules.push(`  left: 50%;`)
      cssRules.push(`  transform: translate(-50%, -50%);`)
      break
    case 'diagonal':
      cssRules.push(`  top: 50%;`)
      cssRules.push(`  left: 50%;`)
      cssRules.push(`  transform: translate(-50%, -50%) rotate(${watermark.rotation}deg);`)
      break
    case 'top-right':
      cssRules.push(`  top: 20px;`)
      cssRules.push(`  right: 20px;`)
      break
    case 'top-left':
      cssRules.push(`  top: 20px;`)
      cssRules.push(`  left: 20px;`)
      break
    case 'bottom-right':
      cssRules.push(`  bottom: 20px;`)
      cssRules.push(`  right: 20px;`)
      break
    case 'bottom-left':
      cssRules.push(`  bottom: 20px;`)
      cssRules.push(`  left: 20px;`)
      break
  }

  cssRules.push(`}`)

  return cssRules.join('\n')
}

/**
 * Generate watermark HTML element
 */
export function generateWatermarkHtml(watermark: WatermarkConfig): string {
  if (!watermark.enabled) return ''
  return `<div class="template-watermark">${watermark.text}</div>`
}

/**
 * Merge CSS with conflict resolution
 * New CSS overrides existing CSS for same selectors
 */
export function mergeCss(css1: string, css2: string): string {
  if (!css1) return css2 || ''
  if (!css2) return css1 || ''

  // Simple merge: append css2 to css1
  // CSS specificity will handle overrides
  return `${css1.trim()}\n\n/* Merged styles */\n${css2.trim()}`
}

/**
 * Merge CSS into HTML template
 */
export function mergeCssIntoHtml(
  bodyHtml: string,
  css: string,
  existingCss?: string,
  watermark?: WatermarkConfig,
): string {
  if (!bodyHtml || !bodyHtml.trim()) {
    bodyHtml = '<p></p>'
  }

  // Combine existing CSS and new CSS with better merging
  let combinedCss = ''
  if (existingCss && existingCss.trim()) {
    combinedCss = existingCss.trim()
  }
  if (css && css.trim()) {
    if (combinedCss) {
      // Use merge function for better conflict resolution
      combinedCss = mergeCss(combinedCss, css.trim())
    } else {
      combinedCss = css.trim()
    }
  }

  // If no CSS at all, use empty string (will be handled by caller)

  // Add watermark CSS if enabled
  if (watermark && watermark.enabled) {
    const watermarkCss = generateWatermarkCss(watermark)
    if (watermarkCss) {
      combinedCss += '\n\n/* Watermark styles */\n' + watermarkCss
    }
  }

  // Check if bodyHtml already has full HTML structure
  const hasHtmlStructure = bodyHtml.includes('<!doctype') || bodyHtml.includes('<html')

  if (hasHtmlStructure) {
    let result = bodyHtml

    // Extract or replace style tag
    if (combinedCss) {
      // Replace existing style tag or add new one
      if (result.includes('<style')) {
        result = result.replace(
          /<style[^>]*>[\s\S]*?<\/style>/i,
          `<style>\n${combinedCss}\n</style>`,
        )
      } else {
        // Find head tag and add style
        const headMatch = result.match(/<head[^>]*>([\s\S]*?)<\/head>/i)
        if (headMatch) {
          result = result.replace(
            /<head[^>]*>([\s\S]*?)<\/head>/i,
            `<head>${headMatch[1]}\n<style>\n${combinedCss}\n</style>\n</head>`,
          )
        } else {
          // No head tag, add before body
          result = result.replace(
            /<body/i,
            `<head>\n<style>\n${combinedCss}\n</style>\n</head>\n<body`,
          )
        }
      }
    }

    // Add watermark HTML if enabled
    if (watermark && watermark.enabled) {
      const watermarkHtml = generateWatermarkHtml(watermark)
      // Find body tag and add watermark (only if not already present)
      if (!result.includes('template-watermark')) {
        result = result.replace(/<body([^>]*)>/i, `<body$1>${watermarkHtml}`)
      }
    }

    return result
  }

  // Build full HTML structure
  const watermarkHtml = watermark && watermark.enabled ? generateWatermarkHtml(watermark) : ''

  return `<!doctype html>
<html>
  <head>
    <meta charset="UTF-8">
    ${combinedCss ? `<style>\n${combinedCss}\n</style>` : ''}
  </head>
  <body>
    ${watermarkHtml}
    ${bodyHtml}
  </body>
</html>`
}

/**
 * Parse CSS back to style object (for loading defaults)
 * This is a simplified parser - may not handle all CSS cases
 */
export function parseCssToStyleObject(css: string): Partial<TemplateStyleObject> {
  const styleObj: Partial<TemplateStyleObject> = {}

  if (!css || !css.trim()) return styleObj

  // Extract body styles
  const bodyMatch = css.match(/body\s*\{([^}]+)\}/i)
  if (bodyMatch && bodyMatch[1]) {
    const bodyStyles = bodyMatch[1]
    styleObj.typography = {
      fontFamily: (extractCssValue(bodyStyles, 'font-family') ||
        'Arial, Helvetica, sans-serif') as string,
      fontSize: (extractCssValue(bodyStyles, 'font-size') || '12px') as string,
      fontWeight: (extractCssValue(bodyStyles, 'font-weight') || '400') as string,
      lineHeight: (extractCssValue(bodyStyles, 'line-height') || '1.4') as string,
      textAlign: (extractCssValue(bodyStyles, 'text-align') || 'left') as
        | 'left'
        | 'center'
        | 'right'
        | 'justify',
    }
    styleObj.colors = {
      text: (extractCssValue(bodyStyles, 'color') || '#000000') as string,
      background: (extractCssValue(bodyStyles, 'background-color') || '#ffffff') as string,
      link: (extractCssValue(css, 'a.*color') || '#0066cc') as string,
    }
  }

  return styleObj
}

/**
 * Extract CSS property value from CSS string
 */
function extractCssValue(css: string, property: string): string | null {
  // Handle simple property:value
  const regex = new RegExp(`${property}\\s*:\\s*([^;]+)`, 'i')
  const match = css.match(regex)
  if (match && match[1]) {
    return match[1].trim()
  }
  return null
}

/**
 * Sanitize CSS (basic validation)
 */
export function sanitizeCss(css: string): string {
  if (!css || !css.trim()) return ''

  // Remove potentially dangerous CSS
  const sanitized = css
    .replace(/expression\s*\(/gi, '') // Remove IE expressions
    .replace(/javascript\s*:/gi, '') // Remove javascript: URLs
    .replace(/@import/gi, '') // Remove @import (security risk)
    .replace(/behavior\s*:/gi, '') // Remove IE behaviors

  return sanitized.trim()
}

/**
 * Format CSS (basic formatting)
 */
export function formatCss(css: string): string {
  if (!css || !css.trim()) return ''

  // Basic formatting: add newlines after semicolons and closing braces
  return css
    .replace(/\s*\{\s*/g, ' {\n  ')
    .replace(/\s*\}\s*/g, '\n}\n')
    .replace(/\s*;\s*/g, ';\n  ')
    .replace(/\n\s*\n/g, '\n')
    .trim()
}
