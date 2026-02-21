package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func runListKeys(cmd *cobra.Command, args []string) {
	accounts := viper.GetStringMap("accounts")
	if len(accounts) == 0 {
		fmt.Println("No accounts linked. Use 'keys add [alias]' to start.")
		return
	}

	fmt.Println("LINKED ACCOUNTS:")
	for alias := range accounts {
		fmt.Printf("- %s\n", alias)
	}
}
