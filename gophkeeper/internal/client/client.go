// Package client содержит вспомогательные функции для gRPC клиента,
// включая создание соединения и interceptor для автоматического добавления
// JWT токена в исходящие запросы.
package client

import (
	"context"
	"fmt"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// AuthInterceptor представляет собой клиентский gRPC Unary Interceptor.
// Он добавляет JWT токен аутентификации в метаданные каждого RPC вызова.
type AuthInterceptor struct {
	token string
}

// NewAuthInterceptor создает новый AuthInterceptor с предоставленным токеном.
func NewAuthInterceptor(token string) *AuthInterceptor {
	return &AuthInterceptor{token: token}
}

// Unary возвращает функцию grpc.UnaryClientInterceptor, которая реализует логику перехватчика.
func (i *AuthInterceptor) Unary() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		// Добавляем токен в метаданные
		md := metadata.New(map[string]string{"authorization": "Bearer " + i.token})
		ctx = metadata.NewOutgoingContext(ctx, md)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// GetConnection устанавливает gRPC соединение с сервером.
// Функция пытается прочитать JWT токен из файла "token.jwt" и, если он найден,
// настраивает interceptor для автоматической аутентификации.
// Если токен не найден, устанавливается соединение без аутентификации.
func GetConnection() (*grpc.ClientConn, error) {
	token, err := os.ReadFile("token.jwt")
	// Если токена нет, просто соединяемся без него (для register/login)
	if err != nil {
		return grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	authInterceptor := NewAuthInterceptor(string(token))

	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(authInterceptor.Unary()),
	)
	if err != nil {
		return nil, fmt.Errorf("did not connect: %w", err)
	}

	return conn, nil
}

// GetConnectionWithoutAuth устанавливает gRPC соединение с сервером без
// попытки добавить токен аутентификации. Используется для команд register и login.
func GetConnectionWithoutAuth() (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("did not connect: %w", err)
	}
	return conn, nil
}
