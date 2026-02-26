package model

import (
	"fmt"
	"math"
	"time"

	itt "github.com/MatheusGrego/itt-engine"
	"github.com/MatheusGrego/sparc-itt/data"
)

// epoch is the base time. Radius is encoded as pseudo-time offset.
var epoch = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

// GalaxyToEvents converts a Galaxy into ITT Events using fractional allocation.
//
// At each radius rᵢ, the observed gravitational budget is Vobs².
// Each known component (gas, disk, bulge) explains a fraction of it.
// The remainder goes to the "unknown" phantom node.
// All fractions sum to 1.0 → valid probability distribution for JSD.
func GalaxyToEvents(g *data.Galaxy) []itt.Event {
	events := make([]itt.Event, 0, len(g.Bins)*4)

	for i, bin := range g.Bins {
		vObs2 := bin.Vobs * bin.Vobs
		if vObs2 == 0 {
			continue
		}

		vGas2 := bin.Vgas * bin.Vgas
		vDisk2 := bin.Vdisk * bin.Vdisk
		vBulge2 := bin.Vbulge * bin.Vbulge

		fGas := vGas2 / vObs2
		fDisk := vDisk2 / vObs2
		fBulge := vBulge2 / vObs2
		fUnknown := math.Max(0, 1.0-fGas-fDisk-fBulge)

		target := fmt.Sprintf("rot_r%d", i)
		ts := epoch.Add(time.Duration(i) * time.Hour) // radius as pseudo-time

		events = append(events,
			itt.Event{Source: "gas", Target: target, Weight: fGas, Timestamp: ts, Type: "gravity"},
			itt.Event{Source: "disk", Target: target, Weight: fDisk, Timestamp: ts, Type: "gravity"},
			itt.Event{Source: "bulge", Target: target, Weight: fBulge, Timestamp: ts, Type: "gravity"},
			itt.Event{Source: "unknown", Target: target, Weight: fUnknown, Timestamp: ts, Type: "gravity"},
		)
	}

	return events
}
