package cmd

import (
	"context"
	"fmt"
	"log"
	"time"

	"gophkeeper/internal/client"
	"gophkeeper/pkg/proto"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a data item by ID",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		itemID := args[0]
		conn, err := client.GetConnection()
		if err != nil {
			log.Fatal(err)
		}
		defer conn.Close()
		c := proto.NewKeeperClient(conn)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		_, err = c.DeleteItem(ctx, &proto.DeleteItemRequest{Id: itemID})
		if err != nil {
			log.Fatalf("could not delete item: %v", err)
		}

		fmt.Printf("Item with ID %s deleted successfully.\n", itemID)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
