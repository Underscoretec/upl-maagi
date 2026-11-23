package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"

	propertyDomain "maagi/internal/modules/property/domain"
	propertysqlc "maagi/internal/modules/property/infrastructure/sqlc"
	"maagi/internal/shared/domain"
)

// attachProperty loads the full Property aggregate for a listing's PropertyID
// within the same tx, replicating GORM's Preload("Property") (+ optional
// Property.Images / Property.Documents). Reuses the property core pass's exported
// sqlc scan (propertyToDomain) + association loaders. A missing property yields a
// zero Property (GORM leaves the belongs-to zero-valued when the row is absent).
func attachProperty(ctx context.Context, tx pgx.Tx, propertyID domain.ID, withImages, withDocuments bool) (propertyDomain.Property, error) {
	var out propertyDomain.Property
	rows, err := propertysqlc.NewQuerier(tx).GetPropertyByID(ctx, ppToUUID(propertyID))
	if err != nil {
		return out, err
	}
	if len(rows) == 0 {
		return out, nil
	}
	p, err := propertyToDomain(rows[0])
	if err != nil {
		return out, err
	}
	if withImages {
		imgs, e := loadImages(ctx, tx, propertyID)
		if e != nil {
			return out, e
		}
		p.Images = imgs
	}
	if withDocuments {
		docs, e := loadDocuments(ctx, tx, propertyID)
		if e != nil {
			return out, e
		}
		p.Documents = docs
	}
	return *p, nil
}

// moneyVal decodes a jsonb Money column into a value (zero Money on NULL/empty).
func moneyVal(b []byte) domain.Money {
	if m := moneyPtrFromBytes(b); m != nil {
		return *m
	}
	return domain.Money{}
}
