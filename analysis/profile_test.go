package analysis

import (
	"math"
	"testing"
)

func makeBins(radii, tensions []float64) []BinTension {
	bins := make([]BinTension, len(radii))
	for i := range radii {
		bins[i] = BinTension{Radius: radii[i], Tension: tensions[i]}
	}
	return bins
}

// monotone-decreasing τ → cusp (inner-dominated, falling outward)
func TestClassifyProfile_Cusp(t *testing.T) {
	bins := makeBins(
		[]float64{0.5, 1.0, 2.0, 4.0, 8.0, 16.0},
		[]float64{0.9, 0.7, 0.5, 0.3, 0.1, 0.05},
	)
	innerFrac, peakNorm, mono, class := ClassifyProfile(bins)
	if class != "cusp" {
		t.Errorf("class = %q, want cusp (innerFrac=%.3f, peakNorm=%.3f, mono=%.3f)",
			class, innerFrac, peakNorm, mono)
	}
	if innerFrac <= 1.0 {
		t.Errorf("innerFrac = %.3f, want > 1 for cusp", innerFrac)
	}
	if mono >= 0 {
		t.Errorf("monotonicity = %.3f, want < 0 for cusp", mono)
	}
}

// uniform τ → flat
func TestClassifyProfile_Flat(t *testing.T) {
	bins := makeBins(
		[]float64{1, 2, 3, 4, 5, 6},
		[]float64{0.1, 0.1, 0.1, 0.1, 0.1, 0.1},
	)
	_, _, _, class := ClassifyProfile(bins)
	if class != "flat" {
		t.Errorf("class = %q, want flat", class)
	}
}

// monotone-increasing τ → outer
func TestClassifyProfile_Outer(t *testing.T) {
	bins := makeBins(
		[]float64{1, 2, 3, 4, 5, 6},
		[]float64{0.01, 0.02, 0.04, 0.08, 0.15, 0.30},
	)
	_, peakNorm, mono, class := ClassifyProfile(bins)
	if class != "outer" {
		t.Errorf("class = %q, want outer (peakNorm=%.3f, mono=%.3f)", class, peakNorm, mono)
	}
}

// low inner τ, peak at mid-range → core
func TestClassifyProfile_Core(t *testing.T) {
	bins := makeBins(
		[]float64{1, 2, 3, 4, 5, 6, 7, 8},
		[]float64{0.02, 0.03, 0.15, 0.20, 0.18, 0.10, 0.05, 0.03},
	)
	innerFrac, peakNorm, _, class := ClassifyProfile(bins)
	if class != "core" {
		t.Errorf("class = %q, want core (innerFrac=%.3f, peakNorm=%.3f)", class, innerFrac, peakNorm)
	}
	// Fixture must have innerFrac >= 0.8: this proves the original spec's
	// tauInnerFrac < 0.8 guard would have blocked this classification,
	// validating the decision to drop it.
	if innerFrac < 0.8 {
		t.Errorf("innerFrac = %.3f, want >= 0.8; fixture should exercise the dropped guard path", innerFrac)
	}
}

// edge: empty bins → flat, no panic
func TestClassifyProfile_Empty(t *testing.T) {
	_, _, _, class := ClassifyProfile(nil)
	if class != "flat" {
		t.Errorf("class = %q, want flat for empty bins", class)
	}
}

// Spearman helper: perfect positive rank correlation
func TestSpearman_PerfectPositive(t *testing.T) {
	xs := []float64{1, 2, 3, 4, 5}
	ys := []float64{2, 4, 6, 8, 10}
	got := spearman(xs, ys)
	if math.Abs(got-1.0) > 0.001 {
		t.Errorf("spearman = %.6f, want 1.0", got)
	}
}

// Spearman helper: perfect negative rank correlation
func TestSpearman_PerfectNegative(t *testing.T) {
	xs := []float64{1, 2, 3, 4, 5}
	ys := []float64{10, 8, 6, 4, 2}
	got := spearman(xs, ys)
	if math.Abs(got+1.0) > 0.001 {
		t.Errorf("spearman = %.6f, want −1.0", got)
	}
}
