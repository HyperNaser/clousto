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

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Lists the files in the bucket prefixed with the prefix if provided",
	Run:   runList,
}

func init() {
	rootCmd.AddCommand(uploadCmd)
	rootCmd.AddCommand(downloadCmd)
	rootCmd.AddCommand(listCmd)
}
