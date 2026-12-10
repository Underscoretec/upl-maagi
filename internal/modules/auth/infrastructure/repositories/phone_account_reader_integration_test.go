//go:build integration

package repositories

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type PhoneAccountReaderIntegrationTestSuite struct {
	suite.Suite
	AuthIntegrationTestSuite
	reader *PhoneAccountReader
}

func (s *PhoneAccountReaderIntegrationTestSuite) SetupSuite() {
	s.AuthIntegrationTestSuite.SetupSuite(s.T())
	s.reader = NewPhoneAccountReader(s.SuperPool)
}

func (s *PhoneAccountReaderIntegrationTestSuite) TearDownSuite() {
	s.AuthIntegrationTestSuite.TearDownSuite(s.T())
}

func (s *PhoneAccountReaderIntegrationTestSuite) SetupTest() {
	s.AuthIntegrationTestSuite.SetupTest(s.T())
}

func (s *PhoneAccountReaderIntegrationTestSuite) seedPhoneUser(tenantID domain.ID, phone, status string) domain.ID {
	id := domain.NewID()
	_, err := s.TestDB.SQL.Exec(`
		INSERT INTO identity.users (id, tenant_id, email, password_hash, status, phone)
		VALUES ($1, $2, $3, 'x', $4, $5)`,
		id.String(), tenantID.String(), "phone-"+id.String()+"@test.local", status, phone)
	require.NoError(s.T(), err)
	return id
}

// Phone sign-in finds every account under the number, in any agency and any
// status (the service decides who may sign in), whatever spacing it was saved with.
func (s *PhoneAccountReaderIntegrationTestSuite) TestFindsEveryAccountUnderTheNumberAcrossAgencies() {
	otherAgency := domain.NewID()
	s.SeedTenantOrg(s.T(), otherAgency)

	fouad := s.seedPhoneUser(s.TenantID, "+2250707070909", "active")
	fadi := s.seedPhoneUser(s.TenantID, "+225 07 07 07 09 09", "inactive")
	elsewhere := s.seedPhoneUser(otherAgency, "+225-0707070909", "active")
	s.seedPhoneUser(s.TenantID, "+2250707070908", "active") // a different number

	ids, err := s.reader.UserIDsByPhone(s.Ctx, "+225 0707070909")
	require.NoError(s.T(), err)
	assert.ElementsMatch(s.T(), []domain.ID{fouad, fadi, elsewhere}, ids)

	none, err := s.reader.UserIDsByPhone(s.Ctx, "+2250101010101")
	require.NoError(s.T(), err)
	assert.Empty(s.T(), none)

	blank, err := s.reader.UserIDsByPhone(s.Ctx, "  ")
	require.NoError(s.T(), err)
	assert.Empty(s.T(), blank, "a blank number matches no account")
}

func TestPhoneAccountReaderIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(PhoneAccountReaderIntegrationTestSuite))
}
