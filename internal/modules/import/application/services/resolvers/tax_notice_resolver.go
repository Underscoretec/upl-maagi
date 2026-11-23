package resolvers

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// TaxNoticeResolver resolves tax notice identifiers (notice number or UUID) to notice UUIDs
type TaxNoticeResolver struct {
	findByNumber func(ctx context.Context, tenantID domain.ID, number string) (*domain.ID, error)
}

func NewTaxNoticeResolver(
	findByNumber func(ctx context.Context, tenantID domain.ID, number string) (*domain.ID, error),
) *TaxNoticeResolver {
	return &TaxNoticeResolver{
		findByNumber: findByNumber,
	}
}

func (r *TaxNoticeResolver) EntityType() string {
	return "tax_notice"
}

func (r *TaxNoticeResolver) Resolve(ctx context.Context, identifier string, tenantID domain.ID) (domain.ID, error) {
	if identifier == "" {
		return domain.ID{}, fmt.Errorf("tax notice identifier cannot be empty")
	}

	// Try parsing as UUID first
	if id, err := domain.ParseID(identifier); err == nil {
		return id, nil
	}

	// Try finding by notice number
	if r.findByNumber != nil {
		if noticeID, err := r.findByNumber(ctx, tenantID, identifier); err == nil && noticeID != nil {
			return *noticeID, nil
		}
	}

	return domain.ID{}, fmt.Errorf("tax notice not found with identifier: %s (tried UUID and notice number)", identifier)
}
