package client

import (
	"context"
	"fmt"
	"time"

	authServices "maagi/internal/modules/auth/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/config"
	
	pb "maagi/internal/grpc/generated/proto/auth/v1"
	commonpb "maagi/internal/grpc/generated/proto/common/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/retry"
)

// GRPCAuthServiceClient implements auth operations using gRPC
type GRPCAuthServiceClient struct {
	conn                *grpc.ClientConn
	authClient          pb.AuthServiceClient
	authorizationClient pb.AuthorizationServiceClient
	logger              domain.Logger
	featureFlags        *config.FeatureFlags
}

// NewGRPCAuthServiceClient creates a new gRPC auth service client
func NewGRPCAuthServiceClient(address string, logger domain.Logger, featureFlags *config.FeatureFlags) (*GRPCAuthServiceClient, error) {
	// Connection options with production-ready interceptors
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(1024*1024*4), // 4MB
			grpc.MaxCallSendMsgSize(1024*1024*4),
		),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                time.Minute,
			Timeout:             time.Second * 20,
			PermitWithoutStream: true,
		}),
		// Add retry and timeout interceptors
		grpc.WithUnaryInterceptor(grpc_middleware.ChainUnaryClient(
			grpc_retry.UnaryClientInterceptor(
				grpc_retry.WithMax(3),
				grpc_retry.WithBackoff(grpc_retry.BackoffExponential(100*time.Millisecond)),
			),
			func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
				// Logging interceptor
				start := time.Now()
				err := invoker(ctx, method, req, reply, cc, opts...)
				duration := time.Since(start)
				
				if err != nil {
					logger.Error("gRPC Auth client call failed",
						domain.Field{Key: "method", Value: method},
						domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
						domain.Field{Key: "error", Value: err.Error()},
					)
				} else {
					logger.Debug("gRPC Auth client call completed",
						domain.Field{Key: "method", Value: method},
						domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
					)
				}
				return err
			},
		)),
	}

	conn, err := grpc.Dial(address, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Auth gRPC server at %s: %w", address, err)
	}

	authClient := pb.NewAuthServiceClient(conn)
	authorizationClient := pb.NewAuthorizationServiceClient(conn)

	return &GRPCAuthServiceClient{
		conn:                conn,
		authClient:          authClient,
		authorizationClient: authorizationClient,
		logger:              logger,
		featureFlags:        featureFlags,
	}, nil
}

// AuthServiceInterface defines the interface that can be implemented by both gRPC and HTTP clients
type AuthServiceInterface interface {
	Login(ctx context.Context, request authServices.LoginRequest) (*authServices.AuthResponse, error)
	RegisterUser(ctx context.Context, request authServices.RegisterUserRequest) (*userDomain.User, error)
	RefreshToken(ctx context.Context, refreshToken string) (*authServices.AuthResponse, error)
	Logout(ctx context.Context, refreshToken string) error
	GetUserProfile(ctx context.Context, userID domain.ID) (*userDomain.User, error)
	UpdateUserProfile(ctx context.Context, userID domain.ID, updates map[string]interface{}) (*userDomain.User, error)
}

// AuthorizationServiceInterface defines the interface for authorization operations
type AuthorizationServiceInterface interface {
	CheckPermission(ctx context.Context, userID, tenantID domain.ID, resource, action string) (bool, error)
	GetUserRolesAndPermissions(ctx context.Context, userID, tenantID domain.ID) ([]*userDomain.Role, []string, error)
	AssignUserRole(ctx context.Context, userID, tenantID domain.ID, roleName string, assignedBy domain.ID) (*userDomain.Role, error)
	RevokeUserRole(ctx context.Context, userID, tenantID domain.ID, roleName string, revokedBy domain.ID) error
}

// Login authenticates a user via gRPC
func (c *GRPCAuthServiceClient) Login(ctx context.Context, request authServices.LoginRequest) (*authServices.AuthResponse, error) {
	c.logger.Info("Authenticating user via gRPC",
		domain.Field{Key: "email", Value: request.Email},
	)

	// Convert to protobuf request
	pbRequest := &pb.LoginRequest{
		Email:    request.Email,
		Password: request.Password,
	}

	// Make gRPC call with timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	response, err := c.authClient.Login(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC Login failed",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "email", Value: request.Email},
		)
		return nil, fmt.Errorf("gRPC authentication failed: %w", err)
	}

	// Convert response
	return &authServices.AuthResponse{
		User:         convertPbUserProfileToUser(response.User),
		AccessToken:  response.AccessToken,
		RefreshToken: response.RefreshToken,
		ExpiresIn:    response.ExpiresIn,
	}, nil
}

