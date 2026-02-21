package cmd

import (
	"fmt"
	"log"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func runAddKey(cmd *cobra.Command, args []string) {
	alias := args[0]

	promptProvider := promptui.Select{
		Label: "Select Cloud Provider",
		Items: []string{"Backblaze B2", "AWS S3", "Cloudflare R2"},
	}
	_, provider, _ := promptProvider.Run()

	promptEndpoint := promptui.Prompt{
		Label: "Enter S3 Endpoint (e.g., https://s3.us-west-004.backblazeb2.com)",
	}
	endpoint, _ := promptEndpoint.Run()

	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		endpoint = "https://" + endpoint
	}

	promptBucket := promptui.Prompt{
		Label: "Enter Bucket Name",
	}
	bucket, _ := promptBucket.Run()

	promptID := promptui.Prompt{
		Label: "Enter Key ID",
	}
	keyID, _ := promptID.Run()

	promptSecret := promptui.Prompt{
		Label: "Enter Application Key",
		Mask:  '*',
	}
	secret, _ := promptSecret.Run()

	accountData := map[string]string{
		"provider": provider,
		"endpoint": endpoint,
		"bucket":   bucket,
		"key_id":   keyID,
		"app_key":  secret,
	}

	accounts := viper.GetStringMap("accounts")
	if accounts == nil {
		accounts = make(map[string]any)
	}
	accounts[alias] = accountData
	viper.Set("accounts", accounts)

	if err := viper.WriteConfig(); err != nil {
		if err := viper.SafeWriteConfig(); err != nil {
			log.Fatalf("Error saving config: %v", err)
		}
	}

	fmt.Printf("\nAccount '%s' (%s) linked successfully!\n", alias, provider)
}
