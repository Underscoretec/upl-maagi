/**
 * Owner Statement Template Service
 * Generates PDF templates for owner monthly/quarterly/annual statements
 * Based on the structure: Relevé de compte propriétaire
 */

import type {
  FinancialStatement,
  RentalIncome,
  StatementExpense,
  StatementAdjustment,
} from '@/types/owner'
import type { Property } from '@/types/property'

export interface OwnerStatementData {
  // Statement metadata
  statement: FinancialStatement

  // Owner information
  owner: {
    name: string
    company_name?: string
    email?: string
    phone?: string
    address?: {
      street?: string
      city?: string
      region?: string
      postal_code?: string
      country?: string
    }
    tax_info?: {
      tax_id?: string
      tax_type?: string
    }
  }

  // Properties owned by this owner
  properties: Array<{
    id: string
    title: string
    property_code?: string
    address: {
      street: string
      city: string
      country: string
    }
    property_type: string
    rental_income?: number
    expenses?: number
  }>

  // Detailed income entries
  rental_income: RentalIncome[]

  // Detailed expense entries
  expenses: StatementExpense[]

  // Adjustments (credits/debits)
  adjustments: StatementAdjustment[]
}

export interface OwnerStatementSummary {
  // Previous balance
  previous_balance: number

  // Income section
  total_rent_collected: number
  rent_by_property: Array<{
    property_id: string
    property_name: string
    property_reference: string
    amount: number
    currency: string
    month_covered: string
  }>

  // Other income
  other_income: number
  total_income: number

  // Expenses section
  expenses_by_category: Array<{
    category: string
    amount: number
    currency: string
    description?: string
  }>
  total_expenses: number

  // Charges & Commission
  agency_commission: number
  commission_rate?: number
  tax_withheld: number

  // Net calculation
  gross_rental_income: number
  net_amount_before_tax: number
  net_amount_after_deductions: number

  // Final balance
  amount_due_to_owner: number
  new_balance: number
  currency: string
}

/**
 * Owner Statement Template Service
 * Handles PDF generation and data formatting for owner financial statements
 */
export class OwnerStatementTemplateService {
  /**
   * Calculate statement summary from detailed data
   */
  static calculateSummary(data: OwnerStatementData): OwnerStatementSummary {
    const currency = data.statement.gross_rental_income.currency || 'XOF'

    // Calculate rental income by property
    const rentByProperty = data.rental_income.map((income) => {
      // Find property details from properties array
      const property = data.properties.find((p) => p.id === income.property_id)
      return {
        property_id: income.property_id,
        property_name: property?.title || 'Unknown Property',
        property_reference: property?.property_code || '',
        amount: income.amount.amount,
        currency: income.amount.currency || currency,
        month_covered: income.payment_date || '',
      }
    })

    // Sum total rent collected
    const total_rent_collected = data.rental_income.reduce(
      (sum, income) => sum + income.amount.amount,
      0,
    )

    // Calculate expenses by category
    const expensesByCategory = new Map<string, number>()
    data.expenses.forEach((expense) => {
      const category = expense.category || 'Other'
      const current = expensesByCategory.get(category) || 0
      expensesByCategory.set(category, current + expense.amount.amount)
    })

    const expenses_by_category = Array.from(expensesByCategory.entries()).map(
      ([category, amount]) => ({
        category,
        amount,
        currency,
      }),
    )

    const total_expenses = data.statement.total_expenses.amount

    // Commission and taxes
    const agency_commission = data.statement.agency_commission.amount
    const tax_withheld = data.statement.tax_withheld.amount

    // Calculate net amounts
    const gross_rental_income = data.statement.gross_rental_income.amount
    const net_amount_before_tax = gross_rental_income - total_expenses - agency_commission
    const net_amount_after_deductions = data.statement.net_amount.amount
    const amount_due_to_owner = data.statement.amount_due.amount

    return {
      previous_balance: 0, // This should come from previous statement
      total_rent_collected,
      rent_by_property: rentByProperty,
      other_income: 0,
      total_income: total_rent_collected,
      expenses_by_category,
      total_expenses,
      agency_commission,
      commission_rate: 10, // Default 10%, should be from settings
      tax_withheld,
      gross_rental_income,
      net_amount_before_tax,
      net_amount_after_deductions,
      amount_due_to_owner,
      new_balance: amount_due_to_owner,
      currency,
    }
  }

