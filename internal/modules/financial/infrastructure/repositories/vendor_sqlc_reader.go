package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// vendor_sqlc_reader.go holds the sqlc/pgx READ implementations for
// VendorRepository — kept separate from the GORM implementation in
// vendor_repository.go so the GORM path can be deleted as one file when the reads
// flag is retired (Track C — Phase 1). Each read runs through the generated
// querier bound to a database.InTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces the same tenant isolation the GORM path
// gets from TenantContextMiddleware. The queries carry no tenant_id predicate by
// design — RLS scopes them — and the not-found semantics match the GORM path
// exactly. Only the fixed-shape reads are migrated; List() stays on GORM because
// it builds variable WHERE clauses + pagination.

// getByIDSQLC mirrors GetByID over the pilot pool.
func (r *VendorRepository) getByIDSQLC(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Vendor, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.Vendor
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetVendorByID(ctx, idToPgUUID(id))
			if err != nil {
				return err
			}
			result = vendorRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewDomainError("vendor_not_found", "vendor not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get vendor: %w", err)
	}
	return result, nil
}

// getByKindSQLC mirrors GetByKind over the pilot pool: all vendors of a kind for
// the caller's tenant, display_name ASC. RLS scopes the tenant.
func (r *VendorRepository) getByKindSQLC(ctx context.Context, kind domain.VendorKind, tenantID sharedDomain.ID) ([]*domain.Vendor, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result []*domain.Vendor
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListVendorsByKind(ctx, string(kind))
			if err != nil {
				return err
			}
			result = make([]*domain.Vendor, 0, len(rows))
			for i := range rows {
				result = append(result, vendorRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get vendors by kind: %w", err)
	}
	return result, nil
}

// vendorRowToDomain maps a generated sqlc row onto the domain entity, producing
// the same shape the GORM path returns. Version is intentionally not mapped — the
// domain carries it gorm:"-" (in-memory only), so the GORM read never populates it
// either.
func vendorRowToDomain(row financialdb.FinancialVendor) *domain.Vendor {
	v := &domain.Vendor{
		VendorKind:   domain.VendorKind(row.VendorKind),
		DisplayName:  row.DisplayName,
		LegalName:    row.LegalName.String,    // NULL ⇒ "", matching the GORM read
		BusinessType: row.BusinessType.String, // NULL ⇒ ""
		TaxID:        row.TaxID.String,        // NULL ⇒ ""
		Email:        row.Email.String,        // NULL ⇒ ""
		Phone:        row.Phone.String,        // NULL ⇒ ""
		Address:      jsonMapFromBytes(row.Address),
		BankDetails:  decodeVendorBankDetails(row.BankDetails),
		PaymentTerms: row.PaymentTerms.String, // NULL ⇒ ""
		Status:       domain.VendorStatus(row.Status),
		Notes:        row.Notes.String, // NULL ⇒ ""
		Metadata:     row.Metadata,
	}
	v.ID = pgUUIDToID(row.ID)
	v.TenantID = pgUUIDToID(row.TenantID)
	v.CreatedBy = pgUUIDToID(row.CreatedBy)
	v.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		v.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		v.UpdatedAt = row.UpdatedAt.Time
	}
	return v
}

// jsonMapFromBytes decodes a nullable jsonb column (generated as []byte) into a
// JSONMap. A NULL/empty column yields an empty map, matching the GORM path where
// JSONMap.Scan(nil) initialises the field to make(JSONMap). Malformed JSON is
// tolerated as an empty map rather than surfaced — the read must not fail on
// legacy data.
func jsonMapFromBytes(raw []byte) sharedDomain.JSONMap {
	m := make(sharedDomain.JSONMap)
	if len(raw) == 0 || string(raw) == "null" {
		return m
	}
	_ = json.Unmarshal(raw, &m)
	if m == nil {
		m = make(sharedDomain.JSONMap)
	}
	return m
}

// listSQLC mirrors listGORM over the pilot pool: VendorFilter's 3 optional
// predicates via sqlc.narg("NULL OR =") — see ListVendorsFiltered/
// CountVendorsFiltered in vendor.sql. tenant_id stays an explicit fixed param
// (mirrors the GORM path's `tenant_id = ?`). page/limit already normalized by
// List.
func (r *VendorRepository) listSQLC(ctx context.Context, tenantID sharedDomain.ID, filter domain.VendorFilter, page, limit int) ([]*domain.Vendor, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	offset := (page - 1) * limit

	var kind, status pgtype.Text
	if filter.Kind != nil {
		kind = pgText(string(*filter.Kind))
	}
	if filter.Status != nil {
		status = pgText(string(*filter.Status))
	}

	countParams := financialdb.CountVendorsFilteredParams{
		TenantID: idToPgUUID(tenantID),
		Kind:     kind,
		Status:   status,
		Search:   optionalPgText(filter.Search),
	}
	listParams := financialdb.ListVendorsFilteredParams{
		TenantID: countParams.TenantID, Kind: countParams.Kind, Status: countParams.Status,
		Search: countParams.Search,
		Lim:    int32(limit), Off: int32(offset),
	}

	var (
		vendors []*domain.Vendor
		total   int64
	)
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			count, err := q.CountVendorsFiltered(ctx, countParams)
			if err != nil {
				return err
			}
			total = count

			rows, err := q.ListVendorsFiltered(ctx, listParams)
			if err != nil {
				return err
			}
			vendors = make([]*domain.Vendor, 0, len(rows))
			for i := range rows {
				vendors = append(vendors, vendorRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list vendors: %w", err)
	}
	return vendors, total, nil
}

// decodeVendorBankDetails decodes the bank_details jsonb column (stored by GORM's
// serializer:json) back into the domain pointer. A NULL/empty/`null` column
// yields nil, matching the GORM path where the pointer stays nil when unset.
// Malformed JSON is tolerated as nil rather than surfaced.
func decodeVendorBankDetails(raw json.RawMessage) *domain.VendorBankDetails {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var bd domain.VendorBankDetails
	if err := json.Unmarshal(raw, &bd); err != nil {
		return nil
	}
	return &bd
}
