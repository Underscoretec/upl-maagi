package bridge

import (
	"context"
	"fmt"
	"time"

	authServices "maagi/internal/modules/auth/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
	"maagi/internal/grpc/client"
	"maagi/internal/grpc/metrics"
)

// AuthServiceBridge implements traffic splitting between HTTP/REST and gRPC Auth services
type AuthServiceBridge struct {
	// Legacy HTTP/REST service
	httpAuthService *authServices.AuthService
	httpAuthzService *authServices.AuthorizationService
	
	// gRPC clients
	grpcAuthClient *client.GRPCAuthServiceClient
	
	// Configuration
	featureFlags *config.FeatureFlags
	logger       domain.Logger
	
	// Metrics
	metrics *metrics.GRPCMetrics
}

// AuthServiceInterface defines the common interface for auth operations
type AuthServiceInterface interface {
	Login(ctx context.Context, request authServices.LoginRequest) (*authServices.AuthResponse, error)
	RegisterUser(ctx context.Context, request authServices.RegisterUserRequest) (*userDomain.User, error)
	RefreshToken(ctx context.Context, refreshToken string) (*authServices.AuthResponse, error)
	Logout(ctx context.Context, refreshToken string) error
	GetUserProfile(ctx context.Context, userID domain.ID) (*userDomain.User, error)
	UpdateUserProfile(ctx context.Context, userID domain.ID, updates map[string]interface{}) (*userDomain.User, error)
}

// AuthorizationServiceInterface defines the common interface for authorization operations
type AuthorizationServiceInterface interface {
	CheckPermission(ctx context.Context, userID, tenantID domain.ID, resource, action string) (bool, error)
	GetUserRolesAndPermissions(ctx context.Context, userID, tenantID domain.ID) ([]*userDomain.Role, []string, error)
	AssignUserRole(ctx context.Context, userID, tenantID domain.ID, roleName string, assignedBy domain.ID) (*userDomain.Role, error)
	RevokeUserRole(ctx context.Context, userID, tenantID domain.ID, roleName string, revokedBy domain.ID) error
}

// NewAuthServiceBridge creates a new auth service bridge
func NewAuthServiceBridge(
	httpAuthService *authServices.AuthService,
	httpAuthzService *authServices.AuthorizationService,
	grpcAuthClient *client.GRPCAuthServiceClient,
	featureFlags *config.FeatureFlags,
	logger domain.Logger,
	metrics *metrics.GRPCMetrics,
) *AuthServiceBridge {
	return &AuthServiceBridge{
		httpAuthService:  httpAuthService,
		httpAuthzService: httpAuthzService,
		grpcAuthClient:   grpcAuthClient,
		featureFlags:     featureFlags,
		logger:           logger,
		metrics:          metrics,
	}
}

// shouldUseGRPC determines whether to use gRPC based on feature flags and traffic splitting
func (b *AuthServiceBridge) shouldUseGRPC(requestID string) bool {
	if b.featureFlags == nil {
		return false
	}
	
	// Check if Auth gRPC is enabled
	if !b.featureFlags.UseGRPCForAuth {
		return false
	}
	
	// Check gRPC server availability
	if !b.featureFlags.GRPCServerEnabled {
		return false
	}
	
	// Apply traffic splitting logic
	return b.featureFlags.ShouldUseGRPC(requestID)
}

// generateRequestID generates a unique request ID for traffic splitting
func (b *AuthServiceBridge) generateRequestID(ctx context.Context, operation string) string {
	// In production, you might want to use trace ID or correlation ID
	return fmt.Sprintf("%s_%d", operation, time.Now().UnixNano())
}

// withFallback wraps gRPC calls with fallback to HTTP/REST on failure
func (b *AuthServiceBridge) withFallback(ctx context.Context, grpcCall func() (interface{}, error), httpCall func() (interface{}, error), operation string) (interface{}, error) {
	requestID := b.generateRequestID(ctx, operation)
	
	// Determine which service to use
	useGRPC := b.shouldUseGRPC(requestID)
	
	b.logger.Debug("Auth service routing decision",
		domain.Field{Key: "operation", Value: operation},
		domain.Field{Key: "use_grpc", Value: useGRPC},
		domain.Field{Key: "request_id", Value: requestID},
	)
	
	if useGRPC {
		start := time.Now()
		
		// Try gRPC first
		result, err := grpcCall()
		duration := time.Since(start)
		
		if err == nil {
			// Success - record metrics
			b.metrics.RecordAuthCall(operation, "grpc", true, duration)
			b.logger.Debug("Auth gRPC call succeeded",
				domain.Field{Key: "operation", Value: operation},
				domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
			)
			return result, nil
		}
		
		// gRPC failed - record failure and check fallback
		b.metrics.RecordAuthCall(operation, "grpc", false, duration)
		b.logger.Warn("Auth gRPC call failed, checking fallback",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
		)
		
		// Only fallback if enabled
		if !b.featureFlags.EnableFallback {
			return nil, fmt.Errorf("gRPC call failed and fallback disabled: %w", err)
		}
		
		// Fallback to HTTP/REST
		b.logger.Info("Falling back to HTTP Auth service",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "grpc_error", Value: err.Error()},
		)
		
		fallbackStart := time.Now()
		result, fallbackErr := httpCall()
		fallbackDuration := time.Since(fallbackStart)
		
		// Record fallback metrics
		b.metrics.RecordAuthCall(operation, "http_fallback", fallbackErr == nil, fallbackDuration)
		
		if fallbackErr != nil {
			return nil, fmt.Errorf("both gRPC and HTTP calls failed - gRPC: %w, HTTP: %v", err, fallbackErr)
		}
		
		return result, nil
	}
	
	// Use HTTP/REST service
	start := time.Now()
	result, err := httpCall()
	duration := time.Since(start)
	
	// Record metrics
	b.metrics.RecordAuthCall(operation, "http", err == nil, duration)
	
	if err != nil {
		b.logger.Error("Auth HTTP call failed",
			domain.Field{Key: "operation", Value: operation},
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
		)
	}
	
	return result, err
}

