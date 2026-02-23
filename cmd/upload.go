package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"clousto/internal/storage"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func runUpload(cmd *cobra.Command, args []string) {
	localPath := args[0]

	destPath := ""
	if len(args) > 1 {
		destPath = args[1]
		if destPath != "" && !strings.HasSuffix(destPath, "/") {
			destPath += "/"
		}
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
		remoteKey := filepath.ToSlash(filepath.Join(destPath, fileName))

		fmt.Printf("Uploading %s to %s...\n", localPath, alias)

		err = prov.UploadFile(context.Background(), bucket, remoteKey, localPath)
		if err != nil {
			log.Fatalf("Upload failed: %v", err)
		}

		fmt.Printf("Successfully uploaded to %s/%s\n", bucket, remoteKey)
	} else {
		fmt.Printf("Uploading contents of %s to %s...\n", localPath, alias)

		destPath = filepath.Join(filepath.Base(localPath), destPath)
		if destPath != "" && !strings.HasSuffix(destPath, "/") {
			destPath += "/"
		}

		output, err := prov.UploadDir(context.Background(), bucket, destPath, localPath)
		if err != nil {
			fmt.Println("Upload failed")
		}

		if output.ObjectsUploaded > 0 {
			fmt.Printf("Uploaded %d files\n", output.ObjectsUploaded)
		} else {
			fmt.Println("No files uploaded")
		}

		if output.ObjectsFailed > 0 {
			fmt.Printf("%d files failed to upload\n", output.ObjectsFailed)
		}
	}
}

func init() {
	uploadCmd.Flags().StringP("to", "t", "", "The account alias (e.g., 'personal')")
}