// RegisterUser creates a new user account via gRPC
func (c *GRPCAuthServiceClient) RegisterUser(ctx context.Context, request authServices.RegisterUserRequest) (*userDomain.User, error) {
	c.logger.Info("Registering user via gRPC",
		domain.Field{Key: "email", Value: request.Email},
		domain.Field{Key: "initial_role", Value: request.InitialRoleSlug},
	)

	// Convert to protobuf request
	pbRequest := &pb.RegisterUserRequest{
		Email:     request.Email,
		Password:  request.Password,
		FirstName: request.FirstName,
		LastName:  request.LastName,
		Phone:     request.Phone,
		// TODO: Update protobuf to use InitialRoleSlug instead of UserType
		// For now, using a placeholder value since UserType enum was removed
		UserType:  pb.UserType_USER_TYPE_UNSPECIFIED, // request.InitialRoleSlug,
		TenantId:  &commonpb.ID{Value: request.TenantID.String()},
		RoleNames: request.RoleNames,
	}

	// Make gRPC call with timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	response, err := c.authClient.RegisterUser(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC RegisterUser failed",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "email", Value: request.Email},
		)
		return nil, fmt.Errorf("gRPC user registration failed: %w", err)
	}

	return convertPbUserProfileToUser(response.User), nil
}

