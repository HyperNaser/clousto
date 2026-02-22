package cmd

import (
	"context"
	"fmt"
	"log"

	"clousto/internal/storage"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func runDelete(cmd *cobra.Command, args []string) {
	remoteKey := args[0]

	alias, _ := cmd.Flags().GetString("from")

	if alias == "" {
		log.Fatal("Error: --from [alias] is required")
	}

	prov, err := storage.GetProvider(alias)
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	account := viper.GetStringMapString("accounts." + alias)
	if len(account) == 0 {
		log.Fatalf("account %s not found", alias)
	}

	bucket := account["bucket"]

	fmt.Printf("Deleting %s from %s...\n", remoteKey, alias)

	err = prov.Delete(context.Background(), bucket, remoteKey)
	if err != nil {
		log.Fatalf("Delete failed: %v", err)
	}

	fmt.Println("File deletion complete!")
}

func init() {
	deleteCmd.Flags().StringP("from", "f", "", "The account alias (e.g., 'personal')")
}