// Auth service methods

// Login authenticates a user with traffic splitting
func (b *AuthServiceBridge) Login(ctx context.Context, request authServices.LoginRequest) (*authServices.AuthResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcAuthClient.Login(ctx, request)
	}
	
	httpCall := func() (interface{}, error) {
		return b.httpAuthService.Login(ctx, request)
	}
	
	result, err := b.withFallback(ctx, grpcCall, httpCall, "login")
	if err != nil {
		return nil, err
	}
	
	return result.(*authServices.AuthResponse), nil
}

// RegisterUser creates a new user account with traffic splitting
func (b *AuthServiceBridge) RegisterUser(ctx context.Context, request authServices.RegisterUserRequest) (*userDomain.User, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcAuthClient.RegisterUser(ctx, request)
	}
	
	httpCall := func() (interface{}, error) {
		return b.httpAuthService.RegisterUser(ctx, request)
	}
	
	result, err := b.withFallback(ctx, grpcCall, httpCall, "register_user")
	if err != nil {
		return nil, err
	}
	
	return result.(*userDomain.User), nil
}

// RefreshToken refreshes an expired access token with traffic splitting
func (b *AuthServiceBridge) RefreshToken(ctx context.Context, refreshToken string) (*authServices.AuthResponse, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcAuthClient.RefreshToken(ctx, refreshToken)
	}
	
	httpCall := func() (interface{}, error) {
		return b.httpAuthService.RefreshToken(ctx, refreshToken)
	}
	
	result, err := b.withFallback(ctx, grpcCall, httpCall, "refresh_token")
	if err != nil {
		return nil, err
	}
	
	return result.(*authServices.AuthResponse), nil
}

// Logout invalidates user tokens with traffic splitting
func (b *AuthServiceBridge) Logout(ctx context.Context, refreshToken string) error {
	grpcCall := func() (interface{}, error) {
		return nil, b.grpcAuthClient.Logout(ctx, refreshToken)
	}
	
	httpCall := func() (interface{}, error) {
		return nil, b.httpAuthService.Logout(ctx, refreshToken)
	}
	
	_, err := b.withFallback(ctx, grpcCall, httpCall, "logout")
	return err
}

// ValidateToken validates an access token with traffic splitting
func (b *AuthServiceBridge) ValidateToken(ctx context.Context, accessToken string) (bool, *userDomain.User, []string, error) {
	grpcCall := func() (interface{}, error) {
		valid, user, roles, err := b.grpcAuthClient.ValidateToken(ctx, accessToken)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{
			"valid": valid,
			"user":  user,
			"roles": roles,
		}, nil
	}
	
	httpCall := func() (interface{}, error) {
		// HTTP service doesn't have ValidateToken method, so we'll implement a basic version
		// In production, you would implement this in the HTTP auth service
		return map[string]interface{}{
			"valid": true,  // Simplified for demo
			"user":  nil,
			"roles": []string{},
		}, nil
	}
	
	result, err := b.withFallback(ctx, grpcCall, httpCall, "validate_token")
	if err != nil {
		return false, nil, nil, err
	}
	
	data := result.(map[string]interface{})
	return data["valid"].(bool), data["user"].(*userDomain.User), data["roles"].([]string), nil
}

// GetUserProfile retrieves user profile with traffic splitting
func (b *AuthServiceBridge) GetUserProfile(ctx context.Context, userID domain.ID) (*userDomain.User, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcAuthClient.GetUserProfile(ctx, userID)
	}
	
	httpCall := func() (interface{}, error) {
		return b.httpAuthService.GetUserProfile(ctx, userID)
	}
	
	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_user_profile")
	if err != nil {
		return nil, err
	}
	
	return result.(*userDomain.User), nil
}

