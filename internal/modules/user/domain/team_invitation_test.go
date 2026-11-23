package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func TestNewTeamInvitation_DefaultLocale(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)

	invitedBy := domain.NewID()
	tenantID := domain.NewID()

	invitation, err := NewTeamInvitation(email, "agency_manager", invitedBy, tenantID)

	require.NoError(t, err)
	assert.Equal(t, "en", invitation.Locale, "default locale should be 'en'")
}

func TestNewTeamInvitationWithMetadata_ExplicitLocale(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)

	invitedBy := domain.NewID()
	tenantID := domain.NewID()

	invitation, err := NewTeamInvitationWithMetadata(email, "agency_manager", invitedBy, tenantID, nil, "fr")

	require.NoError(t, err)
	assert.Equal(t, "fr", invitation.Locale, "locale should be 'fr' when explicitly set")
}

func TestNewTeamInvitationWithMetadata_EmptyLocaleDefaultsToEnglish(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)

	invitedBy := domain.NewID()
	tenantID := domain.NewID()

	invitation, err := NewTeamInvitationWithMetadata(email, "agency_manager", invitedBy, tenantID, nil, "")

	require.NoError(t, err)
	assert.Equal(t, "en", invitation.Locale, "empty locale should default to 'en'")
}

func TestTeamInvitationCreatedEvent_PayloadIncludesLocale(t *testing.T) {
	invitationID := domain.NewID()
	invitedBy := domain.NewID()
	tenantID := domain.NewID()

	event := NewTeamInvitationCreatedEventWithMetadata(
		invitationID,
		"test@example.com",
		"agency_manager",
		"test-token",
		invitedBy,
		"John Doe",
		tenantID,
		"Test Agency",
		"https://app.maagi.com/invitations/accept?token=test-token",
		time.Now().Add(7*24*time.Hour),
		nil,
		"fr",
	)

	payload, ok := event.GetPayload().(map[string]interface{})
	require.True(t, ok, "payload should be a map")
	assert.Equal(t, "fr", payload["locale"], "event payload should include locale")
	assert.Equal(t, "test@example.com", payload["email"])
	assert.Equal(t, tenantID.String(), payload["tenant_id"])
}

func TestTeamInvitationCreatedEvent_EmptyLocaleInPayload(t *testing.T) {
	invitationID := domain.NewID()
	invitedBy := domain.NewID()
	tenantID := domain.NewID()

	event := NewTeamInvitationCreatedEvent(
		invitationID,
		"test@example.com",
		"agency_manager",
		"test-token",
		invitedBy,
		"John Doe",
		tenantID,
		"Test Agency",
		"https://app.maagi.com/invitations/accept?token=test-token",
		time.Now().Add(7*24*time.Hour),
	)

	payload, ok := event.GetPayload().(map[string]interface{})
	require.True(t, ok, "payload should be a map")
	assert.Equal(t, "", payload["locale"], "event created without locale should have empty string")
}

func TestNewTeamInvitation_LocalePreservedAcrossOperations(t *testing.T) {
	email, err := domain.NewEmail("test@example.com")
	require.NoError(t, err)

	invitedBy := domain.NewID()
	tenantID := domain.NewID()

	invitation, err := NewTeamInvitationWithMetadata(email, "agency_manager", invitedBy, tenantID, nil, "fr")
	require.NoError(t, err)
	assert.Equal(t, "fr", invitation.Locale)

	// Locale should persist after token regeneration
	err = invitation.RegenerateToken()
	require.NoError(t, err)
	assert.Equal(t, "fr", invitation.Locale, "locale should persist after token regeneration")
}
