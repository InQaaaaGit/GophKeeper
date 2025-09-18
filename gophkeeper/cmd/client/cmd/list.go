package cmd

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"text/tabwriter"
	"time"

	"gophkeeper/internal/client"
	"gophkeeper/internal/crypto"
	"gophkeeper/pkg/proto"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all data items",
	Run: func(cmd *cobra.Command, args []string) {
		if masterPassword == "" {
			log.Fatal("master password is required for decryption. Use --master-password flag.")
		}
		key := crypto.DeriveKey(masterPassword, nil)

		conn, err := client.GetConnection()
		if err != nil {
			log.Fatal(err)
		}
		defer conn.Close()
		c := proto.NewKeeperClient(conn)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		r, err := c.ListItems(ctx, &proto.ListItemsRequest{})
		if err != nil {
			log.Fatalf("could not list items: %v", err)
		}

		if len(r.GetItems()) == 0 {
			fmt.Println("No items found.")
			return
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', tabwriter.Debug)
		fmt.Fprintln(w, "ID\tTYPE\tMETADATA\tCREATED AT")
		for _, item := range r.GetItems() {
			encodedMeta, _ := base64.StdEncoding.DecodeString(item.GetMetadata())
			decryptedMeta, err := crypto.Decrypt(encodedMeta, key)
			if err != nil {
				// Если не можем расшифровать, показываем как есть
				decryptedMeta = []byte("<DECRYPTION FAILED>")
			}

			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
				item.GetId(),
				item.GetType().String(),
				string(decryptedMeta),
				item.GetCreatedAt().AsTime().Format(time.RFC822))
		}
		w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
