package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/messaging/domain"
	messagingsqlc "maagi/internal/modules/messaging/infrastructure/sqlc"
	messagingdb "maagi/internal/modules/messaging/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// ConversationRepository implements domain.ConversationRepository via sqlc on the pgx pilot pool.
// messaging.conversations + messaging.conversation_participants are tenant-scoped (messaging.* RLS),
// so every method runs through database.InTenantTx.
type ConversationRepository struct {
	pool *pgxpool.Pool
}

// NewConversationRepository creates a new sqlc/pgx-backed ConversationRepository.
func NewConversationRepository(pool *pgxpool.Pool) domain.ConversationRepository {
	return &ConversationRepository{pool: pool}
}

// Create inserts a new conversation.
func (r *ConversationRepository) Create(ctx context.Context, conv *domain.Conversation) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			now := time.Now().UTC()
			if conv.CreatedAt.IsZero() {
				conv.CreatedAt = now
			}
			if conv.UpdatedAt.IsZero() {
				conv.UpdatedAt = now
			}
			if conv.Version == 0 {
				conv.Version = 1
			}
			meta, err := metaToJSON(conv.Metadata)
			if err != nil {
				return err
			}
			if err := messagingsqlc.NewQuerier(tx).CreateConversation(ctx, messagingdb.CreateConversationParams{
				ID:            pgconv.IDToPgUUID(conv.ID),
				TenantID:      pgconv.IDToPgUUID(conv.TenantID),
				Subject:       pgconv.PgText(conv.Subject),
				Type:          string(conv.Type),
				Status:        string(conv.Status),
				PropertyID:    pgconv.IDPtrToPgUUID(conv.PropertyID),
				ContextType:   pgconv.PgTextFromPtr(conv.ContextType),
				ContextID:     pgconv.IDPtrToPgUUID(conv.ContextID),
				LastMessageAt: pgconv.PgTimestamptzPtr(conv.LastMessageAt),
				MessageCount:  int32(conv.MessageCount),
				Metadata:      metaArg(meta),
				CreatedAt:     pgconv.PgTimestamptz(conv.CreatedAt),
				UpdatedAt:     pgconv.PgTimestamptz(conv.UpdatedAt),
				DeletedAt:     pgconv.PgTimestamptzPtr(conv.DeletedAt),
				CreatedBy:     pgconv.IDToPgUUID(conv.CreatedBy),
				UpdatedBy:     pgconv.IDOrNull(conv.UpdatedBy),
				Version:       int32(conv.Version),
			}); err != nil {
				return fmt.Errorf("failed to create conversation: %w", err)
			}
			return nil
		})
}

// GetByID retrieves a conversation by ID with tenant isolation.
func (r *ConversationRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Conversation, error) {
	var out *domain.Conversation
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := messagingsqlc.NewQuerier(tx).GetConversationByID(ctx, messagingdb.GetConversationByIDParams{
				ID: pgconv.IDToPgUUID(id), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewDomainError("conversation_not_found", "Conversation not found")
				}
				return fmt.Errorf("failed to get conversation: %w", err)
			}
			conv, err := convToDomain(row)
			if err != nil {
				return err
			}
			out = conv
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetByUser retrieves conversations for a user with tenant isolation. When
// IncludeUnclaimedSupport is set, the result also includes support conversations with no active
// staff participant (available to claim); otherwise only conversations the user participates in.
func (r *ConversationRepository) GetByUser(ctx context.Context, userID, tenantID sharedDomain.ID, filters domain.ConversationFilters) ([]domain.Conversation, int64, error) {
	var conversations []domain.Conversation
	var total int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := messagingsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountConversationsForUser(ctx, messagingdb.CountConversationsForUserParams{
				TenantID:         pgconv.IDToPgUUID(tenantID),
				UserID:           pgconv.IDToPgUUID(userID),
				IncludeUnclaimed: filters.IncludeUnclaimedSupport,
				Status:           nargStatus(filters.Status),
				Ctype:            nargType(filters.Type),
				PropertyID:       pgconv.IDPtrToPgUUID(filters.PropertyID),
			})
			if err != nil {
				return fmt.Errorf("failed to count conversations: %w", err)
			}
			lim, off := pageToLimitOffset(filters.Limit, filters.Page)
			rows, err := q.ListConversationsForUser(ctx, messagingdb.ListConversationsForUserParams{
				TenantID:         pgconv.IDToPgUUID(tenantID),
				UserID:           pgconv.IDToPgUUID(userID),
				IncludeUnclaimed: filters.IncludeUnclaimedSupport,
				Status:           nargStatus(filters.Status),
				Ctype:            nargType(filters.Type),
				PropertyID:       pgconv.IDPtrToPgUUID(filters.PropertyID),
				Lim:              lim,
				Off:              off,
			})
			if err != nil {
				return fmt.Errorf("failed to get conversations: %w", err)
			}
			conversations, err = convsToDomain(rows)
			return err
		})
	if err != nil {
		return nil, 0, err
	}
	return conversations, total, nil
}

