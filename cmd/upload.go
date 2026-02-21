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

var uploadCmd = &cobra.Command{
	Use:   "upload [file-path]",
	Short: "Upload a file to a specific cloud account",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		localPath := args[0]
		destPath := args[1]

		fileName := filepath.Base(localPath)
		remoteKey := filepath.Join(destPath, fileName)

		remoteKey = filepath.ToSlash(remoteKey)

		alias, _ := cmd.Flags().GetString("to")

		if alias == "" {
			log.Fatal("Error: --to [alias] is required")
		}

		prov, err := storage.GetProvider(alias)
		if err != nil {
			log.Fatalf("Configuration error: %v", err)
		}

		fmt.Printf("Uploading %s to %s...\n", localPath, alias)

		account := viper.GetStringMapString("accounts." + alias)
		if len(account) == 0 {
			log.Fatalf("account %s not found", alias)
		}

		err = prov.Upload(context.Background(), account["bucket"], remoteKey, localPath)
		if err != nil {
			log.Fatalf("Upload failed: %v", err)
		}

		fmt.Printf("Successfully uploaded to %s/%s\n", account["bucket"], remoteKey)
	},
}

func init() {
	rootCmd.AddCommand(uploadCmd)

	uploadCmd.Flags().StringP("to", "t", "", "The account alias (e.g., 'personal')")
}
