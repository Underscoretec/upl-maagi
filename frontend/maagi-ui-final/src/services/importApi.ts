import { apiClient } from './apiClient'
import type { AxiosInstance } from 'axios'

export type EntityType =
  | 'prospects'
  | 'owners'
  | 'properties'
  | 'renters'
  | 'owners-and-properties'
  | 'owners-and-renters'
  | 'legacy_combo'
  /**
   * ZIP-archive import: bulk-attach documents to existing entities via a
   * manifest CSV bundled inside the ZIP. Backend processes both the manifest
   * and the binary attachments through the same /imports/jobs endpoint.
   */
  | 'documents'

export interface ImportJob {
  id: string
  type: string
  file_name: string
  file_size: number
  total_rows: number
  status: ImportJobStatus
  skip_duplicates: boolean
  continue_on_error: boolean
  validate_only: boolean
  created_at: string
  processed_records?: number
  successful_records?: number
  failed_records?: number
}

export type ImportJobStatus = 'pending' | 'processing' | 'completed' | 'failed' | 'cancelled'

export interface CreateImportJobResponse {
  success: boolean
  message: string
  data: {
    job: ImportJob
    polling_url: string
  }
  // Alternative response format (direct job object)
  id?: string
  job_type?: string
  type?: string
  status?: ImportJobStatus
}

export interface ImportJobStatusResponse {
  success: boolean
  data: ImportJob
}

/**
 * Preview report returned under the `preview` key of
 * GET /api/v1/imports/jobs/:id/report when the job was run with dry_run=true.
 * Keys are snake_case to match the backend JSON shape verbatim.
 */
export interface ImportPreviewPaymentSchedule {
  total_payments: number
  total_amount: { amount: number; currency: string }
  earliest_due_date?: string
  latest_due_date?: string
  suppressed_leases: number
}

export interface ImportPreviewWarning {
  row: number
  type: string
  message: string
}

export interface ImportPreviewReport {
  dry_run: boolean
  total_rows: number
  valid_rows: number
  rejected_rows: number
  rejection_reasons?: Record<string, number>
  would_create: Record<string, number>
  would_use_existing: Record<string, number>
  payment_schedule?: ImportPreviewPaymentSchedule
  warnings?: ImportPreviewWarning[]
}

export interface ImportJobReport {
  jobId: string
  summary: {
    totalRecords: number
    successfulRecords: number
    failedRecords: number
    skippedRecords: number
    duration: string
  }
  errors: Array<{ row: number; column?: string; field?: string; message: string; code?: string }>
  warnings: ImportPreviewWarning[]
  /** Present only when the job was run with dry_run=true. */
  preview?: ImportPreviewReport
}

export interface ImportTemplate {
  entity_type: string
  display_name: string
  description: string
  fields: Array<{
    name: string
    display_name: string
    required: boolean
    data_type: string
    description: string
    example: string
    validation?: {
      allowed_values?: string[]
    }
  }>
  sample_data: Array<Record<string, string>>
  supported_formats: string[]
}

class ImportApiService {
  private client: AxiosInstance

  constructor() {
    this.client = apiClient
  }

