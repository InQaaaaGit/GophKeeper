package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	version   = "dev"
	buildDate = "unknown"
)

func init() {
	rootCmd.Version = version
	rootCmd.SetVersionTemplate(`{{printf "%s\n" .Version}}`)

	rootCmd.AddCommand(&cobra.Command{
		Use:   "build-info",
		Short: "Prints build date",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Build date: %s\n", buildDate)
		},
	})
}
