package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type SessionTestSuite struct {
	suite.Suite
	userID       domain.ID
	sessionID    string
	refreshToken string
	expiresAt    time.Time
}

func (suite *SessionTestSuite) SetupTest() {
	suite.userID = domain.NewID()
	suite.sessionID = "test-session-id"
	suite.refreshToken = "test-refresh-token"
	suite.expiresAt = time.Now().UTC().Add(24 * time.Hour)
}

func (suite *SessionTestSuite) TestNewSession_Success() {
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, suite.expiresAt)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), session)
	assert.False(suite.T(), session.ID.IsEmpty())
	assert.Equal(suite.T(), suite.userID, session.UserID)
	assert.Equal(suite.T(), suite.sessionID, session.SessionID)
	assert.Equal(suite.T(), suite.refreshToken, session.RefreshToken)
	assert.Equal(suite.T(), suite.expiresAt, session.ExpiresAt)
	assert.True(suite.T(), session.IsActive)
	assert.WithinDuration(suite.T(), time.Now().UTC(), session.LastUsedAt, time.Second)
}

func (suite *SessionTestSuite) TestNewSession_EmptySessionID() {
	session, err := NewSession(suite.userID, "", suite.refreshToken, suite.expiresAt)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), session)
	assert.Contains(suite.T(), err.Error(), "session ID is required")
}

func (suite *SessionTestSuite) TestNewSession_EmptyRefreshToken() {
	session, err := NewSession(suite.userID, suite.sessionID, "", suite.expiresAt)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), session)
	assert.Contains(suite.T(), err.Error(), "refresh token is required")
}

func (suite *SessionTestSuite) TestNewSession_ExpiredTime() {
	pastTime := time.Now().UTC().Add(-1 * time.Hour)
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, pastTime)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), session)
	assert.Contains(suite.T(), err.Error(), "expiration time must be in the future")
}

func (suite *SessionTestSuite) TestIsExpired() {
	// Test non-expired session
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, suite.expiresAt)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), session.IsExpired())

	// Test expired session
	session.ExpiresAt = time.Now().UTC().Add(-1 * time.Hour)
	assert.True(suite.T(), session.IsExpired())
}

func (suite *SessionTestSuite) TestIsValid() {
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, suite.expiresAt)
	assert.NoError(suite.T(), err)

	// Active and not expired
	assert.True(suite.T(), session.IsValid())

	// Inactive but not expired
	session.IsActive = false
	assert.False(suite.T(), session.IsValid())

	// Active but expired
	session.IsActive = true
	session.ExpiresAt = time.Now().UTC().Add(-1 * time.Hour)
	assert.False(suite.T(), session.IsValid())
}

func (suite *SessionTestSuite) TestUse_ValidSession() {
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, suite.expiresAt)
	assert.NoError(suite.T(), err)

	originalLastUsed := session.LastUsedAt
	time.Sleep(10 * time.Millisecond) // Small delay to ensure time difference

	err = session.Use()
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), session.LastUsedAt.After(originalLastUsed))
}

func (suite *SessionTestSuite) TestUse_ExpiredSession() {
	// First create a valid session, then make it expired
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, suite.expiresAt)
	assert.NoError(suite.T(), err)
	
	// Now make it expired
	session.ExpiresAt = time.Now().UTC().Add(-1 * time.Hour)

	err = session.Use()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "session has expired")
}

func (suite *SessionTestSuite) TestUse_InactiveSession() {
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, suite.expiresAt)
	assert.NoError(suite.T(), err)

	session.IsActive = false
	err = session.Use()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "session is inactive")
}

func (suite *SessionTestSuite) TestRevoke() {
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, suite.expiresAt)
	assert.NoError(suite.T(), err)

	assert.True(suite.T(), session.IsActive)
	session.Revoke()
	assert.False(suite.T(), session.IsActive)
}

func (suite *SessionTestSuite) TestExtendExpiration_ActiveSession() {
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, suite.expiresAt)
	assert.NoError(suite.T(), err)

	extension := 12 * time.Hour
	expectedMinTime := time.Now().UTC().Add(extension)

	err = session.ExtendExpiration(extension)
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), session.ExpiresAt.After(expectedMinTime.Add(-1*time.Second))) // Allow 1 second tolerance
}

func (suite *SessionTestSuite) TestExtendExpiration_InactiveSession() {
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, suite.expiresAt)
	assert.NoError(suite.T(), err)

	session.IsActive = false
	err = session.ExtendExpiration(12 * time.Hour)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "cannot extend inactive session")
}

func (suite *SessionTestSuite) TestUpdateMetadata() {
	session, err := NewSession(suite.userID, suite.sessionID, suite.refreshToken, suite.expiresAt)
	assert.NoError(suite.T(), err)

	userAgent := "Mozilla/5.0"
	ipAddress := "192.168.1.1"
	originalLastUsed := session.LastUsedAt

	time.Sleep(10 * time.Millisecond) // Small delay to ensure time difference
	session.UpdateMetadata(userAgent, ipAddress)

	assert.Equal(suite.T(), userAgent, session.UserAgent)
	assert.Equal(suite.T(), ipAddress, session.IPAddress)
	assert.True(suite.T(), session.LastUsedAt.After(originalLastUsed))
}

func (suite *SessionTestSuite) TestTableName() {
	session := &Session{}
	assert.Equal(suite.T(), "identity.sessions", session.TableName())
}

func TestSessionTestSuite(t *testing.T) {
	suite.Run(t, new(SessionTestSuite))
}