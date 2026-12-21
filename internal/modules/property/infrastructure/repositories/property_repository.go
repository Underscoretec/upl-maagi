package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	propertyDomain "maagi/internal/modules/property/domain"
	propertysqlc "maagi/internal/modules/property/infrastructure/sqlc"
	propertydb "maagi/internal/modules/property/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/searchsql"
)

// PropertyRepository is the pgx implementation of the property repository over the
// RLS-fenced pilot pool. property.properties is FORCE row-level security; every
// method runs inside database.InTenantTx (enlist-or-open). The wide 66-column row
// is scanned by sqlc (propertydb.PropertyProperty → propertyToDomain in
// property_pgx_reader.go); dynamic search / status filters / aggregates are
// hand-rolled here. Writes reuse the primitives in property_pgx_writer.go
// (CreateOnTx/UpdateOnTx), plus the owner.property_owners sync that the GORM path
// performed. Property has NO soft-delete — Delete is a hard DELETE.
type PropertyRepository struct {
	pilotPool *pgxpool.Pool
}

// NewPropertyRepository creates a new pgx-backed property repository.
func NewPropertyRepository(pilotPool *pgxpool.Pool) *PropertyRepository {
	return &PropertyRepository{pilotPool: pilotPool}
}

// errPropertyCodeNotImplemented mirrors the old gorm.ErrNotImplemented sentinel:
// code generation is a service-layer concern, not a repository one.
var errPropertyCodeNotImplemented = errors.New("GenerateUniquePropertyCode must be handled by the service layer")

// errPropertyCodeExists mirrors the old gorm.ErrDuplicatedKey sentinel for a
// reservation collision.
var errPropertyCodeExists = errors.New("property code already exists")

// preloadOpts selects which associations to eager-load after the wide scan.
type preloadOpts struct {
	documents bool
	images    bool
	units     bool
}

var (
	plDocsImages      = preloadOpts{documents: true, images: true}
	plDocsImagesUnits = preloadOpts{documents: true, images: true, units: true}
	plImages          = preloadOpts{images: true}
	plDocs            = preloadOpts{documents: true}
)

func preloadAssoc(ctx context.Context, tx pgx.Tx, p *propertyDomain.Property, opts preloadOpts) error {
	// landmark and virtual_tour_url are read beside the wide row (the generated
	// model predates them).
	var landmark, tour *string
	if err := tx.QueryRow(ctx, `SELECT landmark, virtual_tour_url FROM property.properties WHERE id = $1`,
		p.ID.String()).Scan(&landmark, &tour); err != nil {
		return err
	}
	if landmark != nil {
		p.Landmark = *landmark
	}
	if tour != nil {
		p.VirtualTourURL = *tour
	}
	if opts.documents {
		docs, err := loadDocuments(ctx, tx, p.ID)
		if err != nil {
			return err
		}
		p.Documents = docs
	}
	if opts.images {
		imgs, err := loadImages(ctx, tx, p.ID)
		if err != nil {
			return err
		}
		p.Images = imgs
	}
	if opts.units {
		units, err := loadUnits(ctx, tx, p.ID)
		if err != nil {
			return err
		}
		p.Units = units
	}
	return nil
}

// bestEffort runs fn inside a savepoint and swallows any error, matching the GORM
// path's tolerance for a missing owner schema/table (e.g. isolated tests).
func bestEffort(ctx context.Context, tx pgx.Tx, fn func(pgx.Tx) error) {
	sp, err := tx.Begin(ctx)
	if err != nil {
		return
	}
	if err := fn(sp); err != nil {
		_ = sp.Rollback(ctx)
		return
	}
	_ = sp.Commit(ctx)
}

// ---- helpers to run sqlc reads + preload in one tenant tx ----

