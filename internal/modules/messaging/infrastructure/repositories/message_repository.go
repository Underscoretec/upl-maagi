package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/messaging/domain"
	messagingsqlc "maagi/internal/modules/messaging/infrastructure/sqlc"
	messagingdb "maagi/internal/modules/messaging/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// MessageRepository implements domain.MessageRepository via sqlc on the pgx pilot pool.
type MessageRepository struct {
	pool *pgxpool.Pool
}

// NewMessageRepository creates a new sqlc/pgx-backed MessageRepository.
func NewMessageRepository(pool *pgxpool.Pool) domain.MessageRepository {
	return &MessageRepository{pool: pool}
}

func msgToDomain(r messagingdb.MessagingMessage) (*domain.Message, error) {
	m := &domain.Message{
		ID:             pgconv.PgUUIDToID(r.ID),
		ConversationID: pgconv.PgUUIDToID(r.ConversationID),
		SenderID:       pgconv.PgUUIDToIDPtr(r.SenderID),
		SenderType:     domain.SenderType(r.SenderType),
		Content:        r.Content,
		ContentType:    domain.ContentType(r.ContentType),
		IsDeleted:      r.IsDeleted,
		DeletedAt:      pgconv.TimePtrFromTz(r.DeletedAt),
		CreatedAt:      pgconv.TimeFromTz(r.CreatedAt),
		UpdatedAt:      pgconv.TimeFromTz(r.UpdatedAt),
	}
	if err := jsonbUnmarshal(r.Attachments, &m.Attachments); err != nil {
		return nil, fmt.Errorf("unmarshal attachments: %w", err)
	}
	if err := jsonbUnmarshal(r.Metadata, &m.Metadata); err != nil {
		return nil, fmt.Errorf("unmarshal message metadata: %w", err)
	}
	return m, nil
}

// Create inserts a message and, in the same tx, bumps the conversation's
// last_message_at/message_count and increments unread_count for other participants.
func (r *MessageRepository) Create(ctx context.Context, msg *domain.Message) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			now := time.Now().UTC()
			if msg.CreatedAt.IsZero() {
				msg.CreatedAt = now
			}
			msg.UpdatedAt = now
			att, err := jsonbMarshal(len(msg.Attachments) == 0, msg.Attachments)
			if err != nil {
				return err
			}
			meta, err := jsonbMarshal(len(msg.Metadata) == 0, msg.Metadata)
			if err != nil {
				return err
			}
			q := messagingsqlc.NewQuerier(tx)
			if err := q.CreateMessage(ctx, messagingdb.CreateMessageParams{
				ID:             pgconv.IDToPgUUID(msg.ID),
				ConversationID: pgconv.IDToPgUUID(msg.ConversationID),
				SenderID:       pgconv.IDPtrToPgUUID(msg.SenderID),
				SenderType:     string(msg.SenderType),
				Content:        msg.Content,
				ContentType:    string(msg.ContentType),
				Attachments:    att,
				Metadata:       meta,
				IsDeleted:      msg.IsDeleted,
				DeletedAt:      pgconv.PgTimestamptzPtr(msg.DeletedAt),
				CreatedAt:      pgconv.PgTimestamptz(msg.CreatedAt),
				UpdatedAt:      pgconv.PgTimestamptz(msg.UpdatedAt),
			}); err != nil {
				return fmt.Errorf("failed to create message: %w", err)
			}
			if err := q.BumpConversationOnMessage(ctx, messagingdb.BumpConversationOnMessageParams{
				Ts:             pgconv.PgTimestamptz(now),
				ConversationID: pgconv.IDToPgUUID(msg.ConversationID),
			}); err != nil {
				return fmt.Errorf("failed to update conversation: %w", err)
			}
			if msg.SenderID != nil {
				if err := q.IncrementUnreadForOthers(ctx, messagingdb.IncrementUnreadForOthersParams{
					ConversationID: pgconv.IDToPgUUID(msg.ConversationID),
					SenderID:       pgconv.IDToPgUUID(*msg.SenderID),
				}); err != nil {
					return fmt.Errorf("failed to update unread counts: %w", err)
				}
			}
			return nil
		})
}

// GetByID retrieves a non-deleted message by ID.
func (r *MessageRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Message, error) {
	var out *domain.Message
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := messagingsqlc.NewQuerier(tx).GetMessageByID(ctx, pgconv.IDToPgUUID(id))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return sharedDomain.NewDomainError("message_not_found", "Message not found")
				}
				return fmt.Errorf("failed to get message: %w", err)
			}
			m, err := msgToDomain(row)
			if err != nil {
				return err
			}
			out = m
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetByConversation returns messages (newest first) for a conversation with offset pagination + total.
func (r *MessageRepository) GetByConversation(ctx context.Context, conversationID sharedDomain.ID, pagination domain.Pagination) ([]domain.Message, int64, error) {
	var messages []domain.Message
	var total int64
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := messagingsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountMessagesByConversation(ctx, pgconv.IDToPgUUID(conversationID))
			if err != nil {
				return fmt.Errorf("failed to count messages: %w", err)
			}
			offset := pagination.Offset()
			if offset < 0 {
				offset = 0
			}
			rows, err := q.ListMessagesByConversation(ctx, messagingdb.ListMessagesByConversationParams{
				ConversationID: pgconv.IDToPgUUID(conversationID),
				Lim:            int32(pagination.Limit),
				Off:            int32(offset),
			})
			if err != nil {
				return fmt.Errorf("failed to get messages: %w", err)
			}
			messages = make([]domain.Message, 0, len(rows))
			for _, row := range rows {
				m, err := msgToDomain(row)
				if err != nil {
					return err
				}
				messages = append(messages, *m)
			}
			return nil
		})
	if err != nil {
		return nil, 0, err
	}
	return messages, total, nil
}

