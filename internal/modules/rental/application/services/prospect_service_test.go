package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	sharedServices "maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
)

// ============================================================================
// Mock: ProspectRepository
// ============================================================================

type MockProspectRepository struct {
	mock.Mock
}

func (m *MockProspectRepository) Create(ctx context.Context, prospect *rentalDomain.Prospect) error {
	args := m.Called(ctx, prospect)
	return args.Error(0)
}

func (m *MockProspectRepository) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.Prospect, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.Prospect), args.Error(1)
}

func (m *MockProspectRepository) Update(ctx context.Context, prospect *rentalDomain.Prospect) error {
	args := m.Called(ctx, prospect)
	return args.Error(0)
}

func (m *MockProspectRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockProspectRepository) Save(ctx context.Context, prospect *rentalDomain.Prospect) error {
	args := m.Called(ctx, prospect)
	return args.Error(0)
}

func (m *MockProspectRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.Prospect, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.Prospect), args.Error(1)
}

func (m *MockProspectRepository) GetByEmail(ctx context.Context, email string, tenantID domain.ID) (*rentalDomain.Prospect, error) {
	args := m.Called(ctx, email, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.Prospect), args.Error(1)
}

func (m *MockProspectRepository) GetByPhone(ctx context.Context, phone string, tenantID domain.ID) (*rentalDomain.Prospect, error) {
	args := m.Called(ctx, phone, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.Prospect), args.Error(1)
}

func (m *MockProspectRepository) FindByStatus(ctx context.Context, status rentalDomain.ProspectStatus, tenantID domain.ID) ([]*rentalDomain.Prospect, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Prospect), args.Error(1)
}

func (m *MockProspectRepository) CountByStatus(ctx context.Context, status rentalDomain.ProspectStatus, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockProspectRepository) FindByInterestedProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*rentalDomain.Prospect, error) {
	args := m.Called(ctx, propertyID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Prospect), args.Error(1)
}

func (m *MockProspectRepository) FindByApplicationDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Prospect, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Prospect), args.Error(1)
}

func (m *MockProspectRepository) FindProspectsNeedingFollowUp(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Prospect, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Prospect), args.Error(1)
}

func (m *MockProspectRepository) Search(ctx context.Context, criteria rentalDomain.ProspectSearchCriteria) ([]*rentalDomain.Prospect, error) {
	args := m.Called(ctx, criteria)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Prospect), args.Error(1)
}

func (m *MockProspectRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.Prospect, error) {
	args := m.Called(ctx, tenantID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Prospect), args.Error(1)
}

func (m *MockProspectRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

// ============================================================================
// Mock: WorkflowDefinitionRepository (inline, minimal — only GetByWorkflowType used)
// ============================================================================

type mockWFDefRepo struct {
	mock.Mock
}

func (m *mockWFDefRepo) GetByWorkflowType(ctx context.Context, workflowType string) (*domain.WorkflowDefinition, error) {
	args := m.Called(ctx, workflowType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.WorkflowDefinition), args.Error(1)
}

func (m *mockWFDefRepo) List(ctx context.Context) ([]domain.WorkflowDefinition, error) {
	return nil, nil
}

func (m *mockWFDefRepo) Create(ctx context.Context, def *domain.WorkflowDefinition) error {
	return nil
}

func (m *mockWFDefRepo) Update(ctx context.Context, def *domain.WorkflowDefinition) error {
	return nil
}

func (m *mockWFDefRepo) GetByID(ctx context.Context, id domain.ID) (*domain.WorkflowDefinition, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.WorkflowDefinition), args.Error(1)
}

func (m *mockWFDefRepo) ListAll(ctx context.Context) ([]domain.WorkflowDefinition, error) {
	return nil, nil
}

// mockRegulatoryRepo is a no-op regulatory profile repository used when no
// regulatory overrides are needed in a test.
type mockRegulatoryRepo struct{ mock.Mock }

