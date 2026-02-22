// Package cmd provides the arguments parsing logic
package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "clousto",
	Short: "A tool for seamlessly interacting with different cloud storage providers",
	Long: `The tool allows you to easily upload and download your files and content from the cloud without knowledge of where the content is.
You can have multiple cloud providers linked combining their storage into one unified interface for ease of use`,
	Version: version,
}

func Execute() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("Could not find home directory: %v", err)
	}

	configPath := filepath.Join(home, ".clousto.yaml")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		err := os.WriteFile(configPath, []byte("accounts: {}\n"), 0o600)
		if err != nil {
			log.Fatalf("CRITICAL: Failed to create config file at %s: %v", configPath, err)
		} else {
			fmt.Println("Created new config file at:", configPath)
		}
	}

	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("CRITICAL: Error reading config file: %v", err)
	}

	err = rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
