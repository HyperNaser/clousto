package cmd

import (
	"context"
	"fmt"
	"log"

	"clousto/internal/storage"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func runList(cmd *cobra.Command, args []string) {
	alias, _ := cmd.Flags().GetString("from")
	prefix, _ := cmd.Flags().GetString("prefix")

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

	files, err := prov.List(context.Background(), account["bucket"], prefix)
	if err != nil {
		log.Fatalf("Listing failed: %v", err)
	}

	fmt.Printf("Listing all %d files in the %s bucket\n", len(files), account["bucket"])

	for _, file := range files {
		fmt.Println(file)
	}
}

func init() {
	listCmd.Flags().StringP("from", "f", "", "The account alias (e.g., 'personal' )")
	listCmd.Flags().StringP("prefix", "p", "", "The file prefix")
}
