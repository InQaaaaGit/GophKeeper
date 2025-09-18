// Package server содержит реализацию gRPC сервера GophKeeper.
package server

import (
	"context"
	"fmt"
	"gophkeeper/internal/auth"
	"gophkeeper/internal/storage"
	"gophkeeper/pkg/proto"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// AuthServer реализует gRPC сервис proto.AuthServer для аутентификации пользователей.
type AuthServer struct {
	proto.UnimplementedAuthServer
	UserStorage *storage.InMemoryUserStorage
}

// Register обрабатывает RPC запрос на регистрацию нового пользователя.
func (s *AuthServer) Register(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error) {
	log.Printf("Register request for login: %s", req.Login)

	if req.Login == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "login and password are required")
	}

	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to hash password")
	}

	userID, err := s.UserStorage.CreateUser(req.Login, passwordHash)
	if err != nil {
		// TODO: Проверять конкретную ошибку (уже существует)
		return nil, status.Error(codes.AlreadyExists, "user already exists")
	}

	return &proto.RegisterResponse{UserId: userID}, nil
}

// Login обрабатывает RPC запрос на аутентификацию пользователя.
// В случае успеха возвращает JWT токен.
func (s *AuthServer) Login(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error) {
	log.Printf("Login request for login: %s", req.Login)

	if req.Login == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "login and password are required")
	}

	user, err := s.UserStorage.GetUserByLogin(req.Login)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	if !auth.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	// Генерируем JWT токен
	token, err := auth.GenerateJWT(user.ID, jwtSecretKey)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate token: %v", err)
	}

	return &proto.LoginResponse{Token: token}, nil
}

// KeeperServer реализует gRPC сервис proto.KeeperServer для управления данными пользователя.
type KeeperServer struct {
	proto.UnimplementedKeeperServer
	DataStorage *storage.InMemoryDataStorage
}

// AddItem обрабатывает RPC запрос на добавление нового элемента данных.
func (s *KeeperServer) AddItem(ctx context.Context, req *proto.AddItemRequest) (*proto.AddItemResponse, error) {
	userID, ok := ctx.Value(UserIDKey).(string)
	if !ok || userID == "" {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	itemID, err := s.DataStorage.AddItem(userID, req.GetType(), []byte(req.GetData()), req.GetMetadata())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to add item: %v", err)
	}

	return &proto.AddItemResponse{Id: itemID}, nil
}

// GetItem обрабатывает RPC запрос на получение элемента данных по ID.
func (s *KeeperServer) GetItem(ctx context.Context, req *proto.GetItemRequest) (*proto.GetItemResponse, error) {
	userID, ok := ctx.Value(UserIDKey).(string)
	if !ok || userID == "" {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	item, err := s.DataStorage.GetItem(userID, req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "item not found: %v", err)
	}

	return &proto.GetItemResponse{
		Item: &proto.DataItem{
			Id:        item.ID,
			Type:      item.Type,
			Data:      item.Data,
			Metadata:  item.Metadata,
			CreatedAt: timestamppb.New(item.CreatedAt),
			UpdatedAt: timestamppb.New(item.UpdatedAt),
		},
	}, nil
}

// ListItems обрабатывает RPC запрос на получение списка всех элементов данных пользователя.
func (s *KeeperServer) ListItems(ctx context.Context, req *proto.ListItemsRequest) (*proto.ListItemsResponse, error) {
	userID, ok := ctx.Value(UserIDKey).(string)
	if !ok || userID == "" {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	items, err := s.DataStorage.ListItems(userID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list items: %v", err)
	}

	var protoItems []*proto.DataItem
	for _, item := range items {
		protoItems = append(protoItems, &proto.DataItem{
			Id:        item.ID,
			Type:      item.Type,
			Data:      item.Data,
			Metadata:  item.Metadata,
			CreatedAt: timestamppb.New(item.CreatedAt),
			UpdatedAt: timestamppb.New(item.UpdatedAt),
		})
	}

	return &proto.ListItemsResponse{Items: protoItems}, nil
}

// DeleteItem обрабатывает RPC запрос на удаление элемента данных.
func (s *KeeperServer) DeleteItem(ctx context.Context, req *proto.DeleteItemRequest) (*proto.DeleteItemResponse, error) {
	userID, ok := ctx.Value(UserIDKey).(string)
	if !ok || userID == "" {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	err := s.DataStorage.DeleteItem(userID, req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "item not found or could not be deleted: %v", err)
	}

	return &proto.DeleteItemResponse{}, nil
}

// Start инициализирует и запускает gRPC сервер на порту :50051.
// Регистрирует сервисы Auth и Keeper, а также interceptor для аутентификации.
func Start() {
	userStorage := storage.NewInMemoryUserStorage()
	dataStorage := storage.NewInMemoryDataStorage()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer(
		grpc.UnaryInterceptor(AuthInterceptor),
	)
	proto.RegisterAuthServer(s, &AuthServer{UserStorage: userStorage})
	proto.RegisterKeeperServer(s, &KeeperServer{DataStorage: dataStorage})

	fmt.Println("gRPC server started on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
