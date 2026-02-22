package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"clousto/internal/storage"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func runUpload(cmd *cobra.Command, args []string) {
	localPath := args[0]

	destPath := ""
	if len(args) > 1 {
		destPath = args[1]
	}

	alias, _ := cmd.Flags().GetString("to")

	if alias == "" {
		log.Fatal("Error: --to [alias] is required")
	}

	prov, err := storage.GetProvider(alias)
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	account := viper.GetStringMapString("accounts." + alias)
	if len(account) == 0 {
		log.Fatalf("account %s not found", alias)
	}

	fileInfo, err := os.Stat(localPath)
	if err != nil {
		log.Fatalf("Error reading path: %v", err)
	}

	bucket := account["bucket"]

	if !fileInfo.IsDir() {
		fileName := filepath.Base(localPath)
		remoteKey := filepath.Join(destPath, fileName)

		remoteKey = filepath.ToSlash(remoteKey)

		fmt.Printf("Uploading %s to %s...\n", localPath, alias)

		err = prov.Upload(context.Background(), account["bucket"], remoteKey, localPath)
		if err != nil {
			log.Fatalf("Upload failed: %v", err)
		}

		fmt.Printf("Successfully uploaded to %s/%s\n", account["bucket"], remoteKey)
	} else {
		fmt.Printf("Uploading contents of %s to %s...\n", localPath, alias)

		err = filepath.WalkDir(localPath, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if d.IsDir() {
				return nil
			}

			relPath, _ := filepath.Rel(localPath, path)
			basePath := filepath.Base(localPath)
			remoteKey := filepath.ToSlash(filepath.Join(destPath, basePath, relPath))

			fmt.Printf("  -> Uploading %s...\n", relPath)
			uploadErr := prov.Upload(context.Background(), bucket, remoteKey, path)

			if uploadErr != nil {
				fmt.Printf("Failed to upload %s: %v\n", relPath, uploadErr)
			}

			return nil
		})
		if err != nil {
			log.Fatalf("Directory upload error: %v", err)
		}
	}
}

func init() {
	uploadCmd.Flags().StringP("to", "t", "", "The account alias (e.g., 'personal')")
}
