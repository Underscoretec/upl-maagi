package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	userDomain "maagi/internal/modules/user/domain"
	usersqlc "maagi/internal/modules/user/infrastructure/sqlc"
	userdb "maagi/internal/modules/user/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// UserCommunicationRepository is the sqlc-on-pgx implementation over the pilot
// pool. identity.user_communications is FORCE row-level security → every
// query runs inside runInTenantTx via usersqlc.NewQuerier(tx). jsonb fields
// (variables, attachments, metadata) round-trip via encoding/json; text[] fields
// (cc_addresses, bcc_addresses, tags) map to []string (pgx native).
type UserCommunicationRepository struct {
	pool *pgxpool.Pool
}

// NewUserCommunicationRepository creates a sqlc-on-pgx user communication repository.
func NewUserCommunicationRepository(pool *pgxpool.Pool) *UserCommunicationRepository {
	return &UserCommunicationRepository{pool: pool}
}

func communicationRowToDomain(r userdb.IdentityUserCommunication) (*userDomain.UserCommunication, error) {
	c := &userDomain.UserCommunication{
		UserID:        pgUUIDToID(r.UserID),
		Type:          userDomain.CommunicationType(r.Type),
		Channel:       userDomain.Channel(r.Channel),
		Direction:     userDomain.Direction(r.Direction),
		Status:        userDomain.MessageStatus(r.Status),
		Subject:       pgTextVal(r.Subject),
		Content:       pgTextVal(r.Content),
		Template:      pgTextVal(r.Template),
		FromAddress:   pgTextVal(r.FromAddress),
		ToAddress:     r.ToAddress,
		CCAddresses:   r.CcAddresses,
		BCCAddresses:  r.BccAddresses,
		PropertyID:    pgUUIDToIDPtr(r.PropertyID),
		LeaseID:       pgUUIDToIDPtr(r.LeaseID),
		WorkOrderID:   pgUUIDToIDPtr(r.WorkOrderID),
		InvoiceID:     pgUUIDToIDPtr(r.InvoiceID),
		SentAt:        timePtrFromTz(r.SentAt),
		DeliveredAt:   timePtrFromTz(r.DeliveredAt),
		ReadAt:        timePtrFromTz(r.ReadAt),
		ClickedAt:     timePtrFromTz(r.ClickedAt),
		BouncedAt:     timePtrFromTz(r.BouncedAt),
		FailureReason: pgTextVal(r.FailureReason),
		RetryCount:    pgInt4Val(r.RetryCount),
		MaxRetries:    pgInt4Val(r.MaxRetries),
		NextRetryAt:   timePtrFromTz(r.NextRetryAt),
		ThreadID:      pgTextVal(r.ThreadID),
		ParentID:      pgUUIDToIDPtr(r.ParentID),
		Priority:      userDomain.Priority(pgTextVal(r.Priority)),
		Tags:          r.Tags,
		ExternalID:    pgTextVal(r.ExternalID),
		ProviderID:    pgTextVal(r.ProviderID),
		ProviderType:  pgTextVal(r.ProviderType),
	}
	c.ID = pgUUIDToID(r.ID)
	c.TenantID = pgUUIDToID(r.TenantID)
	c.CreatedAt = timeFromPg(r.CreatedAt)
	c.UpdatedAt = timeFromPg(r.UpdatedAt)
	c.CreatedBy = pgUUIDToID(r.CreatedBy)
	c.UpdatedBy = pgUUIDToID(r.UpdatedBy)
	if err := unmarshalJSON(r.Variables, &c.Variables); err != nil {
		return nil, fmt.Errorf("variables: %w", err)
	}
	if err := unmarshalJSON(r.Attachments, &c.Attachments); err != nil {
		return nil, fmt.Errorf("attachments: %w", err)
	}
	if err := unmarshalJSON(r.Metadata, &c.Metadata); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	return c, nil
}

