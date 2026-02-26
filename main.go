package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/MatheusGrego/sparc-itt/analysis"
	"github.com/MatheusGrego/sparc-itt/data"
	"github.com/MatheusGrego/sparc-itt/server"
)

var (
	dataDir string
	port    string
)

var rootCmd = &cobra.Command{
	Use:   "sparc-itt",
	Short: "ITT Engine applied to galaxy rotation curves",
}

var downloadCmd = &cobra.Command{
	Use:   "download",
	Short: "Download SPARC dataset into --data-dir",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := os.MkdirAll(dataDir, 0755); err != nil {
			return err
		}
		fmt.Printf("downloading SPARC data to %s...\n", dataDir)
		if err := data.DownloadSPARC(dataDir); err != nil {
			return err
		}
		fmt.Println("done.")
		return nil
	},
}

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Run ITT analysis on all galaxies in --data-dir",
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

		galaxies, err := data.ParseAll(dataDir)
		if err != nil {
			return fmt.Errorf("parse: %w", err)
		}
		if len(galaxies) == 0 {
			return fmt.Errorf("no .dat files found in %s — run download first", dataDir)
		}
		logger.Info("loaded galaxies", "count", len(galaxies))

		results, err := analysis.AnalyzeAll(context.Background(), galaxies, logger)
		if err != nil {
			return fmt.Errorf("analyze: %w", err)
		}

		outPath := filepath.Join(dataDir, "results.json")
		f, err := os.Create(outPath)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := json.NewEncoder(f).Encode(results); err != nil {
			return err
		}
		logger.Info("results saved", "path", outPath, "galaxies", len(results.Galaxies))
		return nil
	},
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start API server + dashboard",
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

		resultsPath := filepath.Join(dataDir, "results.json")
		f, err := os.Open(resultsPath)
		if err != nil {
			return fmt.Errorf("open results: %w (run analyze first)", err)
		}
		defer f.Close()

		var results analysis.AllResults
		if err := json.NewDecoder(f).Decode(&results); err != nil {
			return fmt.Errorf("decode results: %w", err)
		}
		logger.Info("loaded results", "galaxies", len(results.Galaxies))

		addr := "localhost:" + port
		srv := server.New(&results, logger)
		return srv.Start(addr)
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dataDir, "data-dir", ".sparc-data", "directory for SPARC data and results")
	serveCmd.Flags().StringVar(&port, "port", "9090", "port for the HTTP server")
}

func main() {
	rootCmd.AddCommand(downloadCmd, analyzeCmd, serveCmd)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
