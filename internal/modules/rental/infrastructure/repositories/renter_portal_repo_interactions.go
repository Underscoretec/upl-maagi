package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/shared/domain"
)

// GetRenterMessages returns paginated messages (conversations) where the renter
// is a participant. Renter messages live in the messaging schema (conversations +
// conversation_participants + messages), NOT in owner.owner_messages.
func (r *RenterPortalRepository) GetRenterMessages(ctx context.Context, renterUserID, tenantID domain.ID, filters MessageFilters) (*PaginatedRenterMessages, error) {
	page, limit, offset := renterPortalPaginate(filters.Page, filters.Limit)

	whereClause := "c.tenant_id = ? AND cp.user_id = ?"
	args := []interface{}{tenantID, renterUserID}
	if filters.Unread {
		whereClause += " AND cp.unread_count > 0"
	}

	type msgRow struct {
		MessageID     string     `db:"message_id"`
		SenderType    string     `db:"sender_type"`
		SenderID      string     `db:"sender_id"`
		RecipientType string     `db:"recipient_type"`
		RecipientID   string     `db:"recipient_id"`
		Topic         *string    `db:"topic"`
		MessageText   string     `db:"message_text"`
		PropertyID    *string    `db:"property_id"`
		ReadAt        *time.Time `db:"read_at"`
		CreatedAt     time.Time  `db:"created_at"`
	}

	var total int64
	var rows []msgRow
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		var e error
		countSQL := fmt.Sprintf(`
			SELECT COUNT(*)
			FROM messaging.conversations c
			JOIN messaging.conversation_participants cp ON cp.conversation_id = c.id
			WHERE %s AND c.deleted_at IS NULL
		`, whereClause)
		if total, e = portalScalar[int64](ctx, tx, countSQL, args...); e != nil {
			return fmt.Errorf("failed to count messages: %w", e)
		}
		querySQL := fmt.Sprintf(`
			SELECT
				c.id::text                                                     AS message_id,
				COALESCE(lm.sender_type, 'system')                            AS sender_type,
				COALESCE(lm.sender_id::text, '')                              AS sender_id,
				''                                                             AS recipient_type,
				''                                                             AS recipient_id,
				c.subject                                                      AS topic,
				COALESCE(lm.content, c.subject)                               AS message_text,
				c.property_id::text                                            AS property_id,
				cp.last_read_at                                                AS read_at,
				COALESCE(c.last_message_at, c.created_at)                     AS created_at
			FROM messaging.conversations c
			JOIN messaging.conversation_participants cp ON cp.conversation_id = c.id
			LEFT JOIN LATERAL (
				SELECT m.sender_id, m.sender_type, m.content
				FROM messaging.messages m
				WHERE m.conversation_id = c.id AND m.is_deleted = false
				ORDER BY m.created_at DESC
				LIMIT 1
			) lm ON true
			WHERE %s AND c.deleted_at IS NULL
			ORDER BY COALESCE(c.last_message_at, c.created_at) DESC
			LIMIT ? OFFSET ?
		`, whereClause)
		pageArgs := append(append([]interface{}{}, args...), limit, offset)
		if rows, e = portalCollect[msgRow](ctx, tx, querySQL, pageArgs...); e != nil {
			return fmt.Errorf("failed to get messages: %w", e)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	messages := make([]RenterMessageInfo, 0, len(rows))
	for _, row := range rows {
		info := RenterMessageInfo{
			MessageID:     row.MessageID,
			SenderType:    row.SenderType,
			SenderID:      row.SenderID,
			RecipientType: row.RecipientType,
			RecipientID:   row.RecipientID,
			Topic:         row.Topic,
			MessageText:   row.MessageText,
			PropertyID:    row.PropertyID,
			CreatedAt:     row.CreatedAt.Format(time.RFC3339),
		}
		if row.ReadAt != nil {
			ra := row.ReadAt.Format(time.RFC3339)
			info.ReadAt = &ra
		}
		messages = append(messages, info)
	}

	totalPages := renterPortalTotalPages(total, limit)
	return &PaginatedRenterMessages{
		Messages:    messages,
		Page:        page,
		Limit:       limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// GetAgencyAdminForTenant returns the first agency admin user ID for the given tenant.
// This mirrors the owner portal behaviour: renter messages are always addressed to the agency.
func (r *RenterPortalRepository) GetAgencyAdminForTenant(ctx context.Context, tenantID domain.ID) (domain.ID, error) {
	sqlText := `
		SELECT u.id::text AS user_id
		FROM identity.users u
		JOIN identity.user_roles ur ON ur.user_id = u.id
		JOIN identity.roles r ON r.id = ur.role_id
		WHERE u.tenant_id = ?
		  AND r.slug IN ('agency_admin', 'agency_manager', 'admin')
		  AND u.deleted_at IS NULL
		ORDER BY r.organization_level DESC
		LIMIT 1
	`
	var userID string
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		v, _, e := portalOne[string](ctx, tx, sqlText, tenantID)
		userID = v
		return e
	})
	if err != nil {
		return domain.ID{}, fmt.Errorf("failed to find agency admin: %w", err)
	}
	if userID == "" {
		return domain.ID{}, fmt.Errorf("no agency admin found for tenant")
	}
	id, err := domain.ParseID(userID)
	if err != nil {
		return domain.ID{}, fmt.Errorf("invalid agency admin id: %w", err)
	}
	return id, nil
}

// CreateMessage inserts a new message from the renter to the agency.
func (r *RenterPortalRepository) CreateMessage(ctx context.Context, input CreateMessageInput) (string, error) {
	propertyArg := "NULL"
	args := []interface{}{
		input.TenantID,
		input.SenderID,
		"owner", // sender_type reuses the owner schema; renter sends as "owner" participant type
		input.RecipientID,
		"agency", // recipient_type
		input.Topic,
		input.MessageText,
	}
	if input.PropertyID != nil && !input.PropertyID.IsEmpty() {
		propertyArg = "?"
		args = append(args, *input.PropertyID)
	}

	insertSQL := fmt.Sprintf(`
		INSERT INTO owner.owner_messages (
			id, tenant_id,
			sender_id, sender_type,
			recipient_id, recipient_type,
			topic, message_text,
			related_property_id,
			delivery_method, delivery_status,
			created_at
		) VALUES (
			gen_random_uuid(), ?,
			?, ?,
			?, ?,
			?, ?,
			%s,
			'internal', 'sent',
			NOW()
		)
		RETURNING id::text
	`, propertyArg)

	var id string
	err := runInTenantTx(ctx, r.pool, input.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		var e error
		id, e = portalScalar[string](ctx, tx, insertSQL, args...)
		return e
	})
	if err != nil {
		return "", fmt.Errorf("failed to create message: %w", err)
	}
	return id, nil
}

