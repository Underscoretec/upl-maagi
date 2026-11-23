import type { InvoiceTemplate, TemplateLineItem, PaymentTerms } from '@/types/invoice'
import { getPaymentTerms } from '@/types/invoice'

/**
 * Predefined invoice templates for different countries and payment types
 * These templates define the structure and calculation rules for invoices
 */
export class InvoiceTemplateService {
  private static templates: InvoiceTemplate[] = []

  /**
   * Initialize predefined templates based on country payment rules
   */
  static initializeTemplates(): void {
    const countries = ['CI', 'SN', 'GH']

    this.templates = countries.flatMap((countryCode) => {
      const terms = getPaymentTerms(countryCode)

      return [
        this.createFirstPaymentTemplate(countryCode, terms),
        this.createRegularMonthlyTemplate(countryCode, terms),
      ]
    })
  }

  /**
   * Create a first payment template for a country
   */
  private static createFirstPaymentTemplate(
    countryCode: string,
    terms: PaymentTerms,
  ): InvoiceTemplate {
    const lineItems: TemplateLineItem[] = [
      {
        description: `Advance Rent - ${terms.advance_months} months`,
        quantity: terms.advance_months,
        unit_price: 0, // Will be calculated from monthly_rent
        line_type: 'rent',
        is_required: true,
        calculation_rule: 'monthly_rent',
      },
      {
        description: 'Current Month Rent',
        quantity: 1,
        unit_price: 0,
        line_type: 'rent',
        is_required: true,
        calculation_rule: 'monthly_rent',
      },
      {
        description: `Security Deposit - ${terms.security_deposit_months} month${terms.security_deposit_months > 1 ? 's' : ''}`,
        quantity: terms.security_deposit_months,
        unit_price: 0,
        line_type: 'deposit',
        is_required: true,
        calculation_rule: 'monthly_rent',
      },
    ]

    return {
      id: `template-first-${countryCode}`,
      name: `${terms.country_name} - First Payment`,
      description: `First payment template for ${terms.country_name}. Includes ${terms.advance_months} months advance + current month + ${terms.security_deposit_months} month security deposit.`,
      country_code: countryCode,
      country_name: terms.country_name,
      template_type: 'first_payment',
      default_line_items: lineItems,
      payment_terms: terms,
      is_active: true,
      created_by: 'system',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    }
  }

  /**
   * Create a regular monthly payment template for a country
   */
  private static createRegularMonthlyTemplate(
    countryCode: string,
    terms: PaymentTerms,
  ): InvoiceTemplate {
    const lineItems: TemplateLineItem[] = [
      {
        description: 'Monthly Rent',
        quantity: terms.subsequent_months,
        unit_price: 0,
        line_type: 'rent',
        is_required: true,
        calculation_rule: 'monthly_rent',
      },
    ]

    return {
      id: `template-regular-${countryCode}`,
      name: `${terms.country_name} - Regular Monthly Payment`,
      description: `Regular monthly payment template for ${terms.country_name}. Collects ${terms.subsequent_months} month rent for past period.`,
      country_code: countryCode,
      country_name: terms.country_name,
      template_type: 'regular_monthly',
      default_line_items: lineItems,
      payment_terms: terms,
      is_active: true,
      created_by: 'system',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    }
  }

  /**
   * Get all available templates
   */
  static getTemplates(): InvoiceTemplate[] {
    if (this.templates.length === 0) {
      this.initializeTemplates()
    }
    return [...this.templates]
  }

  /**
   * Get templates filtered by country
   */
  static getTemplatesByCountry(countryCode: string): InvoiceTemplate[] {
    return this.getTemplates().filter((t) => t.country_code === countryCode && t.is_active)
  }

  /**
   * Get templates filtered by type
   */
  static getTemplatesByType(templateType: InvoiceTemplate['template_type']): InvoiceTemplate[] {
    return this.getTemplates().filter((t) => t.template_type === templateType && t.is_active)
  }

  /**
   * Get a specific template by ID
   */
  static getTemplateById(id: string): InvoiceTemplate | undefined {
    return this.getTemplates().find((t) => t.id === id)
  }

  /**
   * Get templates for a country and payment type
   */
  static getTemplatesForPaymentType(
    countryCode: string,
    isFirstPayment: boolean,
  ): InvoiceTemplate[] {
    const templateType = isFirstPayment ? 'first_payment' : 'regular_monthly'
    return this.getTemplates().filter(
      (t) => t.country_code === countryCode && t.template_type === templateType && t.is_active,
    )
  }

  /**
   * Generate line items from a template based on monthly rent
   */
  static generateLineItemsFromTemplate(
    template: InvoiceTemplate,
    monthlyRent: number,
    invoiceDate: string,
  ): Array<{
    description: string
    quantity: number
    unit_price: number
    total: number
    line_type: InvoiceTemplate['default_line_items'][0]['line_type']
    period_start?: string
  }> {
    return template.default_line_items.map((item) => {
      let unitPrice = 0

      // Calculate unit price based on calculation rule
      if (item.calculation_rule === 'monthly_rent') {
        unitPrice = monthlyRent
      } else if (item.calculation_rule === 'percentage') {
        unitPrice = monthlyRent * ((item.calculation_value || 0) / 100)
      } else {
        // Fixed price
        unitPrice = item.unit_price || 0
      }

      const total = item.quantity * unitPrice

      return {
        description: item.description,
        quantity: item.quantity,
        unit_price: unitPrice,
        total,
        line_type: item.line_type,
        period_start: item.line_type === 'rent' ? invoiceDate : undefined,
      }
    })
  }
}