// Update saves a message's mutable fields.
func (r *MessageRepository) Update(ctx context.Context, msg *domain.Message) error {
	msg.UpdatedAt = time.Now().UTC()
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			att, err := jsonbMarshal(len(msg.Attachments) == 0, msg.Attachments)
			if err != nil {
				return err
			}
			meta, err := jsonbMarshal(len(msg.Metadata) == 0, msg.Metadata)
			if err != nil {
				return err
			}
			if err := messagingsqlc.NewQuerier(tx).UpdateMessage(ctx, messagingdb.UpdateMessageParams{
				ID:          pgconv.IDToPgUUID(msg.ID),
				Content:     msg.Content,
				ContentType: string(msg.ContentType),
				Attachments: att,
				Metadata:    meta,
				IsDeleted:   msg.IsDeleted,
				DeletedAt:   pgconv.PgTimestamptzPtr(msg.DeletedAt),
				UpdatedAt:   pgconv.PgTimestamptz(msg.UpdatedAt),
			}); err != nil {
				return fmt.Errorf("failed to update message: %w", err)
			}
			return nil
		})
}

// Delete soft-deletes a message.
func (r *MessageRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := messagingsqlc.NewQuerier(tx).SoftDeleteMessage(ctx, messagingdb.SoftDeleteMessageParams{
				Ts: pgconv.PgTimestamptz(time.Now().UTC()),
				ID: pgconv.IDToPgUUID(id),
			})
			if err != nil {
				return fmt.Errorf("failed to delete message: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("message_not_found", "Message not found or already deleted")
			}
			return nil
		})
}

// MarkAsRead resets the participant's unread_count and stamps last_read_at.
func (r *MessageRepository) MarkAsRead(ctx context.Context, conversationID, userID, upToMessageID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := messagingsqlc.NewQuerier(tx).MarkMessagesRead(ctx, messagingdb.MarkMessagesReadParams{
				Ts:             pgconv.PgTimestamptz(time.Now().UTC()),
				ConversationID: pgconv.IDToPgUUID(conversationID),
				UserID:         pgconv.IDToPgUUID(userID),
			})
			if err != nil {
				return fmt.Errorf("failed to update read status: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("participant_not_found", "Participant not found in conversation")
			}
			return nil
		})
}

// GetUnreadCounts returns per-conversation unread counts for a user within a tenant.
func (r *MessageRepository) GetUnreadCounts(ctx context.Context, userID, tenantID sharedDomain.ID) (map[sharedDomain.ID]int, error) {
	result := make(map[sharedDomain.ID]int)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := messagingsqlc.NewQuerier(tx).GetUnreadCountsForUser(ctx, messagingdb.GetUnreadCountsForUserParams{
				UserID:   pgconv.IDToPgUUID(userID),
				TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("failed to get unread counts: %w", err)
			}
			for _, row := range rows {
				cid, err := sharedDomain.ParseID(row.ConversationID)
				if err != nil {
					return fmt.Errorf("parse conversation_id: %w", err)
				}
				result[cid] = int(row.UnreadCount)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetLatestMessage returns the newest non-deleted message in a conversation, or nil if none.
func (r *MessageRepository) GetLatestMessage(ctx context.Context, conversationID sharedDomain.ID) (*domain.Message, error) {
	var out *domain.Message
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := messagingsqlc.NewQuerier(tx).GetLatestMessage(ctx, pgconv.IDToPgUUID(conversationID))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil // no messages yet is not an error
				}
				return fmt.Errorf("failed to get latest message: %w", err)
			}
			m, err := msgToDomain(row)
			if err != nil {
				return err
			}
			out = m
			return nil
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CountByConversation counts non-deleted messages in a conversation.
func (r *MessageRepository) CountByConversation(ctx context.Context, conversationID sharedDomain.ID) (int64, error) {
	var count int64
	err := database.InTenantTx(ctx, r.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var err error
			count, err = messagingsqlc.NewQuerier(tx).CountMessagesByConversation(ctx, pgconv.IDToPgUUID(conversationID))
			return err
		})
	if err != nil {
		return 0, fmt.Errorf("failed to count messages: %w", err)
	}
	return count, nil
}