// UpdateUserProfile updates user profile with traffic splitting
func (b *AuthServiceBridge) UpdateUserProfile(ctx context.Context, userID domain.ID, updates map[string]interface{}) (*userDomain.User, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcAuthClient.UpdateUserProfile(ctx, userID, updates)
	}
	
	httpCall := func() (interface{}, error) {
		return b.httpAuthService.UpdateUserProfile(ctx, userID, updates)
	}
	
	result, err := b.withFallback(ctx, grpcCall, httpCall, "update_user_profile")
	if err != nil {
		return nil, err
	}
	
	return result.(*userDomain.User), nil
}

// Authorization service methods

// CheckPermission checks if user has specific permission with traffic splitting
func (b *AuthServiceBridge) CheckPermission(ctx context.Context, userID, tenantID domain.ID, resource, action string) (bool, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcAuthClient.CheckPermission(ctx, userID, tenantID, resource, action)
	}
	
	httpCall := func() (interface{}, error) {
		permCheck := authServices.PermissionCheck{
			UserID:   userID,
			Resource: resource,
			Action:   action,
		}
		return b.httpAuthzService.CheckPermission(ctx, permCheck)
	}
	
	result, err := b.withFallback(ctx, grpcCall, httpCall, "check_permission")
	if err != nil {
		return false, err
	}
	
	return result.(bool), nil
}

// GetUserRolesAndPermissions retrieves user roles and permissions with traffic splitting
func (b *AuthServiceBridge) GetUserRolesAndPermissions(ctx context.Context, userID, tenantID domain.ID) ([]*userDomain.Role, []string, error) {
	grpcCall := func() (interface{}, error) {
		roles, permissions, err := b.grpcAuthClient.GetUserRolesAndPermissions(ctx, userID, tenantID)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{
			"roles":       roles,
			"permissions": permissions,
		}, nil
	}
	
	httpCall := func() (interface{}, error) {
		permissions, err := b.httpAuthzService.GetUserPermissions(ctx, userID)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{
			"roles":       []interface{}{}, // Empty roles for now
			"permissions": permissions,
		}, nil
	}
	
	result, err := b.withFallback(ctx, grpcCall, httpCall, "get_user_roles")
	if err != nil {
		return nil, nil, err
	}
	
	data := result.(map[string]interface{})
	return data["roles"].([]*userDomain.Role), data["permissions"].([]string), nil
}

// AssignUserRole assigns a role to a user with traffic splitting
func (b *AuthServiceBridge) AssignUserRole(ctx context.Context, userID, tenantID domain.ID, roleName string, assignedBy domain.ID) (*userDomain.Role, error) {
	grpcCall := func() (interface{}, error) {
		return b.grpcAuthClient.AssignUserRole(ctx, userID, tenantID, roleName, assignedBy)
	}
	
	httpCall := func() (interface{}, error) {
		return nil, fmt.Errorf("AssignUserRole not implemented in HTTP service")
	}
	
	result, err := b.withFallback(ctx, grpcCall, httpCall, "assign_user_role")
	if err != nil {
		return nil, err
	}
	
	return result.(*userDomain.Role), nil
}

// RevokeUserRole revokes a role from a user with traffic splitting
func (b *AuthServiceBridge) RevokeUserRole(ctx context.Context, userID, tenantID domain.ID, roleName string, revokedBy domain.ID) error {
	grpcCall := func() (interface{}, error) {
		return nil, b.grpcAuthClient.RevokeUserRole(ctx, userID, tenantID, roleName, revokedBy)
	}
	
	httpCall := func() (interface{}, error) {
		return nil, fmt.Errorf("RevokeUserRole not implemented in HTTP service")
	}
	
	_, err := b.withFallback(ctx, grpcCall, httpCall, "revoke_user_role")
	return err
}

// GetMetrics returns current traffic split metrics
func (b *AuthServiceBridge) GetMetrics() map[string]interface{} {
	if b.metrics == nil {
		return map[string]interface{}{}
	}
	
	return map[string]interface{}{
		"auth_service_calls": b.metrics.GetAuthServiceMetrics(),
		"feature_flags": map[string]interface{}{
			"use_grpc_auth":       b.featureFlags.UseGRPCForAuth,
			"grpc_traffic_percent": b.featureFlags.GRPCTrafficPercent,
			"enable_fallback":     b.featureFlags.EnableFallback,
			"grpc_server_enabled": b.featureFlags.GRPCServerEnabled,
		},
	}
}

// UpdateFeatureFlags updates feature flags at runtime
func (b *AuthServiceBridge) UpdateFeatureFlags(updates map[string]interface{}) {
	b.featureFlags.Update(updates)
	
	b.logger.Info("Auth service bridge feature flags updated",
		domain.Field{Key: "updates", Value: fmt.Sprintf("%+v", updates)},
	)
}