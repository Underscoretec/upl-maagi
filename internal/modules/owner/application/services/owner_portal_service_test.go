package services

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// ========== Mock Owner Portal Repository ==========

type MockOwnerPortalRepository struct {
	paymentStatuses  map[domain.ID]*ownerDomain.RenterPaymentStatus
	legalDocuments   map[domain.ID]*ownerDomain.LegalDocument
	messages         map[domain.ID]*ownerDomain.OwnerMessage
	activities       map[domain.ID]*ownerDomain.OwnerActivity
	properties       map[domain.ID]*ownerDomain.OwnerProperty
	shouldFailGet    bool
	shouldFailCreate bool
	shouldFailUpdate bool
}

func NewMockOwnerPortalRepository() *MockOwnerPortalRepository {
	return &MockOwnerPortalRepository{
		paymentStatuses: make(map[domain.ID]*ownerDomain.RenterPaymentStatus),
		legalDocuments:  make(map[domain.ID]*ownerDomain.LegalDocument),
		messages:        make(map[domain.ID]*ownerDomain.OwnerMessage),
		activities:      make(map[domain.ID]*ownerDomain.OwnerActivity),
		properties:      make(map[domain.ID]*ownerDomain.OwnerProperty),
	}
}

// Payment Status Operations
func (m *MockOwnerPortalRepository) CreatePaymentStatus(ctx context.Context, paymentStatus *ownerDomain.RenterPaymentStatus) error {
	if m.shouldFailCreate {
		return domain.NewDomainError("create_failed", "Failed to create payment status")
	}
	m.paymentStatuses[paymentStatus.ID] = paymentStatus
	return nil
}

func (m *MockOwnerPortalRepository) GetPaymentStatusByID(ctx context.Context, tenantID, paymentStatusID domain.ID) (*ownerDomain.RenterPaymentStatus, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get payment status")
	}
	ps, exists := m.paymentStatuses[paymentStatusID]
	if !exists {
		return nil, domain.NewDomainError("not_found", "Payment status not found")
	}
	return ps, nil
}

func (m *MockOwnerPortalRepository) GetPaymentStatusesByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters ownerDomain.PaymentStatusFilters) (*ownerDomain.PaginatedPaymentStatuses, error) {
	var result []ownerDomain.RenterPaymentStatus
	for _, ps := range m.paymentStatuses {
		if ps.TenantID == tenantID && ps.OwnerID == ownerID {
			// Apply property filter if specified
			if filters.PropertyID != nil && ps.PropertyID != *filters.PropertyID {
				continue
			}
			// Apply status filter if specified
			if filters.PaymentStatus != "" && ps.PaymentStatus != filters.PaymentStatus {
				continue
			}
			result = append(result, *ps)
		}
	}

	// Apply pagination
	limit := filters.Limit
	if limit == 0 {
		limit = 10
	}

	return &ownerDomain.PaginatedPaymentStatuses{
		PaymentStatuses: result,
		Total:           int64(len(result)),
		Page:            filters.Page,
		Limit:           limit,
		TotalPages:      (len(result) + limit - 1) / limit,
		HasNext:         false,
		HasPrevious:     filters.Page > 1,
	}, nil
}

func (m *MockOwnerPortalRepository) UpdatePaymentStatus(ctx context.Context, paymentStatus *ownerDomain.RenterPaymentStatus) error {
	if m.shouldFailUpdate {
		return domain.NewDomainError("update_failed", "Failed to update payment status")
	}
	m.paymentStatuses[paymentStatus.ID] = paymentStatus
	return nil
}

func (m *MockOwnerPortalRepository) DeletePaymentStatus(ctx context.Context, tenantID, paymentStatusID domain.ID) error {
	delete(m.paymentStatuses, paymentStatusID)
	return nil
}

func (m *MockOwnerPortalRepository) GetOverduePayments(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.RenterPaymentStatus, error) {
	var result []ownerDomain.RenterPaymentStatus
	for _, ps := range m.paymentStatuses {
		if ps.TenantID == tenantID && ps.OwnerID == ownerID &&
			ps.PaymentStatus == ownerDomain.PaymentStatusOverdue {
			result = append(result, *ps)
		}
	}
	return result, nil
}

// Legal Document Operations
func (m *MockOwnerPortalRepository) CreateLegalDocument(ctx context.Context, document *ownerDomain.LegalDocument) error {
	if m.shouldFailCreate {
		return domain.NewDomainError("create_failed", "Failed to create document")
	}
	m.legalDocuments[document.ID] = document
	return nil
}

func (m *MockOwnerPortalRepository) GetLegalDocumentByID(ctx context.Context, tenantID, documentID domain.ID) (*ownerDomain.LegalDocument, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get document")
	}
	doc, exists := m.legalDocuments[documentID]
	if !exists {
		return nil, domain.NewDomainError("not_found", "Document not found")
	}
	return doc, nil
}

func (m *MockOwnerPortalRepository) GetLegalDocumentsByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters ownerDomain.LegalDocumentFilters) (*ownerDomain.PaginatedLegalDocuments, error) {
	var result []ownerDomain.LegalDocument
	for _, doc := range m.legalDocuments {
		if doc.TenantID == tenantID && doc.OwnerID == ownerID {
			// Apply property filter
			if filters.PropertyID != nil && (doc.PropertyID == nil || *doc.PropertyID != *filters.PropertyID) {
				continue
			}
			// Apply document type filter
			if filters.DocumentType != "" && doc.DocumentType != filters.DocumentType {
				continue
			}
			result = append(result, *doc)
		}
	}

	limit := filters.Limit
	if limit == 0 {
		limit = 10
	}

	return &ownerDomain.PaginatedLegalDocuments{
		Documents:   result,
		Total:       int64(len(result)),
		Page:        filters.Page,
		Limit:       limit,
		TotalPages:  (len(result) + limit - 1) / limit,
		HasNext:     false,
		HasPrevious: filters.Page > 1,
	}, nil
}

func (m *MockOwnerPortalRepository) UpdateLegalDocument(ctx context.Context, document *ownerDomain.LegalDocument) error {
	if m.shouldFailUpdate {
		return domain.NewDomainError("update_failed", "Failed to update document")
	}
	m.legalDocuments[document.ID] = document
	return nil
}

func (m *MockOwnerPortalRepository) DeleteLegalDocument(ctx context.Context, tenantID, documentID domain.ID) error {
	delete(m.legalDocuments, documentID)
	return nil
}

func (m *MockOwnerPortalRepository) SearchLegalDocuments(ctx context.Context, tenantID, ownerID domain.ID, searchQuery string) ([]ownerDomain.LegalDocument, error) {
	var result []ownerDomain.LegalDocument
	searchLower := strings.ToLower(searchQuery)

	for _, doc := range m.legalDocuments {
		if doc.TenantID == tenantID && doc.OwnerID == ownerID {
			// Simple search in title and description
			if strings.Contains(strings.ToLower(doc.DocumentTitle), searchLower) ||
				strings.Contains(strings.ToLower(doc.DocumentDescription), searchLower) {
				result = append(result, *doc)
			}
		}
	}
	return result, nil
}

// Owner Message Operations
func (m *MockOwnerPortalRepository) CreateMessage(ctx context.Context, message *ownerDomain.OwnerMessage) error {
	if m.shouldFailCreate {
		return domain.NewDomainError("create_failed", "Failed to create message")
	}
	m.messages[message.ID] = message
	return nil
}

func (m *MockOwnerPortalRepository) GetMessageByID(ctx context.Context, tenantID, messageID domain.ID) (*ownerDomain.OwnerMessage, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get message")
	}
	msg, exists := m.messages[messageID]
	if !exists {
		return nil, domain.NewDomainError("not_found", "Message not found")
	}
	return msg, nil
}

func (m *MockOwnerPortalRepository) GetMessagesByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters ownerDomain.MessageFilters) (*ownerDomain.PaginatedMessages, error) {
	var result []ownerDomain.OwnerMessage
	for _, msg := range m.messages {
		if msg.TenantID == tenantID && msg.OwnerID == ownerID {
			// Apply unread filter
			if filters.Unread != nil && *filters.Unread && msg.ReadAt != nil {
				continue
			}
			// Apply sender type filter
			if filters.SenderType != "" && msg.SenderType != filters.SenderType {
				continue
			}
			result = append(result, *msg)
		}
	}

	limit := filters.Limit
	if limit == 0 {
		limit = 10
	}

	return &ownerDomain.PaginatedMessages{
		Messages:    result,
		Total:       int64(len(result)),
		Page:        filters.Page,
		Limit:       limit,
		TotalPages:  (len(result) + limit - 1) / limit,
		HasNext:     false,
		HasPrevious: filters.Page > 1,
	}, nil
}

func (m *MockOwnerPortalRepository) UpdateMessage(ctx context.Context, message *ownerDomain.OwnerMessage) error {
	if m.shouldFailUpdate {
		return domain.NewDomainError("update_failed", "Failed to update message")
	}
	m.messages[message.ID] = message
	return nil
}

func (m *MockOwnerPortalRepository) DeleteMessage(ctx context.Context, tenantID, messageID domain.ID) error {
	delete(m.messages, messageID)
	return nil
}

func (m *MockOwnerPortalRepository) MarkMessageAsRead(ctx context.Context, tenantID, messageID domain.ID) error {
	if m.shouldFailUpdate {
		return domain.NewDomainError("update_failed", "Failed to mark message as read")
	}
	msg, exists := m.messages[messageID]
	if !exists {
		return domain.NewDomainError("not_found", "Message not found")
	}
	now := time.Now()
	msg.ReadAt = &now
	return nil
}

func (m *MockOwnerPortalRepository) GetUnreadMessageCount(ctx context.Context, tenantID, ownerID domain.ID) (int64, error) {
	var count int64
	for _, msg := range m.messages {
		if msg.TenantID == tenantID && msg.OwnerID == ownerID && msg.ReadAt == nil {
			count++
		}
	}
	return count, nil
}

func (m *MockOwnerPortalRepository) GetMessageThread(ctx context.Context, tenantID, parentMessageID domain.ID) ([]ownerDomain.OwnerMessage, error) {
	var result []ownerDomain.OwnerMessage
	for _, msg := range m.messages {
		if msg.TenantID == tenantID && msg.ParentMessageID != nil && *msg.ParentMessageID == parentMessageID {
			result = append(result, *msg)
		}
	}
	return result, nil
}

// Owner Activity Operations
func (m *MockOwnerPortalRepository) CreateActivity(ctx context.Context, activity *ownerDomain.OwnerActivity) error {
	if m.shouldFailCreate {
		return domain.NewDomainError("create_failed", "Failed to create activity")
	}
	m.activities[activity.ID] = activity
	return nil
}

func (m *MockOwnerPortalRepository) GetActivityByID(ctx context.Context, tenantID, activityID domain.ID) (*ownerDomain.OwnerActivity, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get activity")
	}
	activity, exists := m.activities[activityID]
	if !exists {
		return nil, domain.NewDomainError("not_found", "Activity not found")
	}
	return activity, nil
}

func (m *MockOwnerPortalRepository) GetActivitiesByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters ownerDomain.ActivityFilters) (*ownerDomain.PaginatedActivities, error) {
	var result []ownerDomain.OwnerActivity
	for _, activity := range m.activities {
		if activity.TenantID == tenantID && activity.OwnerID == ownerID {
			// Apply activity type filter
			if filters.ActivityType != "" && activity.ActivityType != filters.ActivityType {
				continue
			}
			// Apply severity filter
			if filters.Severity != "" && activity.Severity != filters.Severity {
				continue
			}
			result = append(result, *activity)
		}
	}

	limit := filters.Limit
	if limit == 0 {
		limit = 10
	}

	return &ownerDomain.PaginatedActivities{
		Activities:  result,
		Total:       int64(len(result)),
		Page:        filters.Page,
		Limit:       limit,
		TotalPages:  (len(result) + limit - 1) / limit,
		HasNext:     false,
		HasPrevious: filters.Page > 1,
	}, nil
}

