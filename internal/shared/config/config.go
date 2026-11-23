package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	JWT           JWTConfig
	NATS          NATSConfig
	Redis         RedisConfig
	GRPC          GRPCConfig
	FeatureFlags  FeatureFlagsConfig
	Email         EmailConfig
	Passkey       PasskeyConfig
	OpenTelemetry OpenTelemetryConfig

	// dynamicDBProvider manages Vault dynamic database credentials.
	// nil when USE_VAULT_DYNAMIC_DB is not enabled.
	dynamicDBProvider *DynamicDBCredentialProvider
}

// StartDynamicCredentials begins the background lease renewal loop.
// No-op if dynamic credentials are not enabled.
func (c *Config) StartDynamicCredentials() {
	if c.dynamicDBProvider != nil {
		c.dynamicDBProvider.Start()
	}
}

// StopDynamicCredentials stops the background lease renewal loop.
// No-op if dynamic credentials are not enabled.
func (c *Config) StopDynamicCredentials() {
	if c.dynamicDBProvider != nil {
		c.dynamicDBProvider.Stop()
	}
}

// OpenTelemetryConfig contains OpenTelemetry observability configuration
type OpenTelemetryConfig struct {
	Enabled      bool   // Enable/disable OpenTelemetry
	ServiceName  string // Service name for telemetry
	Endpoint     string // OTLP exporter endpoint (e.g., "observability:4317")
	Insecure     bool   // Use insecure connection (no TLS)
	SampleRate   float64 // Trace sample rate (0.0 to 1.0)
}

// PasskeyConfig contains WebAuthn/Passkey configuration
type PasskeyConfig struct {
	RPDisplayName string   // Display name of the Relying Party (e.g., "MAAGI")
	RPID          string   // Relying Party ID (domain name, e.g., "localhost" or "maagi.com")
	RPOrigins     []string // Allowed origins for WebAuthn (e.g., ["http://localhost:5173", "https://maagi.com"])
}

type EmailConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	UseTLS   bool
}

type ServerConfig struct {
	Host           string
	Port           int
	Env            string
	FrontendURL    string   // Primary frontend URL for email links and redirects
	AllowedOrigins []string // Allowed CORS/WebSocket origins (all frontend domains)
}

type DatabaseConfig struct {
	Host              string
	Port              int
	User              string // Runtime login user (DB_USER). Also serves as Goose migration user when MigrationUser is empty.
	Password          string // Runtime login password (DB_PASSWORD). Serves as Goose migration password when MigrationPassword is empty.
	MigrationUser     string // Optional dedicated Goose migration user (DB_MIGRATION_USER). Empty → fall back to User. See dev/prod role parity Phase 2.
	MigrationPassword string // Optional dedicated Goose migration password (DB_MIGRATION_PASSWORD). Empty → fall back to Password.
	AppUser           string // Non-superuser for app queries, subject to RLS (DB_APP_USER)
	AppPassword       string // App user password (DB_APP_PASSWORD)
	Name              string
	SSLMode           string
	ExecutionRole     string // NOLOGIN role assumed via SET ROLE for defense in depth (DB_EXECUTION_ROLE)
}

type JWTConfig struct {
	Secret    string
	ExpiresIn time.Duration
}

