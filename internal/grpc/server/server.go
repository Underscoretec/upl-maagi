package server

import (
	"context"
	"fmt"
	"net"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	authServices "maagi/internal/modules/auth/application/services"
	notificationServices "maagi/internal/modules/notifications/application/services"
	userServices "maagi/internal/modules/user/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	propertyServices "maagi/internal/modules/property/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/grpc/interceptors"

	financialPb "maagi/internal/grpc/generated/proto/financial/v1"
	authPb "maagi/internal/grpc/generated/proto/auth/v1"
	notificationPb "maagi/internal/grpc/generated/proto/notification/v1"
	userPb "maagi/internal/grpc/generated/proto/user/v1"
	rentalPb "maagi/internal/grpc/generated/proto/rental/v1"
	propertyPb "maagi/internal/grpc/generated/proto/property/v1"
	listingPb "maagi/internal/grpc/generated/proto/listing/v1"

	"github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

// GRPCServerConfig holds the configuration for the gRPC server
type GRPCServerConfig struct {
	Port               int
	MaxMessageSize     int
	MaxConnectionIdle  time.Duration
	MaxConnectionAge   time.Duration
	MaxConnectionAgeGrace time.Duration
	Time               time.Duration
	Timeout            time.Duration
}

// DefaultGRPCServerConfig returns a default configuration
func DefaultGRPCServerConfig() GRPCServerConfig {
	return GRPCServerConfig{
		Port:                  9090,
		MaxMessageSize:        1024 * 1024 * 4, // 4MB
		MaxConnectionIdle:     time.Minute * 5,
		MaxConnectionAge:      time.Hour * 2,
		MaxConnectionAgeGrace: time.Minute * 5,
		Time:                  time.Minute * 10,
		Timeout:               time.Second * 30,
	}
}

// GRPCServer manages the gRPC server with all services
type GRPCServer struct {
	server           *grpc.Server
	config           GRPCServerConfig
	logger           domain.Logger

	// Financial Services
	paymentService   *financialServices.PaymentService
	invoiceService   *financialServices.InvoiceService

	// Auth Services
	authService          *authServices.AuthService
	authorizationService *authServices.AuthorizationService

	// Notification Service
	notificationService *notificationServices.NotificationService

	// User Service
	userService *userServices.UserService

	// Rental Service
	renterProfileService *rentalServices.RenterProfileService

	// Property Services
	propertyService *propertyServices.PropertyService
	listingService  *propertyServices.ListingService
}

// NewGRPCServer creates a new gRPC server with interceptors and services
func NewGRPCServer(
	config GRPCServerConfig,
	logger domain.Logger,
	paymentService *financialServices.PaymentService,
	invoiceService *financialServices.InvoiceService,
	authService *authServices.AuthService,
	authorizationService *authServices.AuthorizationService,
	notificationService *notificationServices.NotificationService,
	userService *userServices.UserService,
	renterProfileService *rentalServices.RenterProfileService,
	propertyService *propertyServices.PropertyService,
	listingService *propertyServices.ListingService,
) *GRPCServer {
	
	// Recovery function for panic handling
	recoveryOpts := []grpc_recovery.Option{
		grpc_recovery.WithRecoveryHandler(func(p interface{}) (err error) {
			logger.Error("gRPC panic recovered", 
				domain.Field{Key: "panic", Value: fmt.Sprintf("%v", p)},
			)
			return status.Errorf(codes.Internal, "internal server error")
		}),
	}

	// Server options with interceptors
	serverOpts := []grpc.ServerOption{
		grpc.MaxRecvMsgSize(config.MaxMessageSize),
		grpc.MaxSendMsgSize(config.MaxMessageSize),
		
		// Keepalive configuration
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle:     config.MaxConnectionIdle,
			MaxConnectionAge:      config.MaxConnectionAge,
			MaxConnectionAgeGrace: config.MaxConnectionAgeGrace,
			Time:                  config.Time,
			Timeout:               config.Timeout,
		}),
		
		// Chain unary interceptors
		grpc.UnaryInterceptor(grpc_middleware.ChainUnaryServer(
			grpc_recovery.UnaryServerInterceptor(recoveryOpts...),
			grpc_prometheus.UnaryServerInterceptor,
			interceptors.LoggingUnaryInterceptor(logger),
			// TODO: Add authentication interceptor when ready
		)),
		
		// Chain stream interceptors
		grpc.StreamInterceptor(grpc_middleware.ChainStreamServer(
			grpc_recovery.StreamServerInterceptor(recoveryOpts...),
			grpc_prometheus.StreamServerInterceptor,
			interceptors.LoggingStreamInterceptor(logger),
			// TODO: Add authentication interceptor when ready
		)),
	}

	server := grpc.NewServer(serverOpts...)

	// Initialize Prometheus metrics
	grpc_prometheus.Register(server)

	return &GRPCServer{
		server:               server,
		config:               config,
		logger:               logger,
		paymentService:       paymentService,
		invoiceService:       invoiceService,
		authService:          authService,
		authorizationService: authorizationService,
		notificationService:  notificationService,
		userService:          userService,
		renterProfileService: renterProfileService,
		propertyService:      propertyService,
		listingService:       listingService,
	}
}

