package test

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"maagi/internal/grpc/interceptors"
	authServices "maagi/internal/modules/auth/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/test"
)

func TestAuthInterceptor_UnaryServerInterceptor(t *testing.T) {
	logger := test.NewMockLogger()
	authService := createMockAuthService()
	interceptor := interceptors.NewAuthInterceptor(authService, logger)

	tests := []struct {
		name           string
		method         string
		metadata       map[string]string
		expectedError  codes.Code
		shouldPassAuth bool
	}{
		{
			name:           "public_endpoint_no_auth_required",
			method:         "/auth.v1.AuthService/Login",
			metadata:       map[string]string{},
			expectedError:  codes.OK,
			shouldPassAuth: true,
		},
		{
			name:           "protected_endpoint_missing_auth_header",
			method:         "/user.v1.UserManagementService/GetUser",
			metadata:       map[string]string{},
			expectedError:  codes.Unauthenticated,
			shouldPassAuth: false,
		},
		{
			name:   "protected_endpoint_invalid_auth_format",
			method: "/user.v1.UserManagementService/GetUser",
			metadata: map[string]string{
				"authorization": "InvalidFormat token123",
			},
			expectedError:  codes.Unauthenticated,
			shouldPassAuth: false,
		},
		{
			name:   "protected_endpoint_valid_token",
			method: "/user.v1.UserManagementService/GetUser",
			metadata: map[string]string{
				"authorization": "Bearer valid-jwt-token",
			},
			expectedError:  codes.OK,
			shouldPassAuth: true,
		},
		{
			name:   "protected_endpoint_invalid_token",
			method: "/user.v1.UserManagementService/GetUser",
			metadata: map[string]string{
				"authorization": "Bearer invalid-token",
			},
			expectedError:  codes.Unauthenticated,
			shouldPassAuth: false,
		},
		{
			name:   "service_endpoint_valid_service_token",
			method: "/notification.v1.NotificationService/SendNotification",
			metadata: map[string]string{
				"x-service-token": "valid-service-token-with-32-chars",
				"x-service-id":    "notification-service",
			},
			expectedError:  codes.OK,
			shouldPassAuth: true,
		},
		{
			name:   "service_endpoint_invalid_service_token",
			method: "/notification.v1.NotificationService/SendNotification",
			metadata: map[string]string{
				"x-service-token": "short",
				"x-service-id":    "notification-service",
			},
			expectedError:  codes.Unauthenticated,
			shouldPassAuth: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create context with metadata
			md := metadata.New(tt.metadata)
			ctx := metadata.NewIncomingContext(context.Background(), md)

			// Create mock handler
			called := false
			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				called = true
				return "success", nil
			}

			// Create mock server info
			info := &grpc.UnaryServerInfo{
				FullMethod: tt.method,
			}

			// Call interceptor
			authInterceptor := interceptor.UnaryServerInterceptor()
			_, err := authInterceptor(ctx, nil, info, handler)

			// Check error code
			if tt.expectedError == codes.OK {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
				if !called && tt.shouldPassAuth {
					t.Error("Expected handler to be called")
				}
			} else {
				if err == nil {
					t.Error("Expected error, got nil")
				} else {
					st, ok := status.FromError(err)
					if !ok {
						t.Errorf("Expected gRPC status error, got: %v", err)
					} else if st.Code() != tt.expectedError {
						t.Errorf("Expected error code %v, got: %v", tt.expectedError, st.Code())
					}
				}
				if called {
					t.Error("Expected handler not to be called")
				}
			}
		})
	}
}

