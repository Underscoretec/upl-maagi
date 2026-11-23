package interceptors

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	authServices "maagi/internal/modules/auth/application/services"
	"maagi/internal/shared/domain"
)

// AuthInterceptor provides JWT authentication and authorization for gRPC services
type AuthInterceptor struct {
	authService *authServices.AuthService
	logger      domain.Logger
	
	// Public endpoints that don't require authentication
	publicEndpoints map[string]bool
	
	// Service-to-service endpoints that use different auth
	serviceEndpoints map[string]bool
}

// AuthContext holds authenticated user information
type AuthContext struct {
	UserID       domain.ID
	TenantID     domain.ID
	Email        domain.Email
	Roles        []string
	Permissions  []string
	UIProfile    string
}

// NewAuthInterceptor creates a new authentication interceptor
func NewAuthInterceptor(authService *authServices.AuthService, logger domain.Logger) *AuthInterceptor {
	return &AuthInterceptor{
		authService: authService,
		logger:      logger,
		publicEndpoints: map[string]bool{
			"/auth.v1.AuthService/Login":           true,
			"/auth.v1.AuthService/RefreshToken":    true,
			"/auth.v1.AuthService/ForgotPassword":  true,
			"/auth.v1.AuthService/ResetPassword":   true,
			"/auth.v1.AuthService/VerifyEmail":     true,
			"/grpc.health.v1.Health/Check":         true,
		},
		serviceEndpoints: map[string]bool{
			"/notification.v1.NotificationService/SendNotification": true,
			"/auth.v1.AuthService/ValidateToken":                    true,
		},
	}
}

// UnaryServerInterceptor provides authentication for unary gRPC methods
func (a *AuthInterceptor) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Skip authentication for public endpoints
		if a.publicEndpoints[info.FullMethod] {
			return handler(ctx, req)
		}

		// Handle service-to-service authentication differently
		if a.serviceEndpoints[info.FullMethod] {
			newCtx, err := a.validateServiceAuth(ctx, info.FullMethod)
			if err != nil {
				return nil, err
			}
			return handler(newCtx, req)
		}

		// Validate JWT token for regular endpoints
		newCtx, err := a.validateJWTAuth(ctx, info.FullMethod)
		if err != nil {
			return nil, err
		}

		return handler(newCtx, req)
	}
}

// StreamServerInterceptor provides authentication for streaming gRPC methods
func (a *AuthInterceptor) StreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		// Skip authentication for public endpoints
		if a.publicEndpoints[info.FullMethod] {
			return handler(srv, ss)
		}

		// Handle service-to-service authentication differently
		if a.serviceEndpoints[info.FullMethod] {
			newCtx, err := a.validateServiceAuth(ss.Context(), info.FullMethod)
			if err != nil {
				return err
			}
			wrappedStream := &wrappedStream{ss, newCtx}
			return handler(srv, wrappedStream)
		}

		// Validate JWT token for regular endpoints
		newCtx, err := a.validateJWTAuth(ss.Context(), info.FullMethod)
		if err != nil {
			return err
		}

		wrappedStream := &wrappedStream{ss, newCtx}
		return handler(srv, wrappedStream)
	}
}