func (m *MockOwnerPortalRepository) DeleteActivity(ctx context.Context, tenantID, activityID domain.ID) error {
	delete(m.activities, activityID)
	return nil
}

func (m *MockOwnerPortalRepository) GetRecentActivities(ctx context.Context, tenantID, ownerID domain.ID, limit int) ([]ownerDomain.OwnerActivity, error) {
	var result []ownerDomain.OwnerActivity
	for _, activity := range m.activities {
		if activity.TenantID == tenantID && activity.OwnerID == ownerID {
			result = append(result, *activity)
		}
	}
	// Sort by ActivityDate descending and limit
	if len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (m *MockOwnerPortalRepository) GetUrgentActivities(ctx context.Context, tenantID, ownerID domain.ID) ([]ownerDomain.OwnerActivity, error) {
	var result []ownerDomain.OwnerActivity
	for _, activity := range m.activities {
		if activity.TenantID == tenantID && activity.OwnerID == ownerID &&
			(activity.Severity == ownerDomain.SeverityWarning || activity.Severity == ownerDomain.SeverityError) {
			result = append(result, *activity)
		}
	}
	return result, nil
}

// ========== Dashboard Operations ==========

func (m *MockOwnerPortalRepository) GetOwnerHomeDashboard(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.OwnerHomeDashboard, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get home dashboard")
	}

	// Count properties (simulate property_owners table count)
	propertyCount := 2

	// Calculate financial summary
	var totalPaid, totalPending float64
	for _, ps := range m.paymentStatuses {
		if ps.OwnerID == ownerID {
			if ps.PaymentStatus == ownerDomain.PaymentStatusPaid {
				totalPaid += float64(ps.MonthlyRentAmount)
			} else if ps.PaymentStatus == ownerDomain.PaymentStatusPending {
				totalPending += float64(ps.MonthlyRentAmount)
			}
		}
	}

	// Count unread messages
	unreadCount := 0
	for _, msg := range m.messages {
		if msg.OwnerID == ownerID && msg.ReadAt == nil {
			unreadCount++
		}
	}

	// Get recent activities
	var recentActivities []ownerDomain.OwnerActivity
	count := 0
	for _, activity := range m.activities {
		if activity.OwnerID == ownerID && count < 5 {
			recentActivities = append(recentActivities, *activity)
			count++
		}
	}

	return &ownerDomain.OwnerHomeDashboard{
		OwnerProfile: ownerDomain.OwnerProfileSummary{
			ID:              ownerID,
			Name:            "John Doe",
			Email:           "owner@example.com",
			TotalProperties: propertyCount,
			Status:          "active",
		},
		FinancialSummary: ownerDomain.FinancialSummary{
			CurrentBalance: ownerDomain.MoneyAmount{
				Amount:   totalPaid,
				Currency: "XOF",
			},
			PendingPayments: ownerDomain.MoneyAmount{
				Amount:   totalPending,
				Currency: "XOF",
			},
		},
		RecentActivities: recentActivities,
		Alerts: ownerDomain.DashboardAlerts{
			UnreadMessages:     unreadCount,
			OverduePayments:    0,
			ExpiringAgreements: 0,
			PendingDocuments:   0,
		},
	}, nil
}

// ========== Property Operations ==========

func (m *MockOwnerPortalRepository) GetOwnerProperties(ctx context.Context, tenantID, ownerID domain.ID, filters ownerDomain.PropertyFilters) (*ownerDomain.PaginatedProperties, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get owner properties")
	}

	var result []ownerDomain.OwnerProperty
	for _, prop := range m.properties {
		// In the real implementation, we'd check property_owners table
		// For the mock, we'll just return all properties in the map
		if filters.Status != "" && prop.Status != filters.Status {
			continue
		}
		result = append(result, *prop)
	}

	// Apply pagination
	limit := filters.Limit
	if limit == 0 {
		limit = 20
	}
	page := filters.Page
	if page == 0 {
		page = 1
	}

	totalPages := (len(result) + limit - 1) / limit
	if totalPages == 0 {
		totalPages = 1
	}

	return &ownerDomain.PaginatedProperties{
		Properties:  result,
		Total:       int64(len(result)),
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// ========== Financial Operations ==========

func (m *MockOwnerPortalRepository) GetOwnerFinancialBalance(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.OwnerFinancialBalance, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get financial balance")
	}

	// Mock data
	return &ownerDomain.OwnerFinancialBalance{
		CurrentBalance: ownerDomain.MoneyAmount{
			Amount:   150000.00,
			Currency: "XOF",
		},
		PendingCredits: ownerDomain.MoneyAmount{
			Amount:   25000.00,
			Currency: "XOF",
		},
		PendingDebits: ownerDomain.MoneyAmount{
			Amount:   5000.00,
			Currency: "XOF",
		},
		ProjectedBalance: ownerDomain.MoneyAmount{
			Amount:   170000.00,
			Currency: "XOF",
		},
		LastUpdated: time.Now(),
	}, nil
}

func (m *MockOwnerPortalRepository) GetOwnerFinancialSummary(ctx context.Context, tenantID, ownerID domain.ID, filters ownerDomain.FinancialSummaryFilters) (*ownerDomain.OwnerFinancialSummary, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get financial summary")
	}

	// Mock data
	return &ownerDomain.OwnerFinancialSummary{
		Period: ownerDomain.FinancialPeriod{
			StartDate: filters.StartDate,
			EndDate:   filters.EndDate,
		},
		Income: ownerDomain.FinancialIncomeSummary{
			RentalIncome: ownerDomain.MoneyAmount{
				Amount:   200000.00,
				Currency: "XOF",
			},
			OtherIncome: ownerDomain.MoneyAmount{
				Amount:   10000.00,
				Currency: "XOF",
			},
			Total: ownerDomain.MoneyAmount{
				Amount:   210000.00,
				Currency: "XOF",
			},
		},
		Expenses: ownerDomain.FinancialExpenseSummary{
			Maintenance: ownerDomain.MoneyAmount{
				Amount:   15000.00,
				Currency: "XOF",
			},
			ManagementFees: ownerDomain.MoneyAmount{
				Amount:   20000.00,
				Currency: "XOF",
			},
			Taxes: ownerDomain.MoneyAmount{
				Amount:   10000.00,
				Currency: "XOF",
			},
			Other: ownerDomain.MoneyAmount{
				Amount:   5000.00,
				Currency: "XOF",
			},
			Total: ownerDomain.MoneyAmount{
				Amount:   50000.00,
				Currency: "XOF",
			},
		},
		NetIncome: ownerDomain.MoneyAmount{
			Amount:   160000.00,
			Currency: "XOF",
		},
		PropertiesCount: 2,
	}, nil
}

func (m *MockOwnerPortalRepository) GetOwnerStatements(ctx context.Context, tenantID, ownerID domain.ID, filters ownerDomain.PortalStatementFilters) (*ownerDomain.PaginatedPortalStatements, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get owner statements")
	}

	// Mock data - create some statements
	now := time.Now()
	statements := []ownerDomain.OwnerStatementSummary{
		{
			ID:              domain.NewID(),
			StatementNumber: "STMT-2024-12-001",
			PeriodMonth:     12,
			PeriodYear:      2024,
			PeriodStartDate: time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC),
			PeriodEndDate:   time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			GrossIncome: ownerDomain.MoneyAmount{
				Amount:   200000.00,
				Currency: "XOF",
			},
			TotalExpenses: ownerDomain.MoneyAmount{
				Amount:   50000.00,
				Currency: "XOF",
			},
			NetAmount: ownerDomain.MoneyAmount{
				Amount:   150000.00,
				Currency: "XOF",
			},
			AmountDue: ownerDomain.MoneyAmount{
				Amount:   150000.00,
				Currency: "XOF",
			},
			Status:     "paid",
			IssuedDate: now.AddDate(0, -1, 0),
			DueDate:    now.AddDate(0, -1, 15),
			PaidDate:   &now,
		},
		{
			ID:              domain.NewID(),
			StatementNumber: "STMT-2024-11-001",
			PeriodMonth:     11,
			PeriodYear:      2024,
			PeriodStartDate: time.Date(2024, 11, 1, 0, 0, 0, 0, time.UTC),
			PeriodEndDate:   time.Date(2024, 11, 30, 23, 59, 59, 0, time.UTC),
			GrossIncome: ownerDomain.MoneyAmount{
				Amount:   180000.00,
				Currency: "XOF",
			},
			TotalExpenses: ownerDomain.MoneyAmount{
				Amount:   45000.00,
				Currency: "XOF",
			},
			NetAmount: ownerDomain.MoneyAmount{
				Amount:   135000.00,
				Currency: "XOF",
			},
			AmountDue: ownerDomain.MoneyAmount{
				Amount:   135000.00,
				Currency: "XOF",
			},
			Status:     "sent",
			IssuedDate: now.AddDate(0, -2, 0),
			DueDate:    now.AddDate(0, -2, 15),
		},
	}

	// Apply filters
	var filtered []ownerDomain.OwnerStatementSummary
	for _, stmt := range statements {
		if filters.Year != 0 && stmt.PeriodYear != filters.Year {
			continue
		}
		if filters.Month != 0 && stmt.PeriodMonth != filters.Month {
			continue
		}
		if filters.Status != "" && stmt.Status != filters.Status {
			continue
		}
		filtered = append(filtered, stmt)
	}

	// Apply pagination
	limit := filters.Limit
	if limit == 0 {
		limit = 20
	}
	page := filters.Page
	if page == 0 {
		page = 1
	}

	totalPages := (len(filtered) + limit - 1) / limit
	if totalPages == 0 {
		totalPages = 1
	}

	return &ownerDomain.PaginatedPortalStatements{
		Statements:  filtered,
		Total:       int64(len(filtered)),
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

// ========== Agreement Operations ==========

func (m *MockOwnerPortalRepository) GetOwnerAgreements(ctx context.Context, tenantID, ownerID domain.ID, filters ownerDomain.PortalAgreementFilters) (*ownerDomain.PaginatedPortalAgreements, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get owner agreements")
	}

	now := time.Now()
	endDate := now.AddDate(1, 0, 0) // 1 year from now
	agreements := []ownerDomain.OwnerAgreementDetail{
		{
			ID:                 domain.NewID(),
			AgreementType:      "management",
			Status:             "active",
			StartDate:          now.AddDate(-1, 0, 0), // Started 1 year ago
			EndDate:            &endDate,
			ManagementFeeType:  "percentage",
			ManagementFeeValue: 10.0,
			Properties:         []ownerDomain.AgreementProperty{},
			Terms: ownerDomain.AgreementTerms{
				PaymentTerms:           "monthly",
				NoticePeriodDays:       30,
				AutoRenewal:            true,
				ResponsibilitiesOwner:  []string{"Maintain property"},
				ResponsibilitiesAgency: []string{"Find tenants", "Collect rent"},
			},
			CreatedAt: now.AddDate(-1, 0, 0),
			UpdatedAt: now,
		},
		{
			ID:                 domain.NewID(),
			AgreementType:      "management",
			Status:             "pending",
			StartDate:          now.AddDate(0, 1, 0), // Starts in 1 month
			ManagementFeeType:  "fixed",
			ManagementFeeValue: 5000.0,
			Properties:         []ownerDomain.AgreementProperty{},
			Terms: ownerDomain.AgreementTerms{
				PaymentTerms:           "quarterly",
				NoticePeriodDays:       60,
				AutoRenewal:            false,
				ResponsibilitiesOwner:  []string{},
				ResponsibilitiesAgency: []string{},
			},
			CreatedAt: now.AddDate(0, -1, 0),
			UpdatedAt: now,
		},
	}

	// Apply filters
	var filtered []ownerDomain.OwnerAgreementDetail
	for _, agmt := range agreements {
		if filters.Status != "" && agmt.Status != filters.Status {
			continue
		}
		filtered = append(filtered, agmt)
	}

	// Apply pagination
	limit := filters.Limit
	if limit == 0 {
		limit = 20
	}
	page := filters.Page
	if page == 0 {
		page = 1
	}

	totalPages := (len(filtered) + limit - 1) / limit
	if totalPages == 0 {
		totalPages = 1
	}

	return &ownerDomain.PaginatedPortalAgreements{
		Agreements:  filtered,
		Total:       int64(len(filtered)),
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}, nil
}

