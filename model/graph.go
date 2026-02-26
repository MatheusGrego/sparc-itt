package model

import (
	"fmt"
	"time"

	itt "github.com/MatheusGrego/itt-engine"
	"github.com/MatheusGrego/sparc-itt/data"
)

// epoch is the base time. Radius is encoded as pseudo-time offset.
var epoch = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

// GalaxyToEvents converts a Galaxy into ITT Events using a two-source encoding.
//
// Two sources compete for each radial bin:
//   - "observed"  → rot_rᵢ  weight = Vobs²ᵢ / ΣVobs²   (what the telescope sees)
//   - "baryonic"  → rot_rᵢ  weight = Vbar²ᵢ / ΣVbar²   (what Newton predicts from visible mass)
//
// Both distributions are normalized across all radii, so weights always sum to
// exactly 1.0 per source. No clamping, no phantom node, no negative residuals.
//
// Tension τ(rᵢ) then measures how structurally unique bin i is in each
// distribution: high τ where removing that radius would most perturb the
// observed or baryonic profile relative to the rest of the galaxy.
func GalaxyToEvents(g *data.Galaxy) []itt.Event {
	events := make([]itt.Event, 0, len(g.Bins)*2)

	totalObs := 0.0
	totalBar := 0.0
	for _, bin := range g.Bins {
		totalObs += bin.Vobs * bin.Vobs
		totalBar += bin.Vgas*bin.Vgas + bin.Vdisk*bin.Vdisk + bin.Vbulge*bin.Vbulge
	}
	if totalObs == 0 || totalBar == 0 {
		return events
	}

	for i, bin := range g.Bins {
		wObs := (bin.Vobs * bin.Vobs) / totalObs
		wBar := (bin.Vgas*bin.Vgas + bin.Vdisk*bin.Vdisk + bin.Vbulge*bin.Vbulge) / totalBar

		target := fmt.Sprintf("rot_r%d", i)
		ts := epoch.Add(time.Duration(i) * time.Hour)

		events = append(events,
			itt.Event{Source: "observed", Target: target, Weight: wObs, Timestamp: ts, Type: "gravity"},
			itt.Event{Source: "baryonic", Target: target, Weight: wBar, Timestamp: ts, Type: "gravity"},
		)
	}

	return events
}