  /**
   * Format statement data for PDF generation
   * Returns structured data matching the PDF template requirements
   */
  static formatForPDF(data: OwnerStatementData): Record<string, unknown> {
    const summary = this.calculateSummary(data)
    const statement = data.statement

    // Format period display
    let periodDisplay = ''
    if (statement.statement_type === 'monthly' && statement.period.month && statement.period.year) {
      const monthNames = [
        'Janvier',
        'Février',
        'Mars',
        'Avril',
        'Mai',
        'Juin',
        'Juillet',
        'Août',
        'Septembre',
        'Octobre',
        'Novembre',
        'Décembre',
      ]
      periodDisplay = `${monthNames[statement.period.month - 1]} ${statement.period.year}`
    } else if (
      statement.statement_type === 'quarterly' &&
      statement.period.quarter &&
      statement.period.year
    ) {
      periodDisplay = `Q${statement.period.quarter} ${statement.period.year}`
    } else if (statement.statement_type === 'annual' && statement.period.year) {
      periodDisplay = `Année ${statement.period.year}`
    }

    return {
      // Document metadata
      document_type: 'owner_statement',
      statement_number: statement.statement_number,
      statement_type: statement.statement_type,
      period: periodDisplay,
      issue_date: this.formatDate(statement.issued_date),
      due_date: statement.due_date ? this.formatDate(statement.due_date) : undefined,

      // Owner information
      owner: {
        reference: data.owner.tax_info?.tax_id || '',
        name: data.owner.name,
        company_name: data.owner.company_name,
        email: data.owner.email,
        phone: data.owner.phone,
        address: data.owner.address
          ? {
              street: data.owner.address.street,
              city: data.owner.address.city,
              region: data.owner.address.region,
              postal_code: data.owner.address.postal_code,
              country: data.owner.address.country,
            }
          : undefined,
      },

      // Properties section (Encaissements)
      properties: data.properties.map((prop) => ({
        reference: prop.property_code || prop.id.substring(0, 8),
        title: prop.title,
        address: `${prop.address.city}, ${prop.address.country}`,
        type: this.translatePropertyType(prop.property_type),
        rental_income: prop.rental_income || 0,
      })),

      // Income details (Encaissements détaillés)
      rental_income: summary.rent_by_property.map((item) => ({
        property_reference: item.property_reference,
        property_name: item.property_name,
        period: item.month_covered,
        amount: item.amount,
        currency: item.currency,
      })),

      // Additional resources (Autres Ressources)
      other_income: data.adjustments
        .filter((adj) => adj.adjustment_type === 'credit')
        .map((adj) => ({
          date: this.formatDate(adj.adjustment_date),
          description: adj.description,
          amount: adj.amount.amount,
          currency: adj.amount.currency,
        })),

      // Expenses (Dépenses)
      expenses: data.expenses.map((expense) => ({
        date: this.formatDate(expense.expense_date || expense.created_at),
        category: this.translateExpenseCategory(expense.category),
        description: expense.description,
        vendor: expense.vendor,
        invoice_number: expense.invoice_number,
        amount: expense.amount.amount,
        currency: expense.amount.currency,
        requires_approval: expense.requires_approval,
        approval_status: expense.approval_status,
      })),

      // Summary (Récapitulatif Général)
      summary: {
        previous_balance: this.formatAmount(summary.previous_balance, summary.currency),
        total_rent_collected: this.formatAmount(summary.total_rent_collected, summary.currency),
        other_income: this.formatAmount(summary.other_income, summary.currency),
        total_income: this.formatAmount(summary.total_income, summary.currency),

        // Expenses breakdown
        expenses_by_category: summary.expenses_by_category,
        total_expenses: this.formatAmount(summary.total_expenses, summary.currency),

        // Deductions
        agency_commission: this.formatAmount(summary.agency_commission, summary.currency),
        commission_rate: summary.commission_rate,
        tax_withheld: this.formatAmount(summary.tax_withheld, summary.currency),

        // Net amounts
        gross_rental_income: this.formatAmount(summary.gross_rental_income, summary.currency),
        net_amount_before_tax: this.formatAmount(summary.net_amount_before_tax, summary.currency),
        net_amount_after_deductions: this.formatAmount(
          summary.net_amount_after_deductions,
          summary.currency,
        ),

        // Final balance
        amount_due_to_owner: this.formatAmount(summary.amount_due_to_owner, summary.currency),
        new_balance: this.formatAmount(summary.new_balance, summary.currency),
      },

      // Footer information
      notes: statement.notes,
      payment_info: {
        bank_name: 'AGIRE Group',
        account_holder: data.owner.name,
        // Additional payment details would come from settings
      },
    }
  }

