package server

import (
	"context"
	"gophkeeper/internal/auth"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// TODO: Вынести секретный ключ в конфигурацию
var jwtSecretKey = "super-secret-key"

// AuthInterceptor - это gRPC Unary Interceptor, который проверяет JWT токен
// из метаданных входящего запроса. Он пропускает методы Register и Login
// без проверки. Для всех остальных методов он валидирует токен и, в случае успеха,
// помещает userID в контекст запроса для дальнейшего использования в RPC хендлерах.
func AuthInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	if info.FullMethod == "/proto.Auth/Register" || info.FullMethod == "/proto.Auth/Login" {
		return handler(ctx, req)
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "metadata is not provided")
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return nil, status.Error(codes.Unauthenticated, "authorization token is not provided")
	}

	authHeader := authHeaders[0]
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil, status.Error(codes.Unauthenticated, "authorization token format is invalid")
	}
	token := parts[1]

	userID, err := auth.ValidateJWT(token, jwtSecretKey)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	// Добавляем userID в контекст для использования в хендлерах
	newCtx := context.WithValue(ctx, UserIDKey, userID)
	return handler(newCtx, req)
}