func (r *PropertyRepository) oneProperty(ctx context.Context, tenant string, opts preloadOpts, notFoundID string,
	list func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error)) (*propertyDomain.Property, error) {
	var out *propertyDomain.Property
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := list(ctx, propertysqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return domain.NewNotFoundError("Property", notFoundID)
		}
		p, e := propertyToDomain(rows[0])
		if e != nil {
			return e
		}
		if e := preloadAssoc(ctx, tx, p, opts); e != nil {
			return e
		}
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PropertyRepository) manyProperties(ctx context.Context, tenant string, opts preloadOpts,
	list func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error),
	count func(ctx context.Context, q *propertydb.Queries) (int64, error)) ([]*propertyDomain.Property, int64, error) {
	var (
		out   []*propertyDomain.Property
		total int64
	)
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		q := propertysqlc.NewQuerier(tx)
		n, e := count(ctx, q)
		if e != nil {
			return e
		}
		total = n
		rows, e := list(ctx, q)
		if e != nil {
			return e
		}
		out = make([]*propertyDomain.Property, 0, len(rows))
		for i := range rows {
			p, e := propertyToDomain(rows[i])
			if e != nil {
				return e
			}
			if e := preloadAssoc(ctx, tx, p, opts); e != nil {
				return e
			}
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// limitArg renders the LIMIT NULLIF($n,0) argument (0 → no limit, GORM parity).
func limitArg(limit int) int32 {
	if limit < 0 {
		return 0
	}
	return int32(limit)
}

// propertyWideColumns is the ordered column list matching propertydb.PropertyProperty
// (used for hand-rolled dynamic SELECTs scanned via pgx.RowToStructByPos).
const propertyWideColumns = `id, tenant_id, title, description, property_type, property_status, address, ` +
	`neighborhood, city, region, country, latitude, longitude, total_area, living_area, land_area, ` +
	`bedrooms, bathrooms, floors, parking_spaces, year_built, condition, furnishing, features, ` +
	`utilities_electricity, utilities_water, utilities_gas, utilities_internet, utilities_cable_tv, ` +
	`utilities_waste_collection, owner_id, manager_id, purchase_price, current_value, created_by, ` +
	`updated_by, created_at, updated_at, version, title_deed_number, title_deed_date, land_certificate, ` +
	`tax_id, zoning_type, building_permit, compliance_status, legal_restrictions, last_inspection_at, ` +
	`property_code, property_code_version, municipality, department, district, estate, lot_number, ` +
	`section, parcel, block, land_registry_ref, address_description, plus_code, what3words, ` +
	`location_data, import_metadata, is_multi_unit, total_units, ownership_model`

// nullPropertyStatus wraps a domain status as the sqlc enum param (its Value()
// sends the plain string, which binds against the ::text-cast predicate under
// both the prod enum and the AutoMigrate varchar test schema).
func nullPropertyStatus(s propertyDomain.PropertyStatus) propertydb.NullPropertyPropertyStatus {
	return propertydb.NullPropertyPropertyStatus{PropertyPropertyStatus: propertydb.PropertyPropertyStatus(s), Valid: true}
}

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

// searchAllowedSortColumns whitelists ORDER BY columns for SearchProperties
// (the criteria SortBy is caller-supplied — never interpolate it raw).
var searchAllowedSortColumns = map[string]string{
	"created_at":      "created_at",
	"updated_at":      "updated_at",
	"title":           "title",
	"city":            "city",
	"property_code":   "property_code",
	"bedrooms":        "bedrooms",
	"bathrooms":       "bathrooms",
	"total_area":      "total_area",
	"current_value":   "(current_value->>'amount')::bigint",
	"property_type":   "property_type",
	"property_status": "property_status",
}

func searchOrderBy(sortBy, sortOrder string) string {
	col, ok := searchAllowedSortColumns[strings.ToLower(strings.TrimSpace(sortBy))]
	if !ok {
		return "created_at DESC"
	}
	if strings.EqualFold(sortOrder, "asc") {
		return col + " ASC"
	}
	return col + " DESC"
}

// ---- writes ----

func (r *PropertyRepository) Create(ctx context.Context, property *propertyDomain.Property) error {
	if property.ID.IsEmpty() {
		property.ID = domain.NewID()
	}
	return database.InTenantTx(ctx, r.pilotPool, property.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := r.CreateOnTx(ctx, tx, property); err != nil {
				return err
			}
			if err := persistPropertyChildren(ctx, tx, property); err != nil {
				return err
			}
			if !property.OwnerID.IsZero() {
				r.insertPrimaryOwner(ctx, tx, property, property.CreatedBy)
			}
			return nil
		})
}

func (r *PropertyRepository) Update(ctx context.Context, property *propertyDomain.Property) error {
	return database.InTenantTx(ctx, r.pilotPool, property.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var currentOwnerPtr *string // NULL for a draft saved without an owner
			err := tx.QueryRow(ctx, "SELECT owner_id::text FROM property.properties WHERE id = $1", property.ID.String()).Scan(&currentOwnerPtr)
			currentOwner := ""
			if currentOwnerPtr != nil {
				currentOwner = *currentOwnerPtr
			}
			if errors.Is(err, pgx.ErrNoRows) {
				// GORM Save inserted when the row was absent.
				if e := r.CreateOnTx(ctx, tx, property); e != nil {
					return e
				}
				return persistPropertyChildren(ctx, tx, property)
			}
			if err != nil {
				return err
			}
			if err := r.UpdateOnTx(ctx, tx, property); err != nil {
				return err
			}
			if err := persistPropertyChildren(ctx, tx, property); err != nil {
				return err
			}
			// Owner changed → deactivate the old ownership record, add a new one if none active.
			if !property.OwnerID.IsZero() && property.OwnerID.String() != currentOwner {
				bestEffort(ctx, tx, func(sp pgx.Tx) error {
					if _, e := sp.Exec(ctx,
						"UPDATE owner.property_owners SET is_active = false, updated_at = $3 WHERE property_id = $1 AND tenant_id = $2 AND is_active = true",
						property.ID.String(), property.TenantID.String(), time.Now()); e != nil {
						return e
					}
					var existing int64
					if e := sp.QueryRow(ctx,
						"SELECT count(*) FROM owner.property_owners WHERE property_id = $1 AND tenant_id = $2 AND owner_id = $3 AND is_active = true",
						property.ID.String(), property.TenantID.String(), property.OwnerID.String()).Scan(&existing); e != nil {
						return e
					}
					if existing == 0 {
						return insertPropertyOwnerRow(ctx, sp, property, property.UpdatedBy)
					}
					return nil
				})
			}
			return nil
		})
}