func TestAuthInterceptor_RequirePermission(t *testing.T) {
	logger := test.NewMockLogger()
	authService := createMockAuthService()
	interceptor := interceptors.NewAuthInterceptor(authService, logger)

	tests := []struct {
		name          string
		permission    string
		authContext   *interceptors.AuthContext
		expectedError codes.Code
	}{
		{
			name:          "no_auth_context",
			permission:    "users:read",
			authContext:   nil,
			expectedError: codes.Unauthenticated,
		},
		{
			name:       "has_required_permission",
			permission: "users:read",
			authContext: &interceptors.AuthContext{
				UserID:      domain.NewID(),
				TenantID:    domain.NewID(),
				Email:       domain.MustNewEmail("test@example.com"),
				Permissions: []string{"users:read", "users:write"},
			},
			expectedError: codes.OK,
		},
		{
			name:       "missing_required_permission",
			permission: "admin:write",
			authContext: &interceptors.AuthContext{
				UserID:      domain.NewID(),
				TenantID:    domain.NewID(),
				Email:       domain.MustNewEmail("test@example.com"),
				Permissions: []string{"users:read", "users:write"},
			},
			expectedError: codes.PermissionDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.authContext != nil {
				ctx = context.WithValue(ctx, "auth", tt.authContext)
			}

			// Create mock handler
			called := false
			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				called = true
				return "success", nil
			}

			// Create mock server info
			info := &grpc.UnaryServerInfo{
				FullMethod: "/test.Service/TestMethod",
			}

			// Call permission interceptor
			permissionInterceptor := interceptor.RequirePermission(tt.permission)
			_, err := permissionInterceptor(ctx, nil, info, handler)

			// Check error code
			if tt.expectedError == codes.OK {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
				if !called {
					t.Error("Expected handler to be called")
				}
			} else {
				if err == nil {
					t.Error("Expected error, got nil")
				} else {
					st, ok := status.FromError(err)
					if !ok {
						t.Errorf("Expected gRPC status error, got: %v", err)
					} else if st.Code() != tt.expectedError {
						t.Errorf("Expected error code %v, got: %v", tt.expectedError, st.Code())
					}
				}
				if called {
					t.Error("Expected handler not to be called")
				}
			}
		})
	}
}

func TestAuthInterceptor_RequireRole(t *testing.T) {
	logger := test.NewMockLogger()
	authService := createMockAuthService()
	interceptor := interceptors.NewAuthInterceptor(authService, logger)

	tests := []struct {
		name          string
		role          string
		authContext   *interceptors.AuthContext
		expectedError codes.Code
	}{
		{
			name:          "no_auth_context",
			role:          "admin",
			authContext:   nil,
			expectedError: codes.Unauthenticated,
		},
		{
			name: "has_required_role",
			role: "manager",
			authContext: &interceptors.AuthContext{
				UserID:   domain.NewID(),
				TenantID: domain.NewID(),
				Email:    domain.MustNewEmail("test@example.com"),
				Roles:    []string{"user", "manager"},
			},
			expectedError: codes.OK,
		},
		{
			name: "missing_required_role",
			role: "admin",
			authContext: &interceptors.AuthContext{
				UserID:   domain.NewID(),
				TenantID: domain.NewID(),
				Email:    domain.MustNewEmail("test@example.com"),
				Roles:    []string{"user", "manager"},
			},
			expectedError: codes.PermissionDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.authContext != nil {
				ctx = context.WithValue(ctx, "auth", tt.authContext)
			}

			// Create mock handler
			called := false
			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				called = true
				return "success", nil
			}

			// Create mock server info
			info := &grpc.UnaryServerInfo{
				FullMethod: "/test.Service/TestMethod",
			}

			// Call role interceptor
			roleInterceptor := interceptor.RequireRole(tt.role)
			_, err := roleInterceptor(ctx, nil, info, handler)

			// Check error code
			if tt.expectedError == codes.OK {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
				if !called {
					t.Error("Expected handler to be called")
				}
			} else {
				if err == nil {
					t.Error("Expected error, got nil")
				} else {
					st, ok := status.FromError(err)
					if !ok {
						t.Errorf("Expected gRPC status error, got: %v", err)
					} else if st.Code() != tt.expectedError {
						t.Errorf("Expected error code %v, got: %v", tt.expectedError, st.Code())
					}
				}
				if called {
					t.Error("Expected handler not to be called")
				}
			}
		})
	}
}

