package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// renter_pgx_writer.go — ADDITIVE pgx write primitives for
// RenterProfileRepositoryImpl, added ALONGSIDE the GORM Create/Update in
// renter_repository.go (untouched). No caller is flipped in this stage; these
// methods are dormant until a caller opts into the pgx unit-of-work.
//
// The column set mirrors exactly what GORM's Create/Save persists for the
// rental.renters table: every non-`` field on the Renter aggregate.
// Renter carries a GORM BeforeSave hook that flattens its value objects
// (MonthlyIncome, EmploymentInfo, BankInfo, EmergencyContact) into individual
// columns and keeps FullName/PhoneNumber in sync. The hook does not touch its
// *gorm.DB argument, so we invoke it with nil to replicate GORM's persist-time
// state before building the row — guaranteeing byte-parity with the GORM path.
//
// Raw pgx (not sqlc) keeps the rental module free of new sqlc scaffolding for
// this table and mirrors the engagement/expense/disbursement writers.

// CreateOnTx inserts a new renter on a pgx transaction. Mirrors the GORM
// Create's column set. created_at/updated_at are stamped defensively if zero
// (the GORM path relied on autoCreateTime/autoUpdateTime).
func (r *RenterProfileRepositoryImpl) CreateOnTx(ctx context.Context, tx pgx.Tx, p *rentalDomain.Renter) error {
	// Flatten value objects into their persisted columns (SyncToColumns).
	if err := p.SyncToColumns(); err != nil {
		return fmt.Errorf("create renter (pgx): before-save sync: %w", err)
	}
	references, err := marshalRenterJSONB(p.References)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = now
	}
	updatedBy := p.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = p.CreatedBy
	}

	const q = `
		INSERT INTO rental.renters
			(id, tenant_id, prospect_id, user_id, invitation_status, invitation_token,
			 invitation_sent_at, invitation_expires_at, invitation_accepted_at, invited_by,
			 renter_type, company_name, registration_number, contact_person_name,
			 first_name, last_name, email, phone, secondary_phone, date_of_birth,
			 id_number, id_type, passport_number_encrypted, national_id_encrypted,
			 identity_key_version, data_encryption_status, id_issuing_country,
			 id_issue_date, id_expiry_date, id_verification_status, id_verified_by,
			 id_verified_at, emergency_contact_name, emergency_contact_phone,
			 emergency_contact_relationship, employment_status, employer_name,
			 employer_phone, job_title, employer_address, employment_start_date,
			 years_employed, is_current_job, income_verified, monthly_income,
			 monthly_income_currency, credit_score, bank_name, account_type,
			 account_exists, renter_references, verification_status, renter_code,
			 renter_code_version, status, created_by, updated_by, created_at, updated_at, salutation, legal_form, tax_number, postal_address)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,
			$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38,$39,
			$40,$41,$42,$43,$44,$45,$46,$47,$48,$49,$50,$51,$52,$53,$54,$55,$56,$57,$58,$59,$60,$61,$62,$63)`
	if _, err := tx.Exec(ctx, q,
		p.ID.String(), p.TenantID.String(), leaseIDPtr(p.ProspectID), leaseIDPtr(p.UserID),
		renterOrDefault(p.InvitationStatus, "none"), p.InvitationToken, p.InvitationSentAt, p.InvitationExpiresAt,
		p.InvitationAcceptedAt, leaseIDPtr(p.InvitedBy), renterOrDefault(string(p.RenterType), "individual"), p.CompanyName,
		p.RegistrationNumber, p.ContactPersonName, p.FirstName, p.LastName, p.Email, p.Phone,
		p.SecondaryPhone, p.DateOfBirth, p.GovernmentID, p.GovernmentIDType,
		p.PassportNumberEncrypted, p.NationalIDEncrypted, p.IdentityKeyVersion,
		renterOrDefault(p.DataEncryptionStatus, "plaintext"), p.IDIssuingCountry, p.IDIssueDate, p.IDExpiryDate,
		renterOrDefault(p.IDVerificationStatus, "pending"), leaseIDPtr(p.IDVerifiedBy), p.IDVerifiedAt,
		p.EmergencyContactName, p.EmergencyContactPhone, p.EmergencyContactRelationship,
		p.EmploymentStatus, p.EmployerName, p.EmployerPhone, p.JobTitle, p.EmployerAddress,
		p.EmploymentStartDate, p.YearsEmployed, p.IsCurrentJob, p.IncomeVerified,
		renterMonthlyIncome(p.MonthlyIncomeAmount), p.MonthlyIncomeCurrency, p.CreditScore,
		p.BankName, p.AccountType, p.AccountExists, references, renterOrDefault(string(p.VerificationStatus), "pending"),
		p.RenterCode, p.RenterCodeVersion, renterOrDefault(string(p.Status), "active"),
		p.CreatedBy.String(), updatedBy.String(), p.CreatedAt, p.UpdatedAt, p.Salutation, p.LegalForm, p.TaxNumber,
		encodeRenterPostalAddress(p.PostalAddress),
	); err != nil {
		return fmt.Errorf("create renter (pgx): %w", err)
	}
	return nil
}