type NATSConfig struct {
	URL string
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

type GRPCConfig struct {
	Port    int
	Host    string
	Enabled bool
}

type FeatureFlagsConfig struct {
	GRPCServerEnabled   bool
	UseGRPCFinancial    bool
	GRPCTrafficPercent  int
	EnableFallback      bool
	EnableMetrics       bool
}

func Load() (*Config, error) {
	config := &Config{
		Server: ServerConfig{
			Host:           getEnv("SERVER_HOST", "localhost"),
			Port:           getEnvAsInt("SERVER_PORT", 8080),
			Env:            getEnv("SERVER_ENV", "development"),
			FrontendURL:    getEnvWithFallback("FRONTEND_URL", "EMAIL_BASE_URL", "http://localhost:5173"),
			AllowedOrigins: getEnvAsStringSlice("ALLOWED_ORIGINS", nil),
		},
		Database: DatabaseConfig{
			Host:              getEnv("DB_HOST", "localhost"),
			Port:              getEnvAsInt("DB_PORT", 5432),
			User:              getEnv("DB_USER", "maagi_user"),
			Password:          getEnv("DB_PASSWORD", "maagi_password"),
			MigrationUser:     getEnv("DB_MIGRATION_USER", ""),     // Falls back to DB_USER if empty
			MigrationPassword: getEnv("DB_MIGRATION_PASSWORD", ""), // Falls back to DB_PASSWORD if empty
			AppUser:           getEnv("DB_APP_USER", ""),           // Falls back to DB_USER if empty
			AppPassword:       getEnv("DB_APP_PASSWORD", ""),       // Falls back to DB_PASSWORD if empty
			Name:              getEnv("DB_NAME", "maagi_db"),
			SSLMode:           getEnv("DB_SSL_MODE", "disable"),
			ExecutionRole:     getEnv("DB_EXECUTION_ROLE", ""), // e.g. "app_user"; empty = skip SET ROLE
		},
		JWT: JWTConfig{
			Secret:    getEnv("JWT_SECRET", "your-secret-key-change-this-in-production"),
			ExpiresIn: getEnvAsDuration("JWT_EXPIRES_IN", "24h"),
		},
		NATS: NATSConfig{
			URL: getEnv("NATS_URL", "nats://localhost:4222"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvAsInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
		GRPC: GRPCConfig{
			Host:    getEnv("GRPC_HOST", "localhost"),
			Port:    getEnvAsInt("GRPC_PORT", 9090),
			Enabled: getEnvAsBool("GRPC_ENABLED", false),
		},
		FeatureFlags: FeatureFlagsConfig{
			GRPCServerEnabled:  getEnvAsBool("GRPC_SERVER_ENABLED", false),
			UseGRPCFinancial:   getEnvAsBool("USE_GRPC_FINANCIAL", false),
			GRPCTrafficPercent: getEnvAsInt("GRPC_TRAFFIC_PERCENT", 0),
			EnableFallback:     getEnvAsBool("ENABLE_FALLBACK", true),
			EnableMetrics:      getEnvAsBool("ENABLE_METRICS", true),
		},
		Email: EmailConfig{
			Host:     getEnv("SMTP_HOST", "localhost"),
			Port:     getEnvAsInt("SMTP_PORT", 1025),
			Username: getEnv("SMTP_USERNAME", ""),
			Password: getEnv("SMTP_PASSWORD", ""),
			From:     getEnv("SMTP_FROM", "noreply@maagi.com"),
			UseTLS:   getEnvAsBool("SMTP_TLS", false),
		},
		Passkey: PasskeyConfig{
			RPDisplayName: getEnv("PASSKEY_RP_DISPLAY_NAME", "MAAGI"),
			RPID:          getEnv("PASSKEY_RP_ID", derivePasskeyRPID(getEnvWithFallback("FRONTEND_URL", "EMAIL_BASE_URL", "http://localhost:5173"))),
			RPOrigins:     getEnvAsStringSlice("PASSKEY_RP_ORIGINS", derivePasskeyOrigins(getEnvWithFallback("FRONTEND_URL", "EMAIL_BASE_URL", "http://localhost:5173"))),
		},
		OpenTelemetry: OpenTelemetryConfig{
			Enabled:     getEnvAsBool("OTEL_ENABLED", false),
			ServiceName: getEnv("OTEL_SERVICE_NAME", "maagi-api"),
			Endpoint:    getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
			Insecure:    getEnvAsBool("OTEL_EXPORTER_OTLP_INSECURE", true),
			SampleRate:  getEnvAsFloat("OTEL_SAMPLE_RATE", 1.0),
		},
	}

	// Override secrets from Vault KV (if configured)
	if err := loadSecretsFromVault(config); err != nil {
		fmt.Printf("[VAULT] Secret loading skipped: %v\n", err)
	}

	// Dynamic database credentials from Vault database secrets engine
	if strings.EqualFold(os.Getenv("USE_VAULT_DYNAMIC_DB"), "true") {
		provider, err := NewDynamicDBCredentialProvider()
		if err != nil {
			return nil, fmt.Errorf("failed to init dynamic DB credential provider: %w", err)
		}

		creds, err := provider.FetchInitialCredentials()
		if err != nil {
			return nil, fmt.Errorf("failed to fetch dynamic DB credentials: %w", err)
		}

		// Override app connection credentials with dynamic ones
		config.Database.AppUser = creds.Username
		config.Database.AppPassword = creds.Password
		config.dynamicDBProvider = provider

		fmt.Printf("[VAULT-DB] Dynamic credentials active (TTL-based rotation enabled)\n")
	}

	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return config, nil
}

func (c *Config) validate() error {
	if c.JWT.Secret == "your-secret-key-change-this-in-production" && c.Server.Env == "production" {
		return fmt.Errorf("JWT secret must be changed in production")
	}

	if c.Database.Password == "" {
		return fmt.Errorf("database password is required")
	}

	return nil
}

// GetDatabaseDSN returns the DSN for the runtime login user (DB_USER/DB_PASSWORD).
// This is the connection the API uses at runtime. Goose migrations use
// GetMigrationDSN() — which falls back to GetDatabaseDSN() when no dedicated
// migration credentials are configured, preserving the historical behaviour
// where one role did both jobs.
func (c *Config) GetDatabaseDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

// GetMigrationDSN returns the DSN used for Goose schema migrations.
// Prefers the dedicated migration credentials (DB_MIGRATION_USER /
// DB_MIGRATION_PASSWORD or the Vault secret/data/maagi/migration KV path)
// when set; otherwise falls back to the same credentials as
// GetDatabaseDSN. The fallback preserves backward compatibility with
// environments where one role does both runtime and migration.
//
// Phase 2 of dev/prod role parity — once Phase 3 (dev) and Phase 5
// (staging/prod) configure DB_MIGRATION_USER=migration_role, the
// migrator switches to a dedicated NOLOGIN-by-default role and the
// runtime can be safely demoted in Phase 7.
func (c *Config) GetMigrationDSN() string {
	user := c.Database.MigrationUser
	password := c.Database.MigrationPassword
	if user == "" {
		user = c.Database.User
		password = c.Database.Password
	}
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		user,
		password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

// GetAppDatabaseDSN returns the DSN for the application connection (subject to RLS).
// Falls back to the superuser credentials if DB_APP_USER is not set.
func (c *Config) GetAppDatabaseDSN() string {
	user := c.Database.AppUser
	password := c.Database.AppPassword
	if user == "" {
		user = c.Database.User
		password = c.Database.Password
	}
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		user,
		password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

// GetAppDatabaseDSNBase returns the DSN without user/password fields.
// Used by the dynamic connector to append current credentials per-connection.
func (c *Config) GetAppDatabaseDSNBase() string {
	return fmt.Sprintf("host=%s port=%d dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

// GetDynamicDBProvider returns the dynamic credential provider, or nil if not enabled.
func (c *Config) GetDynamicDBProvider() *DynamicDBCredentialProvider {
	return c.dynamicDBProvider
}

func (c *Config) GetServerAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

func (c *Config) GetRedisAddress() string {
	return fmt.Sprintf("%s:%d", c.Redis.Host, c.Redis.Port)
}

func (c *Config) GetFrontendURL() string {
	return c.Server.FrontendURL
}

// derivePasskeyRPID extracts the hostname from a URL for use as the WebAuthn RP ID.
// Example: "https://app.maagi.com" → "app.maagi.com", "http://localhost:5173" → "localhost"
func derivePasskeyRPID(frontendURL string) string {
	u, err := url.Parse(frontendURL)
	if err != nil || u.Hostname() == "" {
		return "localhost"
	}
	return u.Hostname()
}

// derivePasskeyOrigins returns the frontend URL as the allowed WebAuthn origin.
// The origin includes scheme and host (and port if non-standard).
func derivePasskeyOrigins(frontendURL string) []string {
	u, err := url.Parse(frontendURL)
	if err != nil {
		return []string{"http://localhost:5173"}
	}
	// Origin = scheme + host (including port if present)
	origin := u.Scheme + "://" + u.Host
	return []string{origin}
}

// GetAllowedOrigins returns all origins that should be allowed for CORS and WebSocket.
// Combines: configured AllowedOrigins + FrontendURL + dev defaults.
func (c *Config) GetAllowedOrigins() []string {
	seen := make(map[string]bool)
	var origins []string
	add := func(o string) {
		if o != "" && !seen[o] {
			seen[o] = true
			origins = append(origins, o)
		}
	}

	// Configured origins (from ALLOWED_ORIGINS env)
	for _, o := range c.Server.AllowedOrigins {
		add(o)
	}

	// Frontend URL (primary app domain)
	add(c.Server.FrontendURL)

	// Dev defaults
	for _, o := range []string{
		"http://localhost:5173",
		"http://localhost:5174",
		"http://localhost:3000",
		"http://127.0.0.1:5173",
		"http://127.0.0.1:5174",
	} {
		add(o)
	}

	return origins
}

func (c *Config) IsDevelopment() bool {
	return c.Server.Env == "development"
}

func (c *Config) IsProduction() bool {
	return c.Server.Env == "production"
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvWithFallback tries the primary key, then a fallback key, then the default.
func getEnvWithFallback(primaryKey, fallbackKey, defaultValue string) string {
	if value := os.Getenv(primaryKey); value != "" {
		return value
	}
	if value := os.Getenv(fallbackKey); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue string) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	if duration, err := time.ParseDuration(defaultValue); err == nil {
		return duration
	}
	return time.Hour
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

func getEnvAsStringSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		// Parse comma-separated values
		var result []string
		for _, v := range splitAndTrim(value, ",") {
			if v != "" {
				result = append(result, v)
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return defaultValue
}

func splitAndTrim(s, sep string) []string {
	parts := make([]string, 0)
	for _, p := range splitString(s, sep) {
		trimmed := trimSpace(p)
		if trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return parts
}

func splitString(s, sep string) []string {
	if s == "" {
		return nil
	}
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if i+len(sep) <= len(s) && s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
		}
	}
	result = append(result, s[start:])
	return result
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}

// ---------------------------------------------------------------------------
// Vault secret loading
// ---------------------------------------------------------------------------

// loadSecretsFromVault reads secrets from Vault KV v2 and overrides config values.
// Returns nil if Vault is not configured (USE_VAULT_SECRETS != true).
func loadSecretsFromVault(cfg *Config) error {
	fmt.Println("[VAULT] loadSecretsFromVault called, USE_VAULT_SECRETS=" + os.Getenv("USE_VAULT_SECRETS"))
	if !strings.EqualFold(os.Getenv("USE_VAULT_SECRETS"), "true") {
		return nil
	}

	vc, err := newVaultClient()
	if err != nil {
		return err
	}

	// Database secrets
	if data, err := vc.readKV("secret/data/maagi/database"); err == nil {
		if v, ok := data["password"].(string); ok && v != "" {
			cfg.Database.Password = v
		}
		if v, ok := data["app_password"].(string); ok && v != "" {
			cfg.Database.AppPassword = v
		}
		if v, ok := data["host"].(string); ok && v != "" {
			cfg.Database.Host = v
		}
		if v, ok := data["user"].(string); ok && v != "" {
			cfg.Database.User = v
		}
		if v, ok := data["app_user"].(string); ok && v != "" {
			cfg.Database.AppUser = v
		}
		fmt.Println("[VAULT] Loaded database secrets from Vault")
	} else {
		fmt.Printf("[VAULT] Failed to read database secrets: %v\n", err)
	}

	// Migration credentials (Phase 2 of dev/prod role parity).
	// Optional path — silently skip on NotFound so this works in envs that
	// haven't provisioned the secret yet. When absent, GetMigrationDSN()
	// falls back to the regular database credentials, preserving the
	// historical one-role-for-everything behaviour.
	if data, err := vc.readKV("secret/data/maagi/migration"); err == nil {
		if v, ok := data["user"].(string); ok && v != "" {
			cfg.Database.MigrationUser = v
		}
		if v, ok := data["password"].(string); ok && v != "" {
			cfg.Database.MigrationPassword = v
		}
		fmt.Println("[VAULT] Loaded migration credentials from Vault")
	} else {
		fmt.Printf("[VAULT] Migration credentials not in Vault (will fall back to database creds): %v\n", err)
	}

	// Auth / JWT secrets
	if data, err := vc.readKV("secret/data/maagi/auth"); err == nil {
		if v, ok := data["jwt_secret"].(string); ok && v != "" {
			cfg.JWT.Secret = v
			// Also set env var so auth middleware can access it via os.Getenv
			os.Setenv("JWT_SECRET", v)
		}
		fmt.Println("[VAULT] Loaded auth secrets from Vault")
	} else {
		fmt.Printf("[VAULT] Failed to read auth secrets: %v\n", err)
	}

	// Redis secrets
	if data, err := vc.readKV("secret/data/maagi/redis"); err == nil {
		if v, ok := data["password"].(string); ok && v != "" {
			cfg.Redis.Password = v
		}
		fmt.Println("[VAULT] Loaded Redis secrets from Vault")
	} else {
		fmt.Printf("[VAULT] Failed to read Redis secrets: %v\n", err)
	}

	// SMTP secrets
	if data, err := vc.readKV("secret/data/maagi/smtp"); err == nil {
		if v, ok := data["host"].(string); ok && v != "" {
			cfg.Email.Host = v
		}
		if v, ok := data["port"].(string); ok && v != "" {
			if p, err := strconv.Atoi(v); err == nil && p > 0 {
				cfg.Email.Port = p
			}
		}
		if v, ok := data["username"].(string); ok && v != "" {
			cfg.Email.Username = v
		}
		if v, ok := data["password"].(string); ok && v != "" {
			cfg.Email.Password = v
		}
		if v, ok := data["from"].(string); ok && v != "" {
			cfg.Email.From = v
		}
		if v, ok := data["tls"].(string); ok {
			cfg.Email.UseTLS = v == "true" || v == "1"
		}
		fmt.Println("[VAULT] Loaded SMTP secrets from Vault")
	} else {
		fmt.Printf("[VAULT] Failed to read SMTP secrets: %v\n", err)
	}

	// S3 storage — set env vars so bootstrap modules pick them up via os.Getenv()
	if data, err := vc.readKV("secret/data/maagi/s3"); err == nil {
		setEnvFromVault(data, "access_key_id", "S3_ACCESS_KEY_ID")
		setEnvFromVault(data, "secret_access_key", "S3_SECRET_ACCESS_KEY")
		setEnvFromVault(data, "endpoint", "S3_ENDPOINT")
		setEnvFromVault(data, "region", "S3_REGION")
		setEnvFromVault(data, "bucket_files", "S3_BUCKET_FILES")
		setEnvFromVault(data, "bucket_documents", "S3_BUCKET_DOCUMENTS")
		setEnvFromVault(data, "bucket_backups", "S3_BUCKET_BACKUPS")
		fmt.Println("[VAULT] Loaded S3 secrets from Vault")
	} else {
		fmt.Printf("[VAULT] Failed to read S3 secrets: %v\n", err)
	}

	return nil
}

// setEnvFromVault sets an environment variable from a Vault data map entry.
func setEnvFromVault(data map[string]interface{}, key, envVar string) {
	if v, ok := data[key].(string); ok && v != "" {
		os.Setenv(envVar, v)
	}
}

// vaultClient is a minimal Vault KV v2 client for config loading.
type vaultClient struct {
	mu         sync.RWMutex
	addr       string
	token      string
	httpClient *http.Client
}

// getToken returns the current token (thread-safe).
func (vc *vaultClient) getToken() string {
	vc.mu.RLock()
	defer vc.mu.RUnlock()
	return vc.token
}

// setToken updates the token (thread-safe).
func (vc *vaultClient) setToken(t string) {
	vc.mu.Lock()
	vc.token = t
	vc.mu.Unlock()
}

// lookupTokenTTL returns the remaining TTL of the current token.
func (vc *vaultClient) lookupTokenTTL() (time.Duration, error) {
	req, err := http.NewRequest("GET", vc.addr+"/v1/auth/token/lookup-self", nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("X-Vault-Token", vc.getToken())

	resp, err := vc.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("token lookup failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("token lookup: status %d", resp.StatusCode)
	}

	var result struct {
		Data struct {
			TTL int `json:"ttl"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}
	return time.Duration(result.Data.TTL) * time.Second, nil
}

// renewToken renews the current Vault auth token. Returns the new TTL.
func (vc *vaultClient) renewToken() (time.Duration, error) {
	payload, _ := json.Marshal(map[string]interface{}{
		"increment": "1h",
	})

	req, err := http.NewRequest("POST", vc.addr+"/v1/auth/token/renew-self", bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("X-Vault-Token", vc.getToken())
	req.Header.Set("Content-Type", "application/json")

	resp, err := vc.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("token renewal failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("token renewal: status %d", resp.StatusCode)
	}

	var result struct {
		Auth struct {
			ClientToken   string `json:"client_token"`
			LeaseDuration int    `json:"lease_duration"`
		} `json:"auth"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	if result.Auth.ClientToken != "" {
		vc.setToken(result.Auth.ClientToken)
	}

	return time.Duration(result.Auth.LeaseDuration) * time.Second, nil
}

// reAuthenticate performs a fresh AppRole login to replace an expired token.
func (vc *vaultClient) reAuthenticate() (time.Duration, error) {
	roleID := os.Getenv("VAULT_ROLE_ID")
	secretID := os.Getenv("VAULT_SECRET_ID")
	if roleID == "" || secretID == "" {
		return 0, fmt.Errorf("cannot re-authenticate: VAULT_ROLE_ID or VAULT_SECRET_ID not set")
	}

	token, err := appRoleLogin(vc.addr, roleID, secretID)
	if err != nil {
		return 0, fmt.Errorf("re-authentication failed: %w", err)
	}
	vc.setToken(token)

	// Look up the new token's TTL
	ttl, err := vc.lookupTokenTTL()
	if err != nil {
		return 30 * time.Minute, nil // assume 30min if lookup fails
	}
	return ttl, nil
}

func newVaultClient() (*vaultClient, error) {
	addr := os.Getenv("VAULT_ADDR")
	if addr == "" {
		return nil, fmt.Errorf("VAULT_ADDR not set")
	}

	token := os.Getenv("VAULT_TOKEN")

	// If no static token, authenticate via AppRole
	if token == "" {
		roleID := os.Getenv("VAULT_ROLE_ID")
		secretID := os.Getenv("VAULT_SECRET_ID")
		if roleID == "" || secretID == "" {
			return nil, fmt.Errorf("no Vault credentials (need VAULT_TOKEN or VAULT_ROLE_ID+VAULT_SECRET_ID)")
		}

		var err error
		token, err = appRoleLogin(addr, roleID, secretID)
		if err != nil {
			return nil, fmt.Errorf("Vault AppRole login failed: %w", err)
		}
		fmt.Println("[VAULT] AppRole login successful")
	}

	return &vaultClient{
		addr:       addr,
		token:      token,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func appRoleLogin(addr, roleID, secretID string) (string, error) {
	payload, _ := json.Marshal(map[string]string{
		"role_id":   roleID,
		"secret_id": secretID,
	})

	resp, err := http.Post(addr+"/v1/auth/approle/login", "application/json", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("auth failed (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Auth struct {
			ClientToken string `json:"client_token"`
		} `json:"auth"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.Auth.ClientToken == "" {
		return "", fmt.Errorf("empty client token in auth response")
	}
	return result.Auth.ClientToken, nil
}

// readKV reads a KV v2 secret and returns the inner data map.
func (vc *vaultClient) readKV(path string) (map[string]interface{}, error) {
	req, err := http.NewRequest("GET", vc.addr+"/v1/"+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Vault-Token", vc.getToken())

	resp, err := vc.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("vault read %s: status %d", path, resp.StatusCode)
	}

	var result struct {
		Data struct {
			Data map[string]interface{} `json:"data"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Data.Data, nil
}