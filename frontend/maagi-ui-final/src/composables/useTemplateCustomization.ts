import { ref, computed, type Ref } from 'vue'

export interface TemplateCustomizationOptions {
  templateName: string
  companyName: string
  primaryColor: string
  fontFamily: string
  logoUrl: string
  sectionToggles: Record<string, boolean>
}

export interface ToggleableSection {
  id: string
  labelKey: string
  selector: string
  defaultVisible: boolean
}

export function useTemplateCustomization(rawHtml: Ref<string>, sections?: ToggleableSection[]) {
  // Form state
  const templateName = ref('')
  const companyName = ref('')
  const primaryColor = ref('#0d2c25')
  const fontFamily = ref('Inter')
  const logoUrl = ref('')
  const sectionToggles = ref<Record<string, boolean>>({})

  // Initialize section toggles from metadata
  if (sections) {
    for (const s of sections) {
      sectionToggles.value[s.id] = s.defaultVisible
    }
  }

  // The main computed - applies all customizations to raw HTML
  const customizedHtml = computed(() => {
    if (!rawHtml.value) return ''
    let html = rawHtml.value

    // 1. Apply primary color to CSS
    const styleMatch = html.match(/<style[^>]*>([\s\S]*?)<\/style>/i)
    if (styleMatch?.[1]) {
      let css = styleMatch[1]

      // Replace common color patterns
      // Table headers bg
      css = css.replace(
        /(th\s*\{[^}]*?)(background-color:\s*[^;]+)/gi,
        `$1background-color: ${primaryColor.value}`,
      )
      css = css.replace(
        /(\.items-table\s+th\s*\{[^}]*?)(background-color:\s*[^;]+)/gi,
        `$1background-color: ${primaryColor.value}`,
      )
      // Header h1/company name color
      css = css.replace(
        /(\.company-name\s*\{[^}]*?)(color:\s*[^;]+)/gi,
        `$1color: ${primaryColor.value}`,
      )
      css = css.replace(
        /(\.header-left\s+h1\s*\{[^}]*?)(color:\s*[^;]+)/gi,
        `$1color: ${primaryColor.value}`,
      )
      // Total row borders
      css = css.replace(
        /(\.total-row\s+td\s*\{[^}]*?)(border-bottom:\s*\d+px\s+solid\s+)[^;]+/gi,
        `$1$2${primaryColor.value}`,
      )
      css = css.replace(
        /(\.total-row\s+td\s*\{[^}]*?)(color:\s*)[^;]+/gi,
        `$1$2${primaryColor.value}`,
      )
      // Amount in words border
      css = css.replace(
        /(\.total-words\s*\{[^}]*?)(border-left:\s*\d+px\s+solid\s+)[^;]+/gi,
        `$1$2${primaryColor.value}`,
      )

      // Font family
      css = css.replace(
        /(body\s*\{[^}]*?)(font-family:\s*[^;]+)/gi,
        `$1font-family: '${fontFamily.value}', system-ui, sans-serif`,
      )

      // Section toggles - inject display:none for hidden sections
      for (const [id, visible] of Object.entries(sectionToggles.value)) {
        const section = sections?.find((s) => s.id === id)
        if (section && !visible) {
          css += `\n${section.selector} { display: none !important; }\n`
        }
      }

      html = html.replace(styleMatch[0], `<style>${css}</style>`)
    }

    // 2. Replace company name
    if (companyName.value.trim()) {
      const name = companyName.value
      html = html.replace(/UrbanNest\s+Realty/gi, name)
      html = html.replace(/AGIRE\s+Group/gi, name)
      html = html.replace(/AGIRE\s+group/gi, name)
      html = html.replace(/{{data\.company\.name}}/gi, name)
      // Replace in strong tags
      html = html.replace(
        /(<strong[^>]*>)\s*(?:UrbanNest|AGIRE)[^<]*?\s*(<\/strong>)/gi,
        `$1${name}$2`,
      )
      // Replace company-name div
      html = html.replace(
        /(<div[^>]*class=["']company-name["'][^>]*>)[^<]*(<\/div>)/gi,
        `$1${name}$2`,
      )
    }

    // 3. Replace logo
    if (logoUrl.value) {
      html = html.replace(/{{branding\.logo_url}}/gi, logoUrl.value)
      // Also replace src in img tags within company-logo divs
      html = html.replace(
        /(class=["']company-logo["'][^>]*>[\s\S]*?<img[^>]*src=")[^"]*(")/gi,
        `$1${logoUrl.value}$2`,
      )
    }

    return html
  })

  // Initialize from brand settings
  function initFromBrand(brand: {
    company_name?: string
    primary_color?: string
    logo_url?: string
    font_family?: string
  }) {
    if (brand.company_name) companyName.value = brand.company_name
    if (brand.primary_color) primaryColor.value = brand.primary_color
    if (brand.logo_url) logoUrl.value = brand.logo_url
    if (brand.font_family) fontFamily.value = brand.font_family
  }

  // Initialize name from variant
  function initFromVariant(variantName: string) {
    templateName.value = `${variantName} - Custom`
  }

  return {
    templateName,
    companyName,
    primaryColor,
    fontFamily,
    logoUrl,
    sectionToggles,
    customizedHtml,
    initFromBrand,
    initFromVariant,
  }
}