func (m *mockRegulatoryRepo) GetByID(ctx context.Context, id string) (*domain.RegulatoryProfile, error) {
	return nil, errors.New("not found")
}

func (m *mockRegulatoryRepo) GetByCountry(ctx context.Context, country string) (*domain.RegulatoryProfile, error) {
	return nil, errors.New("not found")
}

func (m *mockRegulatoryRepo) GetMostSpecificByCountry(ctx context.Context, country string) (*domain.RegulatoryProfile, error) {
	return nil, errors.New("not found")
}

func (m *mockRegulatoryRepo) List(ctx context.Context) ([]domain.RegulatoryProfile, error) {
	return nil, nil
}

func (m *mockRegulatoryRepo) Create(ctx context.Context, profile *domain.RegulatoryProfile) error {
	return nil
}

func (m *mockRegulatoryRepo) Update(ctx context.Context, profile *domain.RegulatoryProfile) error {
	return nil
}

// ============================================================================
// Helpers
// ============================================================================

// prospectToRenterDefinition returns a full prospect_to_renter workflow
// definition with all stages enabled (none disabled).
func prospectToRenterDefinition() *domain.WorkflowDefinition {
	return &domain.WorkflowDefinition{
		ID:           domain.NewID(),
		WorkflowType: "prospect_to_renter",
		Name:         "Prospect to Renter",
		Module:       "rental",
		Version:      1,
		Stages: []domain.StageConfig{
			{ID: "prospect", Required: true, Label: "Prospect"},
			{ID: "visiting", Required: false, Label: "Visiting"},
			{ID: "applicant", Required: false, Label: "Applicant"},
			{ID: "in_vetting", Required: false, Label: "In Vetting"},
			{ID: "approved", Required: false, Label: "Approved"},
			{ID: "lease_created", Required: false, Label: "Lease Created"},
			{ID: "payment_received", Required: false, Label: "Payment Received"},
			{ID: "pre_delivery", Required: false, Label: "Pre Delivery"},
			{ID: "delivering", Required: false, Label: "Delivering"},
			{ID: "keys_handed_over", Required: false, Label: "Keys Handed Over"},
			{ID: "renter", Required: true, Label: "Renter"},
		},
		UniversalTransitions: []string{"reject", "close"},
		TerminalStates:       []string{"renter", "rejected", "closed", "former_renter"},
		ReopenableStates:     []string{"rejected", "closed"},
		IsActive:             true,
	}
}

// newTestProspect creates a minimal prospect in the given status.
func newTestProspect(status rentalDomain.ProspectStatus, tenantID domain.ID) *rentalDomain.Prospect {
	p, _ := rentalDomain.NewProspect(
		"test@example.com",
		"Test",
		"User",
		"+22177000001",
		tenantID,
		domain.NewID(),
	)
	// Force-set the status directly without going through the full transition
	// graph — the domain CanTransitionTo guard would prevent some of these
	// assignments otherwise.  This is acceptable in tests because we are
	// testing the service layer, not the domain transition guard.
	p.Status = status
	return p
}

// buildWorkflowService constructs a real WorkflowConfigService backed by the
// given definition repository.  The regulatory provider and tenant provider
// are nil (no overrides) so all optional stages remain active.
func buildWorkflowService(defRepo domain.WorkflowDefinitionRepository) *sharedServices.WorkflowConfigService {
	return sharedServices.NewWorkflowConfigService(defRepo, &mockRegulatoryRepo{}, nil)
}

// ============================================================================
// Test Suite
// ============================================================================

type ProspectServiceTransitionTestSuite struct {
	suite.Suite
	ctx          context.Context
	tenantID     domain.ID
	userID       domain.ID
	prospectRepo *MockProspectRepository
	defRepo      *mockWFDefRepo
	service      *ProspectService
}

