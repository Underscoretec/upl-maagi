package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
)

// mockRegulatoryProfileRepoForOnboarding is a minimal stub for the
// domain.RegulatoryProfileRepository interface, focused on the
// GetByCountry path that UpdateAgencyBasics consumes.
type mockRegulatoryProfileRepoForOnboarding struct {
	mock.Mock
}

func (m *mockRegulatoryProfileRepoForOnboarding) GetByID(ctx context.Context, id string) (*domain.RegulatoryProfile, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RegulatoryProfile), args.Error(1)
}

func (m *mockRegulatoryProfileRepoForOnboarding) GetByCountry(ctx context.Context, country string) (*domain.RegulatoryProfile, error) {
	args := m.Called(ctx, country)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RegulatoryProfile), args.Error(1)
}

func (m *mockRegulatoryProfileRepoForOnboarding) GetMostSpecificByCountry(ctx context.Context, country string) (*domain.RegulatoryProfile, error) {
	args := m.Called(ctx, country)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RegulatoryProfile), args.Error(1)
}

func (m *mockRegulatoryProfileRepoForOnboarding) List(ctx context.Context) ([]domain.RegulatoryProfile, error) {
	return nil, nil
}

func (m *mockRegulatoryProfileRepoForOnboarding) Create(ctx context.Context, p *domain.RegulatoryProfile) error {
	return nil
}

func (m *mockRegulatoryProfileRepoForOnboarding) Update(ctx context.Context, p *domain.RegulatoryProfile) error {
	return nil
}

// TestUpdateAgencyBasics_SetsRegulatoryProfile_KnownCountry verifies that
// when the agency's country matches an active regulatory profile, the
// tenant's Settings.RegulatoryProfile is auto-populated with the
// profile's region. This is the happy path that closes bug #473 for new
// tenants going through onboarding.
func TestUpdateAgencyBasics_SetsRegulatoryProfile_KnownCountry(t *testing.T) {
	tenant := &tenantDomain.Tenant{}
	tenant.CompanyInfo.Address.Country = "CI"
	require.Empty(t, tenant.Settings.RegulatoryProfile)

	repo := new(mockRegulatoryProfileRepoForOnboarding)
	repo.On("GetByCountry", mock.Anything, "CI").Return(
		&domain.RegulatoryProfile{ID: "west_africa_default", Region: "west_africa"}, nil)

	applyRegulatoryProfileFromCountry(t.Context(), tenant, repo)

	assert.Equal(t, "west_africa", tenant.Settings.RegulatoryProfile,
		"known country must auto-populate Settings.RegulatoryProfile")
	repo.AssertExpectations(t)
}

// TestUpdateAgencyBasics_LeavesProfileEmpty_UnknownCountry verifies that
// when the country is set but no regulatory profile matches, the tenant's
// Settings.RegulatoryProfile is left empty (admin can correct later).
// The catalog's safe-default behaviour then returns universal-only methods.
func TestUpdateAgencyBasics_LeavesProfileEmpty_UnknownCountry(t *testing.T) {
	tenant := &tenantDomain.Tenant{}
	tenant.CompanyInfo.Address.Country = "XX"
	require.Empty(t, tenant.Settings.RegulatoryProfile)

	repo := new(mockRegulatoryProfileRepoForOnboarding)
	repo.On("GetByCountry", mock.Anything, "XX").Return(
		nil, errors.New("wrap: "+domain.ErrNotFound.Error()))

	applyRegulatoryProfileFromCountry(t.Context(), tenant, repo)

	assert.Empty(t, tenant.Settings.RegulatoryProfile,
		"unknown country must leave Settings.RegulatoryProfile empty for admin correction")
}

// TestUpdateAgencyBasics_LeavesProfileEmpty_NoCountry verifies that when
// the country is empty (e.g. partial onboarding), no lookup is attempted
// and the profile stays empty.
func TestUpdateAgencyBasics_LeavesProfileEmpty_NoCountry(t *testing.T) {
	tenant := &tenantDomain.Tenant{}
	tenant.CompanyInfo.Address.Country = ""

	repo := new(mockRegulatoryProfileRepoForOnboarding)
	// No expectation set — repo MUST NOT be called when country is empty.

	applyRegulatoryProfileFromCountry(t.Context(), tenant, repo)

	assert.Empty(t, tenant.Settings.RegulatoryProfile)
	repo.AssertNotCalled(t, "GetByCountry", mock.Anything, mock.Anything)
}

// TestUpdateAgencyBasics_NoRepo_GracefulNoop verifies that when no
// regulatory profile repo is wired (legacy callers), the assignment is
// skipped silently rather than panicking.
func TestUpdateAgencyBasics_NoRepo_GracefulNoop(t *testing.T) {
	tenant := &tenantDomain.Tenant{}
	tenant.CompanyInfo.Address.Country = "CI"

	applyRegulatoryProfileFromCountry(t.Context(), tenant, nil)

	assert.Empty(t, tenant.Settings.RegulatoryProfile,
		"nil repo must be a no-op")
}

// Config schema & versioning Phase 2 — interface stubs (unused by this test).
func (*mockRegulatoryProfileRepoForOnboarding) ListVersions(_ context.Context, _ string) ([]domain.RegulatoryProfileVersion, error) {
	return nil, nil
}
func (*mockRegulatoryProfileRepoForOnboarding) Rollback(_ context.Context, _ string, _ int, _ *domain.ID, _ string) (*domain.RegulatoryProfile, error) {
	return nil, nil
}