// insertPrimaryOwner best-effort inserts the initial owner.property_owners record.
func (r *PropertyRepository) insertPrimaryOwner(ctx context.Context, tx pgx.Tx, p *propertyDomain.Property, createdBy domain.ID) {
	bestEffort(ctx, tx, func(sp pgx.Tx) error {
		return insertPropertyOwnerRow(ctx, sp, p, createdBy)
	})
}

func insertPropertyOwnerRow(ctx context.Context, tx pgx.Tx, p *propertyDomain.Property, createdBy domain.ID) error {
	now := time.Now()
	_, err := tx.Exec(ctx, `
		INSERT INTO owner.property_owners
			(id, tenant_id, owner_id, property_id, ownership_percentage, ownership_type,
			 is_primary, is_active, start_date, created_at, updated_at, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		domain.NewID().String(), p.TenantID.String(), p.OwnerID.String(), p.ID.String(),
		100.00, "full", true, true, now, now, now, createdBy.String())
	return err
}

// Save upserts the full property aggregate (GORM Save semantics), without the
// owner.property_owners side-effect.
func (r *PropertyRepository) Save(ctx context.Context, property *propertyDomain.Property) error {
	if property.ID.IsEmpty() {
		property.ID = domain.NewID()
	}
	return database.InTenantTx(ctx, r.pilotPool, property.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var exists bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM property.properties WHERE id = $1)", property.ID.String()).Scan(&exists); err != nil {
				return err
			}
			if exists {
				if e := r.UpdateOnTx(ctx, tx, property); e != nil {
					return e
				}
			} else if e := r.CreateOnTx(ctx, tx, property); e != nil {
				return e
			}
			return persistPropertyChildren(ctx, tx, property)
		})
}

func (r *PropertyRepository) Delete(ctx context.Context, id domain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "DELETE FROM property.properties WHERE id = $1", id.String())
			return err
		})
}

// ---- single-row reads (sqlc scan) ----

func (r *PropertyRepository) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	return r.oneProperty(ctx, database.TenantFromContext(ctx), plDocsImages, id.String(),
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.GetPropertyByID(ctx, ppToUUID(id))
		})
}

func (r *PropertyRepository) FindByIDWithUnits(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	return r.oneProperty(ctx, database.TenantFromContext(ctx), plDocsImagesUnits, id.String(),
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.GetPropertyByID(ctx, ppToUUID(id))
		})
}

func (r *PropertyRepository) FindByIDWithDetails(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	return r.oneProperty(ctx, database.TenantFromContext(ctx), plDocsImages, id.String(),
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.GetPropertyByID(ctx, ppToUUID(id))
		})
}

func (r *PropertyRepository) FindByIDWithImages(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	return r.oneProperty(ctx, database.TenantFromContext(ctx), plImages, id.String(),
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.GetPropertyByID(ctx, ppToUUID(id))
		})
}

func (r *PropertyRepository) FindByIDWithDocuments(ctx context.Context, id domain.ID) (*propertyDomain.Property, error) {
	return r.oneProperty(ctx, database.TenantFromContext(ctx), plDocs, id.String(),
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.GetPropertyByID(ctx, ppToUUID(id))
		})
}

func (r *PropertyRepository) FindByPropertyCode(ctx context.Context, propertyCode string) (*propertyDomain.Property, error) {
	cleanCode := strings.TrimSpace(propertyCode)
	return r.oneProperty(ctx, database.TenantFromContext(ctx), plDocsImages, cleanCode,
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.GetPropertyByCode(ctx, cleanCode)
		})
}

// ---- list reads (sqlc scan + count) ----

func (r *PropertyRepository) FindByOwner(ctx context.Context, ownerID domain.ID, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return r.manyProperties(ctx, tenantID.String(), plDocsImages,
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.FindPropertiesByOwner(ctx, propertydb.FindPropertiesByOwnerParams{
				OwnerID: ppToUUID(ownerID), TenantID: ppToUUID(tenantID), Column3: limitArg(limit), Offset: int32(offset),
			})
		},
		func(ctx context.Context, q *propertydb.Queries) (int64, error) {
			return q.CountPropertiesByOwner(ctx, propertydb.CountPropertiesByOwnerParams{OwnerID: ppToUUID(ownerID), TenantID: ppToUUID(tenantID)})
		})
}

func (r *PropertyRepository) FindByOwnerWithOptions(ctx context.Context, ownerID domain.ID, tenantID domain.ID, limit, offset int, includeUnits bool) ([]*propertyDomain.Property, int64, error) {
	opts := plDocsImages
	if includeUnits {
		opts = plDocsImagesUnits
	}
	return r.manyProperties(ctx, tenantID.String(), opts,
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.FindPropertiesByOwner(ctx, propertydb.FindPropertiesByOwnerParams{
				OwnerID: ppToUUID(ownerID), TenantID: ppToUUID(tenantID), Column3: limitArg(limit), Offset: int32(offset),
			})
		},
		func(ctx context.Context, q *propertydb.Queries) (int64, error) {
			return q.CountPropertiesByOwner(ctx, propertydb.CountPropertiesByOwnerParams{OwnerID: ppToUUID(ownerID), TenantID: ppToUUID(tenantID)})
		})
}

func (r *PropertyRepository) FindByTenant(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return r.manyProperties(ctx, tenantID.String(), plDocsImages,
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.FindPropertiesByTenant(ctx, propertydb.FindPropertiesByTenantParams{
				TenantID: ppToUUID(tenantID), Column2: limitArg(limit), Offset: int32(offset),
			})
		},
		func(ctx context.Context, q *propertydb.Queries) (int64, error) {
			return q.CountPropertiesByTenant(ctx, ppToUUID(tenantID))
		})
}

func (r *PropertyRepository) FindByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	st := nullPropertyStatus(status)
	return r.manyProperties(ctx, tenantID.String(), plDocsImages,
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.FindPropertiesByStatus(ctx, propertydb.FindPropertiesByStatusParams{
				PropertyStatus: st, TenantID: ppToUUID(tenantID), Column3: limitArg(limit), Offset: int32(offset),
			})
		},
		func(ctx context.Context, q *propertydb.Queries) (int64, error) {
			return q.CountPropertiesByStatus(ctx, propertydb.CountPropertiesByStatusParams{PropertyStatus: st, TenantID: ppToUUID(tenantID)})
		})
}

func (r *PropertyRepository) FindByType(ctx context.Context, propertyType propertyDomain.PropertyType, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	pt := propertydb.PropertyPropertyType(propertyType)
	return r.manyProperties(ctx, tenantID.String(), plDocsImages,
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.FindPropertiesByType(ctx, propertydb.FindPropertiesByTypeParams{
				PropertyType: pt, TenantID: ppToUUID(tenantID), Column3: limitArg(limit), Offset: int32(offset),
			})
		},
		func(ctx context.Context, q *propertydb.Queries) (int64, error) {
			return q.CountPropertiesByType(ctx, propertydb.CountPropertiesByTypeParams{PropertyType: pt, TenantID: ppToUUID(tenantID)})
		})
}

func (r *PropertyRepository) FindByTenantPrefix(ctx context.Context, tenantPrefix string, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	prefix := pgText(tenantPrefix + "%")
	return r.manyProperties(ctx, tenantID.String(), plDocsImages,
		func(ctx context.Context, q *propertydb.Queries) ([]propertydb.PropertyProperty, error) {
			return q.FindPropertiesByTenantPrefix(ctx, propertydb.FindPropertiesByTenantPrefixParams{
				TenantID: ppToUUID(tenantID), PropertyCode: prefix, Column3: limitArg(limit), Offset: int32(offset),
			})
		},
		func(ctx context.Context, q *propertydb.Queries) (int64, error) {
			return q.CountPropertiesByTenantPrefix(ctx, propertydb.CountPropertiesByTenantPrefixParams{TenantID: ppToUUID(tenantID), PropertyCode: prefix})
		})
}

// ---- counts ----

func (r *PropertyRepository) CountByOwner(ctx context.Context, ownerID domain.ID, tenantID domain.ID) (int64, error) {
	var n int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		v, e := propertysqlc.NewQuerier(tx).CountPropertiesByOwner(ctx, propertydb.CountPropertiesByOwnerParams{OwnerID: ppToUUID(ownerID), TenantID: ppToUUID(tenantID)})
		n = v
		return e
	})
	return n, err
}

func (r *PropertyRepository) CountByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID domain.ID) (int64, error) {
	st := nullPropertyStatus(status)
	var n int64
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		v, e := propertysqlc.NewQuerier(tx).CountPropertiesByStatus(ctx, propertydb.CountPropertiesByStatusParams{PropertyStatus: st, TenantID: ppToUUID(tenantID)})
		n = v
		return e
	})
	return n, err
}

// FindIDsByManager returns the IDs of properties managed by managerID — the
// portfolio scoping anchor for Home/My Work (Phase 3, docs/proposals/agency/
// home-and-leasing/home-and-leasing-consolidation-proposal.md §2).
func (r *PropertyRepository) FindIDsByManager(ctx context.Context, tenantID, managerID domain.ID) ([]domain.ID, error) {
	var out []domain.ID
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := propertysqlc.NewQuerier(tx).FindPropertyIDsByManager(ctx, propertydb.FindPropertyIDsByManagerParams{
			ManagerID: ppToUUID(managerID), TenantID: ppToUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out = make([]domain.ID, 0, len(rows))
		for _, row := range rows {
			out = append(out, ppID(row))
		}
		return nil
	})
	return out, err
}

func (r *PropertyRepository) PropertyCodeExists(ctx context.Context, propertyCode string) (bool, error) {
	cleanCode := strings.TrimSpace(propertyCode)
	var n int64
	err := database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		v, e := propertysqlc.NewQuerier(tx).CountPropertyCode(ctx, cleanCode)
		n = v
		return e
	})
	return n > 0, err
}

// ---- dynamic / hand-rolled reads ----

func (r *PropertyRepository) FindByTenantWithStatusFilter(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, hasActiveEngagementType *string, hasAvailableUnit *bool) ([]*propertyDomain.Property, int64, error) {
	return r.findByTenantStatusFilter(ctx, tenantID, limit, offset, statusFilter, false, hasActiveEngagementType, hasAvailableUnit)
}

func (r *PropertyRepository) FindByTenantWithStatusFilterAndOptions(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, includeUnits bool, hasActiveEngagementType *string, hasAvailableUnit *bool) ([]*propertyDomain.Property, int64, error) {
	return r.findByTenantStatusFilter(ctx, tenantID, limit, offset, statusFilter, includeUnits, hasActiveEngagementType, hasAvailableUnit)
}

func (r *PropertyRepository) findByTenantStatusFilter(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, includeUnits bool, hasActiveEngagementType *string, hasAvailableUnit *bool) ([]*propertyDomain.Property, int64, error) {
	where := []string{"tenant_id = $1"}
	args := []interface{}{tenantID.String()}
	n := 1
	next := func(v interface{}) string {
		n++
		args = append(args, v)
		return fmt.Sprintf("$%d", n)
	}

	if statusFilter != nil {
		where = append(where, "property_status::text = "+next(string(*statusFilter)))
	} else {
		where = append(where, "property_status::text <> ALL("+next(excludedPropertyStatusStrings())+"::text[])")
	}
	if hasActiveEngagementType != nil && *hasActiveEngagementType != "" {
		ph := next(*hasActiveEngagementType)
		where = append(where, "EXISTS (SELECT 1 FROM engagement.engagements e WHERE e.property_id = p.id AND e.tenant_id = p.tenant_id AND e.engagement_type = "+ph+" AND e.status = 'active')")
	}
	if hasAvailableUnit != nil && *hasAvailableUnit {
		ph := next(string(propertyDomain.UnitStatusAvailable))
		where = append(where, "EXISTS (SELECT 1 FROM property.units u WHERE u.property_id = p.id AND u.tenant_id = p.tenant_id AND u.status::text = "+ph+")")
	}

	opts := plDocsImages
	if includeUnits {
		opts = plDocsImagesUnits
	}
	return r.searchWithWhere(ctx, tenantID.String(), opts, where, args, "created_at DESC", limit, offset)
}

func (r *PropertyRepository) SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) ([]*propertyDomain.Property, int64, error) {
	where := []string{"tenant_id = $1"}
	args := []interface{}{criteria.TenantID.String()}
	n := 1
	next := func(v interface{}) string {
		n++
		args = append(args, v)
		return fmt.Sprintf("$%d", n)
	}

	if criteria.PropertyType != nil {
		where = append(where, "property_type::text = "+next(string(*criteria.PropertyType)))
	}
	if criteria.Status != nil {
		where = append(where, "property_status::text = "+next(string(*criteria.Status)))
	} else {
		// Same default as the plain list: deleted, sold and terminated
		// properties only show when asked for by status.
		where = append(where, "property_status::text <> ALL("+next(excludedPropertyStatusStrings())+"::text[])")
	}
	if criteria.HasActiveEngagementType != nil && *criteria.HasActiveEngagementType != "" {
		ph := next(*criteria.HasActiveEngagementType)
		where = append(where, "EXISTS (SELECT 1 FROM engagement.engagements e WHERE e.property_id = p.id AND e.tenant_id = p.tenant_id AND e.engagement_type = "+ph+" AND e.status = 'active')")
	}
	if criteria.HasAvailableUnit != nil && *criteria.HasAvailableUnit {
		ph := next(string(propertyDomain.UnitStatusAvailable))
		where = append(where, "EXISTS (SELECT 1 FROM property.units u WHERE u.property_id = p.id AND u.tenant_id = p.tenant_id AND u.status::text = "+ph+")")
	}
	if criteria.MinPrice != nil {
		where = append(where, "(current_value->>'amount')::bigint >= "+next(criteria.MinPrice.Amount))
	}
	if criteria.MaxPrice != nil {
		where = append(where, "(current_value->>'amount')::bigint <= "+next(criteria.MaxPrice.Amount))
	}
	if criteria.MinBedrooms != nil {
		where = append(where, "bedrooms >= "+next(*criteria.MinBedrooms))
	}
	if criteria.MaxBedrooms != nil {
		where = append(where, "bedrooms <= "+next(*criteria.MaxBedrooms))
	}
	if criteria.MinBathrooms != nil {
		where = append(where, "bathrooms >= "+next(*criteria.MinBathrooms))
	}
	if criteria.MaxBathrooms != nil {
		where = append(where, "bathrooms <= "+next(*criteria.MaxBathrooms))
	}
	if criteria.MinArea != nil {
		where = append(where, "total_area >= "+next(*criteria.MinArea))
	}
	if criteria.MaxArea != nil {
		where = append(where, "total_area <= "+next(*criteria.MaxArea))
	}
	if criteria.City != nil {
		where = append(where, searchsql.Contains("city", next(*criteria.City)))
	}
	if criteria.Neighborhood != nil {
		where = append(where, searchsql.Contains("neighborhood", next(*criteria.Neighborhood)))
	}
	if criteria.OwnerID != nil {
		where = append(where, "owner_id = "+next(criteria.OwnerID.String()))
	}
	if criteria.Keywords != nil && *criteria.Keywords != "" {
		ph := next(*criteria.Keywords)
		where = append(where, "("+searchsql.AnyContains([]string{"title", "description", "property_code", "city", "neighborhood"}, ph)+
			" OR EXISTS (SELECT 1 FROM owner.owners o WHERE o.id = p.owner_id AND "+
			searchsql.AnyContains([]string{"o.first_name", "o.last_name", "CONCAT(o.first_name,' ',o.last_name)", "o.company_name"}, ph)+"))")
	}

	orderBy := searchOrderBy(criteria.SortBy, criteria.SortOrder)
	opts := plDocsImages
	if criteria.IncludeUnits {
		opts = plDocsImagesUnits
	}
	return r.searchWithWhere(ctx, criteria.TenantID.String(), opts, where, args, orderBy, criteria.Limit, criteria.Offset)
}

// searchWithWhere runs a dynamic WHERE against property.properties (aliased p),
// scanning the wide row via the reader mapper and preloading associations. The
// count and list run in one tenant tx. ORDER BY is a caller-whitelisted clause.
func (r *PropertyRepository) searchWithWhere(ctx context.Context, tenant string, opts preloadOpts, where []string, args []interface{}, orderBy string, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	whereSQL := strings.Join(where, " AND ")
	var (
		out   []*propertyDomain.Property
		total int64
	)
	err := database.InTenantTx(ctx, r.pilotPool, tenant, database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		if e := tx.QueryRow(ctx, "SELECT count(*) FROM property.properties p WHERE "+whereSQL, args...).Scan(&total); e != nil {
			return e
		}
		listArgs := append([]interface{}{}, args...)
		listSQL := "SELECT " + propertyWideColumns + " FROM property.properties p WHERE " + whereSQL + " ORDER BY " + orderBy
		if limit > 0 {
			listArgs = append(listArgs, limit)
			listSQL += fmt.Sprintf(" LIMIT $%d", len(listArgs))
		}
		if offset > 0 {
			listArgs = append(listArgs, offset)
			listSQL += fmt.Sprintf(" OFFSET $%d", len(listArgs))
		}
		rows, e := tx.Query(ctx, listSQL, listArgs...)
		if e != nil {
			return e
		}
		models, e := pgx.CollectRows(rows, pgx.RowToStructByPos[propertydb.PropertyProperty])
		if e != nil {
			return e
		}
		out = make([]*propertyDomain.Property, 0, len(models))
		for i := range models {
			p, e := propertyToDomain(models[i])
			if e != nil {
				return e
			}
			out = append(out, p)
		}
		for _, p := range out {
			if e := preloadAssoc(ctx, tx, p, opts); e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (r *PropertyRepository) FindNearby(ctx context.Context, latitude, longitude float64, radiusKm int, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	// Try PostGIS; fall back to a bounding box if the extension/query is unavailable.
	where := []string{
		"tenant_id = $1",
		"latitude IS NOT NULL",
		"longitude IS NOT NULL",
		"ST_DWithin(ST_MakePoint(longitude, latitude)::geography, ST_MakePoint($2, $3)::geography, $4)",
	}
	args := []interface{}{tenantID.String(), longitude, latitude, radiusKm * 1000}
	props, total, err := r.searchWithWhere(ctx, tenantID.String(), plDocsImages, where, args, "created_at DESC", limit, offset)
	if err != nil {
		return r.findNearbyFallback(ctx, latitude, longitude, radiusKm, tenantID, limit, offset)
	}
	return props, total, nil
}

func (r *PropertyRepository) findNearbyFallback(ctx context.Context, latitude, longitude float64, radiusKm int, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	latRange := float64(radiusKm) / 111.0
	lonRange := latRange
	where := []string{
		"tenant_id = $1",
		"latitude BETWEEN $2 AND $3",
		"longitude BETWEEN $4 AND $5",
	}
	args := []interface{}{tenantID.String(), latitude - latRange, latitude + latRange, longitude - lonRange, longitude + lonRange}
	return r.searchWithWhere(ctx, tenantID.String(), plDocsImages, where, args, "created_at DESC", limit, offset)
}

// ---- aggregates ----

func (r *PropertyRepository) GetPropertyValueStats(ctx context.Context, tenantID domain.ID) (propertyDomain.PropertyValueStats, error) {
	var stats propertyDomain.PropertyValueStats
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		var (
			count                 int64
			avg, minV, maxV, sumV float64
		)
		if e := tx.QueryRow(ctx, `
			SELECT COUNT(*)::bigint,
				COALESCE(AVG((current_value->>'amount')::bigint),0)::float8,
				COALESCE(MIN((current_value->>'amount')::bigint),0)::float8,
				COALESCE(MAX((current_value->>'amount')::bigint),0)::float8,
				COALESCE(SUM((current_value->>'amount')::bigint),0)::float8
			FROM property.properties
			WHERE tenant_id = $1 AND (current_value->>'amount')::bigint > 0`, tenantID.String()).
			Scan(&count, &avg, &minV, &maxV, &sumV); e != nil {
			return e
		}
		stats.TotalProperties = count
		stats.AverageValue = domain.Money{Amount: int64(avg), Currency: "USD"}
		stats.MinValue = domain.Money{Amount: int64(minV), Currency: "USD"}
		stats.MaxValue = domain.Money{Amount: int64(maxV), Currency: "USD"}
		stats.TotalValue = domain.Money{Amount: int64(sumV), Currency: "USD"}

		stats.ByType = make(map[propertyDomain.PropertyType]propertyDomain.PropertyTypeStats)
		rows, e := tx.Query(ctx, `
			SELECT property_type::text, COUNT(*)::bigint,
				COALESCE(AVG((current_value->>'amount')::bigint),0)::float8,
				COALESCE(SUM((current_value->>'amount')::bigint),0)::float8
			FROM property.properties
			WHERE tenant_id = $1 AND (current_value->>'amount')::bigint > 0
			GROUP BY property_type`, tenantID.String())
		if e != nil {
			return e
		}
		for rows.Next() {
			var (
				pt       string
				c        int64
				avgT, sT float64
			)
			if e := rows.Scan(&pt, &c, &avgT, &sT); e != nil {
				rows.Close()
				return e
			}
			stats.ByType[propertyDomain.PropertyType(pt)] = propertyDomain.PropertyTypeStats{
				Count:        c,
				AverageValue: domain.Money{Amount: int64(avgT), Currency: "USD"},
				TotalValue:   domain.Money{Amount: int64(sT), Currency: "USD"},
			}
		}
		if e := rows.Err(); e != nil {
			rows.Close()
			return e
		}
		rows.Close()

		stats.ByStatus = make(map[propertyDomain.PropertyStatus]int64)
		srows, e := tx.Query(ctx, `
			SELECT property_status::text, COUNT(*)::bigint
			FROM property.properties WHERE tenant_id = $1
			GROUP BY property_status`, tenantID.String())
		if e != nil {
			return e
		}
		defer srows.Close()
		for srows.Next() {
			var (
				ss string
				c  int64
			)
			if e := srows.Scan(&ss, &c); e != nil {
				return e
			}
			stats.ByStatus[propertyDomain.PropertyStatus(ss)] = c
		}
		return srows.Err()
	})
	return stats, err
}

func (r *PropertyRepository) GetPropertyCodeStats(ctx context.Context, tenantID domain.ID) (propertyDomain.PropertyCodeStats, error) {
	var stats propertyDomain.PropertyCodeStats
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		codeFilter := "tenant_id = $1 AND property_code IS NOT NULL AND property_code != ''"

		if e := tx.QueryRow(ctx, "SELECT COUNT(*)::bigint FROM property.properties WHERE "+codeFilter, tenantID.String()).Scan(&stats.TotalCodes); e != nil {
			return e
		}

		stats.CodesByVersion = make(map[int]int64)
		vrows, e := tx.Query(ctx, `
			SELECT CASE
					WHEN LENGTH(property_code) = 8 THEN 1
					WHEN LENGTH(property_code) = 13 THEN 2
					ELSE 0
				END AS version,
				COUNT(*)::bigint
			FROM property.properties
			WHERE `+codeFilter+`
			GROUP BY 1`, tenantID.String())
		if e != nil {
			return e
		}
		for vrows.Next() {
			var (
				version int
				c       int64
			)
			if e := vrows.Scan(&version, &c); e != nil {
				vrows.Close()
				return e
			}
			stats.CodesByVersion[version] = c
		}
		if e := vrows.Err(); e != nil {
			vrows.Close()
			return e
		}
		vrows.Close()

		// Unique tenant prefixes (best-effort — matches GORM's err-ignoring behavior).
		var uniquePrefixes int64
		if e := tx.QueryRow(ctx, `
			SELECT COUNT(DISTINCT
				CASE
					WHEN property_code LIKE '%-%--%' THEN SUBSTRING(property_code FROM 1 FOR 5)
					WHEN property_code LIKE '%-%' THEN SUBSTRING(property_code FROM 1 FOR 3)
					ELSE property_code
				END)::bigint
			FROM property.properties WHERE `+codeFilter, tenantID.String()).Scan(&uniquePrefixes); e == nil {
			stats.UniqueTenantPrefix = uniquePrefixes
		}

		var avgLength float64
		if e := tx.QueryRow(ctx, "SELECT COALESCE(AVG(LENGTH(property_code)),0)::float8 FROM property.properties WHERE "+codeFilter, tenantID.String()).Scan(&avgLength); e == nil {
			stats.AverageCodeLength = avgLength
		}

		var firstCode, lastCode pgtype.Text
		if e := tx.QueryRow(ctx, "SELECT property_code FROM property.properties WHERE "+codeFilter+" ORDER BY created_at ASC LIMIT 1", tenantID.String()).Scan(&firstCode); e == nil && firstCode.Valid {
			v := firstCode.String
			stats.FirstCodeGenerated = &v
		}
		if e := tx.QueryRow(ctx, "SELECT property_code FROM property.properties WHERE "+codeFilter+" ORDER BY created_at DESC LIMIT 1", tenantID.String()).Scan(&lastCode); e == nil && lastCode.Valid {
			v := lastCode.String
			stats.LastCodeGenerated = &v
		}
		return nil
	})
	return stats, err
}

// ---- property code operations ----

func (r *PropertyRepository) GenerateUniquePropertyCode(ctx context.Context, tenantID, propertyID domain.ID) (string, error) {
	return "", errPropertyCodeNotImplemented
}

func (r *PropertyRepository) ReservePropertyCode(ctx context.Context, propertyCode string, propertyID domain.ID) error {
	exists, err := r.PropertyCodeExists(ctx, propertyCode)
	if err != nil {
		return err
	}
	if exists {
		return errPropertyCodeExists
	}
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			_, e := tx.Exec(ctx, "UPDATE property.properties SET property_code = $2 WHERE id = $1", propertyID.String(), propertyCode)
			return e
		})
}

var _ propertyDomain.PropertyRepository = (*PropertyRepository)(nil)