func (m *MockOwnerPortalRepository) GetOwnerAgreementByID(ctx context.Context, tenantID, ownerID, agreementID domain.ID) (*ownerDomain.OwnerAgreementDetail, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get owner agreement")
	}

	now := time.Now()
	endDate := now.AddDate(1, 0, 0)
	signedDate := now.AddDate(-1, 0, 0)

	return &ownerDomain.OwnerAgreementDetail{
		ID:                 agreementID,
		AgreementType:      "management",
		Status:             "active",
		StartDate:          now.AddDate(-1, 0, 0),
		EndDate:            &endDate,
		SignedDate:         &signedDate,
		ManagementFeeType:  "percentage",
		ManagementFeeValue: 10.0,
		Properties: []ownerDomain.AgreementProperty{
			{
				PropertyID: domain.NewID(),
				Title:      "Property 1",
				Address:    "123 Main St, City",
			},
		},
		Terms: ownerDomain.AgreementTerms{
			PaymentTerms:           "monthly",
			NoticePeriodDays:       30,
			AutoRenewal:            true,
			ResponsibilitiesOwner:  []string{"Maintain property in good condition", "Provide access for inspections"},
			ResponsibilitiesAgency: []string{"Find and screen tenants", "Collect rent and manage payments"},
		},
		RenewalInfo: &ownerDomain.RenewalInfo{
			CanRenew:      true,
			ExpiresInDays: 365,
		},
		CreatedAt: now.AddDate(-1, 0, 0),
		UpdatedAt: now,
	}, nil
}

func (m *MockOwnerPortalRepository) GetEngagementsByOwner(ctx context.Context, tenantID, ownerID domain.ID, _ ownerDomain.OwnerEngagementFilter) ([]ownerDomain.OwnerEngagement, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get engagements")
	}
	return []ownerDomain.OwnerEngagement{}, nil
}

func (m *MockOwnerPortalRepository) GetOwnerAnalytics(ctx context.Context, tenantID, ownerID domain.ID) (*ownerDomain.OwnerAnalytics, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get analytics")
	}
	return &ownerDomain.OwnerAnalytics{}, nil
}

func (m *MockOwnerPortalRepository) GetMaintenanceByOwner(ctx context.Context, tenantID, ownerID domain.ID, propertyID *domain.ID) ([]ownerDomain.OwnerMaintenanceRequest, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get maintenance requests")
	}
	return []ownerDomain.OwnerMaintenanceRequest{}, nil
}

func (m *MockOwnerPortalRepository) GetAnnualStatement(ctx context.Context, tenantID, ownerID domain.ID, year int) (*ownerDomain.AnnualOwnerStatement, error) {
	if m.shouldFailGet {
		return nil, domain.NewDomainError("get_failed", "Failed to get annual statement")
	}
	return &ownerDomain.AnnualOwnerStatement{Year: year}, nil
}

// ========== Test Setup ==========

func setupPortalService() (*OwnerPortalService, *MockOwnerPortalRepository, *MockEventBus, *MockLogger) {
	portalRepo := NewMockOwnerPortalRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	// Outbox writes go to an in-memory fake (no DB needed); noopTxManager runs
	// the flush with no pgx tx in ctx.
	outboxStore := outboxtest.NewFake()
	service := NewOwnerPortalService(portalRepo, eventBus, logger, noopTxManager{}, nil, outboxStore)
	return service, portalRepo, eventBus, logger
}

// ========== Payment Status Tests ==========

func TestOwnerPortalService_GetPaymentStatuses(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()

	// Create test payment statuses
	for i := 0; i < 3; i++ {
		ps := &ownerDomain.RenterPaymentStatus{
			Entity:        domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
			OwnerID:       ownerID,
			PropertyID:    propertyID,
			PaymentStatus: ownerDomain.PaymentStatusPaid,
			MonthYear:     time.Now().AddDate(0, -i, 0),
		}
		repo.CreatePaymentStatus(ctx, ps)
	}

	request := GetPaymentStatusesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.PaymentStatusFilters{
			Page:  1,
			Limit: 10,
		},
	}

	result, err := service.GetPaymentStatuses(ctx, request)

	if err != nil {
		t.Fatalf("GetPaymentStatuses() unexpected error = %v", err)
	}

	if result.Total != 3 {
		t.Errorf("GetPaymentStatuses() total = %v, want 3", result.Total)
	}

	if len(result.PaymentStatuses) != 3 {
		t.Errorf("GetPaymentStatuses() count = %v, want 3", len(result.PaymentStatuses))
	}
}

func TestOwnerPortalService_GetPaymentStatuses_WithFilters(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()

	// Create payment statuses with different statuses
	psPaid := &ownerDomain.RenterPaymentStatus{
		Entity:        domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:       ownerID,
		PropertyID:    propertyID,
		PaymentStatus: ownerDomain.PaymentStatusPaid,
		MonthYear:     time.Now(),
	}
	repo.CreatePaymentStatus(ctx, psPaid)

	psPending := &ownerDomain.RenterPaymentStatus{
		Entity:        domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:       ownerID,
		PropertyID:    propertyID,
		PaymentStatus: ownerDomain.PaymentStatusPending,
		MonthYear:     time.Now().AddDate(0, -1, 0),
	}
	repo.CreatePaymentStatus(ctx, psPending)

	// Filter by status
	request := GetPaymentStatusesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.PaymentStatusFilters{
			PaymentStatus: ownerDomain.PaymentStatusPaid,
			Page:          1,
			Limit:         10,
		},
	}

	result, err := service.GetPaymentStatuses(ctx, request)

	if err != nil {
		t.Fatalf("GetPaymentStatuses() unexpected error = %v", err)
	}

	if result.Total != 1 {
		t.Errorf("GetPaymentStatuses() total = %v, want 1", result.Total)
	}

	if len(result.PaymentStatuses) != 1 {
		t.Errorf("GetPaymentStatuses() count = %v, want 1", len(result.PaymentStatuses))
	}

	if result.PaymentStatuses[0].PaymentStatus != ownerDomain.PaymentStatusPaid {
		t.Errorf("GetPaymentStatuses() status = %v, want %v", result.PaymentStatuses[0].PaymentStatus, ownerDomain.PaymentStatusPaid)
	}
}

func TestOwnerPortalService_GetOverduePayments(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()

	// Create overdue payment
	psOverdue := &ownerDomain.RenterPaymentStatus{
		Entity:        domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:       ownerID,
		PropertyID:    propertyID,
		PaymentStatus: ownerDomain.PaymentStatusOverdue,
		MonthYear:     time.Now().AddDate(0, -1, 0),
	}
	repo.CreatePaymentStatus(ctx, psOverdue)

	// Create paid payment (should not be included)
	psPaid := &ownerDomain.RenterPaymentStatus{
		Entity:        domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:       ownerID,
		PropertyID:    propertyID,
		PaymentStatus: ownerDomain.PaymentStatusPaid,
		MonthYear:     time.Now(),
	}
	repo.CreatePaymentStatus(ctx, psPaid)

	result, err := service.GetOverduePayments(ctx, ownerID, tenantID)

	if err != nil {
		t.Fatalf("GetOverduePayments() unexpected error = %v", err)
	}

	if len(result) != 1 {
		t.Errorf("GetOverduePayments() count = %v, want 1", len(result))
	}

	if result[0].PaymentStatus != ownerDomain.PaymentStatusOverdue {
		t.Errorf("GetOverduePayments() status = %v, want %v", result[0].PaymentStatus, ownerDomain.PaymentStatusOverdue)
	}
}

// ========== Legal Document Tests ==========

func TestOwnerPortalService_UploadDocument(t *testing.T) {
	t.Skip("Skipping: UploadDocument requires non-nil *gorm.DB for transactions")
	service, repo, eventBus, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	uploadedBy := domain.NewID()
	propertyID := domain.NewID()

	request := UploadDocumentRequest{
		OwnerID:      ownerID,
		PropertyID:   &propertyID,
		DocumentType: ownerDomain.LegalDocTypeLease,
		Title:        "Lease Agreement 2024",
		Description:  "Annual lease agreement",
		FileURL:      "https://storage.example.com/lease-2024.pdf",
		FileSize:     1024000,
		MimeType:     "application/pdf",
		TenantID:     tenantID,
		UploadedBy:   uploadedBy,
	}

	document, err := service.UploadDocument(ctx, request)

	if err != nil {
		t.Fatalf("UploadDocument() unexpected error = %v", err)
	}

	if document == nil {
		t.Fatal("UploadDocument() returned nil document")
	}

	if document.OwnerID != ownerID {
		t.Errorf("UploadDocument() ownerID = %v, want %v", document.OwnerID, ownerID)
	}

	if document.DocumentTitle != "Lease Agreement 2024" {
		t.Errorf("UploadDocument() title = %v, want 'Lease Agreement 2024'", document.DocumentTitle)
	}

	if document.DocumentType != ownerDomain.LegalDocTypeLease {
		t.Errorf("UploadDocument() documentType = %v, want %v", document.DocumentType, ownerDomain.LegalDocTypeLease)
	}

	// Verify document was saved
	savedDoc, exists := repo.legalDocuments[document.ID]
	if !exists {
		t.Error("UploadDocument() document was not saved to repository")
	}

	if savedDoc.ID != document.ID {
		t.Errorf("UploadDocument() saved document ID = %v, want %v", savedDoc.ID, document.ID)
	}

	// Verify event was published
	if len(eventBus.publishedEvents) == 0 {
		t.Error("UploadDocument() expected event to be published but none were")
	}
}

