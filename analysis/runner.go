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

// a0Threshold is a₀ = 1.2×10⁻¹⁰ m/s² converted to (km/s)²/kpc.
// g_bar = Vbar²[km/s] / r[kpc] × (1000²/3.0857e19) m/s²
// threshold = 1.2e-10 × 3.0857e19 / 1e6 ≈ 3703 (km/s)²/kpc
const a0Threshold = 3703.0

// globalJSD computes JSD between the Vobs² and Vbar² radial distributions.
func globalJSD(bins []data.RadialBin) float64 {
	n := len(bins)
	if n == 0 {
		return 0
	}
	p := make([]float64, n)
	q := make([]float64, n)
	totalObs, totalBar := 0.0, 0.0
	for i, b := range bins {
		p[i] = b.Vobs * b.Vobs
		q[i] = b.Vgas*b.Vgas + b.Vdisk*b.Vdisk + b.Vbulge*b.Vbulge
		totalObs += p[i]
		totalBar += q[i]
	}
	if totalObs == 0 || totalBar == 0 {
		return 0
	}
	for i := range p {
		p[i] /= totalObs
		q[i] /= totalBar
	}
	return ittanalysis.JSD{}.Compute(p, q)
}

// mondRadius returns the radius (kpc) where g_bar first drops below a₀,
// interpolating between the two surrounding bins. Returns -1 if the
// baryonic acceleration never crosses a₀ in the measured range
// (galaxy is in the "deep MOND" regime throughout, or baryon-dominated throughout).
func mondRadius(bins []data.RadialBin) float64 {
	type entry struct {
		r    float64
		gbar float64
	}
	var prev *entry
	for _, b := range bins {
		if b.Radius <= 0 {
			continue
		}
		vbar2 := b.Vgas*b.Vgas + b.Vdisk*b.Vdisk + b.Vbulge*b.Vbulge
		gbar := vbar2 / b.Radius
		cur := &entry{r: b.Radius, gbar: gbar}
		if prev != nil && prev.gbar >= a0Threshold && cur.gbar < a0Threshold {
			frac := (prev.gbar - a0Threshold) / (prev.gbar - cur.gbar)
			return prev.r + frac*(cur.r-prev.r)
		}
		prev = cur
	}
	return -1
}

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

	time.Sleep(100 * time.Millisecond)

	results, err := engine.Analyze()
	if err != nil {
		return nil, fmt.Errorf("analyze: %w", err)
	}

	snap := engine.Snapshot()
	defer snap.Close()

	var jsonBuf, dotBuf bytes.Buffer
	snap.Export(itt.ExportJSON, &jsonBuf)
	snap.Export(itt.ExportDOT, &dotBuf)

	gr := &GalaxyResult{
		Name:        g.Name,
		BinCount:    len(g.Bins),
		MeanTension: results.Stats.MeanTension,
		MaxTension:  results.Stats.MaxTension,
		Phase:       results.Temporal.Phase,
		AnomalyRate: results.Stats.AnomalyRate,
		GraphJSON:   jsonBuf.String(),
		GraphDOT:    dotBuf.String(),
		GlobalJSD:   globalJSD(g.Bins),
		MONDRadius:  mondRadius(g.Bins),
	}

	if gr.Phase >= 0 && gr.Phase < len(phaseNames) {
		gr.PhaseName = phaseNames[gr.Phase]
	}

	// Pre-compute normalization totals for per-bin metrics
	totalObs, totalBar := 0.0, 0.0
	for _, b := range g.Bins {
		totalObs += b.Vobs * b.Vobs
		totalBar += b.Vgas*b.Vgas + b.Vdisk*b.Vdisk + b.Vbulge*b.Vbulge
	}
	if totalObs == 0 || totalBar == 0 {
		return gr, nil
	}

	tensionMap := make(map[string]float64)
	concealMap := make(map[string]float64)
	for _, t := range results.Tensions {
		tensionMap[t.NodeID] = t.Tension
		concealMap[t.NodeID] = t.Concealment
	}

	peakTau, peakRadius := -1.0, -1.0
	for i, bin := range g.Bins {
		nodeID := fmt.Sprintf("rot_r%d", i)
		if bin.Vobs == 0 {
			continue
		}
		vObs2 := bin.Vobs * bin.Vobs
		vBar2 := bin.Vgas*bin.Vgas + bin.Vdisk*bin.Vdisk + bin.Vbulge*bin.Vbulge

		deficit := 0.0
		if vObs2 > 0 {
			deficit = math.Max(0, 1.0-vBar2/vObs2)
		}

		gbarA0 := 0.0
		if bin.Radius > 0 {
			gbarA0 = (vBar2 / bin.Radius) / a0Threshold
		}

		tau := tensionMap[nodeID]
		bt := BinTension{
			Radius:      bin.Radius,
			Tension:     tau,
			Concealment: concealMap[nodeID],
			WObs:        vObs2 / totalObs,
			WBar:        vBar2 / totalBar,
			Deficit:     deficit,
			GBarA0:      gbarA0,
			VObs:        bin.Vobs,
			VBar:        math.Sqrt(vBar2),
		}
		gr.Bins = append(gr.Bins, bt)

		if tau > peakTau {
			peakTau = tau
			peakRadius = bin.Radius
		}
	}
	gr.PeakTensionRadius = peakRadius
	gr.TauInnerFrac, gr.TauPeakPosNorm, gr.TauMonotonicity, gr.ProfileClass =
		ClassifyProfile(gr.Bins)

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
