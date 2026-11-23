package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/owner/domain"
	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// CreateMessage creates a new owner message.
func (r *OwnerPortalRepository) CreateMessage(ctx context.Context, message *domain.OwnerMessage) error {
	if err := message.Validate(); err != nil {
		return fmt.Errorf("invalid message: %w", err)
	}
	now := time.Now().UTC()
	if message.CreatedAt.IsZero() {
		message.CreatedAt = now
	}
	message.UpdatedAt = now
	return database.InTenantTx(ctx, r.pilotPool, message.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if err := ownerdb.New(tx).CreateMessage(ctx, ownerdb.CreateMessageParams{
				ID:                pgconv.IDToPgUUID(message.ID),
				OwnerID:           pgconv.IDToPgUUID(message.OwnerID),
				SenderType:        string(message.SenderType),
				SenderID:          pgconv.IDToPgUUID(message.SenderID),
				RecipientType:     string(message.RecipientType),
				RecipientID:       pgconv.IDToPgUUID(message.RecipientID),
				Topic:             pgconv.PgText(message.Topic),
				MessageText:       message.MessageText,
				DeliveryMethod:    pgconv.PgText(string(message.DeliveryMethod)),
				DeliveryStatus:    pgconv.PgText(string(message.DeliveryStatus)),
				Attachments:       jsonOrEmpty(message.Attachments, "[]"),
				RelatedPropertyID: pgconv.IDPtrToPgUUID(message.RelatedPropertyID),
				RelatedTenantID:   pgconv.IDPtrToPgUUID(message.RelatedTenantID),
				ParentMessageID:   pgconv.IDPtrToPgUUID(message.ParentMessageID),
				CreatedAt:         pgconv.PgTimestamptz(message.CreatedAt),
				ReadAt:            pgconv.PgTimestamptzPtr(message.ReadAt),
				DeliveredAt:       pgconv.PgTimestamptzPtr(message.DeliveredAt),
				TenantID:          pgconv.IDToPgUUID(message.TenantID),
				CreatedBy:         pgconv.IDOrNull(message.CreatedBy),
				UpdatedAt:         pgconv.PgTimestamptz(message.UpdatedAt),
				UpdatedBy:         pgconv.IDOrNull(message.UpdatedBy),
			}); err != nil {
				return fmt.Errorf("failed to create message: %w", err)
			}
			return nil
		})
}

