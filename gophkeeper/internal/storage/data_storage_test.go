package storage

import (
	"testing"

	"gophkeeper/pkg/proto"
)

func TestInMemoryDataStorage(t *testing.T) {
	storage := NewInMemoryDataStorage()
	userID := "user-1"
	itemType := proto.DataType_TEXT
	data := []byte("some secret data")
	metadata := "some metadata"

	var itemID string

	t.Run("Add Item", func(t *testing.T) {
		var err error
		itemID, err = storage.AddItem(userID, itemType, data, metadata)
		if err != nil {
			t.Fatalf("failed to add item: %v", err)
		}
		if itemID == "" {
			t.Fatal("expected an item ID, but got empty string")
		}
	})

	t.Run("Get Item", func(t *testing.T) {
		item, err := storage.GetItem(userID, itemID)
		if err != nil {
			t.Fatalf("failed to get item: %v", err)
		}
		if string(item.Data) != string(data) || item.Metadata != metadata {
			t.Errorf("retrieved item data does not match original")
		}
	})

	t.Run("List Items", func(t *testing.T) {
		items, err := storage.ListItems(userID)
		if err != nil {
			t.Fatalf("failed to list items: %v", err)
		}
		if len(items) != 1 {
			t.Fatalf("expected 1 item in list, but got %d", len(items))
		}
		if items[0].ID != itemID {
			t.Errorf("listed item ID does not match added item ID")
		}
	})

	t.Run("Delete Item", func(t *testing.T) {
		err := storage.DeleteItem(userID, itemID)
		if err != nil {
			t.Fatalf("failed to delete item: %v", err)
		}

		_, err = storage.GetItem(userID, itemID)
		if err == nil {
			t.Fatal("expected error when getting deleted item, but got nil")
		}
	})

	t.Run("Get Non-existent Item", func(t *testing.T) {
		_, err := storage.GetItem(userID, "nonexistent-id")
		if err == nil {
			t.Fatal("expected error when getting non-existent item, but got nil")
		}
	})

	t.Run("List Items for User with No Items", func(t *testing.T) {
		items, err := storage.ListItems("new-user")
		if err != nil {
			t.Fatalf("failed to list items for new user: %v", err)
		}
		if len(items) != 0 {
			t.Errorf("expected 0 items for new user, but got %d", len(items))
		}
	})
}