// validateJWTAuth validates JWT token and adds auth context
func (a *AuthInterceptor) validateJWTAuth(ctx context.Context, method string) (context.Context, error) {
	// Extract metadata
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		a.logger.Warn("Missing metadata in gRPC request",
			domain.Field{Key: "method", Value: method},
		)
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	// Extract Authorization header
	authHeader := md.Get("authorization")
	if len(authHeader) == 0 {
		a.logger.Warn("Missing authorization header",
			domain.Field{Key: "method", Value: method},
		)
		return nil, status.Error(codes.Unauthenticated, "missing authorization header")
	}

	// Extract Bearer token
	token := strings.TrimPrefix(authHeader[0], "Bearer ")
	if token == authHeader[0] {
		a.logger.Warn("Invalid authorization header format",
			domain.Field{Key: "method", Value: method},
		)
		return nil, status.Error(codes.Unauthenticated, "invalid authorization header format")
	}

	// Validate token with auth service
	claims, err := a.authService.ValidateToken(token)
	if err != nil {
		a.logger.Warn("Token validation failed",
			domain.Field{Key: "method", Value: method},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}

	// Convert string IDs to domain.ID
	userID, err := domain.ParseID(claims.UserID)
	if err != nil {
		return nil, status.Error(codes.Internal, "invalid user ID")
	}
	tenantID, err := domain.ParseID(claims.TenantID)
	if err != nil {
		return nil, status.Error(codes.Internal, "invalid tenant ID")
	}
	email, err := domain.NewEmail(claims.Email)
	if err != nil {
		return nil, status.Error(codes.Internal, "invalid email")
	}

	// Create auth context
	authCtx := &AuthContext{
		UserID:      userID,
		TenantID:    tenantID,
		Email:       email,
		Roles:       claims.Roles,
		Permissions: []string{}, // JWTClaims doesn't have Permissions field
		UIProfile:   "",         // JWTClaims doesn't have UIProfile field
	}

	// Add auth context to gRPC context
	newCtx := context.WithValue(ctx, "auth", authCtx)
	
	// Also add individual fields for easier access
	newCtx = context.WithValue(newCtx, "user_id", userID)
	newCtx = context.WithValue(newCtx, "tenant_id", tenantID)
	newCtx = context.WithValue(newCtx, "email", email)

	a.logger.Debug("JWT authentication successful",
		domain.Field{Key: "method", Value: method},
		domain.Field{Key: "user_id", Value: userID.String()},
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	return newCtx, nil
}

// validateServiceAuth validates service-to-service authentication
func (a *AuthInterceptor) validateServiceAuth(ctx context.Context, method string) (context.Context, error) {
	// Extract metadata
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	// Check for service token
	serviceToken := md.Get("x-service-token")
	if len(serviceToken) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing service token")
	}

	// Validate service token (simplified - in production this would be more sophisticated)
	if !a.validateServiceToken(serviceToken[0]) {
		a.logger.Warn("Invalid service token",
			domain.Field{Key: "method", Value: method},
		)
		return nil, status.Error(codes.Unauthenticated, "invalid service token")
	}

	// Extract service identity
	serviceID := md.Get("x-service-id")
	if len(serviceID) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing service id")
	}

	// Add service context
	newCtx := context.WithValue(ctx, "service_id", serviceID[0])
	newCtx = context.WithValue(newCtx, "auth_type", "service")

	a.logger.Debug("Service authentication successful",
		domain.Field{Key: "method", Value: method},
		domain.Field{Key: "service_id", Value: serviceID[0]},
	)

	return newCtx, nil
}

// validateServiceToken validates service-to-service authentication token
func (a *AuthInterceptor) validateServiceToken(token string) bool {
	if token == "" {
		return false
	}
	
	// Enhanced validation with multiple strategies
	
	// Strategy 1: JWT-based service tokens
	if strings.HasPrefix(token, "service.") {
		return a.validateServiceJWT(token)
	}
	
	// Strategy 2: Pre-shared key with HMAC
	if len(token) >= 64 {
		return a.validateHMACServiceToken(token)
	}
	
	// Fallback: Basic validation (for development only)
	if os.Getenv("APP_ENV") == "development" {
		return len(token) >= 32
	}
	
	// In production, reject tokens that don't match secure patterns
	return false
}

// RequirePermission creates a middleware that checks for specific permissions
func (a *AuthInterceptor) RequirePermission(permission string) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		authCtx := GetAuthContext(ctx)
		if authCtx == nil {
			return nil, status.Error(codes.Unauthenticated, "authentication required")
		}

		// Check if user has required permission
		hasPermission := false
		for _, perm := range authCtx.Permissions {
			if perm == permission {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			a.logger.Warn("Permission denied",
				domain.Field{Key: "method", Value: info.FullMethod},
				domain.Field{Key: "user_id", Value: authCtx.UserID.String()},
				domain.Field{Key: "required_permission", Value: permission},
			)
			return nil, status.Error(codes.PermissionDenied, fmt.Sprintf("permission %s required", permission))
		}

		return handler(ctx, req)
	}
}

// RequireRole creates a middleware that checks for specific roles
func (a *AuthInterceptor) RequireRole(role string) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		authCtx := GetAuthContext(ctx)
		if authCtx == nil {
			return nil, status.Error(codes.Unauthenticated, "authentication required")
		}

		// Check if user has required role
		hasRole := false
		for _, userRole := range authCtx.Roles {
			if userRole == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			a.logger.Warn("Role denied",
				domain.Field{Key: "method", Value: info.FullMethod},
				domain.Field{Key: "user_id", Value: authCtx.UserID.String()},
				domain.Field{Key: "required_role", Value: role},
			)
			return nil, status.Error(codes.PermissionDenied, fmt.Sprintf("role %s required", role))
		}

		return handler(ctx, req)
	}
}

// GetAuthContext extracts auth context from gRPC context
func GetAuthContext(ctx context.Context) *AuthContext {
	if authCtx, ok := ctx.Value("auth").(*AuthContext); ok {
		return authCtx
	}
	return nil
}

