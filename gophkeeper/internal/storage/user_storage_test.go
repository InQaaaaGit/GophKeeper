package storage

import (
	"sync"
	"testing"
)

func TestInMemoryUserStorage(t *testing.T) {
	storage := NewInMemoryUserStorage()
	login := "testuser"
	passwordHash := "testhash"

	t.Run("Create and Get User", func(t *testing.T) {
		userID, err := storage.CreateUser(login, passwordHash)
		if err != nil {
			t.Fatalf("failed to create user: %v", err)
		}
		if userID == "" {
			t.Fatal("expected a user ID, but got empty string")
		}

		user, err := storage.GetUserByLogin(login)
		if err != nil {
			t.Fatalf("failed to get user: %v", err)
		}

		if user.Login != login || user.PasswordHash != passwordHash {
			t.Errorf("got user %+v, want login %s and hash %s", user, login, passwordHash)
		}
	})

	t.Run("Create Duplicate User", func(t *testing.T) {
		_, err := storage.CreateUser(login, "anotherhash")
		if err == nil {
			t.Fatal("expected error when creating duplicate user, but got nil")
		}
	})

	t.Run("Get Non-existent User", func(t *testing.T) {
		_, err := storage.GetUserByLogin("nonexistent")
		if err == nil {
			t.Fatal("expected error when getting non-existent user, but got nil")
		}
	})

	t.Run("Thread Safety", func(t *testing.T) {
		wg := sync.WaitGroup{}
		for i := 0; i < 100; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				storage.GetUserByLogin(login)
			}()
		}
		wg.Wait()
	})
}
