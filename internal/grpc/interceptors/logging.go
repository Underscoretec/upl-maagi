package interceptors

import (
	"context"
	"time"

	"maagi/internal/shared/domain"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LoggingUnaryInterceptor logs gRPC unary requests and responses
func LoggingUnaryInterceptor(logger domain.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		logger.Info("gRPC request started",
			domain.Field{Key: "method", Value: info.FullMethod},
			domain.Field{Key: "start_time", Value: start.Format(time.RFC3339)},
		)

		resp, err := handler(ctx, req)

		duration := time.Since(start)
		
		if err != nil {
			st, _ := status.FromError(err)
			logger.Error("gRPC request failed",
				domain.Field{Key: "method", Value: info.FullMethod},
				domain.Field{Key: "duration", Value: duration.String()},
				domain.Field{Key: "status_code", Value: st.Code().String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			logger.Info("gRPC request completed",
				domain.Field{Key: "method", Value: info.FullMethod},
				domain.Field{Key: "duration", Value: duration.String()},
				domain.Field{Key: "status_code", Value: codes.OK.String()},
			)
		}

		return resp, err
	}
}

// LoggingStreamInterceptor logs gRPC streaming requests
func LoggingStreamInterceptor(logger domain.Logger) grpc.StreamServerInterceptor {
	return func(srv interface{}, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()

		logger.Info("gRPC stream started",
			domain.Field{Key: "method", Value: info.FullMethod},
			domain.Field{Key: "is_client_stream", Value: info.IsClientStream},
			domain.Field{Key: "is_server_stream", Value: info.IsServerStream},
			domain.Field{Key: "start_time", Value: start.Format(time.RFC3339)},
		)

		err := handler(srv, stream)

		duration := time.Since(start)

		if err != nil {
			st, _ := status.FromError(err)
			logger.Error("gRPC stream failed",
				domain.Field{Key: "method", Value: info.FullMethod},
				domain.Field{Key: "duration", Value: duration.String()},
				domain.Field{Key: "status_code", Value: st.Code().String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			logger.Info("gRPC stream completed",
				domain.Field{Key: "method", Value: info.FullMethod},
				domain.Field{Key: "duration", Value: duration.String()},
				domain.Field{Key: "status_code", Value: codes.OK.String()},
			)
		}

		return err
	}
}