func rowsToCommunications(rows []userdb.IdentityUserCommunication) ([]*userDomain.UserCommunication, error) {
	out := make([]*userDomain.UserCommunication, 0, len(rows))
	for i := range rows {
		m, err := communicationRowToDomain(rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

func (r *UserCommunicationRepository) Create(ctx context.Context, c *userDomain.UserCommunication) error {
	variables, err := marshalJSON(c.Variables)
	if err != nil {
		return fmt.Errorf("variables: %w", err)
	}
	attachments, err := marshalJSON(c.Attachments)
	if err != nil {
		return fmt.Errorf("attachments: %w", err)
	}
	metadata, err := marshalJSON(c.Metadata)
	if err != nil {
		return fmt.Errorf("metadata: %w", err)
	}
	createdAt := c.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := c.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	params := userdb.CreateUserCommunicationParams{
		ID:            idToPgUUID(c.ID),
		TenantID:      idToPgUUID(c.TenantID),
		CreatedAt:     pgTimestamptz(createdAt),
		UpdatedAt:     pgTimestamptz(updatedAt),
		CreatedBy:     idToPgUUID(c.CreatedBy),
		UpdatedBy:     idToPgUUID(c.UpdatedBy),
		UserID:        idToPgUUID(c.UserID),
		Type:          string(c.Type),
		Channel:       string(c.Channel),
		Direction:     string(c.Direction),
		Status:        string(c.Status),
		Subject:       pgTextPtrEmpty(c.Subject),
		Content:       pgTextPtrEmpty(c.Content),
		Template:      pgTextPtrEmpty(c.Template),
		Variables:     variables,
		FromAddress:   pgTextPtrEmpty(c.FromAddress),
		ToAddress:     c.ToAddress,
		CcAddresses:   []string(c.CCAddresses),
		BccAddresses:  []string(c.BCCAddresses),
		PropertyID:    idPtrToPgUUID(c.PropertyID),
		LeaseID:       idPtrToPgUUID(c.LeaseID),
		WorkOrderID:   idPtrToPgUUID(c.WorkOrderID),
		InvoiceID:     idPtrToPgUUID(c.InvoiceID),
		SentAt:        pgTimestamptzPtr(c.SentAt),
		DeliveredAt:   pgTimestamptzPtr(c.DeliveredAt),
		ReadAt:        pgTimestamptzPtr(c.ReadAt),
		ClickedAt:     pgTimestamptzPtr(c.ClickedAt),
		BouncedAt:     pgTimestamptzPtr(c.BouncedAt),
		FailureReason: pgTextPtrEmpty(c.FailureReason),
		RetryCount:    pgInt4(c.RetryCount),
		MaxRetries:    pgInt4(c.MaxRetries),
		NextRetryAt:   pgTimestamptzPtr(c.NextRetryAt),
		ThreadID:      pgTextPtrEmpty(c.ThreadID),
		ParentID:      idPtrToPgUUID(c.ParentID),
		Priority:      pgText(string(c.Priority)),
		Attachments:   attachments,
		Tags:          []string(c.Tags),
		Metadata:      metadata,
		ExternalID:    pgTextPtrEmpty(c.ExternalID),
		ProviderID:    pgTextPtrEmpty(c.ProviderID),
		ProviderType:  pgTextPtrEmpty(c.ProviderType),
	}
	err = runInTenantTx(ctx, r.pool, c.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).CreateUserCommunication(ctx, params)
	})
	if err != nil {
		return fmt.Errorf("failed to create user communication: %w", err)
	}
	return nil
}

func (r *UserCommunicationRepository) GetByID(ctx context.Context, id, tenantID domain.ID) (*userDomain.UserCommunication, error) {
	var out *userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetCommunicationByID(ctx, userdb.GetCommunicationByIDParams{
			ID:       idToPgUUID(id),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			out, e = communicationRowToDomain(rows[0])
		}
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get communication: %w", err)
	}
	if out == nil {
		return nil, fmt.Errorf("communication not found")
	}
	return out, nil
}

func (r *UserCommunicationRepository) Update(ctx context.Context, c *userDomain.UserCommunication) error {
	variables, err := marshalJSON(c.Variables)
	if err != nil {
		return fmt.Errorf("variables: %w", err)
	}
	attachments, err := marshalJSON(c.Attachments)
	if err != nil {
		return fmt.Errorf("attachments: %w", err)
	}
	metadata, err := marshalJSON(c.Metadata)
	if err != nil {
		return fmt.Errorf("metadata: %w", err)
	}
	params := userdb.UpdateUserCommunicationParams{
		UpdatedAt:     pgTimestamptz(time.Now().UTC()),
		UpdatedBy:     idToPgUUID(c.UpdatedBy),
		UserID:        idToPgUUID(c.UserID),
		Type:          string(c.Type),
		Channel:       string(c.Channel),
		Direction:     string(c.Direction),
		Status:        string(c.Status),
		Subject:       pgTextPtrEmpty(c.Subject),
		Content:       pgTextPtrEmpty(c.Content),
		Template:      pgTextPtrEmpty(c.Template),
		Variables:     variables,
		FromAddress:   pgTextPtrEmpty(c.FromAddress),
		ToAddress:     c.ToAddress,
		CcAddresses:   []string(c.CCAddresses),
		BccAddresses:  []string(c.BCCAddresses),
		PropertyID:    idPtrToPgUUID(c.PropertyID),
		LeaseID:       idPtrToPgUUID(c.LeaseID),
		WorkOrderID:   idPtrToPgUUID(c.WorkOrderID),
		InvoiceID:     idPtrToPgUUID(c.InvoiceID),
		SentAt:        pgTimestamptzPtr(c.SentAt),
		DeliveredAt:   pgTimestamptzPtr(c.DeliveredAt),
		ReadAt:        pgTimestamptzPtr(c.ReadAt),
		ClickedAt:     pgTimestamptzPtr(c.ClickedAt),
		BouncedAt:     pgTimestamptzPtr(c.BouncedAt),
		FailureReason: pgTextPtrEmpty(c.FailureReason),
		RetryCount:    pgInt4(c.RetryCount),
		MaxRetries:    pgInt4(c.MaxRetries),
		NextRetryAt:   pgTimestamptzPtr(c.NextRetryAt),
		ThreadID:      pgTextPtrEmpty(c.ThreadID),
		ParentID:      idPtrToPgUUID(c.ParentID),
		Priority:      pgText(string(c.Priority)),
		Attachments:   attachments,
		Tags:          []string(c.Tags),
		Metadata:      metadata,
		ExternalID:    pgTextPtrEmpty(c.ExternalID),
		ProviderID:    pgTextPtrEmpty(c.ProviderID),
		ProviderType:  pgTextPtrEmpty(c.ProviderType),
		ID:            idToPgUUID(c.ID),
		TenantID:      idToPgUUID(c.TenantID),
	}
	var affected int64
	err = runInTenantTx(ctx, r.pool, c.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).UpdateUserCommunication(ctx, params)
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to update communication: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("communication not found")
	}
	return nil
}