  private getFallbackTemplate(entityType: EntityType): ImportTemplate | null {
    if (entityType === 'owners') {
      return {
        entity_type: 'owners',
        display_name: 'Property Owners',
        description: 'Import property owners with required contact information',
        supported_formats: ['csv'],
        fields: [
          {
            name: 'N°',
            display_name: 'N°',
            required: false,
            data_type: 'string',
            description: 'Row number (optional)',
            example: '1',
          },
          {
            name: 'Code',
            display_name: 'Code',
            required: false,
            data_type: 'string',
            description: 'Owner code (optional)',
            example: 'OWN-001',
          },
          {
            name: 'Nom et Prenoms',
            display_name: 'Nom et Prenoms',
            required: true,
            data_type: 'string',
            description: 'Full name (required)',
            example: 'John Doe',
          },
          {
            name: 'Contact',
            display_name: 'Contact',
            required: true,
            data_type: 'string',
            description: 'Phone number (required)',
            example: '+221771234567',
          },
          {
            name: 'Email',
            display_name: 'Email',
            required: false,
            data_type: 'string',
            description: 'Email address (optional)',
            example: 'john.doe@example.com',
          },
          {
            name: 'CNI / Passeport/Attestation',
            display_name: 'CNI / Passeport/Attestation',
            required: false,
            data_type: 'string',
            description: 'ID document number (optional)',
            example: 'SN123456789',
          },
        ],
        sample_data: [
          {
            'N°': '1',
            Code: 'OWN-001',
            'Nom et Prenoms': 'John Doe',
            Contact: '+221771234567',
            Email: 'john.doe@example.com',
            'CNI / Passeport/Attestation': 'SN123456789',
          },
          {
            'N°': '2',
            Code: 'OWN-002',
            'Nom et Prenoms': 'Jane Smith',
            Contact: '+221772345678',
            Email: 'jane.smith@example.com',
            'CNI / Passeport/Attestation': 'SN987654321',
          },
        ],
      }
    }

    if (entityType === 'owners-and-properties') {
      return {
        entity_type: 'owners-and-properties',
        display_name: 'Owners & Properties',
        description: 'Import owners with their properties using French headers.',
        supported_formats: ['csv'],
        fields: [
          {
            name: 'N°',
            display_name: 'N°',
            required: false,
            data_type: 'string',
            description: "Numéro d'identification interne",
            example: '1',
          },
          {
            name: 'Code',
            display_name: 'Code',
            required: false,
            data_type: 'string',
            description: 'Code unique du dossier',
            example: 'DOS-001',
          },
          {
            name: 'Propriétaire',
            display_name: 'Propriétaire',
            required: true,
            data_type: 'string',
            description: 'Nom du propriétaire du bien',
            example: 'Jean Dupont',
          },
          {
            name: 'Biens',
            display_name: 'Biens',
            required: true,
            data_type: 'string',
            description: 'Type ou nature du bien',
            example: 'Villa',
          },
          {
            name: 'Commune',
            display_name: 'Commune',
            required: true,
            data_type: 'string',
            description: 'Commune où se situe le bien',
            example: 'Dakar',
          },
          {
            name: 'Quartier',
            display_name: 'Quartier',
            required: true,
            data_type: 'string',
            description: 'Quartier du bien',
            example: 'Plateau',
          },
          {
            name: 'Cité',
            display_name: 'Cité',
            required: false,
            data_type: 'string',
            description: 'Nom de la cité',
            example: 'Cité des fonctionnaires',
          },
          {
            name: 'Ilot',
            display_name: 'Ilot',
            required: true,
            data_type: 'string',
            description: 'Référence cadastrale (îlot)',
            example: '12',
          },
          {
            name: 'Lot',
            display_name: 'Lot',
            required: true,
            data_type: 'string',
            description: 'Référence cadastrale (lot)',
            example: '45B',
          },
          {
            name: 'Section',
            display_name: 'Section',
            required: true,
            data_type: 'string',
            description: 'Section cadastrale',
            example: 'S3',
          },
          {
            name: 'Parcelle',
            display_name: 'Parcelle',
            required: false,
            data_type: 'string',
            description: 'Numéro de parcelle',
            example: 'P-09',
          },
          {
            name: 'Copropriété',
            display_name: 'Copropriété',
            required: false,
            data_type: 'string',
            description: 'Indication de copropriété',
            example: 'Oui',
          },
          {
            name: 'Centre',
            display_name: 'Centre',
            required: true,
            data_type: 'string',
            description: "Centre d'imposition",
            example: 'Centre-ville',
          },
          {
            name: 'Poste Comptable',
            display_name: 'Poste Comptable',
            required: true,
            data_type: 'string',
            description: 'Poste comptable associé',
            example: 'PC-001',
          },
          {
            name: 'NCC',
            display_name: 'NCC',
            required: true,
            data_type: 'string',
            description: 'Numéro du Compte Contribuable',
            example: 'NCC123456',
          },
          {
            name: 'Statut',
            display_name: 'Statut',
            required: true,
            data_type: 'string',
            description: 'Indique si le bien est déclaré ou non',
            example: 'Déclaré',
          },
        ],
        sample_data: [
          {
            'N°': '1',
            Code: 'DOS-001',
            Propriétaire: 'Jean Dupont',
            Biens: 'Villa',
            Commune: 'Dakar',
            Quartier: 'Plateau',
            Cité: 'Cité des fonctionnaires',
            Ilot: '12',
            Lot: '45B',
            Section: 'S3',
            Parcelle: 'P-09',
            Copropriété: 'Non',
            Centre: 'Centre-ville',
            'Poste Comptable': 'PC-001',
            NCC: 'NCC123456',
            Statut: 'Déclaré',
          },
          {
            'N°': '2',
            Code: 'DOS-002',
            Propriétaire: 'Marie Diop',
            Biens: 'Appartement',
            Commune: 'Thiès',
            Quartier: 'Centre',
            Ilot: '8',
            Lot: '23A',
            Section: 'S2',
            Centre: 'Centre-Thiès',
            'Poste Comptable': 'PC-002',
            NCC: 'NCC789012',
            Statut: 'Déclaré',
          },
        ],
      }
    }

    if (entityType === 'owners-and-renters') {
      return {
        entity_type: 'owners-and-renters',
        display_name: 'Owners & Renters',
        description: 'Import owners and renters from one CSV using French headers.',
        supported_formats: ['csv'],
        fields: [
          {
            name: 'N°',
            display_name: 'N°',
            required: false,
            data_type: 'string',
            description: 'Row number (optional)',
            example: '1',
          },
          {
            name: 'Proprietaire',
            display_name: 'Proprietaire',
            required: true,
            data_type: 'string',
            description: 'Nom et prénoms du propriétaire du bien',
            example: 'Jean Dupont',
          },
          {
            name: 'Contact proprietaire',
            display_name: 'Contact proprietaire',
            required: true,
            data_type: 'string',
            description: 'Numéro de téléphone du propriétaire',
            example: '+221771234567',
          },
          {
            name: 'Email proprietaire',
            display_name: 'Email proprietaire',
            required: false,
            data_type: 'string',
            description: 'Adresse email du propriétaire',
            example: 'jean.dupont@example.com',
          },
          {
            name: 'Locataire',
            display_name: 'Locataire',
            required: true,
            data_type: 'string',
            description: 'Nom et prénoms du locataire (si le bien est loué)',
            example: 'Awa Traoré',
          },
          {
            name: 'Contact',
            display_name: 'Contact',
            required: true,
            data_type: 'string',
            description: 'Numéro de téléphone du locataire',
            example: '+221772345678',
          },
          {
            name: 'Email',
            display_name: 'Email',
            required: false,
            data_type: 'string',
            description: 'Adresse email du locataire',
            example: 'awa.traore@example.com',
          },
          {
            name: 'Date mise a disposition',
            display_name: 'Date mise a disposition',
            required: true,
            data_type: 'string',
            description: 'Date à laquelle le bien est mis à disposition du location',
            example: '2024-01-15',
          },
          {
            name: 'Loyer',
            display_name: 'Loyer',
            required: true,
            data_type: 'string',
            description: 'Montant du loyer mensuel convenu',
            example: '150000',
          },
          {
            name: 'Charge',
            display_name: 'Charge',
            required: true,
            data_type: 'string',
            description: 'Montant des charges pour entretien',
            example: '25000',
          },
        ],
        sample_data: [
          {
            'N°': '1',
            Proprietaire: 'Jean Dupont',
            'Contact proprietaire': '+221771234567',
            'Email proprietaire': 'jean.dupont@example.com',
            Locataire: 'Awa Traoré',
            Contact: '+221772345678',
            Email: 'awa.traore@example.com',
            'Date mise a disposition': '2024-01-15',
            Loyer: '150000',
            Charge: '25000',
          },
          {
            'N°': '2',
            Proprietaire: 'Marie Diop',
            'Contact proprietaire': '+221773456789',
            'Email proprietaire': 'marie.diop@example.com',
            Locataire: 'Amadou Ndiaye',
            Contact: '+221774567890',
            Email: 'amadou.ndiaye@example.com',
            'Date mise a disposition': '2024-02-01',
            Loyer: '200000',
            Charge: '30000',
          },
        ],
      }
    }

    if (entityType === 'legacy_combo') {
      return {
        entity_type: 'legacy_combo',
        display_name: 'Legacy System Import',
        description:
          'Import owners, properties, units, renters, and leases from a legacy system in a single file.',
        supported_formats: ['csv'],
        fields: [
          // Owner fields
          {
            name: 'legacy_owner_id',
            display_name: 'Legacy Owner ID',
            required: false,
            data_type: 'string',
            description: 'Unique identifier from the legacy system',
            example: 'OWN-001',
          },
          {
            name: 'owner_type',
            display_name: 'Owner Type',
            required: false,
            data_type: 'string',
            description: 'Type of owner: individual or company',
            example: 'individual',
            validation: { allowed_values: ['individual', 'company'] },
          },
          {
            name: 'owner_first_name',
            display_name: 'Owner First Name',
            required: false,
            data_type: 'string',
            description: 'First name (required for individual owners)',
            example: 'John',
          },
          {
            name: 'owner_last_name',
            display_name: 'Owner Last Name',
            required: false,
            data_type: 'string',
            description: 'Last name (required for individual owners)',
            example: 'Doe',
          },
          {
            name: 'owner_company_name',
            display_name: 'Owner Company Name',
            required: false,
            data_type: 'string',
            description: 'Company name (required for company owners)',
            example: 'Doe Properties LLC',
          },
          {
            name: 'owner_email',
            display_name: 'Owner Email',
            required: false,
            data_type: 'string',
            description: 'Email address (either email or phone required)',
            example: 'john.doe@example.com',
          },
          {
            name: 'owner_phone',
            display_name: 'Owner Phone',
            required: false,
            data_type: 'string',
            description: 'Phone number (either email or phone required)',
            example: '+221771234567',
          },
          // Property fields
          {
            name: 'legacy_property_id',
            display_name: 'Legacy Property ID',
            required: false,
            data_type: 'string',
            description: 'Unique property identifier from the legacy system',
            example: 'PROP-001',
          },
          {
            name: 'property_title',
            display_name: 'Property Title',
            required: false,
            data_type: 'string',
            description: 'Property name or title',
            example: 'Villa Sunset',
          },
          {
            name: 'property_type',
            display_name: 'Property Type',
            required: false,
            data_type: 'string',
            description: 'Type of property',
            example: 'building',
            validation: { allowed_values: ['building', 'house', 'land', 'commercial'] },
          },
          {
            name: 'property_address',
            display_name: 'Property Address',
            required: false,
            data_type: 'string',
            description: 'Street address',
            example: '123 Main Street',
          },
          {
            name: 'property_city',
            display_name: 'Property City',
            required: false,
            data_type: 'string',
            description: 'City where property is located',
            example: 'Dakar',
          },
          {
            name: 'property_country',
            display_name: 'Property Country',
            required: false,
            data_type: 'string',
            description: 'Country where property is located',
            example: 'Senegal',
          },
          // Unit fields
          {
            name: 'unit_number',
            display_name: 'Unit Number',
            required: false,
            data_type: 'string',
            description: 'Unit identifier within the property',
            example: 'A1',
          },
          {
            name: 'unit_type',
            display_name: 'Unit Type',
            required: false,
            data_type: 'string',
            description: 'Type of unit',
            example: 'apartment',
            validation: { allowed_values: ['apartment', 'studio', 'shop', 'office', 'warehouse'] },
          },
          {
            name: 'unit_bedrooms',
            display_name: 'Unit Bedrooms',
            required: false,
            data_type: 'number',
            description: 'Number of bedrooms',
            example: '2',
          },
          {
            name: 'unit_bathrooms',
            display_name: 'Unit Bathrooms',
            required: false,
            data_type: 'number',
            description: 'Number of bathrooms',
            example: '1',
          },
          {
            name: 'unit_area',
            display_name: 'Unit Area (sqm)',
            required: false,
            data_type: 'number',
            description: 'Total area in square meters',
            example: '75',
          },
          // Renter fields
          {
            name: 'renter_phone',
            display_name: 'Renter Phone',
            required: false,
            data_type: 'string',
            description: 'Renter phone number (used as identifier)',
            example: '+221779998888',
          },
          {
            name: 'renter_type',
            display_name: 'Renter Type',
            required: false,
            data_type: 'string',
            description: 'Type of renter: individual or company',
            example: 'individual',
            validation: { allowed_values: ['individual', 'company'] },
          },
          {
            name: 'renter_first_name',
            display_name: 'Renter First Name',
            required: false,
            data_type: 'string',
            description: 'Renter first name',
            example: 'Jane',
          },
          {
            name: 'renter_last_name',
            display_name: 'Renter Last Name',
            required: false,
            data_type: 'string',
            description: 'Renter last name',
            example: 'Smith',
          },
          {
            name: 'renter_company_name',
            display_name: 'Renter Company Name',
            required: false,
            data_type: 'string',
            description: 'Renter company name (for company renters)',
            example: 'Smith Enterprises',
          },
          {
            name: 'renter_email',
            display_name: 'Renter Email',
            required: false,
            data_type: 'string',
            description: 'Renter email address',
            example: 'jane.smith@example.com',
          },
          // Lease fields
          {
            name: 'legacy_lease_id',
            display_name: 'Legacy Lease ID',
            required: false,
            data_type: 'string',
            description: 'Unique lease identifier from legacy system',
            example: 'LEASE-001',
          },
          {
            name: 'lease_start_date',
            display_name: 'Lease Start Date',
            required: false,
            data_type: 'date',
            description: 'Lease start date (YYYY-MM-DD)',
            example: '2024-01-01',
          },
          {
            name: 'lease_end_date',
            display_name: 'Lease End Date',
            required: false,
            data_type: 'date',
            description: 'Lease end date (YYYY-MM-DD)',
            example: '2024-12-31',
          },
          {
            name: 'lease_monthly_rent',
            display_name: 'Monthly Rent',
            required: false,
            data_type: 'number',
            description: 'Monthly rent amount in minor units (e.g., centimes)',
            example: '50000000',
          },
          {
            name: 'lease_status',
            display_name: 'Lease Status',
            required: false,
            data_type: 'string',
            description: 'Current status of the lease',
            example: 'active',
            validation: { allowed_values: ['active', 'expired', 'terminated', 'cancelled'] },
          },
        ],
        sample_data: [
          {
            legacy_owner_id: 'OWN-001',
            owner_type: 'individual',
            owner_first_name: 'John',
            owner_last_name: 'Doe',
            owner_email: 'john.doe@example.com',
            owner_phone: '+221771234567',
            legacy_property_id: 'PROP-001',
            property_title: 'Villa Sunset',
            property_type: 'building',
            property_address: '123 Main Street',
            property_city: 'Dakar',
            property_country: 'Senegal',
            unit_number: 'A1',
            unit_type: 'apartment',
            unit_bedrooms: '2',
            unit_bathrooms: '1',
            unit_area: '75',
            renter_phone: '+221779998888',
            renter_type: 'individual',
            renter_first_name: 'Jane',
            renter_last_name: 'Smith',
            renter_email: 'jane.smith@example.com',
            legacy_lease_id: 'LEASE-001',
            lease_start_date: '2024-01-01',
            lease_end_date: '2024-12-31',
            lease_monthly_rent: '50000000',
            lease_status: 'active',
          },
          {
            legacy_owner_id: 'OWN-001',
            owner_type: 'individual',
            owner_first_name: 'John',
            owner_last_name: 'Doe',
            owner_email: 'john.doe@example.com',
            legacy_property_id: 'PROP-001',
            property_title: 'Villa Sunset',
            property_type: 'building',
            property_city: 'Dakar',
            property_country: 'Senegal',
            renter_phone: '+221778887777',
            renter_type: 'individual',
            renter_first_name: 'Bob',
            renter_last_name: 'Wilson',
            legacy_lease_id: 'LEASE-002',
            lease_start_date: '2020-01-01',
            lease_end_date: '2021-12-31',
            lease_monthly_rent: '35000000',
            lease_status: 'expired',
          },
        ],
      }
    }

    return null
  }

