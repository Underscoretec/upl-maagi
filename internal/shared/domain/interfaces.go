package domain

import (
	"context"
)

// EventBus defines the interface for publishing domain events
type EventBus interface {
	Publish(ctx context.Context, event DomainEvent) error
	Subscribe(eventType string, handler EventHandler) error
	Close() error
}

// EventHandler defines the interface for handling domain events
type EventHandler interface {
	Handle(ctx context.Context, event DomainEvent) error
	GetEventType() string
}

// EventPublisher defines the interface for publishing domain events
type EventPublisher interface {
	PublishDomainEvents(ctx context.Context, aggregate AggregateRoot) error
	PublishEvent(ctx context.Context, event DomainEvent) error
}

// UnitOfWork defines the interface for managing transactions across multiple repositories
type UnitOfWork interface {
	Begin(ctx context.Context) error
	Commit() error
	Rollback() error
	RegisterRepository(name string, repo interface{})
	GetRepository(name string) interface{}
	Execute(ctx context.Context, fn func(uow UnitOfWork) error) error
}

// CacheManager defines the interface for caching operations
type CacheManager interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl int) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	Clear(ctx context.Context, pattern string) error
}

// Logger defines the interface for logging operations
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	Fatal(msg string, fields ...Field)
	With(fields ...Field) Logger
}

// Field represents a logging field
type Field struct {
	Key   string
	Value interface{}
}

// EmailService defines the interface for email operations
type EmailService interface {
	SendEmail(ctx context.Context, to []string, subject, body string) error
	SendTemplateEmail(ctx context.Context, to []string, template string, data interface{}) error
}

// FileStorageService defines the interface for file storage operations
type FileStorageService interface {
	Upload(ctx context.Context, filename string, content []byte) (string, error)
	Download(ctx context.Context, filename string) ([]byte, error)
	Delete(ctx context.Context, filename string) error
	GeneratePresignedURL(ctx context.Context, filename string, expiration int) (string, error)
}

// SearchService defines the interface for search operations
type SearchService interface {
	Index(ctx context.Context, indexName string, id string, document interface{}) error
	Search(ctx context.Context, indexName string, query SearchQuery) (*SearchResult, error)
	Delete(ctx context.Context, indexName string, id string) error
	BulkIndex(ctx context.Context, indexName string, documents map[string]interface{}) error
}

// SearchQuery represents a search query
type SearchQuery struct {
	Query   string                 `json:"query"`
	Filters map[string]interface{} `json:"filters"`
	Sort    []SortField            `json:"sort"`
	Limit   int                    `json:"limit"`
	Offset  int                    `json:"offset"`
}

// SortField represents a sort field
type SortField struct {
	Field string `json:"field"`
	Order string `json:"order"` // "asc" or "desc"
}

// SearchResult represents search results
type SearchResult struct {
	Total     int64                    `json:"total"`
	Documents []map[string]interface{} `json:"documents"`
	Facets    map[string]interface{}   `json:"facets"`
}

// NotificationService defines the interface for notification operations
type NotificationService interface {
	SendNotification(ctx context.Context, notification Notification) error
	SendBulkNotifications(ctx context.Context, notifications []Notification) error
}

// Notification represents a notification
type Notification struct {
	ID       ID                     `json:"id"`
	Type     string                 `json:"type"`
	Channels []string               `json:"channels"` // email, sms, push, webhook
	To       []string               `json:"to"`
	Subject  string                 `json:"subject"`
	Body     string                 `json:"body"`
	Data     map[string]interface{} `json:"data"`
	Priority string                 `json:"priority"` // low, normal, high, urgent
}

// PaymentGateway defines the interface for payment operations
type PaymentGateway interface {
	ProcessPayment(ctx context.Context, payment PaymentRequest) (*PaymentResult, error)
	RefundPayment(ctx context.Context, transactionID string, amount float64) (*RefundResult, error)
	CheckPaymentStatus(ctx context.Context, transactionID string) (*PaymentStatus, error)
	ValidateWebhook(signature, payload string) bool
}

// PaymentRequest represents a payment request
type PaymentRequest struct {
	Amount      float64           `json:"amount"`
	Currency    string            `json:"currency"`
	Method      string            `json:"method"`
	Description string            `json:"description"`
	Customer    CustomerInfo      `json:"customer"`
	Metadata    map[string]string `json:"metadata"`
}