// Update saves a conversation's mutable fields.
func (r *ConversationRepository) Update(ctx context.Context, conv *domain.Conversation) error {
	conv.UpdatedAt = time.Now().UTC()
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			meta, err := metaToJSON(conv.Metadata)
			if err != nil {
				return err
			}
			if err := messagingsqlc.NewQuerier(tx).UpdateConversation(ctx, messagingdb.UpdateConversationParams{
				ID:            pgconv.IDToPgUUID(conv.ID),
				Subject:       pgconv.PgText(conv.Subject),
				Type:          string(conv.Type),
				Status:        string(conv.Status),
				PropertyID:    pgconv.IDPtrToPgUUID(conv.PropertyID),
				ContextType:   pgconv.PgTextFromPtr(conv.ContextType),
				ContextID:     pgconv.IDPtrToPgUUID(conv.ContextID),
				LastMessageAt: pgconv.PgTimestamptzPtr(conv.LastMessageAt),
				MessageCount:  int32(conv.MessageCount),
				Metadata:      meta,
				UpdatedAt:     pgconv.PgTimestamptz(conv.UpdatedAt),
				DeletedAt:     pgconv.PgTimestamptzPtr(conv.DeletedAt),
				UpdatedBy:     pgconv.IDOrNull(conv.UpdatedBy),
				Version:       int32(conv.Version),
			}); err != nil {
				return fmt.Errorf("failed to update conversation: %w", err)
			}
			return nil
		})
}

// Delete soft-deletes a conversation with tenant isolation.
func (r *ConversationRepository) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := messagingsqlc.NewQuerier(tx).SoftDeleteConversation(ctx, messagingdb.SoftDeleteConversationParams{
				DeletedAt: pgconv.PgTimestamptz(time.Now().UTC()),
				ID:        pgconv.IDToPgUUID(id),
				TenantID:  pgconv.IDToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("failed to delete conversation: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("conversation_not_found", "Conversation not found or already deleted")
			}
			return nil
		})
}

// AddParticipant adds a participant to a conversation.
func (r *ConversationRepository) AddParticipant(ctx context.Context, participant *domain.Participant) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if participant.JoinedAt.IsZero() {
				participant.JoinedAt = time.Now().UTC()
			}
			if err := messagingsqlc.NewQuerier(tx).AddParticipant(ctx, messagingdb.AddParticipantParams{
				ID:              pgconv.IDToPgUUID(participant.ID),
				ConversationID:  pgconv.IDToPgUUID(participant.ConversationID),
				UserID:          pgconv.IDToPgUUID(participant.UserID),
				ParticipantType: string(participant.ParticipantType),
				Role:            string(participant.Role),
				LastReadAt:      pgconv.PgTimestamptzPtr(participant.LastReadAt),
				IsMuted:         participant.IsMuted,
				UnreadCount:     int32(participant.UnreadCount),
				JoinedAt:        pgconv.PgTimestamptz(participant.JoinedAt),
				LeftAt:          pgconv.PgTimestamptzPtr(participant.LeftAt),
			}); err != nil {
				return fmt.Errorf("failed to add participant: %w", err)
			}
			return nil
		})
}

