package domain

import (
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// ParticipantType represents the type of participant
type ParticipantType string

const (
	ParticipantTypeRenter ParticipantType = "renter"
	ParticipantTypeOwner  ParticipantType = "owner"
	ParticipantTypeStaff  ParticipantType = "staff"
	ParticipantTypeSystem ParticipantType = "system"
)

// IsValid checks if the participant type is valid
func (pt ParticipantType) IsValid() bool {
	switch pt {
	case ParticipantTypeRenter, ParticipantTypeOwner, ParticipantTypeStaff, ParticipantTypeSystem:
		return true
	}
	return false
}

// ParticipantRole represents the role of a participant in a conversation
type ParticipantRole string

const (
	ParticipantRoleMember ParticipantRole = "member"
	ParticipantRoleAdmin  ParticipantRole = "admin"
)

// IsValid checks if the participant role is valid
func (pr ParticipantRole) IsValid() bool {
	switch pr {
	case ParticipantRoleMember, ParticipantRoleAdmin:
		return true
	}
	return false
}

// Participant represents a user participating in a conversation
type Participant struct {
	ID              domain.ID       `json:"id"`
	ConversationID  domain.ID       `json:"conversation_id"`
	UserID          domain.ID       `json:"user_id"`
	ParticipantType ParticipantType `json:"participant_type"`
	Role            ParticipantRole `json:"role"`
	LastReadAt      *time.Time      `json:"last_read_at,omitempty"`
	IsMuted         bool            `json:"is_muted"`
	UnreadCount     int             `json:"unread_count"`
	JoinedAt        time.Time       `json:"joined_at"`
	LeftAt          *time.Time      `json:"left_at,omitempty"`
}

// TableName returns the database table name
func (Participant) TableName() string {
	return "messaging.conversation_participants"
}

// NewParticipant creates a new participant
func NewParticipant(conversationID, userID domain.ID, participantType ParticipantType, role ParticipantRole) (*Participant, error) {
	if conversationID.IsEmpty() {
		return nil, errors.New("conversation ID is required")
	}
	if userID.IsEmpty() {
		return nil, errors.New("user ID is required")
	}
	if !participantType.IsValid() {
		return nil, errors.New("invalid participant type")
	}
	if !role.IsValid() {
		return nil, errors.New("invalid participant role")
	}

	return &Participant{
		ID:              domain.NewID(),
		ConversationID:  conversationID,
		UserID:          userID,
		ParticipantType: participantType,
		Role:            role,
		IsMuted:         false,
		UnreadCount:     0,
		JoinedAt:        time.Now().UTC(),
	}, nil
}

// Validate validates the participant entity
func (p *Participant) Validate() error {
	if p.ConversationID.IsEmpty() {
		return errors.New("conversation ID is required")
	}
	if p.UserID.IsEmpty() {
		return errors.New("user ID is required")
	}
	if !p.ParticipantType.IsValid() {
		return errors.New("invalid participant type")
	}
	if !p.Role.IsValid() {
		return errors.New("invalid participant role")
	}
	return nil
}

// MarkAsRead marks messages as read up to a certain point
func (p *Participant) MarkAsRead() {
	now := time.Now().UTC()
	p.LastReadAt = &now
	p.UnreadCount = 0
}

// MarkAsReadUpTo marks messages as read up to a specific time
func (p *Participant) MarkAsReadUpTo(readTime time.Time) {
	p.LastReadAt = &readTime
	p.UnreadCount = 0
}

// IncrementUnread increments the unread message count
func (p *Participant) IncrementUnread() {
	if !p.IsMuted {
		p.UnreadCount++
	}
}

// SetUnreadCount sets the unread message count
func (p *Participant) SetUnreadCount(count int) {
	if count < 0 {
		count = 0
	}
	p.UnreadCount = count
}

// Mute mutes notifications for this conversation
func (p *Participant) Mute() {
	p.IsMuted = true
}

// Unmute unmutes notifications for this conversation
func (p *Participant) Unmute() {
	p.IsMuted = false
}

// Leave marks the participant as having left the conversation
func (p *Participant) Leave() {
	now := time.Now().UTC()
	p.LeftAt = &now
}

// Rejoin allows a participant to rejoin the conversation
func (p *Participant) Rejoin() {
	p.LeftAt = nil
}

// IsActive returns true if the participant is still in the conversation
func (p *Participant) IsActive() bool {
	return p.LeftAt == nil
}

// IsAdmin returns true if the participant is an admin
func (p *Participant) IsAdmin() bool {
	return p.Role == ParticipantRoleAdmin
}

// PromoteToAdmin promotes the participant to admin
func (p *Participant) PromoteToAdmin() {
	p.Role = ParticipantRoleAdmin
}

// DemoteToMember demotes the participant to member
func (p *Participant) DemoteToMember() {
	p.Role = ParticipantRoleMember
}

// HasUnreadMessages returns true if there are unread messages
func (p *Participant) HasUnreadMessages() bool {
	return p.UnreadCount > 0
}