// RefreshToken refreshes an expired access token via gRPC
func (c *GRPCAuthServiceClient) RefreshToken(ctx context.Context, refreshToken string) (*authServices.AuthResponse, error) {
	c.logger.Info("Refreshing token via gRPC")

	pbRequest := &pb.RefreshTokenRequest{
		RefreshToken: refreshToken,
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	response, err := c.authClient.RefreshToken(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC RefreshToken failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC token refresh failed: %w", err)
	}

	return &authServices.AuthResponse{
		User:         convertPbUserProfileToUser(response.User),
		AccessToken:  response.AccessToken,
		RefreshToken: response.RefreshToken,
		ExpiresIn:    response.ExpiresIn,
	}, nil
}

// Logout invalidates user tokens via gRPC
func (c *GRPCAuthServiceClient) Logout(ctx context.Context, refreshToken string) error {
	c.logger.Info("Logging out user via gRPC")

	pbRequest := &pb.LogoutRequest{
		RefreshToken: refreshToken,
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err := c.authClient.Logout(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC Logout failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("gRPC logout failed: %w", err)
	}

	return nil
}

// ValidateToken validates an access token via gRPC
func (c *GRPCAuthServiceClient) ValidateToken(ctx context.Context, accessToken string) (bool, *userDomain.User, []string, error) {
	c.logger.Debug("Validating token via gRPC")

	pbRequest := &pb.ValidateTokenRequest{
		AccessToken: accessToken,
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	response, err := c.authClient.ValidateToken(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC ValidateToken failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return false, nil, nil, fmt.Errorf("gRPC token validation failed: %w", err)
	}

	var user *userDomain.User
	if response.User != nil {
		user = convertPbUserProfileToUser(response.User)
	}

	return response.Valid, user, response.Roles, nil
}

// GetUserProfile retrieves user profile via gRPC
func (c *GRPCAuthServiceClient) GetUserProfile(ctx context.Context, userID domain.ID) (*userDomain.User, error) {
	c.logger.Info("Getting user profile via gRPC",
		domain.Field{Key: "user_id", Value: userID.String()},
	)

	pbRequest := &pb.GetUserProfileRequest{
		UserId: &commonpb.ID{Value: userID.String()},
		// TenantId will be extracted from context or token in real implementation
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	response, err := c.authClient.GetUserProfile(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC GetUserProfile failed",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "user_id", Value: userID.String()},
		)
		return nil, fmt.Errorf("gRPC get user profile failed: %w", err)
	}

	return convertPbUserProfileToUser(response), nil
}

// UpdateUserProfile updates user profile via gRPC
func (c *GRPCAuthServiceClient) UpdateUserProfile(ctx context.Context, userID domain.ID, updates map[string]interface{}) (*userDomain.User, error) {
	c.logger.Info("Updating user profile via gRPC",
		domain.Field{Key: "user_id", Value: userID.String()},
	)

	pbRequest := &pb.UpdateUserProfileRequest{
		UserId: &commonpb.ID{Value: userID.String()},
		// TenantId will be extracted from context or token in real implementation
		CustomFields: make(map[string]string),
	}

	// Convert updates to protobuf fields
	for key, value := range updates {
		switch key {
		case "first_name":
			if v, ok := value.(string); ok {
				pbRequest.FirstName = &v
			}
		case "last_name":
			if v, ok := value.(string); ok {
				pbRequest.LastName = &v
			}
		case "phone":
			if v, ok := value.(string); ok {
				pbRequest.Phone = &v
			}
		case "status":
			if v, ok := value.(string); ok {
				status := convertStringToPbUserStatus(v)
				pbRequest.Status = &status
			}
		default:
			// Handle custom fields
			if v, ok := value.(string); ok {
				pbRequest.CustomFields[key] = v
			}
		}
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	response, err := c.authClient.UpdateUserProfile(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC UpdateUserProfile failed",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "user_id", Value: userID.String()},
		)
		return nil, fmt.Errorf("gRPC update user profile failed: %w", err)
	}

	return convertPbUserProfileToUser(response), nil
}

// Authorization service methods

// CheckPermission checks if user has specific permission via gRPC
func (c *GRPCAuthServiceClient) CheckPermission(ctx context.Context, userID, tenantID domain.ID, resource, action string) (bool, error) {
	c.logger.Debug("Checking permission via gRPC",
		domain.Field{Key: "user_id", Value: userID.String()},
		domain.Field{Key: "resource", Value: resource},
		domain.Field{Key: "action", Value: action},
	)

	pbRequest := &pb.CheckPermissionRequest{
		UserId:   &commonpb.ID{Value: userID.String()},
		TenantId: &commonpb.ID{Value: tenantID.String()},
		Resource: resource,
		Action:   action,
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	response, err := c.authorizationClient.CheckPermission(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC CheckPermission failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return false, fmt.Errorf("gRPC permission check failed: %w", err)
	}

	return response.Allowed, nil
}

// GetUserRolesAndPermissions retrieves user roles and permissions via gRPC
func (c *GRPCAuthServiceClient) GetUserRolesAndPermissions(ctx context.Context, userID, tenantID domain.ID) ([]*userDomain.Role, []string, error) {
	c.logger.Debug("Getting user roles via gRPC",
		domain.Field{Key: "user_id", Value: userID.String()},
	)

	pbRequest := &pb.GetUserRolesRequest{
		UserId:   &commonpb.ID{Value: userID.String()},
		TenantId: &commonpb.ID{Value: tenantID.String()},
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	response, err := c.authorizationClient.GetUserRoles(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC GetUserRoles failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, nil, fmt.Errorf("gRPC get user roles failed: %w", err)
	}

	// Convert protobuf roles to domain roles
	var roles []*userDomain.Role
	for _, pbRole := range response.Roles {
		roles = append(roles, convertPbUserRoleToRole(pbRole))
	}

	return roles, response.Permissions, nil
}

// AssignUserRole assigns a role to a user via gRPC
func (c *GRPCAuthServiceClient) AssignUserRole(ctx context.Context, userID, tenantID domain.ID, roleName string, assignedBy domain.ID) (*userDomain.Role, error) {
	c.logger.Info("Assigning user role via gRPC",
		domain.Field{Key: "user_id", Value: userID.String()},
		domain.Field{Key: "role_name", Value: roleName},
	)

	pbRequest := &pb.AssignUserRoleRequest{
		UserId:     &commonpb.ID{Value: userID.String()},
		TenantId:   &commonpb.ID{Value: tenantID.String()},
		RoleName:   roleName,
		AssignedBy: &commonpb.ID{Value: assignedBy.String()},
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	response, err := c.authorizationClient.AssignUserRole(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC AssignUserRole failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("gRPC assign user role failed: %w", err)
	}

	return convertPbUserRoleToRole(response.AssignedRole), nil
}

// RevokeUserRole revokes a role from a user via gRPC
func (c *GRPCAuthServiceClient) RevokeUserRole(ctx context.Context, userID, tenantID domain.ID, roleName string, revokedBy domain.ID) error {
	c.logger.Info("Revoking user role via gRPC",
		domain.Field{Key: "user_id", Value: userID.String()},
		domain.Field{Key: "role_name", Value: roleName},
	)

	pbRequest := &pb.RevokeUserRoleRequest{
		UserId:    &commonpb.ID{Value: userID.String()},
		TenantId:  &commonpb.ID{Value: tenantID.String()},
		RoleName:  roleName,
		RevokedBy: &commonpb.ID{Value: revokedBy.String()},
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	_, err := c.authorizationClient.RevokeUserRole(ctx, pbRequest)
	if err != nil {
		c.logger.Error("gRPC RevokeUserRole failed",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("gRPC revoke user role failed: %w", err)
	}

	return nil
}

// ShouldUseGRPC determines if Auth gRPC should be used based on feature flags
func (c *GRPCAuthServiceClient) ShouldUseGRPC(requestID string) bool {
	if c.featureFlags == nil {
		return false
	}
	return c.featureFlags.ShouldUseGRPC(requestID) && c.featureFlags.UseGRPCForAuth
}

// Close closes the gRPC connection
func (c *GRPCAuthServiceClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// HealthCheck checks if the gRPC connection is healthy
func (c *GRPCAuthServiceClient) HealthCheck() error {
	state := c.conn.GetState()
	if state == connectivity.Ready {
		return nil
	}
	return fmt.Errorf("gRPC Auth connection not ready, current state: %s", state.String())
}

// Helper conversion functions

func convertPbUserProfileToUser(pbUser *pb.UserProfile) *userDomain.User {
	if pbUser == nil {
		return nil
	}

	userID, _ := domain.ParseID(pbUser.Id.Value)
	tenantID, _ := domain.ParseID(pbUser.TenantId.Value)
	email, _ := domain.NewEmail(pbUser.Email)

	phone, _ := domain.NewPhone(pbUser.Phone)
	
	user := &userDomain.User{
		AggregateRoot: domain.AggregateRoot{
			Entity: domain.Entity{
				ID:        userID,
				TenantID:  tenantID,
				CreatedAt: pbUser.CreatedAt.AsTime(),
				UpdatedAt: pbUser.UpdatedAt.AsTime(),
				CreatedBy: userID, // Simplified - assume self-created
				UpdatedBy: userID, // Simplified - assume self-updated
			},
		},
		Email:     email,
		FirstName: pbUser.FirstName,
		LastName:  pbUser.LastName,
		Phone:     phone,
		Status:    userDomain.UserStatus(convertPbUserStatusToString(pbUser.Status)),
	}

	if pbUser.LastLogin != nil {
		lastLogin := pbUser.LastLogin.AsTime()
		user.LastLoginAt = &lastLogin
	}

	return user
}


func convertStringToPbUserStatus(status string) pb.UserStatus {
	switch status {
	case "active":
		return pb.UserStatus_USER_STATUS_ACTIVE
	case "inactive":
		return pb.UserStatus_USER_STATUS_INACTIVE
	case "suspended":
		return pb.UserStatus_USER_STATUS_SUSPENDED
	case "pending_verification":
		return pb.UserStatus_USER_STATUS_PENDING_VERIFICATION
	default:
		return pb.UserStatus_USER_STATUS_UNSPECIFIED
	}
}

func convertPbUserStatusToString(status pb.UserStatus) string {
	switch status {
	case pb.UserStatus_USER_STATUS_ACTIVE:
		return "active"
	case pb.UserStatus_USER_STATUS_INACTIVE:
		return "inactive"
	case pb.UserStatus_USER_STATUS_SUSPENDED:
		return "suspended"
	case pb.UserStatus_USER_STATUS_PENDING_VERIFICATION:
		return "pending_verification"
	default:
		return "unspecified"
	}
}

func convertPbUserRoleToRole(pbRole *pb.UserRole) *userDomain.Role {
	if pbRole == nil {
		return nil
	}

	roleID, _ := domain.ParseID(pbRole.Id.Value)
	assignedBy, _ := domain.ParseID(pbRole.AssignedBy.Value)

	// Convert string permissions to Permission structs (simplified)
	var permissions []userDomain.Permission
	for _, permStr := range pbRole.Permissions {
		// Simple conversion - in production this should be more robust
		perm := userDomain.Permission{
			Entity: domain.Entity{
				ID: domain.NewID(),
			},
			Name: permStr,
		}
		permissions = append(permissions, perm)
	}

	return &userDomain.Role{
		AggregateRoot: domain.AggregateRoot{
			Entity: domain.Entity{
				ID:        roleID,
				CreatedAt: pbRole.AssignedAt.AsTime(),
				UpdatedAt: pbRole.AssignedAt.AsTime(),
				CreatedBy: assignedBy,
				UpdatedBy: assignedBy,
				TenantID:  domain.NewID(), // Simplified
			},
		},
		Name:        pbRole.Name,
		Description: pbRole.Description,
		Permissions: permissions,
	}
}