// GetUserID extracts user ID from gRPC context
func GetUserID(ctx context.Context) (domain.ID, bool) {
	if userID, ok := ctx.Value("user_id").(domain.ID); ok {
		return userID, true
	}
	return domain.ID{}, false
}

// GetTenantID extracts tenant ID from gRPC context
func GetTenantID(ctx context.Context) (domain.ID, bool) {
	if tenantID, ok := ctx.Value("tenant_id").(domain.ID); ok {
		return tenantID, true
	}
	return domain.ID{}, false
}

// GetUserEmail extracts user email from gRPC context
func GetUserEmail(ctx context.Context) (domain.Email, bool) {
	if email, ok := ctx.Value("email").(domain.Email); ok {
		return email, true
	}
	return domain.Email{}, false
}

// wrappedStream wraps grpc.ServerStream with new context
type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context {
	return w.ctx
}

// TenantScopedInterceptor ensures requests are scoped to the authenticated user's tenant
func (a *AuthInterceptor) TenantScopedInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		authCtx := GetAuthContext(ctx)
		if authCtx == nil {
			return nil, status.Error(codes.Unauthenticated, "authentication required for tenant-scoped operation")
		}

		// Validate tenant access based on request type
		if err := a.validateTenantAccess(ctx, req, authCtx); err != nil {
			return nil, status.Error(codes.PermissionDenied, err.Error())
		}
		
		return handler(ctx, req)
	}
}

// validateTenantAccess validates that the request is scoped to the user's tenant
func (a *AuthInterceptor) validateTenantAccess(ctx context.Context, req interface{}, authCtx *AuthContext) error {
	
	// Check if request has tenant-related fields
	reqValue := reflect.ValueOf(req)
	if reqValue.Kind() == reflect.Ptr {
		reqValue = reqValue.Elem()
	}
	
	if reqValue.Kind() != reflect.Struct {
		return nil // Non-struct requests don't need tenant validation
	}
	
	reqType := reqValue.Type()
	
	// Look for tenant_id fields in the request
	for i := 0; i < reqValue.NumField(); i++ {
		field := reqValue.Field(i)
		fieldType := reqType.Field(i)
		fieldName := strings.ToLower(fieldType.Name)
		
		// Check for tenant ID fields
		if strings.Contains(fieldName, "tenant") && strings.Contains(fieldName, "id") {
			if field.Kind() == reflect.String && field.String() != "" {
				requestedTenantID := field.String()
				if authCtx.TenantID.String() != requestedTenantID {
					return fmt.Errorf("cross-tenant access denied: user tenant %s cannot access tenant %s", 
						authCtx.TenantID.String(), requestedTenantID)
				}
			}
		}
		
		// Recursively check nested structures
		if field.Kind() == reflect.Struct {
			if err := a.validateNestedTenantAccess(field, authCtx); err != nil {
				return err
			}
		} else if field.Kind() == reflect.Ptr && !field.IsNil() && field.Elem().Kind() == reflect.Struct {
			if err := a.validateNestedTenantAccess(field.Elem(), authCtx); err != nil {
				return err
			}
		}
	}
	
	return nil
}

// validateNestedTenantAccess recursively validates tenant access in nested structures
func (a *AuthInterceptor) validateNestedTenantAccess(structValue reflect.Value, authCtx *AuthContext) error {
	
	structType := structValue.Type()
	
	for i := 0; i < structValue.NumField(); i++ {
		field := structValue.Field(i)
		fieldType := structType.Field(i)
		fieldName := strings.ToLower(fieldType.Name)
		
		// Check for tenant ID fields
		if strings.Contains(fieldName, "tenant") && strings.Contains(fieldName, "id") {
			if field.Kind() == reflect.String && field.String() != "" {
				requestedTenantID := field.String()
				if authCtx.TenantID.String() != requestedTenantID {
					return fmt.Errorf("cross-tenant access denied in nested field %s: user tenant %s cannot access tenant %s", 
						fieldType.Name, authCtx.TenantID.String(), requestedTenantID)
				}
			}
		}
		
		// Continue recursion for nested structures
		if field.Kind() == reflect.Struct {
			if err := a.validateNestedTenantAccess(field, authCtx); err != nil {
				return err
			}
		} else if field.Kind() == reflect.Ptr && !field.IsNil() && field.Elem().Kind() == reflect.Struct {
			if err := a.validateNestedTenantAccess(field.Elem(), authCtx); err != nil {
				return err
			}
		}
	}
	
	return nil
}