// RemoveParticipant marks a participant as left from a conversation.
func (r *ConversationRepository) RemoveParticipant(ctx context.Context, conversationID, userID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := messagingsqlc.NewQuerier(tx).RemoveParticipant(ctx, messagingdb.RemoveParticipantParams{
				LeftAt:         pgconv.PgTimestamptz(time.Now().UTC()),
				ConversationID: pgconv.IDToPgUUID(conversationID),
				UserID:         pgconv.IDToPgUUID(userID),
			})
			if err != nil {
				return fmt.Errorf("failed to remove participant: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("participant_not_found", "Participant not found or already left")
			}
			return nil
		})
}

// GetParticipants retrieves all active participants of a conversation.
func (r *ConversationRepository) GetParticipants(ctx context.Context, conversationID sharedDomain.ID) ([]domain.Participant, error) {
	var participants []domain.Participant
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := messagingsqlc.NewQuerier(tx).GetParticipants(ctx, pgconv.IDToPgUUID(conversationID))
			if err != nil {
				return fmt.Errorf("failed to get participants: %w", err)
			}
			participants = make([]domain.Participant, 0, len(rows))
			for _, row := range rows {
				participants = append(participants, *partToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return participants, nil
}

// GetParticipant retrieves a specific active participant.
func (r *ConversationRepository) GetParticipant(ctx context.Context, conversationID, userID sharedDomain.ID) (*domain.Participant, error) {
	var out *domain.Participant
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := messagingsqlc.NewQuerier(tx).GetParticipant(ctx, messagingdb.GetParticipantParams{
				ConversationID: pgconv.IDToPgUUID(conversationID), UserID: pgconv.IDToPgUUID(userID),
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewDomainError("participant_not_found", "Participant not found")
				}
				return fmt.Errorf("failed to get participant: %w", err)
			}
			out = partToDomain(row)
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateParticipant updates a participant's mutable fields.
func (r *ConversationRepository) UpdateParticipant(ctx context.Context, participant *domain.Participant) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := messagingsqlc.NewQuerier(tx).UpdateParticipant(ctx, messagingdb.UpdateParticipantParams{
				ID:              pgconv.IDToPgUUID(participant.ID),
				ParticipantType: string(participant.ParticipantType),
				Role:            string(participant.Role),
				LastReadAt:      pgconv.PgTimestamptzPtr(participant.LastReadAt),
				IsMuted:         participant.IsMuted,
				UnreadCount:     int32(participant.UnreadCount),
				LeftAt:          pgconv.PgTimestamptzPtr(participant.LeftAt),
			}); err != nil {
				return fmt.Errorf("failed to update participant: %w", err)
			}
			return nil
		})
}

// GetByContext retrieves conversations by context type and ID.
func (r *ConversationRepository) GetByContext(ctx context.Context, tenantID sharedDomain.ID, contextType string, contextID sharedDomain.ID) ([]domain.Conversation, error) {
	var conversations []domain.Conversation
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := messagingsqlc.NewQuerier(tx).GetConversationsByContext(ctx, messagingdb.GetConversationsByContextParams{
				TenantID:    pgconv.IDToPgUUID(tenantID),
				ContextType: pgconv.PgText(contextType),
				ContextID:   pgconv.IDToPgUUID(contextID),
			})
			if err != nil {
				return fmt.Errorf("failed to get conversations by context: %w", err)
			}
			conversations, err = convsToDomain(rows)
			return err
		})
	if err != nil {
		return nil, err
	}
	return conversations, nil
}

// GetByProperty retrieves conversations for a property with tenant isolation.
func (r *ConversationRepository) GetByProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID, filters domain.ConversationFilters) ([]domain.Conversation, int64, error) {
	var conversations []domain.Conversation
	var total int64
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := messagingsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountConversationsByProperty(ctx, messagingdb.CountConversationsByPropertyParams{
				TenantID:   pgconv.IDToPgUUID(tenantID),
				PropertyID: pgconv.IDToPgUUID(propertyID),
				Status:     nargStatus(filters.Status),
				Ctype:      nargType(filters.Type),
			})
			if err != nil {
				return fmt.Errorf("failed to count conversations: %w", err)
			}
			lim, off := pageToLimitOffset(filters.Limit, filters.Page)
			rows, err := q.ListConversationsByProperty(ctx, messagingdb.ListConversationsByPropertyParams{
				TenantID:   pgconv.IDToPgUUID(tenantID),
				PropertyID: pgconv.IDToPgUUID(propertyID),
				Status:     nargStatus(filters.Status),
				Ctype:      nargType(filters.Type),
				Lim:        lim,
				Off:        off,
			})
			if err != nil {
				return fmt.Errorf("failed to get conversations: %w", err)
			}
			conversations, err = convsToDomain(rows)
			return err
		})
	if err != nil {
		return nil, 0, err
	}
	return conversations, total, nil
}