func TestOwnerPortalService_UploadDocument_ValidationErrors(t *testing.T) {
	service, _, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	uploadedBy := domain.NewID()

	tests := []struct {
		name    string
		request UploadDocumentRequest
		wantErr bool
	}{
		{
			name: "missing_owner_id",
			request: UploadDocumentRequest{
				DocumentType: ownerDomain.LegalDocTypeLease,
				Title:        "Test",
				FileURL:      "https://example.com/test.pdf",
				TenantID:     tenantID,
				UploadedBy:   uploadedBy,
			},
			wantErr: true,
		},
		{
			name: "missing_title",
			request: UploadDocumentRequest{
				OwnerID:      ownerID,
				DocumentType: ownerDomain.LegalDocTypeLease,
				FileURL:      "https://example.com/test.pdf",
				TenantID:     tenantID,
				UploadedBy:   uploadedBy,
			},
			wantErr: true,
		},
		{
			name: "missing_file_url",
			request: UploadDocumentRequest{
				OwnerID:      ownerID,
				DocumentType: ownerDomain.LegalDocTypeLease,
				Title:        "Test",
				TenantID:     tenantID,
				UploadedBy:   uploadedBy,
			},
			wantErr: true,
		},
		{
			name: "missing_tenant_id",
			request: UploadDocumentRequest{
				OwnerID:      ownerID,
				DocumentType: ownerDomain.LegalDocTypeLease,
				Title:        "Test",
				FileURL:      "https://example.com/test.pdf",
				UploadedBy:   uploadedBy,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.UploadDocument(ctx, tt.request)
			if (err != nil) != tt.wantErr {
				t.Errorf("UploadDocument() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestOwnerPortalService_GetDocuments(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	uploadedBy := domain.NewID()

	// Create test documents
	for i := 0; i < 3; i++ {
		doc := ownerDomain.NewLegalDocument(
			ownerID,
			tenantID,
			uploadedBy,
			nil,
			ownerDomain.LegalDocTypeLease,
			fmt.Sprintf("Document %d", i+1),
			fmt.Sprintf("Description %d", i+1),
			"https://example.com/doc.pdf",
			1024,
			"application/pdf",
		)
		repo.CreateLegalDocument(ctx, doc)
	}

	request := GetDocumentsRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.LegalDocumentFilters{
			Page:  1,
			Limit: 10,
		},
	}

	result, err := service.GetDocuments(ctx, request)

	if err != nil {
		t.Fatalf("GetDocuments() unexpected error = %v", err)
	}

	if result.Total != 3 {
		t.Errorf("GetDocuments() total = %v, want 3", result.Total)
	}

	if len(result.Documents) != 3 {
		t.Errorf("GetDocuments() count = %v, want 3", len(result.Documents))
	}
}

func TestOwnerPortalService_SearchDocuments(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	uploadedBy := domain.NewID()

	// Create documents with specific titles
	doc1 := ownerDomain.NewLegalDocument(
		ownerID,
		tenantID,
		uploadedBy,
		nil,
		ownerDomain.LegalDocTypeLease,
		"Lease Agreement 2024",
		"Annual lease",
		"https://example.com/lease.pdf",
		1024,
		"application/pdf",
	)
	repo.CreateLegalDocument(ctx, doc1)

	doc2 := ownerDomain.NewLegalDocument(
		ownerID,
		tenantID,
		uploadedBy,
		nil,
		ownerDomain.LegalDocTypeInspection,
		"Insurance Policy",
		"Property insurance",
		"https://example.com/insurance.pdf",
		1024,
		"application/pdf",
	)
	repo.CreateLegalDocument(ctx, doc2)

	result, err := service.SearchDocuments(ctx, ownerID, tenantID, "lease")

	if err != nil {
		t.Fatalf("SearchDocuments() unexpected error = %v", err)
	}

	if len(result) != 1 {
		t.Errorf("SearchDocuments() count = %v, want 1", len(result))
	}

	if result[0].DocumentTitle != "Lease Agreement 2024" {
		t.Errorf("SearchDocuments() title = %v, want 'Lease Agreement 2024'", result[0].DocumentTitle)
	}
}

// ========== Message Tests ==========

func TestOwnerPortalService_SendMessage(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	senderID := domain.NewID()
	recipientID := domain.NewID()

	request := SendMessageRequest{
		OwnerID:        ownerID,
		SenderID:       senderID,
		RecipientID:    recipientID,
		SenderType:     ownerDomain.ParticipantTypeOwner,
		RecipientType:  ownerDomain.ParticipantTypeAgency,
		Topic:          "Payment Inquiry",
		MessageText:    "When is the next payment due?",
		DeliveryMethod: ownerDomain.DeliveryMethodEmail,
		TenantID:       tenantID,
	}

	message, err := service.SendMessage(ctx, request)

	if err != nil {
		t.Fatalf("SendMessage() unexpected error = %v", err)
	}

	if message == nil {
		t.Fatal("SendMessage() returned nil message")
	}

	if message.Topic != "Payment Inquiry" {
		t.Errorf("SendMessage() topic = %v, want 'Payment Inquiry'", message.Topic)
	}

	if message.MessageText != "When is the next payment due?" {
		t.Errorf("SendMessage() messageText = %v, want 'When is the next payment due?'", message.MessageText)
	}

	// Verify message was saved
	savedMsg, exists := repo.messages[message.ID]
	if !exists {
		t.Error("SendMessage() message was not saved to repository")
	}

	if savedMsg.ID != message.ID {
		t.Errorf("SendMessage() saved message ID = %v, want %v", savedMsg.ID, message.ID)
	}

	// Note: Event publication verification removed because the service now uses the outbox pattern.
	// Events are saved to the outbox table and published asynchronously by a separate processor.
	// The outbox store successfully saved the event during the transaction (verified by no error).
}

func TestOwnerPortalService_SendMessage_ValidationErrors(t *testing.T) {
	service, _, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	senderID := domain.NewID()
	recipientID := domain.NewID()

	tests := []struct {
		name    string
		request SendMessageRequest
		wantErr bool
	}{
		{
			name: "missing_owner_id",
			request: SendMessageRequest{
				SenderID:    senderID,
				RecipientID: recipientID,
				Topic:       "Test",
				MessageText: "Test message",
				TenantID:    tenantID,
			},
			wantErr: true,
		},
		{
			name: "missing_topic",
			request: SendMessageRequest{
				OwnerID:     ownerID,
				SenderID:    senderID,
				RecipientID: recipientID,
				MessageText: "Test message",
				TenantID:    tenantID,
			},
			wantErr: true,
		},
		{
			name: "missing_message_text",
			request: SendMessageRequest{
				OwnerID:     ownerID,
				SenderID:    senderID,
				RecipientID: recipientID,
				Topic:       "Test",
				TenantID:    tenantID,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.SendMessage(ctx, tt.request)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendMessage() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestOwnerPortalService_GetMessages(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Create test messages
	for i := 0; i < 3; i++ {
		msg := &ownerDomain.OwnerMessage{
			Entity:        domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
			OwnerID:       ownerID,
			Topic:         fmt.Sprintf("Topic %d", i+1),
			MessageText:   fmt.Sprintf("Message %d", i+1),
			SenderType:    ownerDomain.ParticipantTypeOwner,
			RecipientType: ownerDomain.ParticipantTypeAgency,
		}
		repo.CreateMessage(ctx, msg)
	}

	request := GetMessagesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.MessageFilters{
			Page:  1,
			Limit: 10,
		},
	}

	result, err := service.GetMessages(ctx, request)

	if err != nil {
		t.Fatalf("GetMessages() unexpected error = %v", err)
	}

	if result.Total != 3 {
		t.Errorf("GetMessages() total = %v, want 3", result.Total)
	}

	if len(result.Messages) != 3 {
		t.Errorf("GetMessages() count = %v, want 3", len(result.Messages))
	}
}

func TestOwnerPortalService_MarkMessageAsRead(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	readerID := domain.NewID()

	// Create unread message
	msg := &ownerDomain.OwnerMessage{
		Entity:        domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:       ownerID,
		Topic:         "Test Topic",
		MessageText:   "Test message",
		SenderType:    ownerDomain.ParticipantTypeAgency,
		RecipientType: ownerDomain.ParticipantTypeOwner,
	}
	repo.CreateMessage(ctx, msg)

	err := service.MarkMessageAsRead(ctx, msg.ID, ownerID, tenantID, readerID)

	if err != nil {
		t.Fatalf("MarkMessageAsRead() unexpected error = %v", err)
	}

	// Verify message was marked as read
	readMsg, _ := repo.GetMessageByID(ctx, tenantID, msg.ID)
	if readMsg.ReadAt == nil {
		t.Error("MarkMessageAsRead() message was not marked as read")
	}

	// Note: Events are published via outbox pattern (saved to DB), not via eventBus.Publish()
	// The outbox relay publishes events asynchronously, so we verify the operation succeeded
	// without checking the event bus directly
}

func TestOwnerPortalService_GetUnreadMessageCount(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Create 2 unread and 1 read message
	msg1 := &ownerDomain.OwnerMessage{
		Entity:  domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID: ownerID,
		Topic:   "Unread 1",
	}
	repo.CreateMessage(ctx, msg1)

	msg2 := &ownerDomain.OwnerMessage{
		Entity:  domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID: ownerID,
		Topic:   "Unread 2",
	}
	repo.CreateMessage(ctx, msg2)

	now := time.Now()
	msg3 := &ownerDomain.OwnerMessage{
		Entity:  domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID: ownerID,
		Topic:   "Read",
		ReadAt:  &now,
	}
	repo.CreateMessage(ctx, msg3)

	count, err := service.GetUnreadMessageCount(ctx, ownerID, tenantID)

	if err != nil {
		t.Fatalf("GetUnreadMessageCount() unexpected error = %v", err)
	}

	if count != 2 {
		t.Errorf("GetUnreadMessageCount() count = %v, want 2", count)
	}
}

func TestOwnerPortalService_GetMessageThread(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Create parent message
	parentMsg := &ownerDomain.OwnerMessage{
		Entity:  domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID: ownerID,
		Topic:   "Thread Topic",
	}
	repo.CreateMessage(ctx, parentMsg)

	// Create replies
	for i := 0; i < 2; i++ {
		reply := &ownerDomain.OwnerMessage{
			Entity:          domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
			OwnerID:         ownerID,
			Topic:           "Thread Topic",
			ParentMessageID: &parentMsg.ID,
		}
		repo.CreateMessage(ctx, reply)
	}

	result, err := service.GetMessageThread(ctx, parentMsg.ID, tenantID)

	if err != nil {
		t.Fatalf("GetMessageThread() unexpected error = %v", err)
	}

	if len(result) != 2 {
		t.Errorf("GetMessageThread() count = %v, want 2", len(result))
	}
}

// ========== Activity Tests ==========

func TestOwnerPortalService_CreateActivity(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createdBy := domain.NewID()

	request := CreateActivityRequest{
		OwnerID:      ownerID,
		ActivityType: ownerDomain.ActivityTypePayment,
		Title:        "Payment Received",
		Description:  "Monthly rental payment received",
		Severity:     ownerDomain.SeverityInfo,
		TenantID:     tenantID,
		CreatedBy:    createdBy,
	}

	activity, err := service.CreateActivity(ctx, request)

	if err != nil {
		t.Fatalf("CreateActivity() unexpected error = %v", err)
	}

	if activity == nil {
		t.Fatal("CreateActivity() returned nil activity")
	}

	if activity.ActivityTitle != "Payment Received" {
		t.Errorf("CreateActivity() title = %v, want 'Payment Received'", activity.ActivityTitle)
	}

	if activity.ActivityType != ownerDomain.ActivityTypePayment {
		t.Errorf("CreateActivity() activityType = %v, want %v", activity.ActivityType, ownerDomain.ActivityTypePayment)
	}

	// Verify activity was saved
	savedActivity, exists := repo.activities[activity.ID]
	if !exists {
		t.Error("CreateActivity() activity was not saved to repository")
	}

	if savedActivity.ID != activity.ID {
		t.Errorf("CreateActivity() saved activity ID = %v, want %v", savedActivity.ID, activity.ID)
	}

	// Note: Events are published via outbox pattern (saved to DB), not via eventBus.Publish()
	// The outbox relay publishes events asynchronously
}

func TestOwnerPortalService_CreateActivity_ValidationErrors(t *testing.T) {
	service, _, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	createdBy := domain.NewID()

	tests := []struct {
		name    string
		request CreateActivityRequest
		wantErr bool
	}{
		{
			name: "missing_owner_id",
			request: CreateActivityRequest{
				ActivityType: ownerDomain.ActivityTypePayment,
				Title:        "Test",
				TenantID:     tenantID,
				CreatedBy:    createdBy,
			},
			wantErr: true,
		},
		{
			name: "missing_title",
			request: CreateActivityRequest{
				OwnerID:      ownerID,
				ActivityType: ownerDomain.ActivityTypePayment,
				TenantID:     tenantID,
				CreatedBy:    createdBy,
			},
			wantErr: true,
		},
		{
			name: "missing_tenant_id",
			request: CreateActivityRequest{
				OwnerID:      ownerID,
				ActivityType: ownerDomain.ActivityTypePayment,
				Title:        "Test",
				CreatedBy:    createdBy,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateActivity(ctx, tt.request)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateActivity() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestOwnerPortalService_GetActivities(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Create test activities
	for i := 0; i < 3; i++ {
		activity := &ownerDomain.OwnerActivity{
			Entity:              domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
			OwnerID:             ownerID,
			ActivityType:        ownerDomain.ActivityTypePayment,
			ActivityTitle:       fmt.Sprintf("Activity %d", i+1),
			ActivityDescription: fmt.Sprintf("Description %d", i+1),
			Severity:            ownerDomain.SeverityInfo,
		}
		repo.CreateActivity(ctx, activity)
	}

	request := GetActivitiesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.ActivityFilters{
			Page:  1,
			Limit: 10,
		},
	}

	result, err := service.GetActivities(ctx, request)

	if err != nil {
		t.Fatalf("GetActivities() unexpected error = %v", err)
	}

	if result.Total != 3 {
		t.Errorf("GetActivities() total = %v, want 3", result.Total)
	}

	if len(result.Activities) != 3 {
		t.Errorf("GetActivities() count = %v, want 3", len(result.Activities))
	}
}

func TestOwnerPortalService_GetRecentActivities(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Create 5 activities
	for i := 0; i < 5; i++ {
		activity := &ownerDomain.OwnerActivity{
			Entity:              domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
			OwnerID:             ownerID,
			ActivityType:        ownerDomain.ActivityTypePayment,
			ActivityTitle:       fmt.Sprintf("Activity %d", i+1),
			ActivityDescription: fmt.Sprintf("Description %d", i+1),
			Severity:            ownerDomain.SeverityInfo,
		}
		repo.CreateActivity(ctx, activity)
	}

	// Get recent 3 activities
	result, err := service.GetRecentActivities(ctx, ownerID, tenantID, 3)

	if err != nil {
		t.Fatalf("GetRecentActivities() unexpected error = %v", err)
	}

	if len(result) != 3 {
		t.Errorf("GetRecentActivities() count = %v, want 3", len(result))
	}
}

func TestOwnerPortalService_GetUrgentActivities(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Create activities with different severities
	activityInfo := &ownerDomain.OwnerActivity{
		Entity:              domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:             ownerID,
		ActivityType:        ownerDomain.ActivityTypePayment,
		ActivityTitle:       "Info Activity",
		ActivityDescription: "Info activity description",
		Severity:            ownerDomain.SeverityInfo,
	}
	repo.CreateActivity(ctx, activityInfo)

	activityWarning := &ownerDomain.OwnerActivity{
		Entity:              domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:             ownerID,
		ActivityType:        ownerDomain.ActivityTypeMaintenance,
		ActivityTitle:       "Warning Activity",
		ActivityDescription: "Warning activity description",
		Severity:            ownerDomain.SeverityWarning,
	}
	repo.CreateActivity(ctx, activityWarning)

	activityError := &ownerDomain.OwnerActivity{
		Entity:              domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:             ownerID,
		ActivityType:        ownerDomain.ActivityTypeDocument,
		ActivityTitle:       "Error Activity",
		ActivityDescription: "Error activity description",
		Severity:            ownerDomain.SeverityError,
	}
	repo.CreateActivity(ctx, activityError)

	result, err := service.GetUrgentActivities(ctx, ownerID, tenantID)

	if err != nil {
		t.Fatalf("GetUrgentActivities() unexpected error = %v", err)
	}

	// Should only return warning and error activities
	if len(result) != 2 {
		t.Errorf("GetUrgentActivities() count = %v, want 2", len(result))
	}

	for _, activity := range result {
		if activity.Severity != ownerDomain.SeverityWarning && activity.Severity != ownerDomain.SeverityError {
			t.Errorf("GetUrgentActivities() included non-urgent activity with severity = %v", activity.Severity)
		}
	}
}

// ========== Repository Failure Tests ==========

func TestOwnerPortalService_RepositoryFailures(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	uploadedBy := domain.NewID()

	// Test create failures
	repo.shouldFailCreate = true

	uploadReq := UploadDocumentRequest{
		OwnerID:      ownerID,
		DocumentType: ownerDomain.LegalDocTypeLease,
		Title:        "Test",
		FileURL:      "https://example.com/test.pdf",
		TenantID:     tenantID,
		UploadedBy:   uploadedBy,
	}
	_, err := service.UploadDocument(ctx, uploadReq)
	if err == nil {
		t.Error("UploadDocument() expected error for create failure but got none")
	}

	messageReq := SendMessageRequest{
		OwnerID:     ownerID,
		SenderID:    domain.NewID(),
		RecipientID: domain.NewID(),
		Topic:       "Test",
		MessageText: "Test",
		TenantID:    tenantID,
	}
	_, err = service.SendMessage(ctx, messageReq)
	if err == nil {
		t.Error("SendMessage() expected error for create failure but got none")
	}

	activityReq := CreateActivityRequest{
		OwnerID:      ownerID,
		ActivityType: ownerDomain.ActivityTypePayment,
		Title:        "Test",
		TenantID:     tenantID,
		CreatedBy:    domain.NewID(),
	}
	_, err = service.CreateActivity(ctx, activityReq)
	if err == nil {
		t.Error("CreateActivity() expected error for create failure but got none")
	}

	repo.shouldFailCreate = false

	// Test get/read failures
	repo.shouldFailGet = true

	_, err = service.GetPaymentStatuses(ctx, GetPaymentStatusesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
	})
	// Note: GetPaymentStatuses doesn't use GetByID, so it won't fail with shouldFailGet

	repo.shouldFailGet = false
}

// ========== Home Dashboard Tests ==========

func TestOwnerPortalService_GetOwnerHomeDashboard_Success(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID := domain.NewID()

	// Create payment statuses
	psPaid := &ownerDomain.RenterPaymentStatus{
		Entity:            domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:           ownerID,
		PropertyID:        propertyID,
		PaymentStatus:     ownerDomain.PaymentStatusPaid,
		MonthlyRentAmount: 50000,
		MonthYear:         time.Now(),
	}
	repo.CreatePaymentStatus(ctx, psPaid)

	psPending := &ownerDomain.RenterPaymentStatus{
		Entity:            domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:           ownerID,
		PropertyID:        propertyID,
		PaymentStatus:     ownerDomain.PaymentStatusPending,
		MonthlyRentAmount: 75000,
		MonthYear:         time.Now(),
	}
	repo.CreatePaymentStatus(ctx, psPending)

	// Create activities
	activity := &ownerDomain.OwnerActivity{
		Entity:              domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:             ownerID,
		ActivityType:        ownerDomain.ActivityTypePayment,
		ActivityTitle:       "Payment received",
		ActivityDescription: "Payment received for January",
		Severity:            ownerDomain.SeveritySuccess,
	}
	repo.activities[activity.ID] = activity

	// Create unread message
	senderID := domain.NewID()
	msg := &ownerDomain.OwnerMessage{
		Entity:        domain.NewEntity(domain.NewID(), tenantID, domain.NewID()),
		OwnerID:       ownerID,
		SenderID:      senderID,
		SenderType:    ownerDomain.ParticipantTypeAgency,
		RecipientID:   ownerID,
		RecipientType: ownerDomain.ParticipantTypeOwner,
		Topic:         "Test Message",
		MessageText:   "Test body",
		ReadAt:        nil, // Unread message
	}
	repo.messages[msg.ID] = msg

	// Test GetOwnerHomeDashboard
	dashboard, err := service.GetOwnerHomeDashboard(ctx, ownerID, tenantID)

	if err != nil {
		t.Fatalf("GetOwnerHomeDashboard() unexpected error = %v", err)
	}

	if dashboard == nil {
		t.Fatal("GetOwnerHomeDashboard() returned nil dashboard")
	}

	// Verify owner profile
	if dashboard.OwnerProfile.ID != ownerID {
		t.Errorf("OwnerProfile.ID = %v, want %v", dashboard.OwnerProfile.ID, ownerID)
	}

	if dashboard.OwnerProfile.Name != "John Doe" {
		t.Errorf("OwnerProfile.Name = %v, want 'John Doe'", dashboard.OwnerProfile.Name)
	}

	if dashboard.OwnerProfile.TotalProperties != 2 {
		t.Errorf("OwnerProfile.TotalProperties = %v, want 2", dashboard.OwnerProfile.TotalProperties)
	}

	// Verify financial summary
	if dashboard.FinancialSummary.CurrentBalance.Amount != 50000 {
		t.Errorf("FinancialSummary.CurrentBalance.Amount = %v, want 50000", dashboard.FinancialSummary.CurrentBalance.Amount)
	}

	if dashboard.FinancialSummary.PendingPayments.Amount != 75000 {
		t.Errorf("FinancialSummary.PendingPayments.Amount = %v, want 75000", dashboard.FinancialSummary.PendingPayments.Amount)
	}

	// Verify alerts
	if dashboard.Alerts.UnreadMessages != 1 {
		t.Errorf("Alerts.UnreadMessages = %v, want 1", dashboard.Alerts.UnreadMessages)
	}

	// Verify activities
	if len(dashboard.RecentActivities) != 1 {
		t.Errorf("len(RecentActivities) = %v, want 1", len(dashboard.RecentActivities))
	}
}

func TestOwnerPortalService_GetOwnerHomeDashboard_InvalidOwnerID(t *testing.T) {
	service, _, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	invalidOwnerID := domain.ID{} // Empty ID

	_, err := service.GetOwnerHomeDashboard(ctx, invalidOwnerID, tenantID)

	if err == nil {
		t.Error("GetOwnerHomeDashboard() expected error for invalid owner ID but got none")
	}
}

func TestOwnerPortalService_GetOwnerHomeDashboard_RepositoryError(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Simulate repository failure
	repo.shouldFailGet = true

	_, err := service.GetOwnerHomeDashboard(ctx, ownerID, tenantID)

	if err == nil {
		t.Error("GetOwnerHomeDashboard() expected error for repository failure but got none")
	}

	repo.shouldFailGet = false
}

// ========== Property Tests ==========

func TestOwnerPortalService_GetOwnerProperties_Success(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	propertyID1 := domain.NewID()
	propertyID2 := domain.NewID()

	// Create test properties
	prop1 := &ownerDomain.OwnerProperty{
		PropertyID: propertyID1,
		Title:      "Luxury Apartment",
		Address: ownerDomain.PropertyAddress{
			Street:     "123 Main St",
			City:       "Dakar",
			Region:     "Dakar",
			PostalCode: "12345",
			Country:    "Senegal",
		},
		PropertyType:        "apartment",
		OwnershipPercentage: 100.0,
		Status:              "active",
		CurrentLease: &ownerDomain.CurrentLease{
			TenantDisplayName: "John D.",
			LeaseStartDate:    time.Now().AddDate(0, -6, 0),
			LeaseEndDate:      time.Now().AddDate(1, 0, 0),
			MonthlyRent:       ownerDomain.MoneyAmount{Amount: 500000, Currency: "XOF"},
			PaymentStatus:     "paid",
		},
		ManagementAgreement: &ownerDomain.AgreementSummary{
			ID:              domain.NewID(),
			Status:          "active",
			CommissionType:  "percentage",
			CommissionValue: 10.0,
		},
	}
	repo.properties[propertyID1] = prop1

	prop2 := &ownerDomain.OwnerProperty{
		PropertyID: propertyID2,
		Title:      "Beach House",
		Address: ownerDomain.PropertyAddress{
			Street:     "456 Ocean Ave",
			City:       "Saly",
			Region:     "Thiès",
			PostalCode: "67890",
			Country:    "Senegal",
		},
		PropertyType:        "house",
		OwnershipPercentage: 50.0,
		Status:              "active",
		CurrentLease:        nil, // Vacant property
		ManagementAgreement: nil,
	}
	repo.properties[propertyID2] = prop2

	// Test GetOwnerProperties
	request := GetOwnerPropertiesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.PropertyFilters{
			Page:  1,
			Limit: 20,
		},
	}

	result, err := service.GetOwnerProperties(ctx, request)

	if err != nil {
		t.Fatalf("GetOwnerProperties() unexpected error = %v", err)
	}

	if result == nil {
		t.Fatal("GetOwnerProperties() returned nil result")
	}

	// Verify properties count
	if len(result.Properties) != 2 {
		t.Errorf("len(Properties) = %v, want 2", len(result.Properties))
	}

	if result.Total != 2 {
		t.Errorf("Total = %v, want 2", result.Total)
	}

	// Verify pagination metadata
	if result.Page != 1 {
		t.Errorf("Page = %v, want 1", result.Page)
	}

	if result.Limit != 20 {
		t.Errorf("Limit = %v, want 20", result.Limit)
	}

	if result.TotalPages != 1 {
		t.Errorf("TotalPages = %v, want 1", result.TotalPages)
	}

	if result.HasNext != false {
		t.Errorf("HasNext = %v, want false", result.HasNext)
	}

	// Verify property details (first property)
	foundProp1 := false
	for _, prop := range result.Properties {
		if prop.PropertyID == propertyID1 {
			foundProp1 = true
			if prop.Title != "Luxury Apartment" {
				t.Errorf("Title = %v, want 'Luxury Apartment'", prop.Title)
			}
			if prop.Address.City != "Dakar" {
				t.Errorf("Address.City = %v, want 'Dakar'", prop.Address.City)
			}
			if prop.CurrentLease == nil {
				t.Error("CurrentLease should not be nil for property 1")
			}
			if prop.ManagementAgreement == nil {
				t.Error("ManagementAgreement should not be nil for property 1")
			}
		}
	}

	if !foundProp1 {
		t.Error("Property 1 not found in result")
	}
}

func TestOwnerPortalService_GetOwnerProperties_InvalidOwnerID(t *testing.T) {
	service, _, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	invalidOwnerID := domain.ID{} // Empty ID

	request := GetOwnerPropertiesRequest{
		OwnerID:  invalidOwnerID,
		TenantID: tenantID,
		Filters:  ownerDomain.PropertyFilters{Page: 1, Limit: 20},
	}

	_, err := service.GetOwnerProperties(ctx, request)

	if err == nil {
		t.Error("GetOwnerProperties() expected error for invalid owner ID but got none")
	}
}

func TestOwnerPortalService_GetOwnerProperties_RepositoryError(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Simulate repository failure
	repo.shouldFailGet = true

	request := GetOwnerPropertiesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters:  ownerDomain.PropertyFilters{Page: 1, Limit: 20},
	}

	_, err := service.GetOwnerProperties(ctx, request)

	if err == nil {
		t.Error("GetOwnerProperties() expected error for repository failure but got none")
	}

	repo.shouldFailGet = false
}

// ========== Financial Balance Tests ==========

func TestOwnerPortalService_GetOwnerFinancialBalance_Success(t *testing.T) {
	service, _, _, _ := setupPortalService()

	ownerID := domain.NewID()
	tenantID := domain.NewID()

	balance, err := service.GetOwnerFinancialBalance(context.Background(), ownerID, tenantID)

	if err != nil {
		t.Errorf("GetOwnerFinancialBalance() unexpected error: %v", err)
	}

	if balance == nil {
		t.Fatal("GetOwnerFinancialBalance() returned nil balance")
	}

	// Verify balance data
	if balance.CurrentBalance.Amount != 150000.00 {
		t.Errorf("GetOwnerFinancialBalance() CurrentBalance = %f, want 150000.00", balance.CurrentBalance.Amount)
	}

	if balance.CurrentBalance.Currency != "XOF" {
		t.Errorf("GetOwnerFinancialBalance() Currency = %s, want XOF", balance.CurrentBalance.Currency)
	}

	if balance.PendingCredits.Amount != 25000.00 {
		t.Errorf("GetOwnerFinancialBalance() PendingCredits = %f, want 25000.00", balance.PendingCredits.Amount)
	}

	if balance.PendingDebits.Amount != 5000.00 {
		t.Errorf("GetOwnerFinancialBalance() PendingDebits = %f, want 5000.00", balance.PendingDebits.Amount)
	}

	if balance.ProjectedBalance.Amount != 170000.00 {
		t.Errorf("GetOwnerFinancialBalance() ProjectedBalance = %f, want 170000.00", balance.ProjectedBalance.Amount)
	}
}

func TestOwnerPortalService_GetOwnerFinancialBalance_InvalidOwnerID(t *testing.T) {
	service, _, _, _ := setupPortalService()

	emptyOwnerID := domain.ID{}
	tenantID := domain.NewID()

	_, err := service.GetOwnerFinancialBalance(context.Background(), emptyOwnerID, tenantID)

	if err == nil {
		t.Error("GetOwnerFinancialBalance() expected error for empty owner ID but got none")
	}

	if !strings.Contains(err.Error(), "Owner ID is required") {
		t.Errorf("GetOwnerFinancialBalance() error = %v, want error containing 'Owner ID is required'", err)
	}
}

func TestOwnerPortalService_GetOwnerFinancialBalance_RepositoryError(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ownerID := domain.NewID()
	tenantID := domain.NewID()

	repo.shouldFailGet = true

	_, err := service.GetOwnerFinancialBalance(context.Background(), ownerID, tenantID)

	if err == nil {
		t.Error("GetOwnerFinancialBalance() expected error for repository failure but got none")
	}

	repo.shouldFailGet = false
}

// ========== Financial Summary Tests ==========

func TestOwnerPortalService_GetOwnerFinancialSummary_Success(t *testing.T) {
	service, _, _, _ := setupPortalService()

	ownerID := domain.NewID()
	tenantID := domain.NewID()

	now := time.Now()
	request := GetOwnerFinancialSummaryRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.FinancialSummaryFilters{
			StartDate: time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()),
			EndDate:   now,
			Period:    "month",
		},
	}

	summary, err := service.GetOwnerFinancialSummary(context.Background(), request)

	if err != nil {
		t.Errorf("GetOwnerFinancialSummary() unexpected error: %v", err)
	}

	if summary == nil {
		t.Fatal("GetOwnerFinancialSummary() returned nil summary")
	}

	// Verify income data
	if summary.Income.RentalIncome.Amount != 200000.00 {
		t.Errorf("GetOwnerFinancialSummary() RentalIncome = %f, want 200000.00", summary.Income.RentalIncome.Amount)
	}

	if summary.Income.OtherIncome.Amount != 10000.00 {
		t.Errorf("GetOwnerFinancialSummary() OtherIncome = %f, want 10000.00", summary.Income.OtherIncome.Amount)
	}

	if summary.Income.Total.Amount != 210000.00 {
		t.Errorf("GetOwnerFinancialSummary() Total Income = %f, want 210000.00", summary.Income.Total.Amount)
	}

	// Verify expense data
	if summary.Expenses.Maintenance.Amount != 15000.00 {
		t.Errorf("GetOwnerFinancialSummary() Maintenance = %f, want 15000.00", summary.Expenses.Maintenance.Amount)
	}

	if summary.Expenses.ManagementFees.Amount != 20000.00 {
		t.Errorf("GetOwnerFinancialSummary() ManagementFees = %f, want 20000.00", summary.Expenses.ManagementFees.Amount)
	}

	if summary.Expenses.Total.Amount != 50000.00 {
		t.Errorf("GetOwnerFinancialSummary() Total Expenses = %f, want 50000.00", summary.Expenses.Total.Amount)
	}

	// Verify net income
	if summary.NetIncome.Amount != 160000.00 {
		t.Errorf("GetOwnerFinancialSummary() NetIncome = %f, want 160000.00", summary.NetIncome.Amount)
	}

	if summary.PropertiesCount != 2 {
		t.Errorf("GetOwnerFinancialSummary() PropertiesCount = %d, want 2", summary.PropertiesCount)
	}
}

func TestOwnerPortalService_GetOwnerFinancialSummary_InvalidOwnerID(t *testing.T) {
	service, _, _, _ := setupPortalService()

	emptyOwnerID := domain.ID{}
	tenantID := domain.NewID()

	now := time.Now()
	request := GetOwnerFinancialSummaryRequest{
		OwnerID:  emptyOwnerID,
		TenantID: tenantID,
		Filters: ownerDomain.FinancialSummaryFilters{
			StartDate: time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()),
			EndDate:   now,
			Period:    "month",
		},
	}

	_, err := service.GetOwnerFinancialSummary(context.Background(), request)

	if err == nil {
		t.Error("GetOwnerFinancialSummary() expected error for empty owner ID but got none")
	}

	if !strings.Contains(err.Error(), "Owner ID is required") {
		t.Errorf("GetOwnerFinancialSummary() error = %v, want error containing 'Owner ID is required'", err)
	}
}

func TestOwnerPortalService_GetOwnerFinancialSummary_RepositoryError(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ownerID := domain.NewID()
	tenantID := domain.NewID()

	now := time.Now()
	request := GetOwnerFinancialSummaryRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.FinancialSummaryFilters{
			StartDate: time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()),
			EndDate:   now,
			Period:    "month",
		},
	}

	repo.shouldFailGet = true

	_, err := service.GetOwnerFinancialSummary(context.Background(), request)

	if err == nil {
		t.Error("GetOwnerFinancialSummary() expected error for repository failure but got none")
	}

	repo.shouldFailGet = false
}

// ========== Statements Tests ==========

func TestOwnerPortalService_GetOwnerStatements_Success(t *testing.T) {
	service, _, _, _ := setupPortalService()

	ownerID := domain.NewID()
	tenantID := domain.NewID()

	request := GetOwnerStatementsRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.PortalStatementFilters{
			Page:   1,
			Limit:  20,
			Year:   0,
			Month:  0,
			Status: "",
		},
	}

	statements, err := service.GetOwnerStatements(context.Background(), request)

	if err != nil {
		t.Errorf("GetOwnerStatements() unexpected error: %v", err)
	}

	if statements == nil {
		t.Fatal("GetOwnerStatements() returned nil statements")
	}

	// Verify pagination metadata
	if statements.Page != 1 {
		t.Errorf("GetOwnerStatements() Page = %d, want 1", statements.Page)
	}

	if statements.Limit != 20 {
		t.Errorf("GetOwnerStatements() Limit = %d, want 20", statements.Limit)
	}

	if statements.Total != 2 {
		t.Errorf("GetOwnerStatements() Total = %d, want 2", statements.Total)
	}

	// Verify statements data
	if len(statements.Statements) != 2 {
		t.Fatalf("GetOwnerStatements() returned %d statements, want 2", len(statements.Statements))
	}

	// Verify first statement
	stmt1 := statements.Statements[0]
	if stmt1.StatementNumber != "STMT-2024-12-001" {
		t.Errorf("GetOwnerStatements() Statement[0].StatementNumber = %s, want STMT-2024-12-001", stmt1.StatementNumber)
	}

	if stmt1.PeriodYear != 2024 {
		t.Errorf("GetOwnerStatements() Statement[0].PeriodYear = %d, want 2024", stmt1.PeriodYear)
	}

	if stmt1.PeriodMonth != 12 {
		t.Errorf("GetOwnerStatements() Statement[0].PeriodMonth = %d, want 12", stmt1.PeriodMonth)
	}

	if stmt1.Status != "paid" {
		t.Errorf("GetOwnerStatements() Statement[0].Status = %s, want paid", stmt1.Status)
	}

	if stmt1.GrossIncome.Amount != 200000.00 {
		t.Errorf("GetOwnerStatements() Statement[0].GrossIncome = %f, want 200000.00", stmt1.GrossIncome.Amount)
	}

	if stmt1.NetAmount.Amount != 150000.00 {
		t.Errorf("GetOwnerStatements() Statement[0].NetAmount = %f, want 150000.00", stmt1.NetAmount.Amount)
	}

	// Verify second statement
	stmt2 := statements.Statements[1]
	if stmt2.StatementNumber != "STMT-2024-11-001" {
		t.Errorf("GetOwnerStatements() Statement[1].StatementNumber = %s, want STMT-2024-11-001", stmt2.StatementNumber)
	}

	if stmt2.Status != "sent" {
		t.Errorf("GetOwnerStatements() Statement[1].Status = %s, want sent", stmt2.Status)
	}
}

func TestOwnerPortalService_GetOwnerStatements_InvalidOwnerID(t *testing.T) {
	service, _, _, _ := setupPortalService()

	emptyOwnerID := domain.ID{}
	tenantID := domain.NewID()

	request := GetOwnerStatementsRequest{
		OwnerID:  emptyOwnerID,
		TenantID: tenantID,
		Filters: ownerDomain.PortalStatementFilters{
			Page:  1,
			Limit: 20,
		},
	}

	_, err := service.GetOwnerStatements(context.Background(), request)

	if err == nil {
		t.Error("GetOwnerStatements() expected error for empty owner ID but got none")
	}

	if !strings.Contains(err.Error(), "Owner ID is required") {
		t.Errorf("GetOwnerStatements() error = %v, want error containing 'Owner ID is required'", err)
	}
}

func TestOwnerPortalService_GetOwnerStatements_RepositoryError(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ownerID := domain.NewID()
	tenantID := domain.NewID()

	request := GetOwnerStatementsRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.PortalStatementFilters{
			Page:  1,
			Limit: 20,
		},
	}

	repo.shouldFailGet = true

	_, err := service.GetOwnerStatements(context.Background(), request)

	if err == nil {
		t.Error("GetOwnerStatements() expected error for repository failure but got none")
	}

	repo.shouldFailGet = false
}

