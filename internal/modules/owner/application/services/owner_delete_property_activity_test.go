package services

import (
	"context"
	"errors"
	"testing"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// stubOwnerRepoForDelete satisfies ownerDomain.OwnerRepository by embedding the
// interface (all methods nil), overriding only the two DeleteOwner exercises on
// the reader path: GetByID and Delete.
type stubOwnerRepoForDelete struct {
	ownerDomain.OwnerRepository
	owner   *ownerDomain.Owner
	deleted bool
}

func (s *stubOwnerRepoForDelete) GetByID(_ context.Context, _, _ domain.ID) (*ownerDomain.Owner, error) {
	return s.owner, nil
}

func (s *stubOwnerRepoForDelete) Delete(_ context.Context, _, _ domain.ID) error {
	s.deleted = true
	return nil
}

type fakePropertyActivityReader struct {
	count int
	err   error
}

func (f fakePropertyActivityReader) CountActivePropertiesForOwner(_ context.Context, _, _ domain.ID) (int, error) {
	return f.count, f.err
}

// TestDeleteOwner_UsesPropertyActivityReader proves the fix for the
// "owner can never be deleted once it owned a since-deleted property" bug: the
// delete gate must consult the property-module liveness reader (which excludes
// soft-deleted/inactive properties) rather than counting owner-local ownership
// rows.
func TestDeleteOwner_UsesPropertyActivityReader(t *testing.T) {
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	owner := &ownerDomain.Owner{ID: ownerID, TenantID: tenantID}

	t.Run("no active properties -> deletes", func(t *testing.T) {
		repo := &stubOwnerRepoForDelete{owner: owner}
		svc := NewOwnerService(repo, nil)
		svc.SetPropertyActivityReader(fakePropertyActivityReader{count: 0})

		if err := svc.DeleteOwner(context.Background(), tenantID, ownerID); err != nil {
			t.Fatalf("expected delete to succeed, got %v", err)
		}
		if !repo.deleted {
			t.Fatalf("expected owner repo Delete to be called")
		}
	})

	t.Run("has active properties -> ErrOwnerHasActiveProperties", func(t *testing.T) {
		repo := &stubOwnerRepoForDelete{owner: owner}
		svc := NewOwnerService(repo, nil)
		svc.SetPropertyActivityReader(fakePropertyActivityReader{count: 2})

		err := svc.DeleteOwner(context.Background(), tenantID, ownerID)
		if !errors.Is(err, ErrOwnerHasActiveProperties) {
			t.Fatalf("expected ErrOwnerHasActiveProperties, got %v", err)
		}
		if repo.deleted {
			t.Fatalf("owner must not be deleted while it has active properties")
		}
	})
}