// AuditInterceptor logs all gRPC calls for audit purposes
func (a *AuthInterceptor) AuditInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		authCtx := GetAuthContext(ctx)
		
		// Log the gRPC call for audit
		logFields := []domain.Field{
			{Key: "method", Value: info.FullMethod},
			{Key: "timestamp", Value: time.Now().UTC()},
		}

		if authCtx != nil {
			logFields = append(logFields,
				domain.Field{Key: "user_id", Value: authCtx.UserID.String()},
				domain.Field{Key: "tenant_id", Value: authCtx.TenantID.String()},
				domain.Field{Key: "email", Value: authCtx.Email.String()},
			)
		}

		a.logger.Info("gRPC call audit", logFields...)

		return handler(ctx, req)
	}
}

// validateServiceJWT validates JWT-based service tokens
func (a *AuthInterceptor) validateServiceJWT(token string) bool {
	// Remove "service." prefix
	jwtToken := strings.TrimPrefix(token, "service.")
	
	// Get service JWT secret from environment
	serviceSecret := os.Getenv("GRPC_SERVICE_JWT_SECRET")
	if serviceSecret == "" {
		a.logger.Warn("GRPC_SERVICE_JWT_SECRET not configured for service JWT validation")
		return false
	}
	
	// Parse and validate JWT
	parsedToken, err := jwt.ParseWithClaims(jwtToken, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(serviceSecret), nil
	})
	
	if err != nil {
		a.logger.Error("Invalid service JWT", domain.Field{Key: "error", Value: err.Error()})
		return false
	}
	
	if !parsedToken.Valid {
		a.logger.Error("Service JWT is not valid")
		return false
	}
	
	// Check service-specific claims
	if claims, ok := parsedToken.Claims.(jwt.MapClaims); ok {
		// Validate that this is indeed a service token
		if tokenType, exists := claims["type"]; !exists || tokenType != "service" {
			a.logger.Error("JWT does not contain valid service type claim")
			return false
		}
		
		// Check expiration (already handled by jwt.Parse, but double-check)
		if exp, exists := claims["exp"]; exists {
			if expTime, ok := exp.(float64); ok {
				if time.Now().Unix() > int64(expTime) {
					a.logger.Error("Service JWT has expired")
					return false
				}
			}
		}
		
		a.logger.Info("Service JWT validation successful",
			domain.Field{Key: "service_id", Value: claims["service_id"]},
			domain.Field{Key: "issued_at", Value: claims["iat"]},
		)
		return true
	}
	
	return false
}

// validateHMACServiceToken validates HMAC-based service tokens
func (a *AuthInterceptor) validateHMACServiceToken(token string) bool {
	// Expected format: timestamp:service_id:signature
	parts := strings.Split(token, ":")
	if len(parts) != 3 {
		a.logger.Error("Invalid HMAC service token format")
		return false
	}
	
	timestamp, serviceID, providedSignature := parts[0], parts[1], parts[2]
	
	// Get service shared secret from environment
	sharedSecret := os.Getenv("GRPC_SERVICE_SHARED_SECRET")
	if sharedSecret == "" {
		a.logger.Warn("GRPC_SERVICE_SHARED_SECRET not configured for HMAC validation")
		return false
	}
	
	// Validate timestamp (within 5 minutes)
	timestampInt, err := time.Parse("20060102150405", timestamp)
	if err != nil {
		a.logger.Error("Invalid timestamp format in HMAC token", domain.Field{Key: "error", Value: err.Error()})
		return false
	}
	
	if time.Since(timestampInt) > 5*time.Minute {
		a.logger.Error("HMAC service token has expired",
			domain.Field{Key: "timestamp", Value: timestamp},
			domain.Field{Key: "age", Value: time.Since(timestampInt).String()},
		)
		return false
	}
	
	// Calculate expected signature
	message := fmt.Sprintf("%s:%s", timestamp, serviceID)
	mac := hmac.New(sha256.New, []byte(sharedSecret))
	mac.Write([]byte(message))
	expectedSignature := hex.EncodeToString(mac.Sum(nil))
	
	// Compare signatures using constant-time comparison
	if !hmac.Equal([]byte(providedSignature), []byte(expectedSignature)) {
		a.logger.Error("HMAC service token signature validation failed",
			domain.Field{Key: "service_id", Value: serviceID},
			domain.Field{Key: "timestamp", Value: timestamp},
		)
		return false
	}
	
	a.logger.Info("HMAC service token validation successful",
		domain.Field{Key: "service_id", Value: serviceID},
		domain.Field{Key: "timestamp", Value: timestamp},
	)
	
	return true
}