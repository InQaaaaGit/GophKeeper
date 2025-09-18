package cmd

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"gophkeeper/internal/client"
	"gophkeeper/internal/crypto"
	"gophkeeper/pkg/proto"

	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get [id]",
	Short: "Get a data item by ID",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if masterPassword == "" {
			log.Fatal("master password is required for decryption. Use --master-password flag.")
		}
		key := crypto.DeriveKey(masterPassword, nil)

		itemID := args[0]
		conn, err := client.GetConnection()
		if err != nil {
			log.Fatal(err)
		}
		defer conn.Close()
		c := proto.NewKeeperClient(conn)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		r, err := c.GetItem(ctx, &proto.GetItemRequest{Id: itemID})
		if err != nil {
			log.Fatalf("could not get item: %v", err)
		}

		fmt.Println("--- Item Details ---")
		fmt.Printf("ID: %s\n", r.Item.GetId())
		fmt.Printf("Type: %s\n", r.Item.GetType().String())

		encodedMeta, _ := base64.StdEncoding.DecodeString(r.Item.GetMetadata())
		decryptedMeta, err := crypto.Decrypt(encodedMeta, key)
		if err != nil {
			decryptedMeta = []byte("<DECRYPTION FAILED>")
		}
		fmt.Printf("Metadata: %s\n", string(decryptedMeta))

		encodedData, _ := base64.StdEncoding.DecodeString(string(r.Item.GetData()))
		decryptedData, err := crypto.Decrypt(encodedData, key)
		if err != nil {
			decryptedData = []byte("<DECRYPTION FAILED>")
		}

		// Пытаемся красиво отформатировать JSON, если это он
		var jsonData map[string]interface{}
		if json.Unmarshal(decryptedData, &jsonData) == nil {
			prettyJSON, _ := json.MarshalIndent(jsonData, "", "  ")
			fmt.Printf("Data:\n%s\n", string(prettyJSON))
		} else {
			fmt.Printf("Data: %s\n", string(decryptedData))
		}

		fmt.Printf("Created At: %s\n", r.Item.GetCreatedAt().AsTime().Format(time.RFC1123))
		fmt.Printf("Updated At: %s\n", r.Item.GetUpdatedAt().AsTime().Format(time.RFC1123))
		fmt.Println("--------------------")
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
}
