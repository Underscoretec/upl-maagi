/**
 * Template parsing utilities for Basic Mode editor
 */

/**
 * Extract CSS custom properties from a template
 */
export function extractCssVariables(htmlTemplate: string): Record<string, string> {
  const variables: Record<string, string> = {}
  const styleMatch = htmlTemplate.match(/<style[^>]*>([\s\S]*?)<\/style>/i)

  if (styleMatch && styleMatch[1]) {
    const css = styleMatch[1]
    const varMatches = css.matchAll(/--([\w-]+):\s*([^;]+);/g)

    for (const match of varMatches) {
      if (match[1] && match[2]) {
        variables[match[1]] = match[2].trim()
      }
    }
  }

  return variables
}

/**
 * Replace CSS custom properties in a template
 */
export function replaceCssVariables(
  htmlTemplate: string,
  variables: Record<string, string>,
): string {
  let result = htmlTemplate

  for (const [key, value] of Object.entries(variables)) {
    const regex = new RegExp(`--${key}:\\s*[^;]+;`, 'g')
    result = result.replace(regex, `--${key}: ${value};`)
  }

  return result
}

/**
 * Extract text content from specific elements
 */
export function extractTextContent(htmlTemplate: string, selector: string): string[] {
  const parser = new DOMParser()
  const doc = parser.parseFromString(htmlTemplate, 'text/html')
  const elements = doc.querySelectorAll(selector)

  return Array.from(elements)
    .map((el) => el.textContent || '')
    .filter(Boolean)
}

/**
 * Replace text content in specific elements
 */
export function replaceTextContent(
  htmlTemplate: string,
  replacements: Record<string, string>,
): string {
  let result = htmlTemplate

  for (const [selector, newText] of Object.entries(replacements)) {
    const parser = new DOMParser()
    const doc = parser.parseFromString(result, 'text/html')
    const elements = doc.querySelectorAll(selector)

    elements.forEach((el) => {
      if (el.textContent) {
        el.textContent = newText
      }
    })

    result = doc.documentElement.outerHTML
  }

  return result
}

/**
 * Extract image sources from template
 */
export function extractImageSources(htmlTemplate: string): Record<string, string> {
  const images: Record<string, string> = {}
  const parser = new DOMParser()
  const doc = parser.parseFromString(htmlTemplate, 'text/html')
  const imgElements = doc.querySelectorAll('img')

  imgElements.forEach((img, index) => {
    const key = img.getAttribute('data-image-key') || `image-${index}`
    images[key] = img.getAttribute('src') || ''
  })

  return images
}

/**
 * Replace image sources in template
 */
export function replaceImageSources(
  htmlTemplate: string,
  replacements: Record<string, string>,
): string {
  const result = htmlTemplate
  const parser = new DOMParser()
  const doc = parser.parseFromString(result, 'text/html')
  const imgElements = doc.querySelectorAll('img')

  imgElements.forEach((img, index) => {
    const key = img.getAttribute('data-image-key') || `image-${index}`
    if (replacements[key]) {
      img.setAttribute('src', replacements[key])
    }
  })

  return doc.documentElement.outerHTML
}

/**
 * Extract font family from template
 */