  /**
   * Create an import job
   * @param file CSV file to import
   * @param entityType Type of entity to import (prospects, owners, properties, renters)
   * @param options Import options
   */
  async createImportJob(
    file: File,
    entityType: EntityType,
    options: {
      skipDuplicates?: boolean
      continueOnError?: boolean
      validateOnly?: boolean
      batchSize?: number
      updateExisting?: boolean
      // Dry-run preview mode (legacy_combo processor honors it today).
      dryRun?: boolean
      // Legacy-combo payment-schedule controls. Safely ignored by other entity types.
      skipPaymentSchedule?: boolean
      generateScheduleFromDate?: string // ISO date YYYY-MM-DD
    } = {},
  ): Promise<CreateImportJobResponse> {
    const formData = new FormData()
    formData.append('file', file)
    // Backend supports both 'entity_type' and 'type'/'job_type' for backward compatibility
    // Using 'entity_type' as primary, but backend will accept 'type' or 'job_type' too
    formData.append('entity_type', entityType)
    formData.append('skip_duplicates', String(options.skipDuplicates ?? true))
    formData.append('continue_on_error', String(options.continueOnError ?? true))
    formData.append('validate_only', String(options.validateOnly ?? false))

    // Optional parameters from Postman collection
    if (options.batchSize !== undefined) {
      formData.append('batch_size', String(options.batchSize))
    }
    if (options.updateExisting !== undefined) {
      formData.append('update_existing', String(options.updateExisting))
    }

    if (options.dryRun) {
      formData.append('dry_run', 'true')
    }
    if (options.skipPaymentSchedule) {
      formData.append('skip_payment_schedule', 'true')
    }
    if (options.generateScheduleFromDate) {
      formData.append('generate_schedule_from_date', options.generateScheduleFromDate)
    }

    // Backend returns HTTP 202 Accepted for async processing
    const response = await this.client.post<CreateImportJobResponse>('/imports/jobs', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
      // Accept both 201 and 202 status codes (Postman expects 201, backend returns 202)
      validateStatus: (status) => status === 201 || status === 202,
    })

