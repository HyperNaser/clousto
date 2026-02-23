package cmd

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"clousto/internal/storage"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func runDownload(cmd *cobra.Command, args []string) {
	targetPath := filepath.ToSlash(args[0])
	localPath := args[1]

	alias, _ := cmd.Flags().GetString("from")

	if alias == "" {
		log.Fatal("Error: --from [alias] is required")
	}

	prov, err := storage.GetProvider(alias)
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	fmt.Printf("Downloading %s from %s...\n", targetPath, alias)

	account := viper.GetStringMapString("accounts." + alias)
	if len(account) == 0 {
		log.Fatalf("account %s not found", alias)
	}

	err = prov.DownloadFile(context.Background(), account["bucket"], targetPath, localPath)
	if err != nil {
		log.Fatalf("Download failed: %v", err)
	}

	fmt.Printf("Successfully downloaded from %s/%s\n", account["bucket"], targetPath)
}

func init() {
	downloadCmd.Flags().StringP("from", "f", "", "The account alias (e.g., 'personal' )")
}