func (suite *ProspectServiceTransitionTestSuite) SetupTest() {
	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.userID = domain.NewID()
	suite.prospectRepo = new(MockProspectRepository)
	suite.defRepo = new(mockWFDefRepo)

	wfSvc := buildWorkflowService(suite.defRepo)
	suite.service = NewProspectService(
		suite.prospectRepo,
		nil, // vettingRepo not needed for these tests
		nil, // renterProfileRepo not needed for these tests
		wfSvc,
	)
}

// ============================================================================
// GetAvailableTransitions — all stages enabled
// ============================================================================

func (suite *ProspectServiceTransitionTestSuite) TestGetAvailableTransitions_AllStagesEnabled() {
	// A prospect in "prospect" status whose next active stage is "visiting".
	def := prospectToRenterDefinition() // all optional stages active
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "prospect_to_renter").Return(def, nil)

	actions, err := suite.service.GetAvailableTransitions(suite.ctx, rentalDomain.ProspectStatusProspect, suite.tenantID)

	assert.NoError(suite.T(), err)
	// Forward action for "visiting" stage.
	assert.Contains(suite.T(), actions, "schedule_visit")
	// Universal transitions.
	assert.Contains(suite.T(), actions, "reject")
	assert.Contains(suite.T(), actions, "close")
	suite.defRepo.AssertExpectations(suite.T())
}

func (suite *ProspectServiceTransitionTestSuite) TestGetAvailableTransitions_AllStagesEnabled_ApprovedStatus() {
	// From "approved" the forward action should be "create_lease" (lease_created stage).
	def := prospectToRenterDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "prospect_to_renter").Return(def, nil)

	actions, err := suite.service.GetAvailableTransitions(suite.ctx, rentalDomain.ProspectStatusApproved, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Contains(suite.T(), actions, "create_lease")
	assert.Contains(suite.T(), actions, "reject")
}

// Once the lease is paid for, the prospect can be closed but no longer rejected: the
// domain refuses that move, so it is not offered.
func (suite *ProspectServiceTransitionTestSuite) TestGetAvailableTransitions_RejectNotOfferedAfterPayment() {
	def := prospectToRenterDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "prospect_to_renter").Return(def, nil)

	for _, st := range []rentalDomain.ProspectStatus{
		rentalDomain.ProspectStatusPaymentReceived, rentalDomain.ProspectStatusPreDelivery,
		rentalDomain.ProspectStatusDelivering, rentalDomain.ProspectStatusKeysHandedOver,
	} {
		actions, err := suite.service.GetAvailableTransitions(suite.ctx, st, suite.tenantID)
		suite.Require().NoError(err)
		assert.NotContains(suite.T(), actions, "reject", string(st))
		assert.Contains(suite.T(), actions, "close", string(st))
	}
	actions, err := suite.service.GetAvailableTransitions(suite.ctx, rentalDomain.ProspectStatusApproved, suite.tenantID)
	suite.Require().NoError(err)
	assert.Contains(suite.T(), actions, "reject")
}

// ============================================================================
// GetAvailableTransitions — some optional stages disabled
// ============================================================================

