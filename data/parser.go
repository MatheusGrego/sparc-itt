package data

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ParseGalaxyFile reads a single SPARC rotmod .dat file.
// Format: space-delimited, 7 columns: Rad Vobs errV Vgas Vdisk Vbulge SBdisk
func ParseGalaxyFile(path string) (*Galaxy, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	name := filepath.Base(path)
	name = strings.TrimSuffix(name, "_rotmod.dat")
	name = strings.TrimSuffix(name, ".dat")

	g := &Galaxy{Name: name}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var b RadialBin
		n, err := fmt.Sscanf(line, "%f %f %f %f %f %f %f",
			&b.Radius, &b.Vobs, &b.ErrV, &b.Vgas, &b.Vdisk, &b.Vbulge, &b.SBdisk)
		if err != nil || n < 7 {
			continue // skip malformed lines
		}
		g.Bins = append(g.Bins, b)
	}
	return g, scanner.Err()
}

// ParseAll reads all .dat files in a directory.
func ParseAll(dir string) ([]*Galaxy, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var galaxies []*Galaxy
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".dat") {
			continue
		}
		g, err := ParseGalaxyFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		if len(g.Bins) > 0 {
			galaxies = append(galaxies, g)
		}
	}
	return galaxies, nil
}
