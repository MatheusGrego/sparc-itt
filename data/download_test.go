package data_test

import (
	"os"
	"testing"

	"github.com/MatheusGrego/sparc-itt/data"
)

func TestDownloadAndExtract(t *testing.T) {
	dir := t.TempDir()
	err := data.DownloadSPARC(dir)
	if err != nil {
		t.Fatalf("download failed: %v", err)
	}

	// Should have .dat files
	entries, _ := os.ReadDir(dir)
	if len(entries) == 0 {
		t.Fatal("no files extracted")
	}
}
