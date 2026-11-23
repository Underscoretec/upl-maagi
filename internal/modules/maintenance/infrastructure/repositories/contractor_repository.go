package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/maintenance/domain"
	maintenancesqlc "maagi/internal/modules/maintenance/infrastructure/sqlc"
	maintenancedb "maagi/internal/modules/maintenance/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// contractorRepository is the sqlc/pgx implementation of domain.ContractorRepository.
//
// maintenance.contractors has FORCE row-level security, so every query runs
// inside database.InTenantTx bound to maintenancesqlc.NewQuerier(tx). The domain
// aggregate maps to a SUBSET of the (wide) table; the generated SELECT * returns
// the shared model and the mapper reads only the columns this aggregate owns
// (the prefixed address_*/insurance_info_*/availability_*/rating_*/payment_terms_*
// columns and `version` are never read or written). Costs/insurance/availability
// live in jsonb; rating/hourly_rate/minimum_charge are numeric columns.
type contractorRepository struct {
	pool *pgxpool.Pool
}

// NewContractorRepository creates a sqlc-backed contractor repository over the pool.
func NewContractorRepository(pool *pgxpool.Pool) domain.ContractorRepository {
	return &contractorRepository{pool: pool}
}

func (r *contractorRepository) tenant(ctx context.Context) string {
	return database.TenantFromContext(ctx)
}

// collect runs a :many contractor query and maps the rows to domain aggregates.
func (r *contractorRepository) collect(ctx context.Context, tenantID string, fn func(*maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error)) ([]*domain.Contractor, error) {
	var out []*domain.Contractor
	err := runInTenantTx(ctx, r.pool, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(maintenancesqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		out = make([]*domain.Contractor, 0, len(rows))
		for i := range rows {
			c, me := contractorRowToDomain(rows[i])
			if me != nil {
				return me
			}
			out = append(out, c)
		}
		return nil
	})
	return out, err
}

