package cmd

import (
	"github.com/spf13/cobra"
)

var keysCmd = &cobra.Command{
	Use:   "keys",
	Short: "Manage cloud provider credentials",
}

var addKeyCmd = &cobra.Command{
	Use:   "add [alias]",
	Short: "Link a new account",
	Args:  cobra.ExactArgs(1),
	Run:   runAddKey,
}

var listKeysCmd = &cobra.Command{
	Use:   "list",
	Short: "List all linked accounts",
	Run:   runListKeys,
}

var deleteKeyCmd = &cobra.Command{
	Use:   "delete [alias]",
	Short: "Remove a linked cloud account",
	Args:  cobra.ExactArgs(1),
	Run:   runDeleteKey,
}

func init() {
	rootCmd.AddCommand(keysCmd)
	keysCmd.AddCommand(listKeysCmd)
	keysCmd.AddCommand(addKeyCmd)
	keysCmd.AddCommand(deleteKeyCmd)
}