func TestGetAuthContext(t *testing.T) {
	userID := domain.NewID()
	tenantID := domain.NewID()
	email := domain.MustNewEmail("test@example.com")

	authCtx := &interceptors.AuthContext{
		UserID:      userID,
		TenantID:    tenantID,
		Email:       email,
		Roles:       []string{"user"},
		Permissions: []string{"users:read"},
		UIProfile:   "USER_DASHBOARD",
	}

	// Test with auth context
	ctx := context.WithValue(context.Background(), "auth", authCtx)
	result := interceptors.GetAuthContext(ctx)
	if result == nil {
		t.Error("Expected auth context, got nil")
	} else {
		if result.UserID != userID {
			t.Errorf("Expected user ID %v, got %v", userID, result.UserID)
		}
		if result.TenantID != tenantID {
			t.Errorf("Expected tenant ID %v, got %v", tenantID, result.TenantID)
		}
		if result.Email != email {
			t.Errorf("Expected email %v, got %v", email, result.Email)
		}
	}

	// Test without auth context
	ctx = context.Background()
	result = interceptors.GetAuthContext(ctx)
	if result != nil {
		t.Error("Expected nil auth context, got:", result)
	}
}

func TestGetUserID(t *testing.T) {
	userID := domain.NewID()

	// Test with user ID in context
	ctx := context.WithValue(context.Background(), "user_id", userID)
	result, ok := interceptors.GetUserID(ctx)
	if !ok {
		t.Error("Expected to find user ID")
	}
	if result != userID {
		t.Errorf("Expected user ID %v, got %v", userID, result)
	}

	// Test without user ID in context
	ctx = context.Background()
	_, ok = interceptors.GetUserID(ctx)
	if ok {
		t.Error("Expected not to find user ID")
	}
}

func TestGetTenantID(t *testing.T) {
	tenantID := domain.NewID()

	// Test with tenant ID in context
	ctx := context.WithValue(context.Background(), "tenant_id", tenantID)
	result, ok := interceptors.GetTenantID(ctx)
	if !ok {
		t.Error("Expected to find tenant ID")
	}
	if result != tenantID {
		t.Errorf("Expected tenant ID %v, got %v", tenantID, result)
	}

	// Test without tenant ID in context
	ctx = context.Background()
	_, ok = interceptors.GetTenantID(ctx)
	if ok {
		t.Error("Expected not to find tenant ID")
	}
}

// Mock auth service for testing
func createMockAuthService() *authServices.AuthService {
	// This would be a proper mock in a real test
	// For now, return nil as the interceptor test doesn't actually call the service
	return nil
}

// Benchmark auth interceptor performance
func BenchmarkAuthInterceptor(b *testing.B) {
	logger := test.NewMockLogger()
	authService := createMockAuthService()
	interceptor := interceptors.NewAuthInterceptor(authService, logger)

	ctx := context.Background()
	md := metadata.New(map[string]string{
		"authorization": "Bearer valid-jwt-token",
	})
	ctx = metadata.NewIncomingContext(ctx, md)

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/user.v1.UserManagementService/GetUser",
	}

	authInt := interceptor.UnaryServerInterceptor()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = authInt(ctx, nil, info, handler)
	}
}

// Test concurrent auth interceptor usage
func TestAuthInterceptor_Concurrent(t *testing.T) {
	logger := test.NewMockLogger()
	authService := createMockAuthService()
	interceptor := interceptors.NewAuthInterceptor(authService, logger)

	authInt := interceptor.UnaryServerInterceptor()

	// Test concurrent calls
	concurrency := 100
	done := make(chan bool, concurrency)

	for i := 0; i < concurrency; i++ {
		go func() {
			defer func() { done <- true }()

			// Create context with valid token
			md := metadata.New(map[string]string{
				"authorization": "Bearer valid-jwt-token",
			})
			ctx := metadata.NewIncomingContext(context.Background(), md)

			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				time.Sleep(time.Millisecond) // Simulate some work
				return "success", nil
			}

			info := &grpc.UnaryServerInfo{
				FullMethod: "/user.v1.UserManagementService/GetUser",
			}

			_, err := authInt(ctx, nil, info, handler)
			if err != nil {
				t.Errorf("Unexpected error in concurrent test: %v", err)
			}
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < concurrency; i++ {
		<-done
	}
}