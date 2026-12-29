package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/query"
)

// renter_pgx_reader.go — pgx read path for the renter list, replacing the GORM
// ListWithFilters/CountWithFilters when the RLS pilot pool is wired (GORM-exit).
// Reads through database.InTenantTx (enlists in an ambient UoW, else opens a
// tenant-scoped tx that sets the RLS tenant GUC). When pilotPool is nil the GORM
// path in renter_repository.go still runs, so this is additive.
//
// rental.renters is a single table (no joins). The generic query framework
// (query.BuildWhere) builds the equality predicates + free-text search; tenant
// scoping is bespoke ($1). The current GORM list always orders created_at DESC
// and RenterListFilters carries no sort, so the reader mirrors that (no ORDER BY
// param). After scanning, r.HydrateFromColumns() reconstructs the computed value
// objects (EmploymentInfo/BankInfo/EmergencyContact/MonthlyIncome/FullName)
// exactly as the GORM hook did.

// renterSearchColumns are searched for the free-text `q` (accent- and
// case-insensitive contains, see searchsql). The full name lets "jean marc
// kouame" match across both name columns. Trusted expressions.
var renterSearchColumns = []string{
	"first_name", "last_name", "COALESCE(first_name, '') || ' ' || COALESCE(last_name, '')",
	"company_name", "email", "phone", "renter_code",
}

// renterSelectColumns is the explicit projection; order matches scanRenterRow.
// uuid + numeric columns are cast to ::text and nullable text columns COALESCE'd
// to ” so they scan into plain strings.
const renterSelectColumns = `
	id::text, tenant_id::text, prospect_id::text, user_id::text,
	COALESCE(invitation_status,''), COALESCE(invitation_token,''),
	invitation_sent_at, invitation_expires_at, invitation_accepted_at, invited_by::text,
	COALESCE(renter_type,'individual'), company_name, registration_number, contact_person_name, salutation, legal_form, tax_number, postal_address,
	first_name, last_name, COALESCE(email,''), COALESCE(phone,''), COALESCE(secondary_phone,''), date_of_birth,
	COALESCE(id_number,''), COALESCE(id_type,''), passport_number_encrypted, national_id_encrypted,
	identity_key_version, COALESCE(data_encryption_status,'plaintext'), COALESCE(id_issuing_country,''),
	id_issue_date, id_expiry_date, COALESCE(id_verification_status,'pending'), id_verified_by::text, id_verified_at,
	COALESCE(emergency_contact_name,''), COALESCE(emergency_contact_phone,''), COALESCE(emergency_contact_relationship,''),
	COALESCE(employment_status,''), COALESCE(employer_name,''), COALESCE(employer_phone,''), COALESCE(job_title,''),
	COALESCE(employer_address,''), employment_start_date, COALESCE(years_employed,0), COALESCE(is_current_job,true),
	COALESCE(income_verified,false), monthly_income::text, COALESCE(monthly_income_currency,'XOF'), credit_score,
	COALESCE(bank_name,''), COALESCE(account_type,''), COALESCE(account_exists,false),
	renter_references, COALESCE(verification_status,'pending'), renter_code, renter_code_version,
	COALESCE(status,'active'), created_by::text, updated_by::text, created_at, updated_at`

// buildRenterWhere assembles the WHERE fragment (without WHERE) and its args.
// Tenant is $1; generic equality predicates + search follow via query.BuildWhere.
func buildRenterWhere(tenantID domain.ID, filters *rentalDomain.RenterListFilters) (string, []interface{}) {
	clauses := []string{"tenant_id = $1"}
	args := []interface{}{leasePgUUID(tenantID)}

	var lq query.ListQuery
	if filters != nil {
		addEq := func(col, val string) {
			if val != "" {
				lq.Filters = append(lq.Filters, query.Filter{Column: col, Op: query.OpEq, Value: val})
			}
		}
		addEq("status", filters.Status)
		addEq("renter_type", filters.Type)
		addEq("verification_status", filters.VerificationStatus)
		addEq("id_verification_status", filters.IDVerificationStatus)
		if filters.Search != "" {
			lq.Search = filters.Search
			lq.SearchColumns = renterSearchColumns
		}
	}

	genericWhere, genericArgs, _ := lq.BuildWhere(2)
	if genericWhere != "" {
		clauses = append(clauses, genericWhere)
		args = append(args, genericArgs...)
	}
	return strings.Join(clauses, " AND "), args
}

