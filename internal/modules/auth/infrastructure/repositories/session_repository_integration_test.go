//go:build integration

package repositories

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	authDomain "maagi/internal/modules/auth/domain"
	"maagi/internal/shared/domain"
)

type SessionRepositoryIntegrationTestSuite struct {
	suite.Suite
	AuthIntegrationTestSuite
	repository *SessionRepository
}

func (suite *SessionRepositoryIntegrationTestSuite) SetupSuite() {
	suite.AuthIntegrationTestSuite.SetupSuite(suite.T())
	suite.repository = NewSessionRepository(suite.SuperPool).(*SessionRepository)
}

func (suite *SessionRepositoryIntegrationTestSuite) TearDownSuite() {
	suite.AuthIntegrationTestSuite.TearDownSuite(suite.T())
}

func (suite *SessionRepositoryIntegrationTestSuite) SetupTest() {
	suite.AuthIntegrationTestSuite.SetupTest(suite.T())
}

func (suite *SessionRepositoryIntegrationTestSuite) TestCreate_Success() {
	// Create a test session
	session, err := authDomain.NewSession(
		suite.UserID,
		"session-id-123",
		"refresh-token-456",
		time.Now().Add(30*time.Minute),
	)
	require.NoError(suite.T(), err)

	// Save the session
	err = suite.repository.Create(suite.Ctx, session)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), session.ID.IsEmpty())
}

func (suite *SessionRepositoryIntegrationTestSuite) TestFindByID_Success() {
	// Create and save a session
	session, err := authDomain.NewSession(
		suite.UserID,
		"session-id-789",
		"refresh-token-012",
		time.Now().Add(30*time.Minute),
	)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, session)
	require.NoError(suite.T(), err)

	// Retrieve the session
	found, err := suite.repository.FindByID(suite.Ctx, session.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), session.ID, found.ID)
	assert.Equal(suite.T(), session.UserID, found.UserID)
	assert.Equal(suite.T(), session.TenantID, found.TenantID)
}

func (suite *SessionRepositoryIntegrationTestSuite) TestFindByToken_Success() {
	// Create and save a session with unique session ID
	sessionID := "unique-session-id-" + domain.NewID().String()[:8]
	session, err := authDomain.NewSession(
		suite.UserID,
		sessionID,
		"refresh-token-345",
		time.Now().Add(30*time.Minute),
	)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, session)
	require.NoError(suite.T(), err)

	// Find by refresh token (using FindByToken method)
	found, err := suite.repository.FindByToken(suite.Ctx, "refresh-token-345")
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), session.ID, found.ID)
	assert.Equal(suite.T(), "refresh-token-345", found.RefreshToken)
}

func (suite *SessionRepositoryIntegrationTestSuite) TestUpdate_Success() {
	// Create and save a session
	session, err := authDomain.NewSession(
		suite.UserID,
		"session-id-update",
		"refresh-token-update",
		time.Now().Add(30*time.Minute),
	)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, session)
	require.NoError(suite.T(), err)

	// Update session
	session.Use()
	session.UpdateMetadata("mobile-user-agent", "192.168.1.1")

	err = suite.repository.Update(suite.Ctx, session)
	assert.NoError(suite.T(), err)

	// Verify update
	found, err := suite.repository.FindByID(suite.Ctx, session.ID)
	assert.NoError(suite.T(), err)
	// Postgres stores timestamps at microsecond precision, so the in-memory
	// (nanosecond) LastUsedAt won't be byte-equal to the round-tripped value —
	// compare within a tolerance rather than exact (fixes a CI ns-vs-µs flake).
	assert.WithinDuration(suite.T(), session.LastUsedAt, found.LastUsedAt, time.Second)
	assert.Equal(suite.T(), "mobile-user-agent", found.UserAgent)
	assert.Equal(suite.T(), "192.168.1.1", found.IPAddress)
}

func (suite *SessionRepositoryIntegrationTestSuite) TestDelete_Success() {
	// Create and save a session
	session, err := authDomain.NewSession(
		suite.UserID,
		"session-id-delete",
		"refresh-token-delete",
		time.Now().Add(30*time.Minute),
	)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, session)
	require.NoError(suite.T(), err)

	// Delete the session
	err = suite.repository.Delete(suite.Ctx, session.ID)
	assert.NoError(suite.T(), err)

	// Verify it's deleted
	found, err := suite.repository.FindByID(suite.Ctx, session.ID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func (suite *SessionRepositoryIntegrationTestSuite) TestFindActiveByUserID_Success() {
	// Create multiple sessions for the same user
	session1, err := authDomain.NewSession(
		suite.UserID,
		"session-id-active1",
		"refresh-token-active1",
		time.Now().Add(30*time.Minute),
	)
	require.NoError(suite.T(), err)

	session2, err := authDomain.NewSession(
		suite.UserID,
		"session-id-active2",
		"refresh-token-active2",
		time.Now().Add(30*time.Minute),
	)
	require.NoError(suite.T(), err)

	// Create an inactive session
	session3, err := authDomain.NewSession(
		suite.UserID,
		"session-id-inactive",
		"refresh-token-inactive",
		time.Now().Add(30*time.Minute),
	)
	require.NoError(suite.T(), err)
	session3.Revoke()

	err = suite.repository.Create(suite.Ctx, session1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, session2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, session3)
	require.NoError(suite.T(), err)

	// Find active sessions
	activeSessions, err := suite.repository.FindActiveSessions(suite.Ctx, suite.UserID)
	assert.NoError(suite.T(), err)
	// Should have at least 2 active sessions (could be more from other tests)
	assert.GreaterOrEqual(suite.T(), len(activeSessions), 2)

	// Verify all returned sessions are active
	for _, session := range activeSessions {
		assert.True(suite.T(), session.IsActive)
		assert.Equal(suite.T(), suite.UserID, session.UserID)
	}
}

func (suite *SessionRepositoryIntegrationTestSuite) TestDeleteExpiredSessions_Success() {
	// Create a session that we'll manually expire
	expiredSession, err := authDomain.NewSession(
		suite.UserID,
		"session-id-expired",
		"refresh-token-expired",
		time.Now().Add(1*time.Hour), // Valid initially
	)
	require.NoError(suite.T(), err)
	// Manually set expiration to past to simulate expiry
	expiredSession.ExpiresAt = time.Now().Add(-1*time.Hour)

	// Create a valid session
	validSession, err := authDomain.NewSession(
		suite.UserID,
		"session-id-valid",
		"refresh-token-valid",
		time.Now().Add(30*time.Minute),
	)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, expiredSession)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, validSession)
	require.NoError(suite.T(), err)

	// Delete expired sessions
	err = suite.repository.DeleteExpired(suite.Ctx)
	assert.NoError(suite.T(), err)

	// Count remaining sessions to verify deletion
	remainingSessions, err := suite.repository.FindByUserID(suite.Ctx, suite.UserID)
	assert.NoError(suite.T(), err)
	count := int64(len(remainingSessions))
	// Should have only 1 remaining session (the valid one)
	assert.Equal(suite.T(), int64(1), count)

	// Verify only valid session remains
	found, err := suite.repository.FindByID(suite.Ctx, validSession.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)

	// Verify expired session is deleted
	found, err = suite.repository.FindByID(suite.Ctx, expiredSession.ID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func TestSessionRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(SessionRepositoryIntegrationTestSuite))
}