func (suite *ProspectServiceTransitionTestSuite) TestGetAvailableTransitions_StagesDisabled() {
	// Disable visiting, lease_created, payment_received, pre_delivery, delivering,
	// keys_handed_over so the workflow skips them.
	def := prospectToRenterDefinition()
	// visiting is optional — disable it so the next active stage after prospect is applicant.
	for i, s := range def.Stages {
		switch s.ID {
		case "visiting", "lease_created", "payment_received", "pre_delivery", "delivering", "keys_handed_over":
			def.Stages[i].Required = false
		}
	}
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "prospect_to_renter").Return(def, nil)

	// Provide tenant overrides that disable the optional stages.
	defWithOverride := *def
	// Build a WorkflowConfigService that applies overrides disabling visiting.
	defRepoOverride := new(mockWFDefRepo)

	// Construct a definition where visiting is disabled via overrides at the
	// domain level: easiest is to set Required=false and provide an override.
	overriddenDef := &domain.WorkflowDefinition{
		ID:           domain.NewID(),
		WorkflowType: "prospect_to_renter",
		Name:         "Prospect to Renter",
		Module:       "rental",
		Version:      1,
		Stages: []domain.StageConfig{
			{ID: "prospect", Required: true, Label: "Prospect"},
			// "visiting" is absent — only required stages + non-overridden optional
			{ID: "applicant", Required: false, Label: "Applicant"},
			{ID: "in_vetting", Required: false, Label: "In Vetting"},
			{ID: "approved", Required: false, Label: "Approved"},
			// lease_created, payment_received, pre_delivery, delivering, keys_handed_over absent
			{ID: "renter", Required: true, Label: "Renter"},
		},
		UniversalTransitions: []string{"reject", "close"},
		TerminalStates:       []string{"renter", "rejected", "closed", "former_renter"},
		ReopenableStates:     []string{"rejected", "closed"},
		IsActive:             true,
	}
	defRepoOverride.On("GetByWorkflowType", suite.ctx, "prospect_to_renter").Return(overriddenDef, nil)

	svcWithDisabled := NewProspectService(
		suite.prospectRepo,
		nil,
		nil,
		buildWorkflowService(defRepoOverride),
	)

	actions, err := svcWithDisabled.GetAvailableTransitions(suite.ctx, rentalDomain.ProspectStatusProspect, suite.tenantID)

	assert.NoError(suite.T(), err)
	// "visiting" is disabled so the next active stage is "applicant".
	assert.Contains(suite.T(), actions, "submit_application")
	// "schedule_visit" must NOT be present because visiting stage is skipped.
	assert.NotContains(suite.T(), actions, "schedule_visit")

	defRepoOverride.AssertExpectations(suite.T())
	_ = defWithOverride // suppress unused variable warning
}

// ============================================================================
// GetAvailableTransitions — reopenable state
// ============================================================================

func (suite *ProspectServiceTransitionTestSuite) TestGetAvailableTransitions_ReopenableState() {
	def := prospectToRenterDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "prospect_to_renter").Return(def, nil)

	// "rejected" is in ReopenableStates.
	actions, err := suite.service.GetAvailableTransitions(suite.ctx, rentalDomain.ProspectStatusRejected, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Contains(suite.T(), actions, "reopen")
	// Rejected is a terminal state in this definition — no forward action.
	assert.NotContains(suite.T(), actions, "reject")
}

// ============================================================================
// GetAvailableTransitions — terminal state has no universal transitions
// ============================================================================

func (suite *ProspectServiceTransitionTestSuite) TestGetAvailableTransitions_TerminalStateNoUniversal() {
	def := prospectToRenterDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "prospect_to_renter").Return(def, nil)

	// "renter" is terminal.
	actions, err := suite.service.GetAvailableTransitions(suite.ctx, rentalDomain.ProspectStatusRenter, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotContains(suite.T(), actions, "reject")
	assert.NotContains(suite.T(), actions, "close")
}

// ============================================================================
// TransitionProspect — valid action
// ============================================================================

func (suite *ProspectServiceTransitionTestSuite) TestTransitionProspect_ValidAction() {
	def := prospectToRenterDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "prospect_to_renter").Return(def, nil).Once()

	prospect := newTestProspect(rentalDomain.ProspectStatusApproved, suite.tenantID)
	prospectID := prospect.ID

	suite.prospectRepo.On("GetByIDWithTenant", suite.ctx, prospectID, suite.tenantID).Return(prospect, nil)
	suite.prospectRepo.On("Save", suite.ctx, mock.AnythingOfType("*domain.Prospect")).Return(nil)

	req := &TransitionProspectRequest{
		Action: "create_lease",
		Reason: "lease document ready",
	}

	resp, err := suite.service.TransitionProspect(suite.ctx, prospectID, suite.tenantID, suite.userID, req)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), rentalDomain.ProspectStatusLeaseCreated, resp.Prospect.Status)

	suite.prospectRepo.AssertExpectations(suite.T())
	suite.defRepo.AssertExpectations(suite.T())
}

