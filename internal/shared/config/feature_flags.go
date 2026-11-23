package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

// FeatureFlags holds all feature flag configurations
type FeatureFlags struct {
	// gRPC Feature Flags
	UseGRPCForFinancial    bool `json:"use_grpc_financial"`
	UseGRPCForAuth         bool `json:"use_grpc_auth"`
	UseGRPCForNotification bool `json:"use_grpc_notification"`
	UseGRPCForProperty     bool `json:"use_grpc_property"`
	UseGRPCForListing      bool `json:"use_grpc_listing"`

	// Traffic Splitting (0-100 percentage)
	GRPCTrafficPercent int `json:"grpc_traffic_percent"`

	// gRPC Configuration
	GRPCServerEnabled bool   `json:"grpc_server_enabled"`
	GRPCServerPort    int    `json:"grpc_server_port"`
	GRPCServerAddress string `json:"grpc_server_address"`

	// Fallback Configuration
	EnableFallback       bool          `json:"enable_fallback"`
	FallbackTimeout      time.Duration `json:"fallback_timeout"`
	CircuitBreakerThresh int           `json:"circuit_breaker_threshold"`

	// Monitoring
	EnableMetrics    bool `json:"enable_metrics"`
	EnableTracing    bool `json:"enable_tracing"`
	LogGRPCRequests  bool `json:"log_grpc_requests"`
	LogGRPCResponses bool `json:"log_grpc_responses"`

	// Performance Testing
	EnableLoadTesting bool `json:"enable_load_testing"`
	MaxConcurrency    int  `json:"max_concurrency"`

	// Performance Optimizations
	EnableCompression bool          `json:"enable_compression"`
	ConnectionPooling bool          `json:"connection_pooling"`
	MaxConnections    int           `json:"max_connections"`
	KeepaliveTime     time.Duration `json:"keepalive_time"`
	KeepaliveTimeout  time.Duration `json:"keepalive_timeout"`

	// User and Property Service Flags
	UseGRPCForUser bool `json:"use_grpc_user"`

	// Agency Onboarding Flags
	SelfSignupEnabled bool `json:"self_signup_enabled"`

	// Invoice-first go-forward: generate the First Invoice on lease activation
	// (docs/implementation/agency/financial/invoice/07). Default OFF; new leases.
	InvoiceGenerationEnabled bool `json:"financial.invoice_generation_enabled"`

	// OCR Feature Flag
	OCREnabled bool `json:"ocr_enabled"`

	// AsyncPaymentClearanceEnabled activates the async clearance workflow for payment
	// methods tagged settles_async=true in the payment-method catalog (cheque,
	// bank_transfer, bank_deposit). When false (default), ProcessPayment always sets
	// clearance_status='cleared' — identical behaviour to pre-Wave-1. When true,
	// async methods are inserted with clearance_status='pending' and the invoice /
	// ledger are only updated when Clear() is called. Clear() and Reverse() are
	// NOT gated by this flag — they work regardless (idempotent on already-cleared
	// payments).
	AsyncPaymentClearanceEnabled bool `json:"async_payment_clearance_enabled"`

	// DisbursementClearanceGateEnabled gates owner-disbursement creation
	// (DisbursementService.Create, payee_type=owner only) against the owner's
	// derived "cleared funds" balance — rent collected minus prior payouts,
	// Σ over financial.ledger_entries (see
	// services.OwnerClearedFundsReader). Default OFF: when false, Create
	// behaves identically to before this flag existed — the gate block is a
	// complete no-op. Vendor/renter/tax_authority/other disbursements are
	// never gated by this flag, regardless of its value.
	DisbursementClearanceGateEnabled bool `json:"financial.disbursement_clearance_gate_enabled"`

	mu sync.RWMutex
}