func (r *RenterProfileRepositoryImpl) listWithFiltersPgx(ctx context.Context, tenantID domain.ID, filters *rentalDomain.RenterListFilters, offset, limit int) ([]*rentalDomain.RenterProfile, error) {
	where, args := buildRenterWhere(tenantID, filters)
	sqlText := "SELECT" + renterSelectColumns + " FROM rental.renters WHERE " + where + " ORDER BY created_at DESC"
	if limit > 0 {
		args = append(args, limit)
		sqlText += fmt.Sprintf(" LIMIT $%d", len(args))
	}
	if offset > 0 {
		args = append(args, offset)
		sqlText += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	var profiles []*rentalDomain.RenterProfile
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, sqlText, args...)
			if qErr != nil {
				return fmt.Errorf("list renters (pgx): %w", qErr)
			}
			defer rows.Close()
			for rows.Next() {
				rp, sErr := scanRenterRow(rows)
				if sErr != nil {
					return fmt.Errorf("scan renter (pgx): %w", sErr)
				}
				profiles = append(profiles, rp)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, err
	}
	return profiles, nil
}

func (r *RenterProfileRepositoryImpl) countWithFiltersPgx(ctx context.Context, tenantID domain.ID, filters *rentalDomain.RenterListFilters) (int64, error) {
	where, args := buildRenterWhere(tenantID, filters)
	sqlText := "SELECT COUNT(*) FROM rental.renters WHERE " + where

	var count int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, sqlText, args...).Scan(&count)
		})
	if err != nil {
		return 0, fmt.Errorf("count renters (pgx): %w", err)
	}
	return count, nil
}