// --- mappers / helpers ------------------------------------------------------------

func convToDomain(r messagingdb.MessagingConversation) (*domain.Conversation, error) {
	c := &domain.Conversation{
		Subject:       pgconv.PgTextVal(r.Subject),
		Type:          domain.ConversationType(r.Type),
		Status:        domain.ConversationStatus(r.Status),
		PropertyID:    pgconv.PgUUIDToIDPtr(r.PropertyID),
		ContextType:   pgconv.PgTextPtr(r.ContextType),
		ContextID:     pgconv.PgUUIDToIDPtr(r.ContextID),
		LastMessageAt: pgconv.TimePtrFromTz(r.LastMessageAt),
		MessageCount:  int(r.MessageCount),
		Version:       int(r.Version),
	}
	c.ID = pgconv.PgUUIDToID(r.ID)
	c.TenantID = pgconv.PgUUIDToID(r.TenantID)
	c.CreatedAt = pgconv.TimeFromTz(r.CreatedAt)
	c.UpdatedAt = pgconv.TimeFromTz(r.UpdatedAt)
	c.DeletedAt = pgconv.TimePtrFromTz(r.DeletedAt)
	c.CreatedBy = pgconv.PgUUIDToID(r.CreatedBy)
	c.UpdatedBy = pgconv.PgUUIDToID(r.UpdatedBy)
	if len(r.Metadata) > 0 {
		var m sharedDomain.JSONMap
		if err := json.Unmarshal(r.Metadata, &m); err != nil {
			return nil, fmt.Errorf("unmarshal conversation metadata: %w", err)
		}
		c.Metadata = m
	}
	return c, nil
}

func convsToDomain(rows []messagingdb.MessagingConversation) ([]domain.Conversation, error) {
	out := make([]domain.Conversation, 0, len(rows))
	for _, row := range rows {
		c, err := convToDomain(row)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, nil
}

func partToDomain(r messagingdb.MessagingConversationParticipant) *domain.Participant {
	return &domain.Participant{
		ID:              pgconv.PgUUIDToID(r.ID),
		ConversationID:  pgconv.PgUUIDToID(r.ConversationID),
		UserID:          pgconv.PgUUIDToID(r.UserID),
		ParticipantType: domain.ParticipantType(r.ParticipantType),
		Role:            domain.ParticipantRole(r.Role),
		LastReadAt:      pgconv.TimePtrFromTz(r.LastReadAt),
		IsMuted:         r.IsMuted,
		UnreadCount:     int(r.UnreadCount),
		JoinedAt:        pgconv.TimeFromTz(r.JoinedAt),
		LeftAt:          pgconv.TimePtrFromTz(r.LeftAt),
	}
}

// metaToJSON marshals a JSONMap to jsonb bytes (nil map ⇒ nil ⇒ SQL NULL, COALESCE'd to '{}').
func metaToJSON(m sharedDomain.JSONMap) ([]byte, error) {
	if m == nil {
		return nil, nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal conversation metadata: %w", err)
	}
	return b, nil
}

// metaArg adapts the jsonb bytes to the interface{} param sqlc emits for the COALESCE'd insert.
func metaArg(b []byte) interface{} {
	if b == nil {
		return nil
	}
	return b
}

func nargStatus(s *domain.ConversationStatus) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgconv.PgText(string(*s))
}

func nargType(t *domain.ConversationType) pgtype.Text {
	if t == nil {
		return pgtype.Text{}
	}
	return pgconv.PgText(string(*t))
}

func pageToLimitOffset(limit, page int) (int32, int32) {
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}
	return int32(limit), int32(offset)
}
