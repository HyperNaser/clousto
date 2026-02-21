package cmd

import "github.com/spf13/cobra"

var uploadCmd = &cobra.Command{
	Use:   "upload [file-path]",
	Short: "Upload a file to a specific cloud account",
	Args:  cobra.ExactArgs(2),
	Run:   runUpload,
}

func init() {
	rootCmd.AddCommand(uploadCmd)
}