// ========== Agreement Tests ==========

func TestOwnerPortalService_GetOwnerAgreements_Success(t *testing.T) {
	service, _, _, _ := setupPortalService()

	ownerID := domain.NewID()
	tenantID := domain.NewID()

	request := GetOwnerAgreementsRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.PortalAgreementFilters{
			Page:  1,
			Limit: 20,
		},
	}

	agreements, err := service.GetOwnerAgreements(context.Background(), request)

	if err != nil {
		t.Errorf("GetOwnerAgreements() unexpected error: %v", err)
	}

	if agreements == nil {
		t.Fatal("GetOwnerAgreements() returned nil agreements")
	}

	// Verify pagination metadata
	if agreements.Page != 1 {
		t.Errorf("GetOwnerAgreements() Page = %d, want 1", agreements.Page)
	}

	if agreements.Limit != 20 {
		t.Errorf("GetOwnerAgreements() Limit = %d, want 20", agreements.Limit)
	}

	if agreements.Total != 2 {
		t.Errorf("GetOwnerAgreements() Total = %d, want 2", agreements.Total)
	}

	// Verify agreements data
	if len(agreements.Agreements) != 2 {
		t.Fatalf("GetOwnerAgreements() returned %d agreements, want 2", len(agreements.Agreements))
	}

	// Verify first agreement (active)
	agmt1 := agreements.Agreements[0]
	if agmt1.Status != "active" {
		t.Errorf("GetOwnerAgreements() Agreement[0].Status = %s, want active", agmt1.Status)
	}

	if agmt1.ManagementFeeType != "percentage" {
		t.Errorf("GetOwnerAgreements() Agreement[0].ManagementFeeType = %s, want percentage", agmt1.ManagementFeeType)
	}

	if agmt1.ManagementFeeValue != 10.0 {
		t.Errorf("GetOwnerAgreements() Agreement[0].ManagementFeeValue = %f, want 10.0", agmt1.ManagementFeeValue)
	}

	if agmt1.Terms.PaymentTerms != "monthly" {
		t.Errorf("GetOwnerAgreements() Agreement[0].Terms.PaymentTerms = %s, want monthly", agmt1.Terms.PaymentTerms)
	}

	// Verify second agreement (pending)
	agmt2 := agreements.Agreements[1]
	if agmt2.Status != "pending" {
		t.Errorf("GetOwnerAgreements() Agreement[1].Status = %s, want pending", agmt2.Status)
	}
}