func (r *UserCommunicationRepository) Delete(ctx context.Context, id, tenantID domain.ID) error {
	var affected int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).DeleteUserCommunication(ctx, userdb.DeleteUserCommunicationParams{
			ID:       idToPgUUID(id),
			TenantID: idToPgUUID(tenantID),
		})
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to delete communication: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("communication not found")
	}
	return nil
}

func (r *UserCommunicationRepository) GetByUserID(ctx context.Context, userID, tenantID domain.ID, limit, offset int) ([]*userDomain.UserCommunication, error) {
	var out []*userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetCommunicationsByUserID(ctx, userdb.GetCommunicationsByUserIDParams{
			UserID:   idToPgUUID(userID),
			TenantID: idToPgUUID(tenantID),
			Limit:    int32(limit),
			Offset:   int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToCommunications(rows)
		return e
	})
	return out, err
}

func (r *UserCommunicationRepository) GetByStatus(ctx context.Context, status userDomain.MessageStatus, tenantID domain.ID, limit, offset int) ([]*userDomain.UserCommunication, error) {
	var out []*userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetCommunicationsByStatus(ctx, userdb.GetCommunicationsByStatusParams{
			Status:   string(status),
			TenantID: idToPgUUID(tenantID),
			Limit:    int32(limit),
			Offset:   int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToCommunications(rows)
		return e
	})
	return out, err
}

func (r *UserCommunicationRepository) GetByChannel(ctx context.Context, channel userDomain.Channel, tenantID domain.ID, limit, offset int) ([]*userDomain.UserCommunication, error) {
	var out []*userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetCommunicationsByChannel(ctx, userdb.GetCommunicationsByChannelParams{
			Channel:  string(channel),
			TenantID: idToPgUUID(tenantID),
			Limit:    int32(limit),
			Offset:   int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToCommunications(rows)
		return e
	})
	return out, err
}

func (r *UserCommunicationRepository) GetByType(ctx context.Context, communicationType userDomain.CommunicationType, tenantID domain.ID, limit, offset int) ([]*userDomain.UserCommunication, error) {
	var out []*userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetCommunicationsByType(ctx, userdb.GetCommunicationsByTypeParams{
			Type:     string(communicationType),
			TenantID: idToPgUUID(tenantID),
			Limit:    int32(limit),
			Offset:   int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToCommunications(rows)
		return e
	})
	return out, err
}