// RegisterServices registers all gRPC services
func (s *GRPCServer) RegisterServices() {
	// Register Financial Services
	paymentServer := NewFinancialPaymentServer(s.paymentService, s.logger)
	financialPb.RegisterPaymentServiceServer(s.server, paymentServer)
	
	// TODO: Register Invoice Service when implemented
	// invoiceServer := NewFinancialInvoiceServer(s.invoiceService, s.logger)
	// financialPb.RegisterInvoiceServiceServer(s.server, invoiceServer)
	
	// Register Auth Services
	authServer := NewAuthServiceServer(s.authService, s.logger)
	authPb.RegisterAuthServiceServer(s.server, authServer)
	
	authorizationServer := NewAuthorizationServiceServer(s.authorizationService, s.logger)
	authPb.RegisterAuthorizationServiceServer(s.server, authorizationServer)
	
	// Register User Management Service
	if s.userService != nil {
		userManagementServer := NewUserManagementServiceServer(s.userService, s.logger)
		userPb.RegisterUserManagementServiceServer(s.server, userManagementServer)
	}
	
	// Register Notification Service
	if s.notificationService != nil {
		notificationGRPCServer := NewNotificationServiceServer(s.notificationService, s.logger)
		notificationPb.RegisterNotificationServiceServer(s.server, notificationGRPCServer)
	}

	// Register Rental Service
	if s.renterProfileService != nil {
		renterManagementServer := NewRenterManagementServer(s.renterProfileService, nil)
		rentalPb.RegisterRenterManagementServiceServer(s.server, renterManagementServer)
	}

	// Register Property Service
	if s.propertyService != nil {
		propertyServer := NewPropertyServiceServer(s.propertyService, s.logger, nil)
		propertyPb.RegisterPropertyServiceServer(s.server, propertyServer)
	}

	// Register Listing Service
	if s.listingService != nil {
		listingServer := NewListingServiceServer(s.listingService, s.logger, nil)
		listingPb.RegisterListingServiceServer(s.server, listingServer)
	}

	// Enable gRPC reflection for development
	reflection.Register(s.server)

	services := "PaymentService, AuthService, AuthorizationService"
	if s.userService != nil {
		services += ", UserManagementService"
	}
	if s.notificationService != nil {
		services += ", NotificationService"
	}
	if s.renterProfileService != nil {
		services += ", RenterManagementService"
	}
	if s.propertyService != nil {
		services += ", PropertyService"
	}
	if s.listingService != nil {
		services += ", ListingService"
	}
	
	s.logger.Info("gRPC services registered",
		domain.Field{Key: "services", Value: services},
	)
}

// Start starts the gRPC server
func (s *GRPCServer) Start() error {
	address := fmt.Sprintf(":%d", s.config.Port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", address, err)
	}

	s.logger.Info("Starting gRPC server",
		domain.Field{Key: "address", Value: address},
		domain.Field{Key: "max_message_size", Value: s.config.MaxMessageSize},
	)

	// Register services
	s.RegisterServices()

	// Start server
	if err := s.server.Serve(listener); err != nil {
		return fmt.Errorf("failed to serve gRPC: %w", err)
	}

	return nil
}

// Stop gracefully stops the gRPC server
func (s *GRPCServer) Stop(ctx context.Context) error {
	s.logger.Info("Stopping gRPC server")
	
	// Create a channel to signal when graceful stop is complete
	stopped := make(chan struct{})
	
	go func() {
		s.server.GracefulStop()
		close(stopped)
	}()
	
	// Wait for graceful stop or context timeout
	select {
	case <-stopped:
		s.logger.Info("gRPC server stopped gracefully")
		return nil
	case <-ctx.Done():
		s.logger.Warn("gRPC server stop timeout, forcing stop")
		s.server.Stop()
		return ctx.Err()
	}
}

// GetServer returns the underlying gRPC server for testing
func (s *GRPCServer) GetServer() *grpc.Server {
	return s.server
}