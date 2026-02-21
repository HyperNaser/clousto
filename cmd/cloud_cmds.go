package cmd

import "github.com/spf13/cobra"

var uploadCmd = &cobra.Command{
	Use:   "upload [file-path] [remote-path]",
	Short: "Upload a file to a remote bucket",
	Args:  cobra.ExactArgs(2),
	Run:   runUpload,
}

var downloadCmd = &cobra.Command{
	Use:   "download [remote-path] [destination-path]",
	Short: "Downloads a file from a specific bucket to local machine",
	Args:  cobra.ExactArgs(2),
	Run:   runDownload,
}

func init() {
	rootCmd.AddCommand(uploadCmd)
	rootCmd.AddCommand(downloadCmd)
}
