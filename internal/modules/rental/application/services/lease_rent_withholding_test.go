package services

import (
	"context"
	"errors"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// fakeRentWithholdingPolicy allows the renter and lease types it lists (any lease type when none).
type fakeRentWithholdingPolicy struct {
	renterTypes, leaseTypes []string
}

func (f fakeRentWithholdingPolicy) RentWithholdingAllowed(_ context.Context, _ domain.ID, renterType, leaseType string, _ time.Time) (bool, error) {
	in := func(list []string, v string) bool {
		for _, x := range list {
			if x == v {
				return true
			}
		}
		return false
	}
	return in(f.renterTypes, renterType) && (len(f.leaseTypes) == 0 || in(f.leaseTypes, leaseType)), nil
}

func (f fakeRentWithholdingPolicy) RentWithholdingRule(context.Context, domain.ID, time.Time) (*RentWithholdingRuleView, error) {
	return &RentWithholdingRuleView{RenterTypes: f.renterTypes, LeaseTypes: f.leaseTypes}, nil
}

func (suite *LeaseServiceTestSuite) leaseWithRenter(renterType rentalDomain.RenterType) *rentalDomain.Lease {
	lease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	renter, _ := rentalDomain.NewRenterProfile(suite.tenantUserID, "Acme", "SARL", "acme@example.com", "771234567", suite.tenantID, suite.userID)
	renter.ID = domain.NewID()
	renter.RenterType = renterType
	lease.RenterID = &renter.ID
	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, renter.ID, suite.tenantID).Return(renter, nil)
	return lease
}

func withholdingCode(err error) string {
	var de *domain.DomainError
	if errors.As(err, &de) {
		return de.Type
	}
	return ""
}

func (suite *LeaseServiceTestSuite) TestPatchLease_RentWithholdingForACompanyRenter() {
	suite.service.WithRentWithholdingPolicy(fakeRentWithholdingPolicy{renterTypes: []string{"company", "association", "government"}})
	lease := suite.leaseWithRenter(rentalDomain.RenterTypeCompany)
	from := time.Date(2026, 1, 1, 15, 30, 0, 0, time.UTC)

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, lease.ID, suite.tenantID).Return(lease, nil).Once()
	suite.leaseRepo.On("Update", suite.ctx, mock.MatchedBy(func(l *rentalDomain.Lease) bool {
		return l.RentWithholding != nil && l.RentWithholding.From.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) && l.RentWithholding.To == nil
	})).Return(nil).Once()

	_, err := suite.service.PatchLease(suite.ctx, lease.ID, PatchLeaseRequest{RentWithholding: &rentalDomain.RentWithholdingInput{From: &from}}, suite.tenantID, suite.userID)
	assert.NoError(suite.T(), err)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestPatchLease_RentWithholdingRefusedForAnIndividualRenter() {
	suite.service.WithRentWithholdingPolicy(fakeRentWithholdingPolicy{renterTypes: []string{"company"}})
	lease := suite.leaseWithRenter(rentalDomain.RenterTypeIndividual)
	from := time.Now()

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, lease.ID, suite.tenantID).Return(lease, nil).Once()
	_, err := suite.service.PatchLease(suite.ctx, lease.ID, PatchLeaseRequest{RentWithholding: &rentalDomain.RentWithholdingInput{From: &from}}, suite.tenantID, suite.userID)
	assert.Equal(suite.T(), rentalDomain.ErrCodeRentWithholdingNotAllowed, withholdingCode(err))
	suite.leaseRepo.AssertNotCalled(suite.T(), "Update")
}

func (suite *LeaseServiceTestSuite) TestPatchLease_RentWithholdingFollowsThePackLeaseFilter() {
	suite.service.WithRentWithholdingPolicy(fakeRentWithholdingPolicy{renterTypes: []string{"company"}, leaseTypes: []string{"commercial"}})
	lease := suite.leaseWithRenter(rentalDomain.RenterTypeCompany)
	lease.LeaseType = "residential"
	from := time.Now()

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, lease.ID, suite.tenantID).Return(lease, nil).Once()
	_, err := suite.service.PatchLease(suite.ctx, lease.ID, PatchLeaseRequest{RentWithholding: &rentalDomain.RentWithholdingInput{From: &from}}, suite.tenantID, suite.userID)
	assert.Equal(suite.T(), rentalDomain.ErrCodeRentWithholdingNotAllowed, withholdingCode(err))
}

func (suite *LeaseServiceTestSuite) TestPatchLease_RentWithholdingRefusedWithoutACountryRule() {
	lease := suite.leaseWithRenter(rentalDomain.RenterTypeCompany)
	from := time.Now()

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, lease.ID, suite.tenantID).Return(lease, nil).Once()
	_, err := suite.service.PatchLease(suite.ctx, lease.ID, PatchLeaseRequest{RentWithholding: &rentalDomain.RentWithholdingInput{From: &from}}, suite.tenantID, suite.userID)
	assert.Equal(suite.T(), rentalDomain.ErrCodeRentWithholdingNotAllowed, withholdingCode(err))
}

func (suite *LeaseServiceTestSuite) TestPatchLease_ClearingRentWithholdingNeedsNoRule() {
	lease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	lease.RentWithholding = &rentalDomain.RentWithholding{From: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, lease.ID, suite.tenantID).Return(lease, nil).Once()
	suite.leaseRepo.On("Update", suite.ctx, mock.MatchedBy(func(l *rentalDomain.Lease) bool { return l.RentWithholding == nil })).Return(nil).Once()

	_, err := suite.service.PatchLease(suite.ctx, lease.ID, PatchLeaseRequest{RentWithholding: &rentalDomain.RentWithholdingInput{}}, suite.tenantID, suite.userID)
	assert.NoError(suite.T(), err)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestPatchLease_ChangingTheRenterRechecksTheWithholding() {
	suite.service.WithRentWithholdingPolicy(fakeRentWithholdingPolicy{renterTypes: []string{"company"}})
	lease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	lease.RentWithholding = &rentalDomain.RentWithholding{From: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	person := suite.leaseWithRenter(rentalDomain.RenterTypeIndividual)

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, lease.ID, suite.tenantID).Return(lease, nil).Once()
	_, err := suite.service.PatchLease(suite.ctx, lease.ID, PatchLeaseRequest{RenterID: person.RenterID}, suite.tenantID, suite.userID)
	assert.Equal(suite.T(), rentalDomain.ErrCodeRentWithholdingNotAllowed, withholdingCode(err))
	suite.leaseRepo.AssertNotCalled(suite.T(), "Update")
}

func (suite *LeaseServiceTestSuite) TestLeaseTypeForSpace() {
	cases := []struct{ unit, property, want string }{
		{"office", "building", "commercial"},
		{"retail", "", "commercial"},
		{"warehouse", "", "commercial"},
		{"commercial", "", "commercial"},
		{"apartment", "commercial", "residential"},
		{"whole_property", "retail", "commercial"},
		{"whole_property", "villa", "residential"},
		{"", "office", "commercial"},
		{"parking", "", "residential"},
	}
	for _, c := range cases {
		assert.Equal(suite.T(), c.want, leaseTypeForSpace(c.unit, c.property), c.unit+"/"+c.property)
	}
}
