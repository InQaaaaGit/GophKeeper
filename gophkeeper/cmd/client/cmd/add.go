package cmd

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"time"

	"gophkeeper/internal/client"
	"gophkeeper/internal/crypto"
	"gophkeeper/pkg/proto"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new data item",
}

var addLoginPassCmd = &cobra.Command{
	Use:   "loginpass",
	Short: "Add a login/password pair",
	Run: func(cmd *cobra.Command, args []string) {
		if masterPassword == "" {
			log.Fatal("master password is required for encryption. Use --master-password flag.")
		}
		key := crypto.DeriveKey(masterPassword, nil)

		conn, err := client.GetConnection()
		if err != nil {
			log.Fatal(err)
		}
		defer conn.Close()
		c := proto.NewKeeperClient(conn)

		// Собираем данные в одну строку (например, JSON) и шифруем
		dataPayload := fmt.Sprintf(`{"login":"%s","password":"%s"}`, login, password)
		encryptedData, err := crypto.Encrypt([]byte(dataPayload), key)
		if err != nil {
			log.Fatalf("failed to encrypt data: %v", err)
		}
		encodedData := base64.StdEncoding.EncodeToString(encryptedData)

		// Метаданные - сайт, шифруем
		site, _ := cmd.Flags().GetString("site")
		encryptedMeta, err := crypto.Encrypt([]byte(site), key)
		if err != nil {
			log.Fatalf("failed to encrypt metadata: %v", err)
		}
		encodedMeta := base64.StdEncoding.EncodeToString(encryptedMeta)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		r, err := c.AddItem(ctx, &proto.AddItemRequest{
			Type:     proto.DataType_LOGIN_PASSWORD,
			Data:     []byte(encodedData),
			Metadata: encodedMeta,
		})
		if err != nil {
			log.Fatalf("could not add item: %v", err)
		}
		fmt.Printf("Login/password pair added successfully with ID: %s\n", r.GetId())
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.AddCommand(addLoginPassCmd)

	addLoginPassCmd.Flags().String("site", "", "Website URL (metadata)")
	addLoginPassCmd.Flags().StringVarP(&login, "login", "l", "", "Login (required)")
	addLoginPassCmd.Flags().StringVarP(&password, "password", "p", "", "Password (required)")
	addLoginPassCmd.MarkFlagRequired("login")
	addLoginPassCmd.MarkFlagRequired("password")
}