func TestOwnerPortalService_GetOwnerAgreements_InvalidOwnerID(t *testing.T) {
	service, _, _, _ := setupPortalService()

	emptyOwnerID := domain.ID{}
	tenantID := domain.NewID()

	request := GetOwnerAgreementsRequest{
		OwnerID:  emptyOwnerID,
		TenantID: tenantID,
		Filters: ownerDomain.PortalAgreementFilters{
			Page:  1,
			Limit: 20,
		},
	}

	_, err := service.GetOwnerAgreements(context.Background(), request)

	if err == nil {
		t.Error("GetOwnerAgreements() expected error for empty owner ID but got none")
	}

	if !strings.Contains(err.Error(), "Owner ID is required") {
		t.Errorf("GetOwnerAgreements() error = %v, want error containing 'Owner ID is required'", err)
	}
}

func TestOwnerPortalService_GetOwnerAgreements_RepositoryError(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ownerID := domain.NewID()
	tenantID := domain.NewID()

	request := GetOwnerAgreementsRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters: ownerDomain.PortalAgreementFilters{
			Page:  1,
			Limit: 20,
		},
	}

	repo.shouldFailGet = true

	_, err := service.GetOwnerAgreements(context.Background(), request)

	if err == nil {
		t.Error("GetOwnerAgreements() expected error for repository failure but got none")
	}

	repo.shouldFailGet = false
}