// getOne runs a single-row contractor query; ErrNoRows ⇒ sharedDomain.ErrNotFound.
func (r *contractorRepository) getOne(ctx context.Context, tenantID string, fn func(*maintenancedb.Queries) (maintenancedb.MaintenanceContractor, error)) (*domain.Contractor, error) {
	var out *domain.Contractor
	err := runInTenantTx(ctx, r.pool, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		row, e := fn(maintenancesqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		c, me := contractorRowToDomain(row)
		if me != nil {
			return me
		}
		out = c
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

// --- CRUD -------------------------------------------------------------------

func (r *contractorRepository) Create(ctx context.Context, c *domain.Contractor) error {
	params, err := contractorCreateParams(c)
	if err != nil {
		return err
	}
	return runInTenantTx(ctx, r.pool, c.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return maintenancesqlc.NewQuerier(tx).CreateContractor(ctx, params)
	})
}

func (r *contractorRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Contractor, error) {
	return r.getOne(ctx, r.tenant(ctx), func(q *maintenancedb.Queries) (maintenancedb.MaintenanceContractor, error) {
		return q.GetContractorByID(ctx, idToPgUUID(id))
	})
}

func (r *contractorRepository) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Contractor, error) {
	return r.getOne(ctx, tenantID.String(), func(q *maintenancedb.Queries) (maintenancedb.MaintenanceContractor, error) {
		return q.GetContractorByIDWithTenant(ctx, maintenancedb.GetContractorByIDWithTenantParams{
			ID: idToPgUUID(id), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) Update(ctx context.Context, c *domain.Contractor) error {
	params, err := contractorUpdateParams(c)
	if err != nil {
		return err
	}
	tenant := c.TenantID.String()
	if c.TenantID.IsEmpty() {
		tenant = r.tenant(ctx)
	}
	return runInTenantTx(ctx, r.pool, tenant, func(ctx context.Context, tx pgx.Tx) error {
		_, e := maintenancesqlc.NewQuerier(tx).UpdateContractor(ctx, params)
		return e
	})
}

func (r *contractorRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return runInTenantTx(ctx, r.pool, r.tenant(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, e := maintenancesqlc.NewQuerier(tx).DeleteContractor(ctx, idToPgUUID(id))
		return e
	})
}

// --- finders ----------------------------------------------------------------

func (r *contractorRepository) FindByStatus(ctx context.Context, status domain.ContractorStatus, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindContractorsByStatus(ctx, maintenancedb.FindContractorsByStatusParams{
			Status: pgText(string(status)), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) FindBySpecialty(ctx context.Context, specialty domain.MaintenanceCategory, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindContractorsBySpecialty(ctx, maintenancedb.FindContractorsBySpecialtyParams{
			Specialty: json.RawMessage(specialtyJSON(specialty)), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) FindByServiceArea(ctx context.Context, serviceArea string, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindContractorsByServiceArea(ctx, maintenancedb.FindContractorsByServiceAreaParams{
			ServiceArea: json.RawMessage(jsonArray(serviceArea)), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) FindByBusinessType(ctx context.Context, businessType domain.BusinessType, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindContractorsByBusinessType(ctx, maintenancedb.FindContractorsByBusinessTypeParams{
			BusinessType: pgText(string(businessType)), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) FindActive(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.FindByStatus(ctx, domain.ContractorStatusActive, tenantID)
}

func (r *contractorRepository) FindAvailable(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.FindByStatus(ctx, domain.ContractorStatusActive, tenantID)
}

func (r *contractorRepository) FindAvailableForEmergency(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindContractorsAvailableForEmergency(ctx, maintenancedb.FindContractorsAvailableForEmergencyParams{
			Status: pgText(string(domain.ContractorStatusActive)), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) FindAvailableOnDate(ctx context.Context, date time.Time, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	// Load active contractors, then filter blackout windows in application code
	// (availability is stored as JSONB) — same behaviour as the retired repo.
	contractors, err := r.FindByStatus(ctx, domain.ContractorStatusActive, tenantID)
	if err != nil {
		return nil, err
	}
	var available []*domain.Contractor
	for _, c := range contractors {
		ok := true
		if c.AvailabilitySchedule != nil {
			for _, b := range c.AvailabilitySchedule.Blackout {
				if date.After(b.StartDate) && date.Before(b.EndDate) {
					ok = false
					break
				}
			}
		}
		if ok {
			available = append(available, c)
		}
	}
	return available, nil
}

func (r *contractorRepository) FindAvailableForCategory(ctx context.Context, category domain.MaintenanceCategory, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindContractorsAvailableForCategory(ctx, maintenancedb.FindContractorsAvailableForCategoryParams{
			Status: pgText(string(domain.ContractorStatusActive)), Specialty: json.RawMessage(specialtyJSON(category)), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) FindByRatingRange(ctx context.Context, minRating, maxRating float64, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindContractorsByRatingRange(ctx, maintenancedb.FindContractorsByRatingRangeParams{
			MinRating: pgNumeric(minRating), MaxRating: pgNumeric(maxRating), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) FindTopRated(ctx context.Context, limit int, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindTopRatedContractors(ctx, maintenancedb.FindTopRatedContractorsParams{
			TenantID: idToPgUUID(tenantID), Lim: int32(limit),
		})
	})
}

func (r *contractorRepository) FindPreferredVendors(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindPreferredVendors(ctx, idToPgUUID(tenantID))
	})
}

// FindWithExpiringInsurance queries the insurance_info JSONB (keys has_insurance,
// expiry_date).
func (r *contractorRepository) FindWithExpiringInsurance(ctx context.Context, withinDays int, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	cutoff := time.Now().AddDate(0, 0, withinDays)
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindContractorsWithExpiringInsurance(ctx, maintenancedb.FindContractorsWithExpiringInsuranceParams{
			Cutoff: pgTimestamptz(cutoff), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) FindWithExpiredInsurance(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindContractorsWithExpiredInsurance(ctx, idToPgUUID(tenantID))
	})
}

// FindWithExpiringCertifications loads the tenant's contractors and filters on the
// certifications JSONB in application code (matching the retired repo).
func (r *contractorRepository) FindWithExpiringCertifications(ctx context.Context, withinDays int, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	all, err := r.List(ctx, tenantID, 0, 0)
	if err != nil {
		return nil, err
	}
	cutoff := time.Now().AddDate(0, 0, withinDays)
	now := time.Now()
	var result []*domain.Contractor
	for _, c := range all {
		for _, cert := range c.Certifications {
			if cert.ExpiryDate != nil && cert.ExpiryDate.Before(cutoff) && cert.ExpiryDate.After(now) {
				result = append(result, c)
				break
			}
		}
	}
	return result, nil
}

func (r *contractorRepository) FindWithExpiredCertifications(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	all, err := r.List(ctx, tenantID, 0, 0)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var result []*domain.Contractor
	for _, c := range all {
		for _, cert := range c.Certifications {
			if cert.ExpiryDate != nil && cert.ExpiryDate.Before(now) {
				result = append(result, c)
				break
			}
		}
	}
	return result, nil
}

func (r *contractorRepository) GetByEmail(ctx context.Context, email string, tenantID sharedDomain.ID) (*domain.Contractor, error) {
	return r.getOne(ctx, tenantID.String(), func(q *maintenancedb.Queries) (maintenancedb.MaintenanceContractor, error) {
		return q.GetContractorByEmail(ctx, maintenancedb.GetContractorByEmailParams{Email: email, TenantID: idToPgUUID(tenantID)})
	})
}

func (r *contractorRepository) GetByPhone(ctx context.Context, phone string, tenantID sharedDomain.ID) (*domain.Contractor, error) {
	return r.getOne(ctx, tenantID.String(), func(q *maintenancedb.Queries) (maintenancedb.MaintenanceContractor, error) {
		return q.GetContractorByPhone(ctx, maintenancedb.GetContractorByPhoneParams{Phone: phone, TenantID: idToPgUUID(tenantID)})
	})
}

func (r *contractorRepository) GetByLicenseNumber(ctx context.Context, licenseNumber string, tenantID sharedDomain.ID) (*domain.Contractor, error) {
	return r.getOne(ctx, tenantID.String(), func(q *maintenancedb.Queries) (maintenancedb.MaintenanceContractor, error) {
		return q.GetContractorByLicenseNumber(ctx, maintenancedb.GetContractorByLicenseNumberParams{
			LicenseNumber: pgText(licenseNumber), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) FindContractorsNeedingPerformanceReview(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindContractorsNeedingPerformanceReview(ctx, idToPgUUID(tenantID))
	})
}

func (r *contractorRepository) FindInactiveContractors(ctx context.Context, inactiveSinceDays int, tenantID sharedDomain.ID) ([]*domain.Contractor, error) {
	cutoff := time.Now().AddDate(0, 0, -inactiveSinceDays)
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.FindInactiveContractors(ctx, maintenancedb.FindInactiveContractorsParams{
			Cutoff: pgTimestamptz(cutoff), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*domain.Contractor, error) {
	return r.collect(ctx, tenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.ListContractors(ctx, maintenancedb.ListContractorsParams{
			TenantID: idToPgUUID(tenantID), Lim: limitOrNull(limit), Off: offsetOrNull(offset),
		})
	})
}

func (r *contractorRepository) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountContractors(ctx, idToPgUUID(tenantID))
	})
}

func (r *contractorRepository) CountByStatus(ctx context.Context, status domain.ContractorStatus, tenantID sharedDomain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountContractorsByStatus(ctx, maintenancedb.CountContractorsByStatusParams{
			Status: pgText(string(status)), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) CountBySpecialty(ctx context.Context, specialty domain.MaintenanceCategory, tenantID sharedDomain.ID) (int64, error) {
	return r.count(ctx, tenantID.String(), func(q *maintenancedb.Queries) (int64, error) {
		return q.CountContractorsBySpecialty(ctx, maintenancedb.CountContractorsBySpecialtyParams{
			Specialty: json.RawMessage(specialtyJSON(specialty)), TenantID: idToPgUUID(tenantID),
		})
	})
}

func (r *contractorRepository) count(ctx context.Context, tenantID string, fn func(*maintenancedb.Queries) (int64, error)) (int64, error) {
	var total int64
	err := runInTenantTx(ctx, r.pool, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		n, e := fn(maintenancesqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		total = n
		return nil
	})
	return total, err
}

// Search binds the dynamic filters via narg/COALESCE (a single generated query);
// the sound subset from the retired repo is applied. Criteria that referenced
// phantom columns (total_reviews, has_insurance, hourly_rate_amount, …) remain
// unapplied.
func (r *contractorRepository) Search(ctx context.Context, criteria domain.ContractorSearchCriteria) ([]*domain.Contractor, error) {
	params := maintenancedb.SearchContractorsParams{
		TenantID: idToPgUUID(criteria.TenantID),
		Lim:      limitOrNull(criteria.Limit),
		Off:      offsetOrNull(criteria.Offset),
	}
	if criteria.Status != nil {
		params.Status = pgText(string(*criteria.Status))
	}
	if criteria.BusinessType != nil {
		params.BusinessType = pgText(string(*criteria.BusinessType))
	}
	if len(criteria.Specialties) > 0 {
		ss := make([]string, len(criteria.Specialties))
		for i, s := range criteria.Specialties {
			ss[i] = string(s)
		}
		params.Specialties = ss
	}
	if criteria.ServiceArea != nil {
		params.ServiceArea = pgText(*criteria.ServiceArea)
	}
	if criteria.AvailableOnly {
		params.AvailableStatus = pgText(string(domain.ContractorStatusActive))
	}
	if criteria.EmergencyAvailable != nil {
		params.EmergencyAvailable = pgBool(*criteria.EmergencyAvailable)
	}
	if criteria.MinRating != nil {
		params.MinRating = pgFloat8Ptr(criteria.MinRating)
	}
	if criteria.MaxRating != nil {
		params.MaxRating = pgFloat8Ptr(criteria.MaxRating)
	}
	if criteria.PreferredVendorsOnly {
		params.PreferredOnly = pgBool(true)
	}
	if criteria.Email != nil {
		params.Email = pgText(*criteria.Email)
	}
	if criteria.Phone != nil {
		params.Phone = pgText(*criteria.Phone)
	}
	if criteria.LastJobAfter != nil {
		params.LastJobAfter = pgTimestamptz(*criteria.LastJobAfter)
	}
	if criteria.LastJobBefore != nil {
		params.LastJobBefore = pgTimestamptz(*criteria.LastJobBefore)
	}
	if criteria.SearchText != nil {
		params.Search = pgText("%" + *criteria.SearchText + "%")
	}
	if criteria.SortBy != "" {
		params.SortBy = pgText(criteria.SortBy)
		params.SortDir = pgText(sortDir(criteria.SortOrder))
	}

	return r.collect(ctx, criteria.TenantID.String(), func(q *maintenancedb.Queries) ([]maintenancedb.MaintenanceContractor, error) {
		return q.SearchContractors(ctx, params)
	})
}

// --- shared small helpers ---------------------------------------------------

// limitOrNull maps a limit int to a nullable LIMIT param (<=0 ⇒ NULL ⇒ no limit).
func limitOrNull(limit int) pgtype.Int4 {
	if limit > 0 {
		return pgInt4(limit)
	}
	return pgtype.Int4{}
}

// offsetOrNull maps an offset int to a nullable OFFSET param (<=0 ⇒ NULL ⇒ 0).
func offsetOrNull(offset int) pgtype.Int4 {
	if offset > 0 {
		return pgInt4(offset)
	}
	return pgtype.Int4{}
}

// sortDir normalises a sort order to 'asc'/'desc' (the CASE ORDER BY reads it).
func sortDir(order string) string {
	if order == "desc" {
		return "desc"
	}
	return "asc"
}

func specialtyJSON(s domain.MaintenanceCategory) string { return `["` + string(s) + `"]` }
func jsonArray(s string) string                         { return `["` + s + `"]` }

// --- params (domain -> sqlc) ------------------------------------------------

func contractorCreateParams(c *domain.Contractor) (maintenancedb.CreateContractorParams, error) {
	j, err := contractorJSON(c)
	if err != nil {
		return maintenancedb.CreateContractorParams{}, err
	}
	createdAt := c.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := c.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	return maintenancedb.CreateContractorParams{
		ID:                     idToPgUUID(c.ID),
		TenantID:               idToPgUUID(c.TenantID),
		CreatedAt:              pgTimestamptz(createdAt),
		UpdatedAt:              pgTimestamptz(updatedAt),
		CreatedBy:              idToPgUUID(c.CreatedBy),
		UpdatedBy:              idToPgUUID(c.UpdatedBy),
		CompanyName:            c.CompanyName,
		ContactName:            c.ContactName,
		Email:                  c.Email,
		Phone:                  c.Phone,
		SecondaryPhone:         pgTextPtrEmpty(c.AlternatePhone),
		Address:                j.address,
		Website:                pgTextPtrEmpty(c.Website),
		LicenseNumber:          pgTextPtrEmpty(c.LicenseNumber),
		LicenseExpiry:          pgDatePtr(c.LicenseExpiry),
		InsuranceInfo:          j.insurance,
		TaxID:                  pgTextPtrEmpty(c.TaxID),
		BusinessType:           pgText(string(c.BusinessType)),
		Specialties:            j.specialties,
		ServiceAreas:           j.serviceAreas,
		Certifications:         j.certifications,
		AvailabilitySchedule:   j.availability,
		EmergencyAvailable:     pgBool(c.EmergencyAvailable),
		Rating:                 pgNumeric(c.Rating),
		CompletedJobs:          pgInt4(c.CompletedJobs),
		Status:                 pgText(string(c.Status)),
		Verified:               pgBool(c.Verified),
		VerifiedAt:             pgTimestamptzPtr(c.VerifiedAt),
		HourlyRate:             pgNumericPtr(c.HourlyRate),
		MinimumCharge:          pgNumericPtr(c.MinimumCharge),
		PaymentTerms:           pgTextPtrEmpty(c.PaymentTerms),
		ContractStartDate:      pgTimestamptzPtr(c.ContractStartDate),
		ContractEndDate:        pgTimestamptzPtr(c.ContractEndDate),
		PreferredVendor:        pgBool(c.PreferredVendor),
		PreferredContactMethod: pgText(string(c.PreferredContactMethod)),
		Documents:              j.documents,
		Notes:                  pgTextPtrEmpty(c.Notes),
		Tags:                   j.tags,
	}, nil
}

func contractorUpdateParams(c *domain.Contractor) (maintenancedb.UpdateContractorParams, error) {
	j, err := contractorJSON(c)
	if err != nil {
		return maintenancedb.UpdateContractorParams{}, err
	}
	return maintenancedb.UpdateContractorParams{
		ID:                     idToPgUUID(c.ID),
		UpdatedAt:              pgTimestamptz(time.Now().UTC()),
		UpdatedBy:              idToPgUUID(c.UpdatedBy),
		CompanyName:            c.CompanyName,
		ContactName:            c.ContactName,
		Email:                  c.Email,
		Phone:                  c.Phone,
		SecondaryPhone:         pgTextPtrEmpty(c.AlternatePhone),
		Address:                j.address,
		Website:                pgTextPtrEmpty(c.Website),
		LicenseNumber:          pgTextPtrEmpty(c.LicenseNumber),
		LicenseExpiry:          pgDatePtr(c.LicenseExpiry),
		InsuranceInfo:          j.insurance,
		TaxID:                  pgTextPtrEmpty(c.TaxID),
		BusinessType:           pgText(string(c.BusinessType)),
		Specialties:            j.specialties,
		ServiceAreas:           j.serviceAreas,
		Certifications:         j.certifications,
		AvailabilitySchedule:   j.availability,
		EmergencyAvailable:     pgBool(c.EmergencyAvailable),
		Rating:                 pgNumeric(c.Rating),
		CompletedJobs:          pgInt4(c.CompletedJobs),
		Status:                 pgText(string(c.Status)),
		Verified:               pgBool(c.Verified),
		VerifiedAt:             pgTimestamptzPtr(c.VerifiedAt),
		HourlyRate:             pgNumericPtr(c.HourlyRate),
		MinimumCharge:          pgNumericPtr(c.MinimumCharge),
		PaymentTerms:           pgTextPtrEmpty(c.PaymentTerms),
		ContractStartDate:      pgTimestamptzPtr(c.ContractStartDate),
		ContractEndDate:        pgTimestamptzPtr(c.ContractEndDate),
		PreferredVendor:        pgBool(c.PreferredVendor),
		PreferredContactMethod: pgText(string(c.PreferredContactMethod)),
		Documents:              j.documents,
		Notes:                  pgTextPtrEmpty(c.Notes),
		Tags:                   j.tags,
	}, nil
}

// pgTextPtrEmpty maps a Go string to pgtype.Text, "" ⇒ SQL NULL (these columns
// are nullable and were empty-as-null under the GORM omitempty json tags).
func pgTextPtrEmpty(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

type contractorJSONB struct {
	address, insurance, specialties, serviceAreas, certifications, availability, documents, tags []byte
}

func contractorJSON(c *domain.Contractor) (contractorJSONB, error) {
	var j contractorJSONB
	var err error
	if j.address, err = marshalPtr(c.Address); err != nil {
		return j, wrap("address", err)
	}
	if j.insurance, err = marshalPtr(c.InsuranceInfo); err != nil {
		return j, wrap("insurance_info", err)
	}
	if j.availability, err = marshalPtr(c.AvailabilitySchedule); err != nil {
		return j, wrap("availability_schedule", err)
	}
	if j.specialties, err = marshalSlice(c.Specialties); err != nil {
		return j, wrap("specialties", err)
	}
	if j.serviceAreas, err = marshalSliceNullable(c.ServiceAreas); err != nil {
		return j, wrap("service_areas", err)
	}
	if j.certifications, err = marshalSliceNullable(c.Certifications); err != nil {
		return j, wrap("certifications", err)
	}
	if j.documents, err = marshalSliceNullable(c.Documents); err != nil {
		return j, wrap("documents", err)
	}
	if j.tags, err = marshalSliceNullable(c.Tags); err != nil {
		return j, wrap("tags", err)
	}
	return j, nil
}

// marshalPtr marshals a pointer VO; nil ⇒ nil bytes (SQL NULL).
func marshalPtr(v any) ([]byte, error) {
	switch p := v.(type) {
	case *domain.ContractorAddress:
		if p == nil {
			return nil, nil
		}
	case *domain.ContractorInsurance:
		if p == nil {
			return nil, nil
		}
	case *domain.ContractorAvailability:
		if p == nil {
			return nil, nil
		}
	}
	return json.Marshal(v)
}

// marshalSlice marshals a slice as a jsonb array; nil ⇒ '[]' (NOT NULL column).
func marshalSlice[T any](s []T) ([]byte, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(s)
}

// marshalSliceNullable marshals a slice as a jsonb array; nil ⇒ SQL NULL.
func marshalSliceNullable[T any](s []T) ([]byte, error) {
	if s == nil {
		return nil, nil
	}
	return json.Marshal(s)
}

// --- row -> domain ----------------------------------------------------------

func contractorRowToDomain(r maintenancedb.MaintenanceContractor) (*domain.Contractor, error) {
	c := &domain.Contractor{
		CompanyName:            r.CompanyName,
		ContactName:            r.ContactName,
		Email:                  r.Email,
		Phone:                  r.Phone,
		AlternatePhone:         pgTextVal(r.SecondaryPhone),
		Website:                pgTextVal(r.Website),
		LicenseNumber:          pgTextVal(r.LicenseNumber),
		LicenseExpiry:          timePtrFromDate(r.LicenseExpiry),
		TaxID:                  pgTextVal(r.TaxID),
		BusinessType:           domain.BusinessType(pgTextVal(r.BusinessType)),
		EmergencyAvailable:     pgBoolVal(r.EmergencyAvailable),
		Rating:                 numericToFloat(r.Rating),
		CompletedJobs:          pgInt4Val(r.CompletedJobs),
		TotalJobsCompleted:     pgInt4Val(r.CompletedJobs),
		Status:                 domain.ContractorStatus(pgTextVal(r.Status)),
		Verified:               pgBoolVal(r.Verified),
		VerifiedAt:             timePtrFromTz(r.VerifiedAt),
		HourlyRate:             float64PtrFromNumeric(r.HourlyRate),
		MinimumCharge:          float64PtrFromNumeric(r.MinimumCharge),
		PaymentTerms:           pgTextVal(r.PaymentTerms),
		ContractStartDate:      timePtrFromTz(r.ContractStartDate),
		ContractEndDate:        timePtrFromTz(r.ContractEndDate),
		PreferredVendor:        pgBoolVal(r.PreferredVendor),
		PreferredContactMethod: domain.ContactMethod(pgTextVal(r.PreferredContactMethod)),
		Notes:                  pgTextVal(r.Notes),
	}
	c.ID = pgUUIDToID(r.ID)
	c.TenantID = pgUUIDToID(r.TenantID)
	c.CreatedAt = timeFromTz(r.CreatedAt)
	c.UpdatedAt = timeFromTz(r.UpdatedAt)
	c.CreatedBy = pgUUIDToID(r.CreatedBy)
	c.UpdatedBy = pgUUIDToID(r.UpdatedBy)

	if err := unmarshalPtr(r.Address, &c.Address); err != nil {
		return nil, wrap("address", err)
	}
	if err := unmarshalPtr(r.InsuranceInfo, &c.InsuranceInfo); err != nil {
		return nil, wrap("insurance_info", err)
	}
	if err := unmarshalPtr(r.AvailabilitySchedule, &c.AvailabilitySchedule); err != nil {
		return nil, wrap("availability_schedule", err)
	}
	if err := unmarshalSlice(r.Specialties, &c.Specialties); err != nil {
		return nil, wrap("specialties", err)
	}
	if err := unmarshalSlice(r.ServiceAreas, &c.ServiceAreas); err != nil {
		return nil, wrap("service_areas", err)
	}
	if err := unmarshalSlice(r.Certifications, &c.Certifications); err != nil {
		return nil, wrap("certifications", err)
	}
	if err := unmarshalSlice(r.Documents, &c.Documents); err != nil {
		return nil, wrap("documents", err)
	}
	if err := unmarshalSlice(r.Tags, &c.Tags); err != nil {
		return nil, wrap("tags", err)
	}
	return c, nil
}

func unmarshalPtr[T any](b []byte, dst **T) error {
	if len(b) == 0 || string(b) == "null" {
		*dst = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*dst = &v
	return nil
}

func unmarshalSlice[T any](b []byte, dst *[]T) error {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	return json.Unmarshal(b, dst)
}

// wrap prefixes a column name onto a marshal/unmarshal error.
func wrap(col string, err error) error {
	return fmt.Errorf("%s: %w", col, err)
}