func (r *UserCommunicationRepository) GetByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID, limit, offset int) ([]*userDomain.UserCommunication, error) {
	var out []*userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetCommunicationsByDateRange(ctx, userdb.GetCommunicationsByDateRangeParams{
			CreatedAt:   pgTimestamptz(startDate),
			CreatedAt_2: pgTimestamptz(endDate),
			TenantID:    idToPgUUID(tenantID),
			Limit:       int32(limit),
			Offset:      int32(offset),
		})
		if e != nil {
			return e
		}
		out, e = rowsToCommunications(rows)
		return e
	})
	return out, err
}

func (r *UserCommunicationRepository) GetByThreadID(ctx context.Context, threadID string, tenantID domain.ID) ([]*userDomain.UserCommunication, error) {
	var out []*userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetCommunicationsByThreadID(ctx, userdb.GetCommunicationsByThreadIDParams{
			ThreadID: pgText(threadID),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToCommunications(rows)
		return e
	})
	return out, err
}

func (r *UserCommunicationRepository) GetReplies(ctx context.Context, parentID, tenantID domain.ID) ([]*userDomain.UserCommunication, error) {
	var out []*userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetCommunicationReplies(ctx, userdb.GetCommunicationRepliesParams{
			ParentID: idToPgUUID(parentID),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToCommunications(rows)
		return e
	})
	return out, err
}

func (r *UserCommunicationRepository) GetPendingRetries(ctx context.Context, tenantID domain.ID) ([]*userDomain.UserCommunication, error) {
	var out []*userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetPendingRetryCommunications(ctx, userdb.GetPendingRetryCommunicationsParams{
			Status:      string(userDomain.MessageStatusPending),
			NextRetryAt: pgTimestamptz(time.Now().UTC()),
			TenantID:    idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToCommunications(rows)
		return e
	})
	return out, err
}

func (r *UserCommunicationRepository) GetFailedCommunications(ctx context.Context, tenantID domain.ID, since time.Time) ([]*userDomain.UserCommunication, error) {
	var out []*userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetFailedCommunications(ctx, userdb.GetFailedCommunicationsParams{
			UpdatedAt: pgTimestamptz(since),
			TenantID:  idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToCommunications(rows)
		return e
	})
	return out, err
}

func (r *UserCommunicationRepository) GetUndeliveredCommunications(ctx context.Context, tenantID domain.ID, olderThan time.Time) ([]*userDomain.UserCommunication, error) {
	var out []*userDomain.UserCommunication
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetUndeliveredCommunications(ctx, userdb.GetUndeliveredCommunicationsParams{
			CreatedAt: pgTimestamptz(olderThan),
			TenantID:  idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		out, e = rowsToCommunications(rows)
		return e
	})
	return out, err
}

// --- aggregations ---

func (r *UserCommunicationRepository) GetDeliveryStats(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	statusCounts := make(map[string]int64)
	var totalCount int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).CountCommunicationsByStatusSince(ctx, userdb.CountCommunicationsByStatusSinceParams{
			CreatedAt: pgTimestamptz(period),
			TenantID:  idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			statusCounts[row.Status] = row.Count
			totalCount += row.Count
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get delivery stats: %w", err)
	}
	result := map[string]interface{}{
		"total_communications": totalCount,
		"status_breakdown":     statusCounts,
	}
	if totalCount > 0 {
		delivered := statusCounts["delivered"] + statusCounts["read"] + statusCounts["clicked"]
		result["delivery_rate"] = float64(delivered) / float64(totalCount) * 100
		if statusCounts["delivered"] > 0 {
			result["read_rate"] = float64(statusCounts["read"]+statusCounts["clicked"]) / float64(delivered) * 100
		}
		if statusCounts["read"] > 0 {
			result["click_rate"] = float64(statusCounts["clicked"]) / float64(statusCounts["read"]) * 100
		}
		result["bounce_rate"] = float64(statusCounts["bounced"]) / float64(totalCount) * 100
	}
	return result, nil
}