func TestOwnerPortalService_GetOwnerAgreementByID_Success(t *testing.T) {
	service, _, _, _ := setupPortalService()

	ownerID := domain.NewID()
	tenantID := domain.NewID()
	agreementID := domain.NewID()

	agreement, err := service.GetOwnerAgreementByID(context.Background(), ownerID, tenantID, agreementID)

	if err != nil {
		t.Errorf("GetOwnerAgreementByID() unexpected error: %v", err)
	}

	if agreement == nil {
		t.Fatal("GetOwnerAgreementByID() returned nil agreement")
	}

	// Verify agreement details
	if agreement.ID != agreementID {
		t.Errorf("GetOwnerAgreementByID() ID = %s, want %s", agreement.ID, agreementID)
	}

	if agreement.Status != "active" {
		t.Errorf("GetOwnerAgreementByID() Status = %s, want active", agreement.Status)
	}

	if agreement.ManagementFeeType != "percentage" {
		t.Errorf("GetOwnerAgreementByID() ManagementFeeType = %s, want percentage", agreement.ManagementFeeType)
	}

	if agreement.ManagementFeeValue != 10.0 {
		t.Errorf("GetOwnerAgreementByID() ManagementFeeValue = %f, want 10.0", agreement.ManagementFeeValue)
	}

	// Verify properties
	if len(agreement.Properties) != 1 {
		t.Errorf("GetOwnerAgreementByID() Properties count = %d, want 1", len(agreement.Properties))
	}

	if len(agreement.Properties) > 0 && agreement.Properties[0].Title != "Property 1" {
		t.Errorf("GetOwnerAgreementByID() Property[0].Title = %s, want Property 1", agreement.Properties[0].Title)
	}

	// Verify terms
	if agreement.Terms.PaymentTerms != "monthly" {
		t.Errorf("GetOwnerAgreementByID() Terms.PaymentTerms = %s, want monthly", agreement.Terms.PaymentTerms)
	}

	if agreement.Terms.NoticePeriodDays != 30 {
		t.Errorf("GetOwnerAgreementByID() Terms.NoticePeriodDays = %d, want 30", agreement.Terms.NoticePeriodDays)
	}

	// Verify renewal info
	if agreement.RenewalInfo == nil {
		t.Error("GetOwnerAgreementByID() RenewalInfo is nil, want non-nil")
	} else {
		if !agreement.RenewalInfo.CanRenew {
			t.Error("GetOwnerAgreementByID() RenewalInfo.CanRenew = false, want true")
		}
	}
}

func TestOwnerPortalService_GetOwnerAgreementByID_InvalidOwnerID(t *testing.T) {
	service, _, _, _ := setupPortalService()

	emptyOwnerID := domain.ID{}
	tenantID := domain.NewID()
	agreementID := domain.NewID()

	_, err := service.GetOwnerAgreementByID(context.Background(), emptyOwnerID, tenantID, agreementID)

	if err == nil {
		t.Error("GetOwnerAgreementByID() expected error for empty owner ID but got none")
	}

	if !strings.Contains(err.Error(), "Owner ID is required") {
		t.Errorf("GetOwnerAgreementByID() error = %v, want error containing 'Owner ID is required'", err)
	}
}

func TestOwnerPortalService_GetOwnerAgreementByID_RepositoryError(t *testing.T) {
	service, repo, _, _ := setupPortalService()

	ownerID := domain.NewID()
	tenantID := domain.NewID()
	agreementID := domain.NewID()

	repo.shouldFailGet = true

	_, err := service.GetOwnerAgreementByID(context.Background(), ownerID, tenantID, agreementID)

	if err == nil {
		t.Error("GetOwnerAgreementByID() expected error for repository failure but got none")
	}

	repo.shouldFailGet = false
}

// ========== Phase C: GetAnnualStatement aggregator-driven tests ==========

// mockPortalAggregator records every Aggregate call and replays
// pre-seeded snapshots by month index (1-based). Tests assert:
//   - exactly 12 calls per GetAnnualStatement invocation
//   - period bounds are correct for each month
//   - the projection layer faithfully sums recovered amounts
type mockPortalAggregator struct {
	mu              sync.Mutex
	calls           []aggregator.Period
	snapshotByMonth map[int]*aggregator.OwnerStatementSnapshot
	defaultSnap     *aggregator.OwnerStatementSnapshot
	err             error
}

func (m *mockPortalAggregator) Aggregate(
	ctx context.Context,
	tenantID domain.ID,
	ownerID domain.ID,
	period aggregator.Period,
	opts aggregator.AggregateOptions,
) (*aggregator.OwnerStatementSnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.calls = append(m.calls, period)
	if m.err != nil {
		return nil, m.err
	}
	monthIdx := int(period.Start.Month())
	if snap, ok := m.snapshotByMonth[monthIdx]; ok {
		return snap, nil
	}
	if m.defaultSnap != nil {
		return m.defaultSnap, nil
	}
	return &aggregator.OwnerStatementSnapshot{
		Currency:   "XOF",
		Period:     period,
		Properties: []aggregator.PropertySnapshot{},
	}, nil
}

// TestGetAnnualStatement_LegacyPath_AggregatorNotWired verifies that when the
// aggregator is nil (test bootstrap without cross-module init), the service
// returns the legacy statement untouched.
func TestGetAnnualStatement_LegacyPath_AggregatorNotWired(t *testing.T) {
	service, repo, _, _ := setupPortalService()
	// Aggregator intentionally not set.

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	stmt, err := service.GetAnnualStatement(ctx, ownerID, tenantID, 2026)
	if err != nil {
		t.Fatalf("GetAnnualStatement() unexpected error = %v", err)
	}
	if stmt == nil {
		t.Fatal("GetAnnualStatement() returned nil statement")
	}
	if stmt.Year != 2026 {
		t.Errorf("expected year 2026, got %d", stmt.Year)
	}
	_ = repo // repo's mock returns &AnnualOwnerStatement{Year: year}
}

