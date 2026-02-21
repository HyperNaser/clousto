package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func runDeleteKey(cmd *cobra.Command, args []string) {
	alias := args[0]

	accounts := viper.GetStringMap("accounts")

	if _, exists := accounts[alias]; !exists {
		fmt.Printf("Error: Account '%s' not found.\n", alias)
		return
	}

	delete(accounts, alias)

	viper.Set("accounts", accounts)
	if err := viper.WriteConfig(); err != nil {
		log.Fatalf("Failed to save config: %v", err)
	}

	fmt.Printf("Account '%s' has been removed.\n", alias)
}
