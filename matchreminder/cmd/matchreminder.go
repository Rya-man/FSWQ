package cmd

import "github.com/spf13/cobra"

var matchreminder = &cobra.Command{
	Use: "matchreminder",
	Short: "A pop up notification that reminds the match is going to start",

	Run: GetInfoNotifyAndSetNext
}