export function extractFontFamily(htmlTemplate: string): string {
  const styleMatch = htmlTemplate.match(/<style[^>]*>([\s\S]*?)<\/style>/i)

  if (styleMatch && styleMatch[1]) {
    const css = styleMatch[1]
    const fontMatch = css.match(/font-family:\s*['"]?([^;'"]+)['"]?/i)

    if (fontMatch && fontMatch[1]) {
      // Get first font from the list
      const firstFont = fontMatch[1].split(',')[0]
      if (firstFont) {
        return firstFont.trim().replace(/['"]/g, '')
      }
    }
  }

  return 'Arial'
}

/**
 * Replace font family in template
 */
export function replaceFontFamily(htmlTemplate: string, fontFamily: string): string {
  const styleMatch = htmlTemplate.match(/<style[^>]*>([\s\S]*?)<\/style>/i)

  if (styleMatch && styleMatch[0] && styleMatch[1]) {
    const css = styleMatch[1]
    const updatedCss = css.replace(
      /font-family:\s*['"]?[^;'"]+['"]?/gi,
      `font-family: '${fontFamily}', sans-serif`,
    )

    return htmlTemplate.replace(styleMatch[0], `<style>${updatedCss}</style>`)
  }

  return htmlTemplate
}

/**
 * Extract font size from template
 */
export function extractFontSize(htmlTemplate: string): number {
  const styleMatch = htmlTemplate.match(/<style[^>]*>([\s\S]*?)<\/style>/i)

  if (styleMatch && styleMatch[1]) {
    const css = styleMatch[1]
    const fontSizeMatch = css.match(/font-size:\s*(\d+)px/i)

    if (fontSizeMatch && fontSizeMatch[1]) {
      return parseInt(fontSizeMatch[1], 10)
    }
  }

  return 12
}

/**
 * Replace base font size in template
 */
export function replaceFontSize(htmlTemplate: string, fontSize: number): string {
  const styleMatch = htmlTemplate.match(/<style[^>]*>([\s\S]*?)<\/style>/i)

  if (styleMatch && styleMatch[0] && styleMatch[1]) {
    const css = styleMatch[1]
    const updatedCss = css.replace(/font-size:\s*\d+px/gi, `font-size: ${fontSize}px`)

    return htmlTemplate.replace(styleMatch[0], `<style>${updatedCss}</style>`)
  }

  return htmlTemplate
}

/**
 * Toggle section visibility using Handlebars conditionals
 */
export function toggleSection(htmlTemplate: string, sectionKey: string, visible: boolean): string {
  // If section should be visible, ensure it's not wrapped in a false condition
  // If section should be hidden, wrap it in a false condition

  // This is a simplified approach - in practice, you'd need to identify
  // sections by data attributes or specific markers
  const sectionMarker = `data-section="${sectionKey}"`

  if (!visible) {
    // Wrap section in a false conditional
    return htmlTemplate.replace(
      new RegExp(`(<[^>]+${sectionMarker}[^>]*>)([\\s\\S]*?)(<\\/[^>]+>)`, 'gi'),
      (match, openTag, content, closeTag) => {
        return `{{#if false}}${match}{{/if}}`
      },
    )
  } else {
    // Remove false conditional wrapper
    return htmlTemplate.replace(
      new RegExp(`\\{\\{#if false\\}\\}([\\s\\S]*?)\\{\\{/if\\}\\}`, 'gi'),
      '$1',
    )
  }
}

/**
 * Apply color to elements by class or selector with specific CSS property
 */
export function applyColor(
  htmlTemplate: string,
  selector: string,
  color: string,
  property:
    | 'color'
    | 'background-color'
    | 'background'
    | 'border-color'
    | 'border-bottom-color' = 'color',
): string {
  const styleMatch = htmlTemplate.match(/<style[^>]*>([\s\S]*?)<\/style>/i)

  if (!styleMatch || !styleMatch[1]) return htmlTemplate

  const css = styleMatch[1]
  const escapedSelector = selector.replace(/\./g, '\\.')

  // Find the selector block
  const selectorBlockRegex = new RegExp(`(${escapedSelector}\\s*\\{)([^}]*)(\\})`, 'i')

  if (!selectorBlockRegex.test(css)) {
    // Selector doesn't exist, add new rule
    const propertyName = property === 'background' ? 'background' : property
    const newRule = `\n${selector} { ${propertyName}: ${color}; }\n`
    const updatedCss = css + newRule
    if (styleMatch && styleMatch[0]) {
      return htmlTemplate.replace(styleMatch[0], `<style>${updatedCss}</style>`)
    }
    return htmlTemplate
  }

  // Selector exists, update or add property
  const updatedCss = css.replace(
    selectorBlockRegex,
    (match: string, openBrace: string, content: string, closeBrace: string) => {
      if (property === 'border-bottom-color') {
        // Handle border-bottom (can be shorthand or separate)
        const borderBottomRegex = /border-bottom:\s*[^;]+/i
        if (borderBottomRegex.test(content)) {
          // Replace existing border-bottom, preserving width and style
          const existingBorder = content.match(/border-bottom:\s*([^;]+)/i)?.[1] || ''
          const parts = existingBorder.trim().split(/\s+/)
          // Keep width and style if they exist, otherwise use defaults
          const width = parts.find((p: string) => /^\d+/.test(p)) || '2px'
          const style =
            parts.find((p: string) => /^(solid|dashed|dotted|double)$/i.test(p)) || 'solid'
          return `${openBrace}${content.replace(borderBottomRegex, `border-bottom: ${width} ${style} ${color}`)}${closeBrace}`
        } else {
          // Add border-bottom
          return `${openBrace}${content}\n  border-bottom: 2px solid ${color};${closeBrace}`
        }
      } else if (property === 'border-color') {
        // Handle border-color (for border shorthand)
        const borderRegex = /border:\s*[^;]+/i
        if (borderRegex.test(content)) {
          // Replace color in border shorthand
          const existingBorder = content.match(/border:\s*([^;]+)/i)?.[1] || ''
          const parts = existingBorder.trim().split(/\s+/)
          // Replace the color part (usually last)
          const updatedBorder = parts.slice(0, -1).join(' ') + ' ' + color
          return `${openBrace}${content.replace(borderRegex, `border: ${updatedBorder}`)}${closeBrace}`
        } else {
          // Add border-color
          return `${openBrace}${content}\n  border-color: ${color};${closeBrace}`
        }
      } else {
        // Handle color, background-color, or background
        const propertyRegex = new RegExp(`(${property.replace(/-/g, '\\-')}):\\s*[^;]+`, 'i')
        if (propertyRegex.test(content)) {
          // Replace existing property
          return `${openBrace}${content.replace(propertyRegex, `$1: ${color}`)}${closeBrace}`
        } else {
          // Add new property
          const propertyName = property === 'background' ? 'background' : property
          return `${openBrace}${content}\n  ${propertyName}: ${color};${closeBrace}`
        }
      }
    },
  )

  return htmlTemplate.replace(styleMatch[0], `<style>${updatedCss}</style>`)
}

/**
 * Safe HTML template update - preserves structure while updating values
 */
export function safeTemplateUpdate(
  htmlTemplate: string,
  updates: {
    colors?: Record<
      string,
      | string
      | {
          color: string
          property:
            | 'color'
            | 'background-color'
            | 'background'
            | 'border-color'
            | 'border-bottom-color'
        }
    >
    text?: Record<string, string>
    images?: Record<string, string>
    fontFamily?: string
    fontSize?: number
  },
): string {
  let result = htmlTemplate

  // Apply color updates
  if (updates.colors) {
    for (const [selector, colorValue] of Object.entries(updates.colors)) {
      if (typeof colorValue === 'string') {
        // Default to color property
        result = applyColor(result, selector, colorValue, 'color')
      } else {
        // Use specified property
        result = applyColor(result, selector, colorValue.color, colorValue.property)
      }
    }
  }

  // Apply text updates
  if (updates.text) {
    result = replaceTextContent(result, updates.text)
  }

  // Apply image updates
  if (updates.images) {
    result = replaceImageSources(result, updates.images)
  }

  // Apply font updates
  if (updates.fontFamily) {
    result = replaceFontFamily(result, updates.fontFamily)
  }

  if (updates.fontSize) {
    result = replaceFontSize(result, updates.fontSize)
  }

  return result
}
