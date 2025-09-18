package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	login          string
	password       string
	masterPassword string
)

var rootCmd = &cobra.Command{
	Use:   "gophkeeper",
	Short: "GophKeeper is a client for storing and managing your private data.",
	Run: func(cmd *cobra.Command, args []string) {
		// Показать help, если нет подкоманд
		cmd.Help()
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&masterPassword, "master-password", "", "Your master password for encryption/decryption (required for data operations)")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Whoops. There was an error while executing your CLI '%s'", err)
		os.Exit(1)
	}
}