// GetMessageByID retrieves a message by ID.
func (r *OwnerPortalRepository) GetMessageByID(ctx context.Context, tenantID, messageID sharedDomain.ID) (*domain.OwnerMessage, error) {
	var result *domain.OwnerMessage
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := ownerdb.New(tx).GetMessageByID(ctx, ownerdb.GetMessageByIDParams{
				ID: pgconv.IDToPgUUID(messageID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if errors.Is(e, pgx.ErrNoRows) {
				return sharedDomain.NewDomainError("message_not_found", "Message not found")
			}
			if e != nil {
				return e
			}
			m := msgFromRow(row)
			result = &m
			return nil
		})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetMessagesByOwner retrieves messages for an owner with filtering.
func (r *OwnerPortalRepository) GetMessagesByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters domain.MessageFilters) (*domain.PaginatedMessages, error) {
	page, limit, offset := calculatePagination(filters.Page, filters.Limit)
	sortDesc := filters.SortOrder != "asc"

	var senderType pgtype.Text
	if filters.SenderType.IsValid() {
		senderType = pgconv.PgText(string(filters.SenderType))
	}
	var propertyID pgtype.UUID
	if filters.PropertyID != nil && !filters.PropertyID.IsEmpty() {
		propertyID = pgconv.IDToPgUUID(*filters.PropertyID)
	}
	var parentID pgtype.UUID
	if filters.ParentID != nil && !filters.ParentID.IsEmpty() {
		parentID = pgconv.IDToPgUUID(*filters.ParentID)
	}

	var total int64
	var out []domain.OwnerMessage
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			q := ownerdb.New(tx)
			n, e := q.CountMessagesByOwner(ctx, ownerdb.CountMessagesByOwnerParams{
				TenantID:          pgconv.IDToPgUUID(tenantID),
				OwnerID:           pgconv.IDToPgUUID(ownerID),
				SenderType:        senderType,
				RelatedPropertyID: propertyID,
				ParentMessageID:   parentID,
				DateFrom:          pgconv.PgTimestamptzPtr(filters.DateFrom),
				DateTo:            pgconv.PgTimestamptzPtr(filters.DateTo),
				Unread:            pgconv.PgBoolPtr(filters.Unread),
			})
			if e != nil {
				return fmt.Errorf("failed to count messages: %w", e)
			}
			total = n
			rows, e := q.ListMessagesByOwner(ctx, ownerdb.ListMessagesByOwnerParams{
				TenantID:          pgconv.IDToPgUUID(tenantID),
				OwnerID:           pgconv.IDToPgUUID(ownerID),
				SenderType:        senderType,
				RelatedPropertyID: propertyID,
				ParentMessageID:   parentID,
				DateFrom:          pgconv.PgTimestamptzPtr(filters.DateFrom),
				DateTo:            pgconv.PgTimestamptzPtr(filters.DateTo),
				Unread:            pgconv.PgBoolPtr(filters.Unread),
				SortBy:            "created_at",
				SortDesc:          sortDesc,
				Lim:               int32(limit),
				Off:               int32(offset),
			})
			if e != nil {
				return fmt.Errorf("failed to get messages: %w", e)
			}
			for _, row := range rows {
				out = append(out, msgFromRow(ownerdb.GetMessageByIDRow(row)))
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return buildPaginatedMessages(out, total, page, limit), nil
}

// UpdateMessage updates an existing message.
func (r *OwnerPortalRepository) UpdateMessage(ctx context.Context, message *domain.OwnerMessage) error {
	if err := message.Validate(); err != nil {
		return fmt.Errorf("invalid message: %w", err)
	}
	message.UpdatedAt = time.Now().UTC()
	return database.InTenantTx(ctx, r.pilotPool, message.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := ownerdb.New(tx).UpdateMessage(ctx, ownerdb.UpdateMessageParams{
				ID:                pgconv.IDToPgUUID(message.ID),
				SenderType:        string(message.SenderType),
				SenderID:          pgconv.IDToPgUUID(message.SenderID),
				RecipientType:     string(message.RecipientType),
				RecipientID:       pgconv.IDToPgUUID(message.RecipientID),
				Topic:             pgconv.PgText(message.Topic),
				MessageText:       message.MessageText,
				DeliveryMethod:    pgconv.PgText(string(message.DeliveryMethod)),
				DeliveryStatus:    pgconv.PgText(string(message.DeliveryStatus)),
				Attachments:       jsonOrEmpty(message.Attachments, "[]"),
				RelatedPropertyID: pgconv.IDPtrToPgUUID(message.RelatedPropertyID),
				RelatedTenantID:   pgconv.IDPtrToPgUUID(message.RelatedTenantID),
				ParentMessageID:   pgconv.IDPtrToPgUUID(message.ParentMessageID),
				ReadAt:            pgconv.PgTimestamptzPtr(message.ReadAt),
				DeliveredAt:       pgconv.PgTimestamptzPtr(message.DeliveredAt),
				UpdatedAt:         pgconv.PgTimestamptz(message.UpdatedAt),
				UpdatedBy:         pgconv.IDOrNull(message.UpdatedBy),
				TenantID:          pgconv.IDToPgUUID(message.TenantID),
			}); err != nil {
				return fmt.Errorf("failed to update message: %w", err)
			}
			return nil
		})
}

// DeleteMessage deletes a message by ID.
func (r *OwnerPortalRepository) DeleteMessage(ctx context.Context, tenantID, messageID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := ownerdb.New(tx).DeleteMessage(ctx, ownerdb.DeleteMessageParams{
				ID: pgconv.IDToPgUUID(messageID), TenantID: pgconv.IDToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("failed to delete message: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("message_not_found", "Message not found")
			}
			return nil
		})
}

// MarkMessageAsRead marks a message as read.
func (r *OwnerPortalRepository) MarkMessageAsRead(ctx context.Context, tenantID, messageID sharedDomain.ID) error {
	now := time.Now().UTC()
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := ownerdb.New(tx).MarkMessageAsRead(ctx, ownerdb.MarkMessageAsReadParams{
				ID: pgconv.IDToPgUUID(messageID), TenantID: pgconv.IDToPgUUID(tenantID),
				ReadAt: pgconv.PgTimestamptz(now),
			})
			if err != nil {
				return fmt.Errorf("failed to mark message as read: %w", err)
			}
			if n == 0 {
				return sharedDomain.NewDomainError("message_not_found", "Message not found or already read")
			}
			return nil
		})
}

// GetUnreadMessageCount returns the count of unread messages for an owner.
func (r *OwnerPortalRepository) GetUnreadMessageCount(ctx context.Context, tenantID, ownerID sharedDomain.ID) (int64, error) {
	var count int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, e := ownerdb.New(tx).CountUnreadMessages(ctx, ownerdb.CountUnreadMessagesParams{
				TenantID: pgconv.IDToPgUUID(tenantID), OwnerID: pgconv.IDToPgUUID(ownerID),
			})
			count = n
			return e
		})
	if err != nil {
		return 0, fmt.Errorf("failed to count unread messages: %w", err)
	}
	return count, nil
}

// GetMessageThread retrieves all messages in a thread (replies only, not parent).
func (r *OwnerPortalRepository) GetMessageThread(ctx context.Context, tenantID, parentMessageID sharedDomain.ID) ([]domain.OwnerMessage, error) {
	var messages []domain.OwnerMessage
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, e := ownerdb.New(tx).GetMessageThread(ctx, ownerdb.GetMessageThreadParams{
				TenantID: pgconv.IDToPgUUID(tenantID), ParentMessageID: pgconv.IDToPgUUID(parentMessageID),
			})
			if e != nil {
				return e
			}
			for _, row := range rows {
				messages = append(messages, msgFromRow(ownerdb.GetMessageByIDRow(row)))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get message thread: %w", err)
	}
	return messages, nil
}
