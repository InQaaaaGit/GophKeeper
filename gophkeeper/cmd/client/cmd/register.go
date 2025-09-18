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

/*
var (
	login    string
	password string
)
*/

var registerCmd = &cobra.Command{
	Use:   "register",
	Short: "Register a new user",
	Run: func(cmd *cobra.Command, args []string) {
		conn, err := client.GetConnectionWithoutAuth()
		if err != nil {
			log.Fatalf("failed to get connection: %v", err)
		}
		defer conn.Close()

		c := proto.NewAuthClient(conn)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		r, err := c.Register(ctx, &proto.RegisterRequest{Login: login, Password: password})
		if err != nil {
			log.Fatalf("could not register: %v", err)
		}
		fmt.Printf("User registered successfully with ID: %s\n", r.GetUserId())
	},
}

func init() {
	rootCmd.AddCommand(registerCmd)
	registerCmd.Flags().StringVarP(&login, "login", "l", "", "User login (required)")
	registerCmd.Flags().StringVarP(&password, "password", "p", "", "User password (required)")
	registerCmd.MarkFlagRequired("login")
	registerCmd.MarkFlagRequired("password")

	// Переменные login и password используются в нескольких командах,
	// поэтому лучше использовать PersistentFlags, если они будут нужны где-то еще,
	// но для двух команд это пока не критично.
}
