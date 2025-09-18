package storage

import (
	"fmt"
	"sync"
	"time"

	"gophkeeper/pkg/proto"

	"github.com/google/uuid"
)

// DataItem представляет собой один элемент данных, хранимый в системе.
// Структура близка к protobuf-сообщению DataItem, но используется для внутреннего представления.
type DataItem struct {
	ID        string
	Type      proto.DataType
	Data      []byte
	Metadata  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// InMemoryDataStorage реализует потокобезопасное хранилище для элементов данных.
// Данные хранятся в map, где первый ключ - userID, а второй - itemID.
type InMemoryDataStorage struct {
	mu    sync.RWMutex
	items map[string]map[string]DataItem // map[userID]map[itemID]DataItem
}

// NewInMemoryDataStorage создает и возвращает новый экземпляр InMemoryDataStorage.
func NewInMemoryDataStorage() *InMemoryDataStorage {
	return &InMemoryDataStorage{
		items: make(map[string]map[string]DataItem),
	}
}

// AddItem добавляет новый элемент данных для указанного пользователя.
// Генерирует уникальный ID для нового элемента и возвращает его.
func (s *InMemoryDataStorage) AddItem(userID string, itemType proto.DataType, data []byte, metadata string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[userID]; !ok {
		s.items[userID] = make(map[string]DataItem)
	}

	itemID := uuid.New().String()
	now := time.Now()

	s.items[userID][itemID] = DataItem{
		ID:        itemID,
		Type:      itemType,
		Data:      data,
		Metadata:  metadata,
		CreatedAt: now,
		UpdatedAt: now,
	}

	return itemID, nil
}

// GetItem возвращает элемент данных по его ID для указанного пользователя.
// Возвращает ошибку, если пользователь или элемент не найден.
func (s *InMemoryDataStorage) GetItem(userID, itemID string) (DataItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userItems, ok := s.items[userID]
	if !ok {
		return DataItem{}, fmt.Errorf("no items found for user %s", userID)
	}

	item, ok := userItems[itemID]
	if !ok {
		return DataItem{}, fmt.Errorf("item with id %s not found", itemID)
	}

	return item, nil
}

// ListItems возвращает срез всех элементов данных для указанного пользователя.
// Возвращает пустой срез, если у пользователя нет данных.
func (s *InMemoryDataStorage) ListItems(userID string) ([]DataItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userItems, ok := s.items[userID]
	if !ok {
		return nil, nil // No items is not an error
	}

	var result []DataItem
	for _, item := range userItems {
		result = append(result, item)
	}

	return result, nil
}

// DeleteItem удаляет элемент данных по его ID для указанного пользователя.
// Возвращает ошибку, если пользователь или элемент не найден.
func (s *InMemoryDataStorage) DeleteItem(userID, itemID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	userItems, ok := s.items[userID]
	if !ok {
		return fmt.Errorf("no items found for user %s", userID)
	}

	if _, ok := userItems[itemID]; !ok {
		return fmt.Errorf("item with id %s not found", itemID)
	}

	delete(s.items[userID], itemID)
	return nil
}