// DefaultFeatureFlags returns safe default values
func DefaultFeatureFlags() *FeatureFlags {
	return &FeatureFlags{
		// Start with gRPC disabled for safety
		UseGRPCForFinancial:    false,
		UseGRPCForAuth:         false,
		UseGRPCForNotification: false,
		UseGRPCForProperty:     false,
		UseGRPCForListing:      false,
		UseGRPCForUser:         false,

		// Start with 0% traffic to gRPC (100% legacy)
		GRPCTrafficPercent: 0,

		// gRPC Server Configuration
		GRPCServerEnabled: false,
		GRPCServerPort:    9090,
		GRPCServerAddress: "localhost:9090",

		// Fallback Configuration
		EnableFallback:       true,
		FallbackTimeout:      time.Second * 5,
		CircuitBreakerThresh: 5,

		// Invoice-first go-forward generation (IF-6) — now ON by default.
		// Per-lease exclusivity (IF-9) keeps it safe alongside legacy leases;
		// env/GHA can still force it OFF per-env.
		InvoiceGenerationEnabled: true,

		// F2b-B: owner-disbursement clearance gate. OFF by default — current
		// Create behaviour is unchanged until explicitly enabled per env.
		DisbursementClearanceGateEnabled: false,

		// Monitoring defaults
		EnableMetrics:    true,
		EnableTracing:    false,
		LogGRPCRequests:  true,
		LogGRPCResponses: false,

		// Performance Testing
		EnableLoadTesting: false,
		MaxConcurrency:    100,

		// Performance Optimizations
		EnableCompression: true,
		ConnectionPooling: true,
		MaxConnections:    50,
		KeepaliveTime:     30 * time.Second,
		KeepaliveTimeout:  5 * time.Second,
	}
}

// LoadFromEnv loads feature flags from environment variables
func (f *FeatureFlags) LoadFromEnv() {
	f.mu.Lock()
	defer f.mu.Unlock()

	// gRPC Feature Flags
	if val := os.Getenv("USE_GRPC_FINANCIAL"); val != "" {
		f.UseGRPCForFinancial = parseBool(val)
	}
	if val := os.Getenv("USE_GRPC_AUTH"); val != "" {
		f.UseGRPCForAuth = parseBool(val)
	}
	if val := os.Getenv("USE_GRPC_NOTIFICATION"); val != "" {
		f.UseGRPCForNotification = parseBool(val)
	}
	if val := os.Getenv("USE_GRPC_PROPERTY"); val != "" {
		f.UseGRPCForProperty = parseBool(val)
	}
	if val := os.Getenv("USE_GRPC_LISTING"); val != "" {
		f.UseGRPCForListing = parseBool(val)
	}
	if val := os.Getenv("USE_GRPC_USER"); val != "" {
		f.UseGRPCForUser = parseBool(val)
	}

	// OCR
	if val := os.Getenv("OCR_ENABLED"); val != "" {
		f.OCREnabled = parseBool(val)
	}

	// Agency Onboarding
	if val := os.Getenv("SELF_SIGNUP_ENABLED"); val != "" {
		f.SelfSignupEnabled = parseBool(val)
	}

	// Invoice-first go-forward generation (IF-6). Default ON (set in
	// DefaultFeatureFlags). Env-overridable so a given env can still force it OFF;
	// per-lease exclusivity (IF-9) keeps it safe alongside legacy leases.
	if val := os.Getenv("INVOICE_GENERATION_ENABLED"); val != "" {
		f.InvoiceGenerationEnabled = parseBool(val)
	}

	// F2b-B: owner-disbursement clearance gate. Default OFF (set in
	// DefaultFeatureFlags); env-overridable per deployment.
	if val := os.Getenv("DISBURSEMENT_CLEARANCE_GATE_ENABLED"); val != "" {
		f.DisbursementClearanceGateEnabled = parseBool(val)
	}

	// sqlc financial pilot (Track C). Default ON (set in DefaultFeatureFlags);
	// Traffic Splitting
	if val := os.Getenv("GRPC_TRAFFIC_PERCENT"); val != "" {
		if percent, err := strconv.Atoi(val); err == nil && percent >= 0 && percent <= 100 {
			f.GRPCTrafficPercent = percent
		}
	}

	// gRPC Server Configuration
	if val := os.Getenv("GRPC_SERVER_ENABLED"); val != "" {
		f.GRPCServerEnabled = parseBool(val)
	}
	if val := os.Getenv("GRPC_SERVER_PORT"); val != "" {
		if port, err := strconv.Atoi(val); err == nil && port > 0 && port < 65536 {
			f.GRPCServerPort = port
		}
	}
	if val := os.Getenv("GRPC_SERVER_ADDRESS"); val != "" {
		f.GRPCServerAddress = val
	}

	// Fallback Configuration
	if val := os.Getenv("ENABLE_FALLBACK"); val != "" {
		f.EnableFallback = parseBool(val)
	}
	if val := os.Getenv("FALLBACK_TIMEOUT"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			f.FallbackTimeout = duration
		}
	}

	// Monitoring
	if val := os.Getenv("ENABLE_METRICS"); val != "" {
		f.EnableMetrics = parseBool(val)
	}
	if val := os.Getenv("ENABLE_TRACING"); val != "" {
		f.EnableTracing = parseBool(val)
	}
	if val := os.Getenv("LOG_GRPC_REQUESTS"); val != "" {
		f.LogGRPCRequests = parseBool(val)
	}

	// Performance Optimizations
	if val := os.Getenv("ENABLE_COMPRESSION"); val != "" {
		f.EnableCompression = parseBool(val)
	}
	if val := os.Getenv("CONNECTION_POOLING"); val != "" {
		f.ConnectionPooling = parseBool(val)
	}
	if val := os.Getenv("MAX_CONNECTIONS"); val != "" {
		if maxConn, err := strconv.Atoi(val); err == nil && maxConn > 0 {
			f.MaxConnections = maxConn
		}
	}
	if val := os.Getenv("KEEPALIVE_TIME"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			f.KeepaliveTime = duration
		}
	}
	if val := os.Getenv("KEEPALIVE_TIMEOUT"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			f.KeepaliveTimeout = duration
		}
	}
}