// scanRenterRow scans one rental.renters row into a domain aggregate, then runs the
// HydrateFromColumns to reconstruct computed value objects. Column order must
// match renterSelectColumns exactly.
func scanRenterRow(rows pgx.Rows) (*rentalDomain.RenterProfile, error) {
	var (
		idStr, tenantIDStr, createdByStr, updatedByStr              string
		prospectIDStr, userIDStr, invitedByStr, idVerifiedByStr     sql.NullString
		companyName, registrationNumber, contactPersonName          sql.NullString
		salutation                                                  sql.NullString
		legalForm                                                   sql.NullString
		postalAddress                                               []byte
		taxNumber                                                   sql.NullString
		firstName, lastName, renterCode                             sql.NullString
		monthlyIncomeText                                           sql.NullString
		identityKeyVersion, creditScore, renterCodeVersion          sql.NullInt64
		passportEnc, nationalIDEnc                                  []byte
		invitationSentAt, invitationExpiresAt, invitationAcceptedAt sql.NullTime
		dateOfBirth, idIssueDate, idExpiryDate, idVerifiedAt        sql.NullTime
		employmentStartDate                                         sql.NullTime
	)

	rp := &rentalDomain.RenterProfile{}
	if err := rows.Scan(
		&idStr, &tenantIDStr, &prospectIDStr, &userIDStr,
		&rp.InvitationStatus, &rp.InvitationToken,
		&invitationSentAt, &invitationExpiresAt, &invitationAcceptedAt, &invitedByStr,
		&rp.RenterType, &companyName, &registrationNumber, &contactPersonName, &salutation, &legalForm, &taxNumber, &postalAddress,
		&firstName, &lastName, &rp.Email, &rp.Phone, &rp.SecondaryPhone, &dateOfBirth,
		&rp.GovernmentID, &rp.GovernmentIDType, &passportEnc, &nationalIDEnc,
		&identityKeyVersion, &rp.DataEncryptionStatus, &rp.IDIssuingCountry,
		&idIssueDate, &idExpiryDate, &rp.IDVerificationStatus, &idVerifiedByStr, &idVerifiedAt,
		&rp.EmergencyContactName, &rp.EmergencyContactPhone, &rp.EmergencyContactRelationship,
		&rp.EmploymentStatus, &rp.EmployerName, &rp.EmployerPhone, &rp.JobTitle,
		&rp.EmployerAddress, &employmentStartDate, &rp.YearsEmployed, &rp.IsCurrentJob,
		&rp.IncomeVerified, &monthlyIncomeText, &rp.MonthlyIncomeCurrency, &creditScore,
		&rp.BankName, &rp.AccountType, &rp.AccountExists,
		&rp.References, &rp.VerificationStatus, &renterCode, &renterCodeVersion,
		&rp.Status, &createdByStr, &updatedByStr, &rp.CreatedAt, &rp.UpdatedAt,
	); err != nil {
		return nil, err
	}

	var err error
	if rp.ID, err = domain.ParseID(idStr); err != nil {
		return nil, err
	}
	if rp.TenantID, err = domain.ParseID(tenantIDStr); err != nil {
		return nil, err
	}
	if rp.CreatedBy, err = domain.ParseID(createdByStr); err != nil {
		return nil, err
	}
	if rp.UpdatedBy, err = domain.ParseID(updatedByStr); err != nil {
		return nil, err
	}
	if rp.ProspectID, err = nullIDPtr(prospectIDStr); err != nil {
		return nil, err
	}
	if rp.UserID, err = nullIDPtr(userIDStr); err != nil {
		return nil, err
	}
	if rp.InvitedBy, err = nullIDPtr(invitedByStr); err != nil {
		return nil, err
	}
	if rp.IDVerifiedBy, err = nullIDPtr(idVerifiedByStr); err != nil {
		return nil, err
	}

	rp.CompanyName = nullStrPtr(companyName)
	rp.RegistrationNumber = nullStrPtr(registrationNumber)
	rp.ContactPersonName = nullStrPtr(contactPersonName)
	rp.Salutation = nullStrPtr(salutation)
	rp.LegalForm = nullStrPtr(legalForm)
	rp.PostalAddress = decodeRenterPostalAddress(postalAddress)
	rp.TaxNumber = nullStrPtr(taxNumber)
	rp.FirstName = nullStrPtr(firstName)
	rp.LastName = nullStrPtr(lastName)
	rp.RenterCode = nullStrPtr(renterCode)
	rp.IdentityKeyVersion = nullIntPtr(identityKeyVersion)
	rp.CreditScore = nullIntPtr(creditScore)
	rp.RenterCodeVersion = nullIntPtr(renterCodeVersion)
	rp.PassportNumberEncrypted = passportEnc
	rp.NationalIDEncrypted = nationalIDEnc

	rp.InvitationSentAt = nullTimePtr(invitationSentAt)
	rp.InvitationExpiresAt = nullTimePtr(invitationExpiresAt)
	rp.InvitationAcceptedAt = nullTimePtr(invitationAcceptedAt)
	rp.DateOfBirth = nullTimePtr(dateOfBirth)
	rp.IDIssueDate = nullTimePtr(idIssueDate)
	rp.IDExpiryDate = nullTimePtr(idExpiryDate)
	rp.IDVerifiedAt = nullTimePtr(idVerifiedAt)
	rp.EmploymentStartDate = nullTimePtr(employmentStartDate)

	if monthlyIncomeText.Valid {
		var mi rentalDomain.DecimalInt64
		if err = mi.Scan([]byte(monthlyIncomeText.String)); err != nil {
			return nil, fmt.Errorf("scan monthly_income: %w", err)
		}
		rp.MonthlyIncomeAmount = &mi
	}

	// Reconstruct computed value objects exactly as the GORM AfterFind hook does.
	if err = rp.HydrateFromColumns(); err != nil {
		return nil, fmt.Errorf("renter AfterFind: %w", err)
	}
	return rp, nil
}

// nullIntPtr maps a nullable bigint to *int (nil on NULL).
func nullIntPtr(ni sql.NullInt64) *int {
	if !ni.Valid {
		return nil
	}
	v := int(ni.Int64)
	return &v
}