    return response.data
  }

  /**
   * Get import job status
   * @param jobId Import job ID
   */
  async getImportJobStatus(jobId: string): Promise<ImportJobStatusResponse> {
    const response = await this.client.get<ImportJobStatusResponse>(`/imports/jobs/${jobId}`)
    return response.data
  }

  /**
   * Get the detailed report for a completed import job. Includes the dry-run
   * preview payload (`preview`) when the job was run with dry_run=true.
   */
  async getImportJobReport(jobId: string): Promise<ImportJobReport> {
    const response = await this.client.get<{ success: boolean; data: Record<string, unknown> }>(
      `/imports/jobs/${jobId}/report`,
    )
    const data = (response.data?.data ?? {}) as Record<string, unknown>
    const summary = (data.summary as Record<string, unknown>) ?? {}
    return {
      jobId: (data.job_id as string) || jobId,
      summary: {
        totalRecords: Number(summary.total_records ?? data.total_records ?? 0),
        successfulRecords: Number(summary.successful_records ?? data.successful_records ?? 0),
        failedRecords: Number(summary.failed_records ?? data.failed_records ?? 0),
        skippedRecords: Number(summary.skipped_records ?? data.skipped_records ?? 0),
        duration: (data.duration as string) || 'N/A',
      },
      errors: ((data.errors as ImportJobReport['errors']) ?? []),
      warnings: ((data.warnings as ImportPreviewWarning[]) ?? []),
      preview: data.preview as ImportPreviewReport | undefined,
    }
  }

  /**
   * List import jobs
   * Supports response shape: data.data.jobs (paginated) or data.data as array (legacy)
   */
  async listImportJobs(filters?: {
    entity_type?: EntityType
    status?: ImportJobStatus
    limit?: number
    offset?: number
    page?: number
  }): Promise<{
    success: boolean
    jobs: ImportJob[]
    total?: number
    page?: number
    limit?: number
    total_pages?: number
    has_next?: boolean
    has_previous?: boolean
  }> {
    const params: Record<string, number | string | undefined> = { ...filters }
    if (params.offset != null && params.page == null) {
      params.page = params.limit ? Math.floor((params.offset as number) / (params.limit as number)) + 1 : 1
    }
    const response = await this.client.get<{
      success?: boolean
      data?: ImportJob[] | { jobs?: ImportJob[]; total?: number; page?: number; limit?: number; total_pages?: number; has_next?: boolean; has_previous?: boolean }
    }>('/imports/jobs', { params })
    const raw = response.data
    const inner = raw?.data
    if (Array.isArray(inner)) {
      return { success: !!raw?.success, jobs: inner }
    }
    const paginated = inner as { jobs?: ImportJob[]; total?: number; page?: number; limit?: number; total_pages?: number; has_next?: boolean; has_previous?: boolean } | undefined
    const jobs = paginated?.jobs ?? []
    return {
      success: !!raw?.success,
      jobs,
      total: paginated?.total,
      page: paginated?.page,
      limit: paginated?.limit,
      total_pages: paginated?.total_pages,
      has_next: paginated?.has_next,
      has_previous: paginated?.has_previous,
    }
  }

  /**
   * Cancel an import job
   * @param jobId Import job ID
   */
  async cancelImportJob(jobId: string): Promise<void> {
    await this.client.delete(`/imports/jobs/${jobId}`)
  }

  /**
   * Create import job (returns immediately, use WebSocket for real-time updates)
   * This method creates the job and returns the job ID. Use useBulkImportRealtime composable
   * to subscribe to real-time status updates via WebSocket instead of polling.
   * @param file CSV file to import
   * @param entityType Type of entity to import
   * @param options Import options
   * @returns Job creation response with job ID
   */
  async createImportJobAndWait(
    file: File,
    entityType: EntityType,
    options: {
      skipDuplicates?: boolean
      continueOnError?: boolean
      validateOnly?: boolean
      batchSize?: number
      updateExisting?: boolean
    } = {},
  ): Promise<CreateImportJobResponse> {
    // Create the job (returns HTTP 202 Accepted)
    const createResponse = await this.createImportJob(file, entityType, options)

    // Extract job ID from response
    const jobId =
      createResponse.data?.job?.id || createResponse.id || (createResponse as any).job?.id
    if (!jobId) {
      throw new Error('Failed to get job ID from import response')
    }

    // Return the response - components should use WebSocket to track progress
    return createResponse
  }

  /**
   * Get import template for an entity type
   * @param entityType Type of entity
   */
  async getImportTemplate(entityType: EntityType): Promise<ImportTemplate> {
    const response = await this.client.get<{
      success: boolean
      message: string
      data: { template: ImportTemplate }
    }>(`/imports/templates/${entityType}`)
    // Backend wraps template in a "template" key
    return response.data.data.template
  }

  /**
   * List all import templates
   */
  async listImportTemplates(): Promise<ImportTemplate[]> {
    const response = await this.client.get<{ success: boolean; data: ImportTemplate[] }>(
      '/imports/templates',
    )
    return response.data.data
  }

  /**
   * Download import template as CSV
   * @param entityType Type of entity
   *
   * Note: Backend currently always returns JSON, so we fetch JSON and convert to CSV
   */
  async downloadTemplate(entityType: EntityType): Promise<Blob> {
    try {
      // For 'owners' type, always use fallback template with French headers (N°, Code, Nom et Prenoms, etc.)
      // For other types, prefer backend template; fall back to local definition for combined imports
      let template: ImportTemplate
      if (entityType === 'owners') {
        const fallbackTemplate = this.getFallbackTemplate(entityType)
        if (!fallbackTemplate) {
          throw new Error('Fallback template for owners is missing')
        }
        template = fallbackTemplate
      } else {
        const fallbackTemplate = this.getFallbackTemplate(entityType)
        template = fallbackTemplate || (await this.getImportTemplate(entityType))
      }

      // Ensure fields and sample_data exist
      if (!template.fields || !Array.isArray(template.fields)) {
        throw new Error('Template fields are missing or invalid')
      }

      if (!template.sample_data || !Array.isArray(template.sample_data)) {
        throw new Error('Template sample data is missing or invalid')
      }

      // Generate CSV from template
      // Use the exact field names from the template (backend expects these exact names)
      const headers = template.fields.map((f) => f.name)
      const headerRow = headers.join(',')

      // Generate sample rows ensuring all headers are present
      const sampleRows = template.sample_data.map((row) => {
        return headers
          .map((h) => {
            // Get value from row, handling case-insensitive matching
            const value = row[h] || row[h.toLowerCase()] || ''
            // Escape quotes and wrap in quotes if value contains comma, quote, or newline
            if (value.includes(',') || value.includes('"') || value.includes('\n')) {
              return `"${value.replace(/"/g, '""')}"`
            }
            return value || ''
          })
          .join(',')
      })

      const csvContent = [headerRow, ...sampleRows].join('\n')
      const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })

      return blob
    } catch (error: any) {
      const errorMessage =
        error?.response?.data?.message || error?.message || 'Failed to download template'
      throw new Error(errorMessage)
    }
  }

  /**
   * Direct synchronous bulk import of owners from CSV file
   * Uses the /imports/owners endpoint which processes the file immediately
   * @param file CSV file to import
   * @returns Import result with created count, errors, and total rows
   */
  async bulkImportOwnersDirect(file: File): Promise<{
    created: number
    errors: string[]
    total_rows: number
  }> {
    const formData = new FormData()
    formData.append('file', file)

    const response = await this.client.post<{
      created: number
      errors: string[]
      total_rows: number
    }>('/imports/owners', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    })

    return response.data
  }

  /**
   * Direct synchronous bulk import of owners and properties from CSV file
   * Uses the /imports/owners-properties endpoint (expects multipart file, not JSON)
   */
  async bulkImportOwnersAndPropertiesDirect(file: File): Promise<{
    owners_created: number
    properties_created: number
    errors: string[]
    total_rows: number
  }> {
    const formData = new FormData()
    formData.append('file', file)

    const response = await this.client.post<{
      owners_created: number
      properties_created: number
      errors: string[]
      total_rows: number
    }>('/imports/owners-properties', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    })

    return response.data
  }

  /**
   * Direct synchronous bulk import of owners and renters from CSV file
   * Uses the /imports/owners-renters endpoint (expects multipart file, not JSON)
   */
  async bulkImportOwnersAndRentersDirect(file: File): Promise<{
    owners_created: number
    renters_created: number
    errors: string[]
    total_rows: number
  }> {
    const formData = new FormData()
    formData.append('file', file)

    const response = await this.client.post<{
      owners_created: number
      renters_created: number
      errors: string[]
      total_rows: number
    }>('/imports/owners-renters', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    })

    return response.data
  }
}

export const importApi = new ImportApiService()