// CustomerInfo represents customer information for payments
type CustomerInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Name  string `json:"name"`
}

// PaymentResult represents payment processing result
type PaymentResult struct {
	TransactionID string                 `json:"transaction_id"`
	Status        string                 `json:"status"`
	Amount        float64                `json:"amount"`
	Fees          float64                `json:"fees"`
	Currency      string                 `json:"currency"`
	ProcessedAt   string                 `json:"processed_at"`
	Metadata      map[string]interface{} `json:"metadata"`
}

// RefundResult represents refund processing result
type RefundResult struct {
	RefundID      string  `json:"refund_id"`
	TransactionID string  `json:"transaction_id"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	ProcessedAt   string  `json:"processed_at"`
}

// PaymentStatus represents payment status
type PaymentStatus struct {
	TransactionID string  `json:"transaction_id"`
	Status        string  `json:"status"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

// WorkflowDefinitionRepository provides access to workflow definitions stored in
// tenant.workflow_definitions. Definitions are platform-level (not per-tenant) so
// none of the methods carry a tenant ID.
type WorkflowDefinitionRepository interface {
	GetByWorkflowType(ctx context.Context, workflowType string) (*WorkflowDefinition, error)
	GetByID(ctx context.Context, id ID) (*WorkflowDefinition, error)
	List(ctx context.Context) ([]WorkflowDefinition, error)
	ListAll(ctx context.Context) ([]WorkflowDefinition, error)
	Create(ctx context.Context, def *WorkflowDefinition) error
	Update(ctx context.Context, def *WorkflowDefinition) error
}

// RegulatoryProfileRepository provides access to regulatory profiles stored in
// tenant.regulatory_profiles.  Profiles are platform-level and identified either
// by their stable slug ID or by a country code.
// RegulatoryProfileRepository is the L1 (country-pack) READ port. Backed solely by
// config.country_profiles (CFG regulatory cutover — the legacy tenant.regulatory_profiles
// table + its dual-read are retired). Writes/versioning/rollback are handled by the
// /admin/config/countries write path (PostgresCountryConfigStore), not this port.
type RegulatoryProfileRepository interface {
	GetByCountry(ctx context.Context, country string) (*RegulatoryProfile, error)
	// GetMostSpecificByCountry returns the L1 profile covering the country. In the
	// consolidated store the specificity is inherent in the region-base + country-overlay
	// merge (a country row wins over its region row per sub-tree). Returns ErrNotFound
	// when no row covers the country.
	GetMostSpecificByCountry(ctx context.Context, country string) (*RegulatoryProfile, error)
	List(ctx context.Context) ([]RegulatoryProfile, error)
}

// HTTPClient defines the interface for HTTP operations
type HTTPClient interface {
	Request(ctx context.Context, method, url string, body []byte, headers map[string]string) ([]byte, error)
}

// PasswordHasher defines the interface for password hashing operations
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) bool
	NeedsRehash(hash string) bool
}

// TokenGenerator defines the interface for token generation operations
type TokenGenerator interface {
	GenerateAccessToken(userID ID, tenantID ID, roles []string, permissions map[string][]string) (string, error)
	GenerateRefreshToken(userID ID) (string, error)
	ValidateAccessToken(token string) (*TokenClaims, error)
	ValidateRefreshToken(token string) (*RefreshTokenClaims, error)
	RevokeToken(tokenID string) error
}

// TokenClaims represents JWT access token claims
type TokenClaims struct {
	UserID      ID                  `json:"user_id"`
	TenantID    ID                  `json:"tenant_id"`
	Email       string              `json:"email"`
	Roles       []string            `json:"roles"`
	Permissions map[string][]string `json:"permissions"`
	SessionID   string              `json:"session_id"`
	TokenType   string              `json:"token_type"`
	ExpiresAt   int64               `json:"exp"`
	IssuedAt    int64               `json:"iat"`
	Issuer      string              `json:"iss"`
	Audience    string              `json:"aud"`
	JWTID       string              `json:"jti"`
}

// RefreshTokenClaims represents JWT refresh token claims
type RefreshTokenClaims struct {
	UserID    ID     `json:"user_id"`
	SessionID string `json:"session_id"`
	TokenType string `json:"token_type"`
	ExpiresAt int64  `json:"exp"`
	IssuedAt  int64  `json:"iat"`
	Issuer    string `json:"iss"`
	Audience  string `json:"aud"`
	JWTID     string `json:"jti"`
}