// GetRenterDocuments returns a paginated list of documents (invoices, receipts,
// lease agreements) scoped to the renter's leases.
func (r *RenterPortalRepository) GetRenterDocuments(ctx context.Context, renterID, tenantID domain.ID, filters DocumentFilters) (*PaginatedRenterDocuments, error) {
	page, limit, offset := renterPortalPaginate(filters.Page, filters.Limit)

	extraWhere := ""
	var extraArgs []interface{}
	if filters.LeaseID != nil && !filters.LeaseID.IsEmpty() {
		extraWhere += " AND sub.lease_id = ?"
		extraArgs = append(extraArgs, filters.LeaseID.String())
	}
	if filters.DocumentType != "" {
		extraWhere += " AND sub.document_type = ?"
		extraArgs = append(extraArgs, filters.DocumentType)
	}

	baseArgs := []interface{}{
		renterID, tenantID, tenantID, // UNION 1: docs via lease entity_ref
		renterID, tenantID, tenantID, // UNION 2: docs via payment entity_ref
		renterID, tenantID, tenantID, // UNION 3: lease agreement fallback + NOT EXISTS
	}

	unionSQL := `
		SELECT * FROM (
			-- Generated documents (from Documents Module) — preferred source with actual file names
			SELECT
				d.id::text AS document_id,
				CASE
					WHEN d.document_type = 'receipt' THEN 'receipt'
					WHEN d.document_type = 'invoice' THEN 'invoice'
					WHEN d.document_type = 'lease' THEN 'lease_agreement'
					ELSE d.document_type
				END AS document_type,
				COALESCE(d.document_number, d.title) AS title,
				NULL::numeric AS amount,
				NULL::text AS currency,
				d.status::text AS status,
				d.created_at::timestamptz AS document_date,
				REPLACE(d.related_entity, 'lease:', '') AS lease_id,
				l.lease_number
			FROM documents.documents d
			JOIN rental.leases l ON d.related_entity LIKE 'lease:%'
			  AND l.id::text = REPLACE(d.related_entity, 'lease:', '')
			WHERE l.renter_id = ? AND l.tenant_id = ?
			  AND d.tenant_id = ?
			  AND d.pdf_path IS NOT NULL AND d.pdf_path != ''
			  AND d.status != 'deleted'
			  AND l.deleted_at IS NULL

			UNION ALL

			-- Generated documents linked via payment entity ref
			SELECT
				d.id::text,
				'receipt',
				COALESCE(d.document_number, d.title),
				NULL::numeric,
				NULL::text,
				d.status::text,
				d.created_at::timestamptz,
				rp.lease_id::text,
				l.lease_number
			FROM documents.documents d
			JOIN rental.rent_payments rp ON d.related_entity = CONCAT('payment:', rp.id::text)
			JOIN rental.leases l ON l.id = rp.lease_id
			WHERE l.renter_id = ? AND l.tenant_id = ?
			  AND d.tenant_id = ?
			  AND d.pdf_path IS NOT NULL AND d.pdf_path != ''
			  AND d.status != 'deleted'
			  AND l.deleted_at IS NULL

			UNION ALL

			-- Lease agreements (from lease record itself, when no Documents Module record exists)
			SELECT
				l.id::text,
				'lease_agreement',
				CONCAT('Lease Agreement — ', l.lease_number),
				NULL::numeric,
				NULL::text,
				'signed',
				COALESCE(l.signed_at, l.created_at),
				l.id::text,
				l.lease_number
			FROM rental.leases l
			WHERE l.renter_id = ? AND l.tenant_id = ?
			  AND l.deleted_at IS NULL
			  AND l.status IN ('active', 'expired', 'terminated')
			  AND NOT EXISTS (
				SELECT 1 FROM documents.documents d
				WHERE d.related_entity = CONCAT('lease:', l.id::text)
				  AND d.tenant_id = ?
				  AND d.document_type = 'lease'
				  AND d.pdf_path IS NOT NULL AND d.pdf_path != ''
				  AND d.status != 'deleted'
			  )
		) sub
		WHERE 1=1
	`

	type docRow struct {
		DocumentID   string    `db:"document_id"`
		DocumentType string    `db:"document_type"`
		Title        string    `db:"title"`
		Amount       *float64  `db:"amount"`
		Currency     *string   `db:"currency"`
		Status       string    `db:"status"`
		DocumentDate time.Time `db:"document_date"`
		LeaseID      *string   `db:"lease_id"`
		LeaseNumber  *string   `db:"lease_number"`
	}

	allArgs := append(append([]interface{}{}, baseArgs...), extraArgs...)
	var total int64
	var rows []docRow
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		var e error
		countSQL := fmt.Sprintf("SELECT COUNT(*) FROM (%s %s) counted", unionSQL, extraWhere)
		if total, e = portalScalar[int64](ctx, tx, countSQL, allArgs...); e != nil {
			return fmt.Errorf("failed to count documents: %w", e)
		}
		dataSQL := fmt.Sprintf("%s %s ORDER BY sub.document_date DESC LIMIT ? OFFSET ?", unionSQL, extraWhere)
		pageArgs := append(append([]interface{}{}, allArgs...), limit, offset)
		if rows, e = portalCollect[docRow](ctx, tx, dataSQL, pageArgs...); e != nil {
			return fmt.Errorf("failed to get documents: %w", e)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	docs := make([]RenterDocumentInfo, 0, len(rows))
	for _, row := range rows {
		docs = append(docs, RenterDocumentInfo{
			DocumentID:   row.DocumentID,
			DocumentType: row.DocumentType,
			Title:        row.Title,
			Amount:       row.Amount,
			Currency:     row.Currency,
			Status:       row.Status,
			DocumentDate: row.DocumentDate.Format("2006-01-02"),
			LeaseID:      row.LeaseID,
			LeaseNumber:  row.LeaseNumber,
		})
	}

	totalPages := renterPortalTotalPages(total, limit)
	return &PaginatedRenterDocuments{
		Documents:   docs,
		Page:        page,
		Limit:       limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// GetDocumentDownloadURL returns the stored URL for the given document, scoping
// the lookup to the renter's own leases for security.
func (r *RenterPortalRepository) GetDocumentDownloadURL(ctx context.Context, renterID, tenantID domain.ID, documentID string, documentType string) (string, error) {
	var url string
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		// First: direct lookup in documents.documents by ID.
		directSQL := `
			SELECT d.pdf_path
			FROM documents.documents d
			WHERE d.id::text = ?
			  AND d.tenant_id = ?
			  AND d.pdf_path IS NOT NULL AND d.pdf_path != ''
			  AND d.status != 'deleted'
			  AND EXISTS (
				SELECT 1 FROM rental.leases l
				WHERE (d.related_entity = CONCAT('lease:', l.id::text)
				   OR d.related_entity IN (
					 SELECT CONCAT('payment:', rp.id::text)
					 FROM rental.rent_payments rp WHERE rp.lease_id = l.id
				   ))
				  AND l.renter_id = ? AND l.tenant_id = ?
			  )
			LIMIT 1
		`
		if v, ok, _ := portalOne[string](ctx, tx, directSQL, documentID, tenantID, renterID, tenantID); ok && v != "" {
			url = v
			return nil
		}

		switch documentType {
		case "invoice":
			sqlText := `
				SELECT d.pdf_path
				FROM documents.documents d
				WHERE d.related_entity = CONCAT('invoice:', ?)
				  AND d.tenant_id = ?
				  AND d.document_type = 'invoice'
				  AND d.pdf_path IS NOT NULL AND d.pdf_path != ''
				ORDER BY d.created_at DESC
				LIMIT 1
			`
			if v, ok, _ := portalOne[string](ctx, tx, sqlText, documentID, tenantID); ok {
				url = v
			}
		case "receipt":
			sqlText := `
				SELECT COALESCE(
					rp.receipt_url,
					(SELECT d.pdf_path FROM documents.documents d
					 WHERE d.related_entity = CONCAT('payment:', rp.id::text)
					   AND d.tenant_id = ?
					   AND d.document_type = 'receipt'
					   AND d.pdf_path IS NOT NULL AND d.pdf_path != ''
					 ORDER BY d.created_at DESC LIMIT 1)
				) AS url
				FROM rental.rent_payments rp
				JOIN rental.leases l ON l.id = rp.lease_id
				WHERE rp.id::text = ?
				  AND l.renter_id = ?
				  AND l.tenant_id = ?
			`
			if v, ok, _ := portalOne[*string](ctx, tx, sqlText, tenantID, documentID, renterID, tenantID); ok && v != nil {
				url = *v
			}
		case "lease_agreement":
			sqlText := `
				SELECT COALESCE(
					l.contract_url,
					(SELECT d.pdf_path FROM documents.documents d
					 WHERE d.related_entity = CONCAT('lease:', l.id::text)
					   AND d.tenant_id = ?
					   AND d.document_type = 'lease'
					   AND d.pdf_path IS NOT NULL AND d.pdf_path != ''
					 ORDER BY d.created_at DESC LIMIT 1)
				) AS url
				FROM rental.leases l
				WHERE l.id::text = ?
				  AND l.renter_id = ?
				  AND l.tenant_id = ?
			`
			if v, ok, _ := portalOne[*string](ctx, tx, sqlText, tenantID, documentID, renterID, tenantID); ok && v != nil {
				url = *v
			}
		default:
			return fmt.Errorf("unknown document type: %s", documentType)
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	if url == "" {
		return "", fmt.Errorf("document not found or not available for download")
	}
	return url, nil
}
