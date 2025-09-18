package cmd

import (
	"context"
	"fmt"
	"gophkeeper/internal/client"
	"log"
	"os"
	"time"

	"github.com/spf13/cobra"

	"gophkeeper/pkg/proto"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Login a user",
	Run: func(cmd *cobra.Command, args []string) {
		conn, err := client.GetConnectionWithoutAuth()
		if err != nil {
			log.Fatalf("failed to get connection: %v", err)
		}
		defer conn.Close()

		c := proto.NewAuthClient(conn)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		r, err := c.Login(ctx, &proto.LoginRequest{Login: login, Password: password})
		if err != nil {
			log.Fatalf("could not login: %v", err)
		}

		// TODO: Сохранять токен в более безопасное место
		err = os.WriteFile("token.jwt", []byte(r.GetToken()), 0644)
		if err != nil {
			log.Fatalf("failed to save token: %v", err)
		}

		fmt.Println("Login successful. Token saved to token.jwt")
	},
}

func init() {
	rootCmd.AddCommand(loginCmd)
	loginCmd.Flags().StringVarP(&login, "login", "l", "", "User login (required)")
	loginCmd.Flags().StringVarP(&password, "password", "p", "", "User password (required)")
	loginCmd.MarkFlagRequired("login")
	loginCmd.MarkFlagRequired("password")
}