// LoadFromFile loads feature flags from a JSON file
func (f *FeatureFlags) LoadFromFile(filename string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, f)
}

// UnmarshalJSON accepts duration fields written either as Go duration strings
// (e.g. "5s") or as the default int64-nanoseconds form. Without this override
// json.Unmarshal rejects "5s" with "cannot unmarshal string into time.Duration",
// silently breaking the whole flag file — every flag falls back to its zero
// value, which for the Alt-B writer flags means "stay on the legacy path".
func (f *FeatureFlags) UnmarshalJSON(data []byte) error {
	type alias FeatureFlags
	aux := struct {
		*alias
		FallbackTimeout  interface{} `json:"fallback_timeout,omitempty"`
		KeepaliveTime    interface{} `json:"keepalive_time,omitempty"`
		KeepaliveTimeout interface{} `json:"keepalive_timeout,omitempty"`
	}{alias: (*alias)(f)}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	parseDuration := func(v interface{}, dst *time.Duration) error {
		switch x := v.(type) {
		case nil:
			return nil
		case string:
			d, err := time.ParseDuration(x)
			if err != nil {
				return fmt.Errorf("invalid duration %q: %w", x, err)
			}
			*dst = d
		case float64:
			*dst = time.Duration(x)
		default:
			return fmt.Errorf("unsupported duration type %T", v)
		}
		return nil
	}

	if err := parseDuration(aux.FallbackTimeout, &f.FallbackTimeout); err != nil {
		return fmt.Errorf("fallback_timeout: %w", err)
	}
	if err := parseDuration(aux.KeepaliveTime, &f.KeepaliveTime); err != nil {
		return fmt.Errorf("keepalive_time: %w", err)
	}
	if err := parseDuration(aux.KeepaliveTimeout, &f.KeepaliveTimeout); err != nil {
		return fmt.Errorf("keepalive_timeout: %w", err)
	}
	return nil
}

// SaveToFile saves current feature flags to a JSON file
func (f *FeatureFlags) SaveToFile(filename string) error {
	f.mu.RLock()
	defer f.mu.RUnlock()

	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// Update safely updates multiple flags at once
func (f *FeatureFlags) Update(updates map[string]interface{}) {
	f.mu.Lock()
	defer f.mu.Unlock()

	for key, value := range updates {
		switch key {
		case "use_grpc_financial":
			if v, ok := value.(bool); ok {
				f.UseGRPCForFinancial = v
			}
		case "use_grpc_auth":
			if v, ok := value.(bool); ok {
				f.UseGRPCForAuth = v
			}
		case "use_grpc_notification":
			if v, ok := value.(bool); ok {
				f.UseGRPCForNotification = v
			}
		case "use_grpc_property":
			if v, ok := value.(bool); ok {
				f.UseGRPCForProperty = v
			}
		case "use_grpc_listing":
			if v, ok := value.(bool); ok {
				f.UseGRPCForListing = v
			}
		case "use_grpc_user":
			if v, ok := value.(bool); ok {
				f.UseGRPCForUser = v
			}
		case "grpc_traffic_percent":
			if v, ok := value.(int); ok && v >= 0 && v <= 100 {
				f.GRPCTrafficPercent = v
			}
		case "enable_fallback":
			if v, ok := value.(bool); ok {
				f.EnableFallback = v
			}
		case "grpc_server_enabled":
			if v, ok := value.(bool); ok {
				f.GRPCServerEnabled = v
			}
		case "enable_compression":
			if v, ok := value.(bool); ok {
				f.EnableCompression = v
			}
		case "connection_pooling":
			if v, ok := value.(bool); ok {
				f.ConnectionPooling = v
			}
		case "max_connections":
			if v, ok := value.(int); ok && v > 0 {
				f.MaxConnections = v
			}
		case "self_signup_enabled":
			if v, ok := value.(bool); ok {
				f.SelfSignupEnabled = v
			}
		}
	}
}

// GetSnapshot returns a read-only copy of current flags
func (f *FeatureFlags) GetSnapshot() FeatureFlags {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return *f
}

// IsGRPCEnabledForFinancial checks if gRPC is enabled for financial operations
func (f *FeatureFlags) IsGRPCEnabledForFinancial() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.UseGRPCForFinancial
}