// UpdateOnTx persists changes to an existing renter on a pgx transaction,
// scoped by id AND tenant_id (RLS also scopes tenant). Mirrors the GORM Save's
// mutable column set and stamps updated_at, matching autoUpdateTime.
func (r *RenterProfileRepositoryImpl) UpdateOnTx(ctx context.Context, tx pgx.Tx, p *rentalDomain.Renter) error {
	if err := p.SyncToColumns(); err != nil {
		return fmt.Errorf("update renter (pgx): before-save sync: %w", err)
	}
	references, err := marshalRenterJSONB(p.References)
	if err != nil {
		return err
	}

	p.UpdatedAt = time.Now().UTC()
	updatedBy := p.UpdatedBy
	if updatedBy.IsEmpty() {
		updatedBy = p.CreatedBy
	}

	const q = `
		UPDATE rental.renters SET
			prospect_id = $2, user_id = $3, invitation_status = $4, invitation_token = $5,
			invitation_sent_at = $6, invitation_expires_at = $7, invitation_accepted_at = $8,
			invited_by = $9, renter_type = $10, company_name = $11, registration_number = $12,
			contact_person_name = $13, first_name = $14, last_name = $15, email = $16,
			phone = $17, secondary_phone = $18, date_of_birth = $19, id_number = $20,
			id_type = $21, passport_number_encrypted = $22, national_id_encrypted = $23,
			identity_key_version = $24, data_encryption_status = $25, id_issuing_country = $26,
			id_issue_date = $27, id_expiry_date = $28, id_verification_status = $29,
			id_verified_by = $30, id_verified_at = $31, emergency_contact_name = $32,
			emergency_contact_phone = $33, emergency_contact_relationship = $34,
			employment_status = $35, employer_name = $36, employer_phone = $37,
			job_title = $38, employer_address = $39, employment_start_date = $40,
			years_employed = $41, is_current_job = $42, income_verified = $43,
			monthly_income = $44, monthly_income_currency = $45, credit_score = $46,
			bank_name = $47, account_type = $48, account_exists = $49,
			renter_references = $50, verification_status = $51, renter_code = $52,
			renter_code_version = $53, status = $54, updated_by = $55, updated_at = $56,
			salutation = $58, legal_form = $59, tax_number = $60, postal_address = $61
		WHERE id = $1 AND tenant_id = $57`
	ct, err := tx.Exec(ctx, q,
		p.ID.String(), leaseIDPtr(p.ProspectID), leaseIDPtr(p.UserID), renterOrDefault(p.InvitationStatus, "none"),
		p.InvitationToken, p.InvitationSentAt, p.InvitationExpiresAt, p.InvitationAcceptedAt,
		leaseIDPtr(p.InvitedBy), renterOrDefault(string(p.RenterType), "individual"), p.CompanyName, p.RegistrationNumber,
		p.ContactPersonName, p.FirstName, p.LastName, p.Email, p.Phone, p.SecondaryPhone,
		p.DateOfBirth, p.GovernmentID, p.GovernmentIDType, p.PassportNumberEncrypted,
		p.NationalIDEncrypted, p.IdentityKeyVersion, renterOrDefault(p.DataEncryptionStatus, "plaintext"), p.IDIssuingCountry,
		p.IDIssueDate, p.IDExpiryDate, renterOrDefault(p.IDVerificationStatus, "pending"), leaseIDPtr(p.IDVerifiedBy),
		p.IDVerifiedAt, p.EmergencyContactName, p.EmergencyContactPhone,
		p.EmergencyContactRelationship, p.EmploymentStatus, p.EmployerName, p.EmployerPhone,
		p.JobTitle, p.EmployerAddress, p.EmploymentStartDate, p.YearsEmployed, p.IsCurrentJob,
		p.IncomeVerified, renterMonthlyIncome(p.MonthlyIncomeAmount), p.MonthlyIncomeCurrency,
		p.CreditScore, p.BankName, p.AccountType, p.AccountExists, references,
		renterOrDefault(string(p.VerificationStatus), "pending"), p.RenterCode, p.RenterCodeVersion, renterOrDefault(string(p.Status), "active"),
		updatedBy.String(), p.UpdatedAt, p.TenantID.String(), p.Salutation, p.LegalForm, p.TaxNumber,
		encodeRenterPostalAddress(p.PostalAddress),
	)
	if err != nil {
		return fmt.Errorf("update renter (pgx): %w", err)
	}
	if ct.RowsAffected() == 0 {
		return domain.NewNotFoundError("Renter", p.ID.String())
	}
	return nil
}