func (suite *ProspectServiceTransitionTestSuite) TestTransitionProspect_ValidAction_Approve() {
	def := prospectToRenterDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "prospect_to_renter").Return(def, nil).Once()

	prospect := newTestProspect(rentalDomain.ProspectStatusInVetting, suite.tenantID)
	prospectID := prospect.ID

	suite.prospectRepo.On("GetByIDWithTenant", suite.ctx, prospectID, suite.tenantID).Return(prospect, nil)
	suite.prospectRepo.On("Save", suite.ctx, mock.AnythingOfType("*domain.Prospect")).Return(nil)

	req := &TransitionProspectRequest{
		Action: "approve",
		Reason: "all checks passed",
	}

	resp, err := suite.service.TransitionProspect(suite.ctx, prospectID, suite.tenantID, suite.userID, req)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), rentalDomain.ProspectStatusApproved, resp.Prospect.Status)
}

// ============================================================================
// TransitionProspect — invalid action
// ============================================================================

func (suite *ProspectServiceTransitionTestSuite) TestTransitionProspect_InvalidAction() {
	def := prospectToRenterDefinition()
	// GetAvailableTransitions will call GetByWorkflowType once.
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "prospect_to_renter").Return(def, nil)

	prospect := newTestProspect(rentalDomain.ProspectStatusProspect, suite.tenantID)
	prospectID := prospect.ID

	suite.prospectRepo.On("GetByIDWithTenant", suite.ctx, prospectID, suite.tenantID).Return(prospect, nil)

	req := &TransitionProspectRequest{
		Action: "hand_over_keys", // not valid from "prospect" status
	}

	resp, err := suite.service.TransitionProspect(suite.ctx, prospectID, suite.tenantID, suite.userID, req)

	assert.Nil(suite.T(), resp)
	assert.ErrorIs(suite.T(), err, ErrTransitionActionNotAvailable)

	// Save should NOT have been called.
	suite.prospectRepo.AssertNotCalled(suite.T(), "Save", mock.Anything, mock.Anything)
}

func (suite *ProspectServiceTransitionTestSuite) TestTransitionProspect_ProspectNotFound() {
	prospect := newTestProspect(rentalDomain.ProspectStatusProspect, suite.tenantID)
	prospectID := prospect.ID

	suite.prospectRepo.On("GetByIDWithTenant", suite.ctx, prospectID, suite.tenantID).Return(nil, errors.New("not found"))

	req := &TransitionProspectRequest{Action: "schedule_visit"}

	resp, err := suite.service.TransitionProspect(suite.ctx, prospectID, suite.tenantID, suite.userID, req)

	assert.Nil(suite.T(), resp)
	assert.ErrorIs(suite.T(), err, ErrProspectNotFound)
}

// ============================================================================
// TransitionProspect — nil workflow service
// ============================================================================

func (suite *ProspectServiceTransitionTestSuite) TestTransitionProspect_NoWorkflowService() {
	svcNoWF := NewProspectService(suite.prospectRepo, nil, nil, nil)

	prospect := newTestProspect(rentalDomain.ProspectStatusProspect, suite.tenantID)
	prospectID := prospect.ID

	suite.prospectRepo.On("GetByIDWithTenant", suite.ctx, prospectID, suite.tenantID).Return(prospect, nil)

	req := &TransitionProspectRequest{Action: "schedule_visit"}

	resp, err := svcNoWF.TransitionProspect(suite.ctx, prospectID, suite.tenantID, suite.userID, req)

	assert.Nil(suite.T(), resp)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "workflow service is not configured")
}

// ============================================================================
// UpdateProspect — engagement type (Slice 4 field surfacing)
// ============================================================================