func (r *UserCommunicationRepository) GetEngagementStats(ctx context.Context, userID, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	statusCounts := make(map[string]int64)
	var totalCount int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).CountCommunicationsByStatusForUserSince(ctx, userdb.CountCommunicationsByStatusForUserSinceParams{
			UserID:    idToPgUUID(userID),
			CreatedAt: pgTimestamptz(period),
			TenantID:  idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			statusCounts[row.Status] = row.Count
			totalCount += row.Count
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get engagement stats: %w", err)
	}
	return map[string]interface{}{
		"total_communications": totalCount,
		"status_breakdown":     statusCounts,
		"engagement_score":     calculateEngagementScore(statusCounts),
	}, nil
}

func (r *UserCommunicationRepository) GetChannelPerformance(ctx context.Context, tenantID domain.ID, period time.Time) (map[string]interface{}, error) {
	channelStats := make(map[string]map[string]int64)
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).CountCommunicationsByChannelStatusSince(ctx, userdb.CountCommunicationsByChannelStatusSinceParams{
			CreatedAt: pgTimestamptz(period),
			TenantID:  idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			if channelStats[row.Channel] == nil {
				channelStats[row.Channel] = make(map[string]int64)
			}
			channelStats[row.Channel][row.Status] = row.Count
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get channel performance: %w", err)
	}
	return map[string]interface{}{"channel_performance": channelStats}, nil
}

func (r *UserCommunicationRepository) MarkAsRead(ctx context.Context, communicationIDs []domain.ID, tenantID domain.ID) error {
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).MarkCommunicationsAsRead(ctx, userdb.MarkCommunicationsAsReadParams{
			ReadAt:   pgTimestamptz(time.Now().UTC()),
			Ids:      idsToPgUUIDs(communicationIDs),
			TenantID: idToPgUUID(tenantID),
		})
	})
	if err != nil {
		return fmt.Errorf("failed to mark communications as read: %w", err)
	}
	return nil
}

func (r *UserCommunicationRepository) MarkAsDelivered(ctx context.Context, communicationIDs []domain.ID, tenantID domain.ID) error {
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).MarkCommunicationsAsDelivered(ctx, userdb.MarkCommunicationsAsDeliveredParams{
			DeliveredAt: pgTimestamptz(time.Now().UTC()),
			Ids:         idsToPgUUIDs(communicationIDs),
			TenantID:    idToPgUUID(tenantID),
		})
	})
	if err != nil {
		return fmt.Errorf("failed to mark communications as delivered: %w", err)
	}
	return nil
}

func (r *UserCommunicationRepository) BulkUpdateStatus(ctx context.Context, communicationIDs []domain.ID, status userDomain.MessageStatus, tenantID domain.ID) error {
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).BulkUpdateCommunicationStatus(ctx, userdb.BulkUpdateCommunicationStatusParams{
			Status:    string(status),
			UpdatedAt: pgTimestamptz(time.Now().UTC()),
			Ids:       idsToPgUUIDs(communicationIDs),
			TenantID:  idToPgUUID(tenantID),
		})
	})
	if err != nil {
		return fmt.Errorf("failed to bulk update status: %w", err)
	}
	return nil
}

func (r *UserCommunicationRepository) DeleteOldCommunications(ctx context.Context, tenantID domain.ID, olderThan time.Time) (int64, error) {
	var affected int64
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).DeleteOldCommunications(ctx, userdb.DeleteOldCommunicationsParams{
			CreatedAt: pgTimestamptz(olderThan),
			TenantID:  idToPgUUID(tenantID),
		})
		affected = n
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to delete old communications: %w", err)
	}
	return affected, nil
}

func (r *UserCommunicationRepository) ArchiveCommunications(ctx context.Context, communicationIDs []domain.ID, tenantID domain.ID) error {
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).ArchiveCommunications(ctx, userdb.ArchiveCommunicationsParams{
			Ids:      idsToPgUUIDs(communicationIDs),
			TenantID: idToPgUUID(tenantID),
		})
	})
	if err != nil {
		return fmt.Errorf("failed to archive communications: %w", err)
	}
	return nil
}

func calculateEngagementScore(statusCounts map[string]int64) float64 {
	total := int64(0)
	for _, count := range statusCounts {
		total += count
	}
	if total == 0 {
		return 0
	}
	score := 0.0
	score += float64(statusCounts["delivered"]) * 1.0
	score += float64(statusCounts["read"]) * 2.0
	score += float64(statusCounts["clicked"]) * 3.0
	score -= float64(statusCounts["bounced"]) * 1.0
	score -= float64(statusCounts["failed"]) * 0.5
	return (score / float64(total)) * 100
}
