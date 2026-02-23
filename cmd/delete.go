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
	remotePrefix := args[0]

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

	fmt.Printf("Searching for files matching '%s' in %s...\n", remotePrefix, alias)

	dryRun, _ := cmd.Flags().GetBool("dry-run")

	deletedFiles, err := prov.Delete(context.Background(), bucket, remotePrefix, dryRun)
	if err != nil {
		log.Fatalf("Delete failed: %v", err)
	}

	if len(deletedFiles) == 0 {
		fmt.Printf("No files found matching '%s'. Nothing was deleted.\n", remotePrefix)
		return
	}

	fmt.Printf("Successfully deleted %d file(s):\n", len(deletedFiles))
	for _, file := range deletedFiles {
		fmt.Printf(" - %s\n", file)
	}
}

func init() {
	deleteCmd.Flags().StringP("from", "f", "", "The account alias (e.g., 'personal')")
	deleteCmd.Flags().BoolP("dry-run", "d", false, "List files to be deleted without removing them")
}
