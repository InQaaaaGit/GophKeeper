// Package storage реализует in-memory (в оперативной памяти) хранилища
// для пользователей и их данных. Хранилища являются потокобезопасными.
package storage

import (
	"fmt"
	"sync"
)

// User представляет сущность пользователя в системе.
type User struct {
	ID           string
	Login        string
	PasswordHash string
}

// InMemoryUserStorage реализует потокобезопасное хранилище пользователей в памяти.
// Ключом для доступа к пользователям является их логин.
type InMemoryUserStorage struct {
	mu      sync.RWMutex
	users   map[string]User // map[login]User
	counter int
}

// NewInMemoryUserStorage создает и возвращает новый экземпляр InMemoryUserStorage.
func NewInMemoryUserStorage() *InMemoryUserStorage {
	return &InMemoryUserStorage{
		users: make(map[string]User),
	}
}

// CreateUser создает нового пользователя с указанным логином и хешем пароля.
// Возвращает уникальный ID нового пользователя или ошибку, если пользователь с таким логином уже существует.
func (s *InMemoryUserStorage) CreateUser(login, passwordHash string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[login]; exists {
		return "", fmt.Errorf("user with login '%s' already exists", login)
	}

	s.counter++
	userID := fmt.Sprintf("user-%d", s.counter)
	s.users[login] = User{
		ID:           userID,
		Login:        login,
		PasswordHash: passwordHash,
	}
	return userID, nil
}

// GetUserByLogin находит и возвращает пользователя по его логину.
// Возвращает ошибку, если пользователь не найден.
func (s *InMemoryUserStorage) GetUserByLogin(login string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[login]
	if !exists {
		return User{}, fmt.Errorf("user with login '%s' not found", login)
	}
	return user, nil
}
