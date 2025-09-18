package server

import (
	"context"
	"log"
	"net"
	"testing"

	"gophkeeper/internal/storage"
	"gophkeeper/pkg/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

var lis *bufconn.Listener

func setupTestServer(t *testing.T) {
	lis = bufconn.Listen(bufSize)
	s := grpc.NewServer()

	// Используем реальные in-memory хранилища для тестов
	userStorage := storage.NewInMemoryUserStorage()
	dataStorage := storage.NewInMemoryDataStorage()

	proto.RegisterAuthServer(s, &AuthServer{UserStorage: userStorage})
	proto.RegisterKeeperServer(s, &KeeperServer{DataStorage: dataStorage})

	go func() {
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Server exited with error: %v", err)
		}
	}()
}

func TestAuthServer_Register(t *testing.T) {
	setupTestServer(t)

	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
		return lis.Dial()
	}), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to dial bufnet: %v", err)
	}
	defer conn.Close()

	client := proto.NewAuthClient(conn)

	t.Run("Successful Registration", func(t *testing.T) {
		req := &proto.RegisterRequest{Login: "testuser", Password: "password"}
		resp, err := client.Register(context.Background(), req)
		if err != nil {
			t.Fatalf("Register failed: %v", err)
		}
		if resp.UserId == "" {
			t.Error("expected non-empty user ID")
		}
	})

	t.Run("Duplicate Registration", func(t *testing.T) {
		req := &proto.RegisterRequest{Login: "testuser", Password: "password"}
		_, err := client.Register(context.Background(), req)
		if err == nil {
			t.Fatal("expected error for duplicate registration, got nil")
		}
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.AlreadyExists {
			t.Errorf("expected status code %v, got %v", codes.AlreadyExists, st.Code())
		}
	})

	t.Run("Invalid Arguments", func(t *testing.T) {
		req := &proto.RegisterRequest{Login: "", Password: "password"}
		_, err := client.Register(context.Background(), req)
		if err == nil {
			t.Fatal("expected error for invalid arguments, got nil")
		}
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.InvalidArgument {
			t.Errorf("expected status code %v, got %v", codes.InvalidArgument, st.Code())
		}
	})
}

func TestAuthServer_Login(t *testing.T) {
	setupTestServer(t)

	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
		return lis.Dial()
	}), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to dial bufnet: %v", err)
	}
	defer conn.Close()

	client := proto.NewAuthClient(conn)

	// Сначала регистрируем пользователя
	registerReq := &proto.RegisterRequest{Login: "loginuser", Password: "password"}
	_, err = client.Register(context.Background(), registerReq)
	if err != nil {
		t.Fatalf("Setup: Register failed: %v", err)
	}

	t.Run("Successful Login", func(t *testing.T) {
		req := &proto.LoginRequest{Login: "loginuser", Password: "password"}
		resp, err := client.Login(context.Background(), req)
		if err != nil {
			t.Fatalf("Login failed: %v", err)
		}
		if resp.Token == "" {
			t.Error("expected non-empty token")
		}
	})

	t.Run("Login with wrong password", func(t *testing.T) {
		req := &proto.LoginRequest{Login: "loginuser", Password: "wrongpassword"}
		_, err := client.Login(context.Background(), req)
		if err == nil {
			t.Fatal("expected error for wrong password, got nil")
		}
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.Unauthenticated {
			t.Errorf("expected status code %v, got %v", codes.Unauthenticated, st.Code())
		}
	})

	t.Run("Login non-existent user", func(t *testing.T) {
		req := &proto.LoginRequest{Login: "nouser", Password: "password"}
		_, err := client.Login(context.Background(), req)
		if err == nil {
			t.Fatal("expected error for non-existent user, got nil")
		}
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.NotFound {
			t.Errorf("expected status code %v, got %v", codes.NotFound, st.Code())
		}
	})
}

func TestKeeperServer(t *testing.T) {
	setupTestServer(t)

	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
		return lis.Dial()
	}), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to dial bufnet: %v", err)
	}
	defer conn.Close()

	authClient := proto.NewAuthClient(conn)
	keeperClient := proto.NewKeeperClient(conn)

	// --- Setup: Register and Login ---
	registerReq := &proto.RegisterRequest{Login: "keeperuser", Password: "password"}
	_, err = authClient.Register(context.Background(), registerReq)
	if err != nil {
		t.Fatalf("Setup: Register failed: %v", err)
	}

	loginReq := &proto.LoginRequest{Login: "keeperuser", Password: "password"}
	loginResp, err := authClient.Login(context.Background(), loginReq)
	if err != nil {
		t.Fatalf("Setup: Login failed: %v", err)
	}
	token := loginResp.Token

	// --- Create Context with Token ---
	md := metadata.New(map[string]string{"authorization": "Bearer " + token})
	authedCtx := metadata.NewOutgoingContext(context.Background(), md)

	var itemID string

	t.Run("Add Item", func(t *testing.T) {
		req := &proto.AddItemRequest{
			Type:     proto.DataType_TEXT,
			Data:     []byte("secret data"),
			Metadata: "meta",
		}
		resp, err := keeperClient.AddItem(authedCtx, req)
		if err != nil {
			t.Fatalf("AddItem failed: %v", err)
		}
		if resp.Id == "" {
			t.Fatal("expected non-empty item ID")
		}
		itemID = resp.Id
	})

	t.Run("Get Item", func(t *testing.T) {
		req := &proto.GetItemRequest{Id: itemID}
		resp, err := keeperClient.GetItem(authedCtx, req)
		if err != nil {
			t.Fatalf("GetItem failed: %v", err)
		}
		if string(resp.Item.Data) != "secret data" {
			t.Errorf("got data %s, want 'secret data'", resp.Item.Data)
		}
	})

	t.Run("List Items", func(t *testing.T) {
		resp, err := keeperClient.ListItems(authedCtx, &proto.ListItemsRequest{})
		if err != nil {
			t.Fatalf("ListItems failed: %v", err)
		}
		if len(resp.Items) != 1 {
			t.Fatalf("expected 1 item, got %d", len(resp.Items))
		}
	})

	t.Run("Delete Item", func(t *testing.T) {
		req := &proto.DeleteItemRequest{Id: itemID}
		_, err := keeperClient.DeleteItem(authedCtx, req)
		if err != nil {
			t.Fatalf("DeleteItem failed: %v", err)
		}

		// Verify deletion
		_, err = keeperClient.GetItem(authedCtx, &proto.GetItemRequest{Id: itemID})
		if err == nil {
			t.Fatal("expected error after deleting item, got nil")
		}
	})

	t.Run("Access without token", func(t *testing.T) {
		req := &proto.ListItemsRequest{}
		_, err := keeperClient.ListItems(context.Background(), req) // No token in context
		if err == nil {
			t.Fatal("expected error when accessing without token, got nil")
		}
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.Unauthenticated {
			t.Errorf("expected status code %v, got %v", codes.Unauthenticated, st.Code())
		}
	})
}