// TestGetAnnualStatement_AggregatorPath_TwelveCalls verifies the aggregator is
// invoked exactly 12 times with the correct monthly period bounds.
func TestGetAnnualStatement_AggregatorPath_TwelveCalls(t *testing.T) {
	service, _, _, _ := setupPortalService()
	mockAgg := &mockPortalAggregator{
		snapshotByMonth: map[int]*aggregator.OwnerStatementSnapshot{},
	}
	service.SetAggregator(mockAgg)

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	year := 2026

	if _, err := service.GetAnnualStatement(ctx, ownerID, tenantID, year); err != nil {
		t.Fatalf("GetAnnualStatement() error = %v", err)
	}

	if got, want := len(mockAgg.calls), 12; got != want {
		t.Fatalf("expected exactly %d aggregator calls, got %d", want, got)
	}

	for i, p := range mockAgg.calls {
		expectedStart := time.Date(year, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		if !p.Start.Equal(expectedStart) {
			t.Errorf("call %d: expected start %v, got %v", i, expectedStart, p.Start)
		}
		expectedEnd := expectedStart.AddDate(0, 1, 0).Add(-time.Second)
		if !p.End.Equal(expectedEnd) {
			t.Errorf("call %d: expected end %v, got %v", i, expectedEnd, p.End)
		}
	}
}

// TestGetAnnualStatement_RecoveryKPIs_FromAggregatorExpectedRent verifies the
// recovery-rate / net-yield KPIs are computed from the aggregator's expected rent
// (Σ per-tenant RentDue), NOT the legacy rent_payments-derived denominator that
// read 0 for invoice-mode tenants. Regression for the KCRA "0 % Taux de
// Recouvrement despite real collections" report.
func TestGetAnnualStatement_RecoveryKPIs_FromAggregatorExpectedRent(t *testing.T) {
	service, _, _, _ := setupPortalService()
	mockAgg := &mockPortalAggregator{snapshotByMonth: map[int]*aggregator.OwnerStatementSnapshot{}}
	service.SetAggregator(mockAgg)

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	year := 2026
	propID := domain.NewID()

	// Expected rent 100_000/month for two months (Σ RentDue = 200_000); recovered
	// 100_000 + 50_000 = 150_000 → RecoveryRate = 75 %. No expenses → NetYield 75 %.
	for monthIdx, rec := range map[int]int64{1: 100_000, 2: 50_000} {
		mockAgg.snapshotByMonth[monthIdx] = &aggregator.OwnerStatementSnapshot{
			Currency: "XOF",
			Properties: []aggregator.PropertySnapshot{
				{
					PropertyID: propID,
					Name:       "Test Property",
					Tenants: []aggregator.TenantSnapshot{
						{Number: 1, Name: "Alice Renter", MonthlyRent: 100_000, RentDue: 100_000, AmountRecovered: rec},
					},
					TotalMonthlyRent: 100_000,
					TotalRecovered:   rec,
				},
			},
		}
	}

	stmt, err := service.GetAnnualStatement(ctx, ownerID, tenantID, year)
	if err != nil {
		t.Fatalf("GetAnnualStatement() error = %v", err)
	}
	if stmt == nil {
		t.Fatal("nil statement")
	}

	if got := stmt.KPIs.RecoveryRate; got < 74.999 || got > 75.001 {
		t.Errorf("RecoveryRate = %v, want 75 (collections/expected = 150k/200k)", got)
	}
	if got := stmt.KPIs.NetYield; got < 74.999 || got > 75.001 {
		t.Errorf("NetYield = %v, want 75 (no expenses)", got)
	}
}

// TestGetAnnualStatement_AggregatorPath_ProjectsRecoveryFields verifies that
// per-month aggregator snapshots are projected correctly into:
//   - PropertyStatement.Tenants[*].Months[i]
//   - PropertyStatement.Subtotal.Months[i] + Total
//   - AnnualOwnerStatement.Collections.Months[i] + Total
//   - BalanceToRemit = Collections - ExpenseTotals (per month)
func TestGetAnnualStatement_AggregatorPath_ProjectsRecoveryFields(t *testing.T) {
	service, _, _, _ := setupPortalService()
	mockAgg := &mockPortalAggregator{
		snapshotByMonth: map[int]*aggregator.OwnerStatementSnapshot{},
	}
	service.SetAggregator(mockAgg)

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()
	year := 2026

	propID := domain.NewID()

	// Seed three months of data with one property and one tenant.
	// Jan: 100_000 recovered, Feb: 150_000, Mar: 200_000.
	for monthIdx, amount := range map[int]int64{1: 100_000, 2: 150_000, 3: 200_000} {
		mockAgg.snapshotByMonth[monthIdx] = &aggregator.OwnerStatementSnapshot{
			Currency: "XOF",
			Properties: []aggregator.PropertySnapshot{
				{
					PropertyID: propID,
					Name:       "Test Property",
					Tenants: []aggregator.TenantSnapshot{
						{
							Number:          1,
							Name:            "Alice Renter",
							MonthlyRent:     100_000,
							AmountRecovered: amount,
						},
					},
					TotalMonthlyRent: 100_000,
					TotalRecovered:   amount,
				},
			},
		}
	}

	stmt, err := service.GetAnnualStatement(ctx, ownerID, tenantID, year)
	if err != nil {
		t.Fatalf("GetAnnualStatement() error = %v", err)
	}
	if stmt == nil {
		t.Fatal("nil statement")
	}

	// Exactly one property in the projection.
	if len(stmt.Properties) != 1 {
		t.Fatalf("expected 1 property, got %d", len(stmt.Properties))
	}
	prop := stmt.Properties[0]
	if prop.PropertyID != propID {
		t.Errorf("propertyID mismatch: got %v, want %v", prop.PropertyID, propID)
	}
	if len(prop.Tenants) != 1 {
		t.Fatalf("expected 1 tenant, got %d", len(prop.Tenants))
	}
	tenant := prop.Tenants[0]
	if tenant.TenantName != "Alice Renter" {
		t.Errorf("tenant name mismatch: %s", tenant.TenantName)
	}
	if tenant.MonthlyRent != 100_000 {
		t.Errorf("monthlyRent mismatch: %v", tenant.MonthlyRent)
	}

	// Per-month tenant cells.
	expectedMonths := map[int]float64{0: 100_000, 1: 150_000, 2: 200_000}
	for i := 0; i < 12; i++ {
		v := tenant.Months[i]
		want, present := expectedMonths[i]
		if !present {
			if v != nil {
				t.Errorf("month %d: expected nil, got %v", i+1, *v)
			}
			continue
		}
		if v == nil {
			t.Errorf("month %d: expected %v, got nil", i+1, want)
			continue
		}
		if *v != want {
			t.Errorf("month %d: expected %v, got %v", i+1, want, *v)
		}
	}

	// Property subtotal == sum of tenant cells.
	expectedTotal := 450_000.0
	if tenant.Total != expectedTotal {
		t.Errorf("tenant.Total: got %v, want %v", tenant.Total, expectedTotal)
	}
	if prop.Subtotal.Total != expectedTotal {
		t.Errorf("prop.Subtotal.Total: got %v, want %v", prop.Subtotal.Total, expectedTotal)
	}
	for i, v := range prop.Subtotal.Months {
		want := float64(0)
		if w, ok := expectedMonths[i]; ok {
			want = w
		}
		if v != want {
			t.Errorf("prop.Subtotal.Months[%d]: got %v, want %v", i, v, want)
		}
	}

	// Grand collections == sum across all properties (we have one, so identical).
	if stmt.Collections.Total != expectedTotal {
		t.Errorf("Collections.Total: got %v, want %v", stmt.Collections.Total, expectedTotal)
	}
	for i := 0; i < 12; i++ {
		got := stmt.Collections.Months[i]
		want := float64(0)
		if w, ok := expectedMonths[i]; ok {
			want = w
		}
		if got != want {
			t.Errorf("Collections.Months[%d]: got %v, want %v", i, got, want)
		}
	}

	// BalanceToRemit per month = Collections - ExpenseTotals.
	// Legacy mock returns empty ExpenseTotals so BalanceToRemit == Collections.
	for i := 0; i < 12; i++ {
		got := stmt.BalanceToRemit.Months[i]
		want := stmt.Collections.Months[i] - stmt.ExpenseTotals.Months[i]
		if got != want {
			t.Errorf("BalanceToRemit.Months[%d]: got %v, want %v", i, got, want)
		}
	}
}

// TestGetAnnualStatement_AggregatorPath_DisbursementFieldsPreserved verifies
// that CumulativeRemitted and OutstandingBalance from the legacy fetch are
// preserved through the aggregator-driven projection (per decisions.md Q4 —
// disbursement-side stays separate).
func TestGetAnnualStatement_AggregatorPath_DisbursementFieldsPreserved(t *testing.T) {
	service, repo, _, _ := setupPortalService()
	// Override the legacy repo to return a non-zero CumulativeRemitted.
	repo.shouldFailGet = false

	mockAgg := &mockPortalAggregator{
		snapshotByMonth: map[int]*aggregator.OwnerStatementSnapshot{
			1: {
				Currency: "XOF",
				Properties: []aggregator.PropertySnapshot{
					{
						PropertyID: domain.NewID(),
						Name:       "P1",
						Tenants: []aggregator.TenantSnapshot{
							{Name: "T1", MonthlyRent: 100_000, AmountRecovered: 100_000},
						},
					},
				},
			},
		},
	}
	service.SetAggregator(mockAgg)

	ctx := context.Background()
	tenantID := domain.NewID()
	ownerID := domain.NewID()

	stmt, err := service.GetAnnualStatement(ctx, ownerID, tenantID, 2026)
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	// The mock legacy repo returns CumulativeRemitted == 0; verify that value is
	// preserved untouched (the aggregator does NOT overwrite it).
	if stmt.CumulativeRemitted != 0 {
		t.Errorf("CumulativeRemitted: expected legacy value 0, got %v", stmt.CumulativeRemitted)
	}
	// OutstandingBalance is derived as BalanceToRemit.Total - CumulativeRemitted.
	if stmt.OutstandingBalance != stmt.BalanceToRemit.Total {
		t.Errorf("OutstandingBalance: expected %v (BalanceToRemit.Total - 0), got %v",
			stmt.BalanceToRemit.Total, stmt.OutstandingBalance)
	}
}

// TestGetAnnualStatement_AggregatorPath_PartialAndOverpaid verifies the
// projection handles Partial + Overpaid payments correctly. The aggregator
// already encodes the Q1 rule (Overpaid → full AmountPaid recovered); the
// portal projection just needs to faithfully sum AmountRecovered into the
// monthly cells without any extra clamping.
func TestGetAnnualStatement_AggregatorPath_PartialAndOverpaid(t *testing.T) {
	service, _, _, _ := setupPortalService()
	mockAgg := &mockPortalAggregator{
		snapshotByMonth: map[int]*aggregator.OwnerStatementSnapshot{},
	}
	service.SetAggregator(mockAgg)

	propID := domain.NewID()

	// Seed:
	// Jul: tenant with TWO payment-derived snapshots in one month — already
	// pre-aggregated by the aggregator into a single tenant row with
	// AmountRecovered = 250_000 (the aggregator-level test verifies the
	// per-payment math; here we only verify the projection sums correctly).
	mockAgg.snapshotByMonth[7] = &aggregator.OwnerStatementSnapshot{
		Currency: "XOF",
		Properties: []aggregator.PropertySnapshot{
			{
				PropertyID: propID,
				Name:       "Triplex",
				Tenants: []aggregator.TenantSnapshot{
					{
						Number:          1,
						Name:            "Bob Tenant",
						MonthlyRent:     200_000,
						AmountRecovered: 250_000, // Partial 200k + Overpaid 50k surplus
					},
				},
			},
		},
	}

	ctx := context.Background()
	stmt, err := service.GetAnnualStatement(ctx, domain.NewID(), domain.NewID(), 2026)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if len(stmt.Properties) != 1 || len(stmt.Properties[0].Tenants) != 1 {
		t.Fatalf("expected 1 property/1 tenant, got %d/%d",
			len(stmt.Properties), len(stmt.Properties[0].Tenants))
	}
	t0 := stmt.Properties[0].Tenants[0]
	julCell := t0.Months[6] // July is index 6 (0-based)
	if julCell == nil {
		t.Fatal("July cell is nil, expected 250_000")
	}
	if *julCell != 250_000 {
		t.Errorf("July cell: got %v, want 250_000", *julCell)
	}
	if t0.Total != 250_000 {
		t.Errorf("tenant total: got %v, want 250_000", t0.Total)
	}
	if stmt.Collections.Months[6] != 250_000 {
		t.Errorf("Collections July: got %v, want 250_000", stmt.Collections.Months[6])
	}
	if stmt.Collections.Total != 250_000 {
		t.Errorf("Collections total: got %v, want 250_000", stmt.Collections.Total)
	}
}

// TestGetAnnualStatement_AggregatorPath_AggregatorErrorFallsBack verifies that
// if the aggregator errors mid-loop, the legacy statement is returned rather
// than 500ing the user.
func TestGetAnnualStatement_AggregatorPath_AggregatorErrorFallsBack(t *testing.T) {
	service, _, _, _ := setupPortalService()
	mockAgg := &mockPortalAggregator{
		err: fmt.Errorf("simulated aggregator failure"),
	}
	service.SetAggregator(mockAgg)

	ctx := context.Background()
	stmt, err := service.GetAnnualStatement(ctx, domain.NewID(), domain.NewID(), 2026)
	if err != nil {
		t.Fatalf("expected fallback to legacy statement, got error: %v", err)
	}
	if stmt == nil {
		t.Fatal("expected non-nil legacy statement, got nil")
	}
	// Year on the legacy mock is what we requested.
	if stmt.Year != 2026 {
		t.Errorf("expected year 2026, got %d", stmt.Year)
	}
}
