package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	authDomain "maagi/internal/modules/auth/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// memMagicLinks is an in-memory MagicLinkRepository holding one link.
type memMagicLinks struct {
	link  *authDomain.MagicLink
	saves int
}

func (m *memMagicLinks) Save(_ context.Context, l *authDomain.MagicLink) error {
	m.link = l
	m.saves++
	return nil
}
func (m *memMagicLinks) FindByToken(context.Context, string) (*authDomain.MagicLink, error) {
	return m.link, nil
}
func (m *memMagicLinks) FindByEmailAndTenant(context.Context, domain.Email, domain.ID) ([]*authDomain.MagicLink, error) {
	return nil, nil
}
func (m *memMagicLinks) FindByEmail(context.Context, domain.Email) ([]*authDomain.MagicLink, error) {
	return nil, nil
}
func (m *memMagicLinks) DeleteExpired(context.Context) error     { return nil }
func (m *memMagicLinks) Delete(context.Context, domain.ID) error { return nil }

func TestValidateMagicLink_RefusedForASuspendedAgencyLeavesTheLinkUsable(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	email, _ := domain.NewEmail("suspended@example.com")
	user, err := userDomain.NewUser(email, "password123", "Sus", "Pended", tenantID)
	require.NoError(t, err)

	users := new(MockUserRepository)
	users.On("FindByEmail", mock.Anything, mock.Anything, mock.Anything).Return(user, nil)
	sessions := new(MockSessionRepository)
	logger := new(MockLogger)
	for _, lvl := range []string{"Info", "Warn", "Error", "Debug"} {
		logger.On(lvl, mock.AnythingOfType("string"), mock.Anything).Maybe()
	}
	auth := NewAuthenticationService(users, sessions, new(MockTenantRepository), "test-secret", 15*time.Minute, new(MockEventBus), logger)
	auth.SetTenantReader(&statusTenantLoginReader{
		fakeTenantLoginReader: fakeTenantLoginReader{names: map[string]string{tenantID.String(): ""}},
		statuses:              map[string]string{tenantID.String(): "suspended"},
	})

	link, err := authDomain.NewMagicLink(email, tenantID, domain.NewID())
	require.NoError(t, err)
	links := &memMagicLinks{link: link}
	svc := NewMagicLinkService(links, users, nil, nil, nil, auth, nil, logger, "http://localhost")

	res, err := svc.ValidateMagicLink(ctx, link.Token)

	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrTenantSuspended)
	assert.Equal(t, 0, links.saves, "a refused link is not used up")
	assert.False(t, links.link.IsUsed())
	sessions.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}
