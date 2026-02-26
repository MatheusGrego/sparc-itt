package analysis

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	itt "github.com/MatheusGrego/itt-engine"
	ittanalysis "github.com/MatheusGrego/itt-engine/analysis"
	"github.com/MatheusGrego/sparc-itt/data"
	"github.com/MatheusGrego/sparc-itt/model"
)

var phaseNames = []string{"FullRecovery", "ScarredRecovery", "ChronicTension", "StructuralCollapse"}

// AnalyzeGalaxy runs the ITT Engine on a single galaxy.
func AnalyzeGalaxy(ctx context.Context, g *data.Galaxy, logger *slog.Logger) (*GalaxyResult, error) {
	events := model.GalaxyToEvents(g)
	if len(events) == 0 {
		return nil, fmt.Errorf("no events for galaxy %s", g.Name)
	}

	engine, err := itt.NewBuilder().
		Divergence(ittanalysis.JSD{}).
		Build()
	if err != nil {
		return nil, fmt.Errorf("engine build: %w", err)
	}

	if err := engine.Start(ctx); err != nil {
		return nil, fmt.Errorf("engine start: %w", err)
	}
	defer engine.Stop()

	if err := engine.AddEvents(events); err != nil {
		return nil, fmt.Errorf("add events: %w", err)
	}

	// Allow processing
	time.Sleep(100 * time.Millisecond)

	results, err := engine.Analyze()
	if err != nil {
		return nil, fmt.Errorf("analyze: %w", err)
	}

	// Export graph
	snap := engine.Snapshot()
	defer snap.Close()

	var jsonBuf, dotBuf bytes.Buffer
	snap.Export(itt.ExportJSON, &jsonBuf)
	snap.Export(itt.ExportDOT, &dotBuf)

	// Map tension results to radial bins
	gr := &GalaxyResult{
		Name:        g.Name,
		BinCount:    len(g.Bins),
		MeanTension: results.Stats.MeanTension,
		MaxTension:  results.Stats.MaxTension,
		Phase:       results.Temporal.Phase,
		AnomalyRate: results.Stats.AnomalyRate,
		GraphJSON:   jsonBuf.String(),
		GraphDOT:    dotBuf.String(),
	}

	if gr.Phase >= 0 && gr.Phase < len(phaseNames) {
		gr.PhaseName = phaseNames[gr.Phase]
	}

	// Build per-bin tension data
	tensionMap := make(map[string]float64)
	concealMap := make(map[string]float64)
	for _, t := range results.Tensions {
		tensionMap[t.NodeID] = t.Tension
		concealMap[t.NodeID] = t.Concealment
	}

	for i, bin := range g.Bins {
		nodeID := fmt.Sprintf("rot_r%d", i)
		vObs2 := bin.Vobs * bin.Vobs
		if vObs2 == 0 {
			continue
		}
		bt := BinTension{
			Radius:      bin.Radius,
			Tension:     tensionMap[nodeID],
			Concealment: concealMap[nodeID],
			FGas:        (bin.Vgas * bin.Vgas) / vObs2,
			FDisk:       (bin.Vdisk * bin.Vdisk) / vObs2,
			FBulge:      (bin.Vbulge * bin.Vbulge) / vObs2,
		}
		bt.FUnknown = math.Max(0, 1.0-bt.FGas-bt.FDisk-bt.FBulge)
		gr.Bins = append(gr.Bins, bt)
	}

	return gr, nil
}

// AnalyzeAll runs ITT Engine on all galaxies.
func AnalyzeAll(ctx context.Context, galaxies []*data.Galaxy, logger *slog.Logger) (*AllResults, error) {
	all := &AllResults{Count: len(galaxies)}
	for i, g := range galaxies {
		logger.Info("analyzing galaxy", "name", g.Name, "progress", fmt.Sprintf("%d/%d", i+1, len(galaxies)))
		gr, err := AnalyzeGalaxy(ctx, g, logger)
		if err != nil {
			logger.Warn("skipping galaxy", "name", g.Name, "err", err)
			continue
		}
		all.Galaxies = append(all.Galaxies, *gr)
	}
	return all, nil
}