// CreateCtx is the ctx-only sibling of CreateOnTx: it composes into a caller's
// ambient pgx tx when present, else opens its own tenant-scoped tx.
func (r *RenterProfileRepositoryImpl) CreateCtx(ctx context.Context, p *rentalDomain.Renter) error {
	return database.InTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, p)
		})
}

// UpdateCtx is the ctx-only sibling of UpdateOnTx.
func (r *RenterProfileRepositoryImpl) UpdateCtx(ctx context.Context, p *rentalDomain.Renter) error {
	return database.InTenantTx(ctx, r.pilotPool, p.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateOnTx(ctx, tx, p)
		})
}

// renterOrDefault mirrors GORM's `default:` tag behavior: GORM omits an empty
// string field that has a default tag, so the DB default applies. The pgx writer
// sends every column explicitly, so an empty string would be written literally and
// violate the CHECK constraints on invitation_status, data_encryption_status,
// id_verification_status, verification_status and status (renter_type has no
// CHECK but is NOT NULL with a non-empty default). Coalescing empty → the
// column's DB default reproduces the GORM-persisted value.
func renterOrDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// renterMonthlyIncome renders the flattened MonthlyIncomeAmount for the
// numeric monthly_income column, mirroring DecimalInt64.Value() (cents → a
// decimal float). nil → SQL NULL.
func renterMonthlyIncome(d *rentalDomain.DecimalInt64) interface{} {
	if d == nil {
		return nil
	}
	return float64(*d) / 100.0
}

// marshalRenterJSONB renders the References slice for the renter_references
// jsonb column, defaulting a nil/empty slice to '[]' (matching
// ReferenceSlice.Value()).
func marshalRenterJSONB(refs rentalDomain.ReferenceSlice) ([]byte, error) {
	if len(refs) == 0 {
		return []byte("[]"), nil
	}
	b, err := json.Marshal(refs)
	if err != nil {
		return nil, fmt.Errorf("marshal renter references: %w", err)
	}
	return b, nil
}

// encodeRenterPostalAddress stores a postal address (nil when none).
func encodeRenterPostalAddress(a *domain.PostalAddress) []byte {
	if a.IsEmpty() {
		return nil
	}
	raw, _ := json.Marshal(a)
	return raw
}

// decodeRenterPostalAddress reads a stored postal address (nil when none or unreadable).
func decodeRenterPostalAddress(raw []byte) *domain.PostalAddress {
	if len(raw) == 0 {
		return nil
	}
	var a domain.PostalAddress
	if err := json.Unmarshal(raw, &a); err != nil || a.IsEmpty() {
		return nil
	}
	return &a
}