// IsSelfSignupEnabled checks if self-signup is enabled for agencies
func (f *FeatureFlags) IsSelfSignupEnabled() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.SelfSignupEnabled
}

// IsInvoiceGenerationEnabled reports whether go-forward First Invoice generation
// on lease activation is enabled (default OFF).
func (f *FeatureFlags) IsInvoiceGenerationEnabled() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.InvoiceGenerationEnabled
}

// IsOCREnabled returns whether the OCR feature is enabled.
func (f *FeatureFlags) IsOCREnabled() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.OCREnabled
}

// IsAsyncPaymentClearanceEnabled returns true when the async clearance workflow is
// active. When false (default), ProcessPayment always clears synchronously —
// preserving pre-Wave-1 behaviour. Clear() and Reverse() are never gated.
func (f *FeatureFlags) IsAsyncPaymentClearanceEnabled() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.AsyncPaymentClearanceEnabled
}

// IsDisbursementClearanceGateEnabled reports whether owner-disbursement
// creation is gated against the owner's derived cleared-funds balance
// (default OFF — current behaviour is unchanged until explicitly enabled).
func (f *FeatureFlags) IsDisbursementClearanceGateEnabled() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.DisbursementClearanceGateEnabled
}

// GetGRPCTrafficPercent returns the percentage of traffic to route to gRPC
func (f *FeatureFlags) GetGRPCTrafficPercent() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.GRPCTrafficPercent
}

// ShouldUseGRPC determines if a request should use gRPC based on traffic splitting
func (f *FeatureFlags) ShouldUseGRPC(requestID string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()

	// If gRPC is disabled, always use legacy
	if !f.UseGRPCForFinancial {
		return false
	}

	// If 100% traffic, always use gRPC
	if f.GRPCTrafficPercent >= 100 {
		return true
	}

	// If 0% traffic, always use legacy
	if f.GRPCTrafficPercent <= 0 {
		return false
	}

	// Use consistent hashing based on request ID for traffic splitting
	hash := simpleHash(requestID)
	return hash%100 < f.GRPCTrafficPercent
}

// Helper functions

func parseBool(val string) bool {
	return val == "true" || val == "1" || val == "yes" || val == "on"
}

// Simple hash function for consistent traffic splitting
func simpleHash(s string) int {
	hash := 0
	for _, c := range s {
		hash = hash*31 + int(c)
	}
	if hash < 0 {
		hash = -hash
	}
	return hash
}

// Global feature flags instance
var globalFlags = DefaultFeatureFlags()

// GetGlobalFlags returns the global feature flags instance
func GetGlobalFlags() *FeatureFlags {
	return globalFlags
}

// InitializeFlags initializes global flags with precedence defaults < file < env.
// The JSON file is loaded FIRST (defaults + committed values), then environment
// variables override it — env is the highest-precedence source, so a per-env
// override (e.g. INVOICE_GENERATION_ENABLED=true in dev) wins over the committed
// default in configs/features/feature_flags.json. (Previously env was loaded
// first and the file clobbered it, making every env override that shared a key
// with the file silently ineffective.)
func InitializeFlags(configFile string) error {
	var fileErr error
	if configFile != "" {
		fileErr = globalFlags.LoadFromFile(configFile)
	}

	// Env overrides file + defaults (highest precedence), even if the file failed.
	globalFlags.LoadFromEnv()

	return fileErr
}
