package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "sparc-itt",
	Short: "ITT Engine applied to galaxy rotation curves",
}

var downloadCmd = &cobra.Command{
	Use:   "download",
	Short: "Download SPARC dataset",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("downloading SPARC data...")
		return nil // stub
	},
}

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Run ITT analysis on all galaxies",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("analyzing...")
		return nil // stub
	},
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start API server + dashboard",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("serving on :9090...")
		return nil // stub
	},
}

func main() {
	rootCmd.AddCommand(downloadCmd, analyzeCmd, serveCmd)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