  /**
   * Helper: Format date for display
   */
  private static formatDate(dateString?: string): string {
    if (!dateString) return ''
    const date = new Date(dateString)
    return date.toLocaleDateString('fr-FR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
    })
  }

  /**
   * Helper: Format amount with currency
   */
  private static formatAmount(amount: number, currency: string): string {
    if (currency === 'XOF') {
      return (
        String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ') + ' FCFA'
      )
    }
    return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  }

  /**
   * Helper: Translate property type to French
   */
  private static translatePropertyType(type: string): string {
    const translations: Record<string, string> = {
      apartment: 'Appartement',
      house: 'Maison',
      villa: 'Villa',
      commercial: 'Commerce',
      office: 'Bureau',
      land: 'Terrain',
      warehouse: 'Entrepôt',
      retail: 'Commerce',
    }
    return translations[type] || type
  }

  /**
   * Helper: Translate expense category
   */
  private static translateExpenseCategory(category: string): string {
    const translations: Record<string, string> = {
      maintenance: 'Maintenance',
      repairs: 'Réparations',
      utilities: 'Charges',
      insurance: 'Assurance',
      taxes: 'Taxes',
      management: 'Gestion',
      other: 'Autres',
    }
    return translations[category] || category
  }

  /**
   * Get HTML template for PDF generation
   * This matches the structure from the sample PDF
   */
  static getHTMLTemplate(): string {
    return `
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    @page {
      size: A4;
      margin: 15mm;
    }

    body {
      font-family: Arial, Helvetica, sans-serif;
      font-size: 10pt;
      color: #333;
      line-height: 1.4;
    }

    .header {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      margin-bottom: 20px;
      border-bottom: 3px solid #0066cc;
      padding-bottom: 10px;
    }

    .logo {
      width: 120px;
    }

    .document-title {
      text-align: center;
      background-color: #000;
      color: #fff;
      padding: 10px;
      font-size: 14pt;
      font-weight: bold;
      margin: 20px 0;
    }

    .issue-date {
      text-align: center;
      font-size: 12pt;
      font-weight: bold;
      margin-bottom: 20px;
    }

    .info-box {
      border: 1px solid #ddd;
      padding: 10px;
      margin-bottom: 15px;
    }

    .info-box table {
      width: 100%;
      border-collapse: collapse;
    }

    .info-box td {
      padding: 5px;
      border-bottom: 1px solid #eee;
    }

    .info-box td:first-child {
      font-weight: bold;
      width: 40%;
    }

    .section-title {
      background-color: #000;
      color: #fff;
      padding: 8px 10px;
      font-weight: bold;
      font-size: 11pt;
      margin: 20px 0 10px 0;
    }

    table.data-table {
      width: 100%;
      border-collapse: collapse;
      margin-bottom: 15px;
      font-size: 9pt;
    }

    table.data-table th {
      background-color: #f5f5f5;
      padding: 8px;
      text-align: left;
      border: 1px solid #ddd;
      font-weight: bold;
    }

    table.data-table td {
      padding: 6px 8px;
      border: 1px solid #ddd;
    }

    table.data-table tr:nth-child(even) {
      background-color: #fafafa;
    }

    table.data-table .amount {
      text-align: right;
      font-weight: bold;
    }

    .total-row {
      background-color: #000 !important;
      color: #fff;
      font-weight: bold;
    }

    .summary-box {
      background-color: #f9f9f9;
      border: 2px solid #000;
      padding: 15px;
      margin: 20px 0;
    }

    .summary-line {
      display: flex;
      justify-content: space-between;
      padding: 5px 0;
      border-bottom: 1px solid #ddd;
    }

    .summary-line.total {
      font-size: 12pt;
      font-weight: bold;
      background-color: #000;
      color: #fff;
      padding: 10px;
      margin-top: 10px;
      border: none;
    }

    .footer {
      margin-top: 30px;
      text-align: center;
      font-size: 8pt;
      color: #666;
      border-top: 1px solid #ddd;
      padding-top: 10px;
    }
  </style>
</head>
<body>
  <!-- Header: company logo and name from data.brand (Company Branding) -->
  <div class="header">
    <div class="logo">
      {{#if data.brand.logoUrl}}
      <img src="{{data.brand.logoUrl}}" alt="{{data.brand.companyName}}" style="max-width: 100%;">
      {{else}}
      <div style="width:120px;height:60px;background:#eee;display:flex;align-items:center;justify-content:center;font-size:10px;color:#666;">{{data.brand.companyName}}</div>
      {{/if}}
    </div>
    <div>
      <strong>{{data.brand.companyName}}</strong><br>
      Gestion Immobilière<br>
      {{data.brand.email}}
    </div>
  </div>

  <!-- Document Title -->
  <div class="document-title">
    Relevé de compte mois de : {{period}}
  </div>

  <div class="issue-date">{{issue_date}}</div>

  <!-- Owner Information -->
  <div class="info-box">
    <table>
      <tr>
        <td>Référence du propriétaire</td>
        <td>{{owner.reference}}</td>
      </tr>
      <tr>
        <td>Commune</td>
        <td>{{owner.address.city}}</td>
      </tr>
      <tr>
        <td>Quartier</td>
        <td>{{owner.address.region}}</td>
      </tr>
      <tr>
        <td>Nature du bien</td>
        <td>{{property_count}} bien(s)</td>
      </tr>
      <tr>
        <td>Nombre de locataire</td>
        <td>{{tenant_count}}</td>
      </tr>
    </table>
  </div>

  <!-- Encaissements (Income) -->
  <div class="section-title">Encaissements</div>
  <table class="data-table">
    <thead>
      <tr>
        <th>#</th>
        <th>Nom & prénoms</th>
        <th>Loyer Mensuel</th>
        <th>Loyer dû</th>
        <th>Montant recouvré</th>
        <th>Mois recouvrés</th>
        <th>Commission Agence</th>
        <th>Montant Impayés</th>
      </tr>
    </thead>
    <tbody>
      {{#each properties}}
      <tr>
        <td>{{add @index 1}}</td>
        <td>{{this.title}}</td>
        <td class="amount">{{this.monthly_rent}}</td>
        <td class="amount">{{this.amount_due}}</td>
        <td class="amount">{{this.amount_collected}}</td>
        <td>{{this.months_covered}}</td>
        <td class="amount">{{this.commission}}</td>
        <td class="amount">{{this.outstanding}}</td>
      </tr>
      {{/each}}
      <tr class="total-row">
        <td colspan="2">TOTAL</td>
        <td class="amount">{{summary.total_monthly_rent}}</td>
        <td class="amount">{{summary.total_due}}</td>
        <td class="amount">{{summary.total_collected}}</td>
        <td>-</td>
        <td class="amount">{{summary.total_commission}}</td>
        <td class="amount">-</td>
      </tr>
    </tbody>
  </table>

  <!-- Autres Ressources (Other Income) -->
  {{#if other_income.length}}
  <div class="section-title">Autres Ressources</div>
  <table class="data-table">
    <thead>
      <tr>
        <th>#</th>
        <th>Date</th>
        <th>Libellé</th>
        <th>Montant</th>
      </tr>
    </thead>
    <tbody>
      {{#each other_income}}
      <tr>
        <td>{{add @index 1}}</td>
        <td>{{this.date}}</td>
        <td>{{this.description}}</td>
        <td class="amount">{{this.amount}}</td>
      </tr>
      {{/each}}
      <tr class="total-row">
        <td colspan="3">Total</td>
        <td class="amount">{{summary.other_income_total}}</td>
      </tr>
    </tbody>
  </table>
  {{/if}}

  <!-- Dépenses (Expenses) -->
  {{#if expenses.length}}
  <div class="section-title">Dépenses</div>
  <table class="data-table">
    <thead>
      <tr>
        <th>Date</th>
        <th>Libellés</th>
        <th>Montant</th>
      </tr>
    </thead>
    <tbody>
      {{#each expenses}}
      <tr>
        <td>{{this.date}}</td>
        <td>{{this.description}}</td>
        <td class="amount">{{this.amount}}</td>
      </tr>
      {{/each}}
      <tr class="total-row">
        <td colspan="2">Total</td>
        <td class="amount">{{summary.total_expenses}}</td>
      </tr>
    </tbody>
  </table>
  {{/if}}

  <!-- Récapitulatif Général (Summary) -->
  <div class="section-title">Récapitulatif Général</div>
  <div class="summary-box">
    <div class="summary-line">
      <span>Solde antérieur à reverser</span>
      <span>{{summary.previous_balance}}</span>
    </div>
    <div class="summary-line">
      <span>Total loyers encaissés</span>
      <span>{{summary.total_rent_collected}}</span>
    </div>
    <div class="summary-line">
      <span>Total autres Ressources</span>
      <span>{{summary.other_income}}</span>
    </div>
    <div class="summary-line">
      <span>Total cautions encaissées</span>
      <span>-</span>
    </div>
    <div class="summary-line">
      <span>Total dépenses</span>
      <span>{{summary.total_expenses}}</span>
    </div>
    <div class="summary-line total">
      <span>Solde à reverser au {{issue_date}}</span>
      <span>{{summary.amount_due_to_owner}}</span>
    </div>
  </div>

  <!-- Footer: use company name and email from data.brand -->
  <div class="footer">
    <p>Ce document est généré automatiquement par le système de gestion {{data.brand.companyName}}</p>
    {{#if data.brand.email}}
    <p>Pour toute question, contactez-nous à {{data.brand.email}}</p>
    {{/if}}
  </div>
</body>
</html>
    `
  }
}
