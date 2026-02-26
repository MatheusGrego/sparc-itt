package data_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MatheusGrego/sparc-itt/data"
)

func TestParseGalaxyFile(t *testing.T) {
	// Write a mock SPARC .dat file
	content := `  0.50  50.2   5.0  10.1  48.5   0.0  100.0
  1.00  80.3   4.0  15.2  70.1   5.0   80.0
  2.00 120.5   3.5  20.0  85.0  10.0   60.0
`
	dir := t.TempDir()
	path := filepath.Join(dir, "NGC1234_rotmod.dat")
	os.WriteFile(path, []byte(content), 0644)

	g, err := data.ParseGalaxyFile(path)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if g.Name != "NGC1234" {
		t.Errorf("expected name NGC1234, got %s", g.Name)
	}
	if len(g.Bins) != 3 {
		t.Fatalf("expected 3 bins, got %d", len(g.Bins))
	}
	if g.Bins[0].Radius != 0.50 {
		t.Errorf("expected radius 0.50, got %f", g.Bins[0].Radius)
	}
	if g.Bins[1].Vobs != 80.3 {
		t.Errorf("expected Vobs 80.3, got %f", g.Bins[1].Vobs)
	}
}

func TestParseAllGalaxies(t *testing.T) {
	dir := t.TempDir()
	content := "  1.0 100.0 5.0 20.0 90.0 10.0 50.0\n"
	os.WriteFile(filepath.Join(dir, "G1_rotmod.dat"), []byte(content), 0644)
	os.WriteFile(filepath.Join(dir, "G2_rotmod.dat"), []byte(content), 0644)

	galaxies, err := data.ParseAll(dir)
	if err != nil {
		t.Fatalf("parse all failed: %v", err)
	}
	if len(galaxies) != 2 {
		t.Fatalf("expected 2 galaxies, got %d", len(galaxies))
	}
}