func (suite *ProspectServiceTransitionTestSuite) TestUpdateProspect_SetsEngagementType() {
	prospect := newTestProspect(rentalDomain.ProspectStatusProspect, suite.tenantID)
	prospectID := prospect.ID
	// Prospects default to rental engagement.
	assert.Equal(suite.T(), rentalDomain.ProspectEngagementRental, prospect.EngagementType)

	suite.prospectRepo.On("GetByIDWithTenant", suite.ctx, prospectID, suite.tenantID).Return(prospect, nil)
	suite.prospectRepo.On("Save", suite.ctx, mock.AnythingOfType("*domain.Prospect")).Return(nil)

	sales := "sales"
	resp, err := suite.service.UpdateProspect(suite.ctx, prospectID, suite.tenantID, suite.userID, UpdateProspectRequest{EngagementType: &sales})

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), rentalDomain.ProspectEngagementSales, resp.Prospect.EngagementType)
	suite.prospectRepo.AssertExpectations(suite.T())
}

// ============================================================================
// Runner
// ============================================================================

func TestProspectServiceTransitionTestSuite(t *testing.T) {
	suite.Run(t, new(ProspectServiceTransitionTestSuite))
}

// Config schema & versioning Phase 2 — interface stubs (unused by this test).
func (*mockRegulatoryRepo) ListVersions(_ context.Context, _ string) ([]domain.RegulatoryProfileVersion, error) {
	return nil, nil
}
func (*mockRegulatoryRepo) Rollback(_ context.Context, _ string, _ int, _ *domain.ID, _ string) (*domain.RegulatoryProfile, error) {
	return nil, nil
}

// ── Phase 1: renter created at create_lease, convert_to_renter idempotent ──────

// A prospect whose renter profile already exists (created at create_lease) must
// be converted by REUSING that renter — never by creating a second one, and
// without being rejected as "already converted" (RenterProfileID is no longer a
// converted signal; the converted timestamp is).
func TestConvertToRenter_ReusesExistingRenter_Idempotent(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	prospect := newTestProspect(rentalDomain.ProspectStatusApproved, tenantID)
	renterID := domain.NewID()
	prospect.RenterProfileID = &renterID // already created at create_lease
	// No LeaseID → LinkRenter (and the lease service) is not exercised here.

	existingRenter, _ := rentalDomain.NewRenterProfile(
		domain.NewID(), "Test", "User", "test@example.com", "+22177000001", tenantID, userID,
	)
	existingRenter.ID = renterID

	prospectRepo := new(MockProspectRepository)
	prospectRepo.On("GetByIDWithTenant", mock.Anything, prospect.ID, tenantID).Return(prospect, nil)
	prospectRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

	renterRepo := new(MockRenterProfileRepository)
	renterRepo.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(existingRenter, nil)

	svc := NewProspectService(prospectRepo, nil, renterRepo, nil)

	resp, err := svc.ConvertToRenter(ctx, prospect.ID, tenantID, ConvertToRenterRequest{ConvertedBy: userID})

	assert.NoError(t, err)
	assert.Equal(t, rentalDomain.ProspectStatusRenter, resp.Prospect.Status)
	// Idempotent: the existing renter is reused — a second one is never created.
	renterRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

// A prospect that has actually been converted (converted timestamp set) is
// rejected on a second convert — even while still in a convertible status, which
// is the case the converted-timestamp guard exists for (RenterProfileID being
// set is no longer sufficient to reject, since create_lease sets it early).
func TestConvertToRenter_AlreadyConverted_Rejected(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	prospect := newTestProspect(rentalDomain.ProspectStatusKeysHandedOver, tenantID)
	now := time.Now()
	prospect.ConvertedToRenterAt = &now

	prospectRepo := new(MockProspectRepository)
	prospectRepo.On("GetByIDWithTenant", mock.Anything, prospect.ID, tenantID).Return(prospect, nil)

	svc := NewProspectService(prospectRepo, nil, new(MockRenterProfileRepository), nil)

	_, err := svc.ConvertToRenter(ctx, prospect.ID, tenantID, ConvertToRenterRequest{ConvertedBy: userID})
	assert.ErrorIs(t, err, ErrProspectAlreadyConverted)
}
