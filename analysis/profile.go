package analysis

import (
	"math"
	"sort"
)

// ClassifyProfile computes τ(r) shape descriptors and returns a morphological
// profile class for the galaxy's dark-matter distribution.
//
// Returns: (tauInnerFrac, tauPeakPosNorm, tauMonotonicity, profileClass)
//
//   - tauInnerFrac: mean τ of inner radial half / mean τ of outer radial half.
//     > 1 means tension is concentrated toward the center.
//   - tauPeakPosNorm: r_peak_τ / r_max, normalised to [0,1].
//   - tauMonotonicity: Spearman rank correlation between r and τ.
//     Negative = τ falls outward; positive = τ rises outward.
//   - profileClass: "cusp" | "core" | "outer" | "flat"
func ClassifyProfile(bins []BinTension) (tauInnerFrac, tauPeakPosNorm, tauMonotonicity float64, profileClass string) {
	if len(bins) < 2 {
		return 1.0, 0.5, 0.0, "flat"
	}

	n := len(bins)
	rMax := bins[n-1].Radius
	if rMax <= 0 {
		return 1.0, 0.5, 0.0, "flat"
	}

	// tau_inner_frac
	mid := n / 2
	var innerSum, outerSum float64
	for i := 0; i < mid; i++ {
		innerSum += bins[i].Tension
	}
	for i := mid; i < n; i++ {
		outerSum += bins[i].Tension
	}
	innerMean := innerSum / float64(mid)
	outerMean := outerSum / float64(n-mid)
	if outerMean > 0 {
		tauInnerFrac = innerMean / outerMean
	} else {
		tauInnerFrac = 1.0
	}

	// tau_peak_pos_norm
	peakIdx := 0
	for i := 1; i < n; i++ {
		if bins[i].Tension > bins[peakIdx].Tension {
			peakIdx = i
		}
	}
	tauPeakPosNorm = bins[peakIdx].Radius / rMax

	// tau_monotonicity (Spearman ρ between radius and tension)
	rs := make([]float64, n)
	ts := make([]float64, n)
	for i, b := range bins {
		rs[i] = b.Radius
		ts[i] = b.Tension
	}
	tauMonotonicity = spearman(rs, ts)

	// profile classification (rules applied in order)
	switch {
	case tauInnerFrac > 1.5 && tauMonotonicity < -0.1:
		profileClass = "cusp"
	case tauPeakPosNorm > 0.65 || tauMonotonicity > 0.3:
		profileClass = "outer"
	// core: peak at mid-range radius. The tauInnerFrac < 0.8 guard from the
	// original spec was dropped: a low inner-half with a mid-range peak
	// almost always produces mono > 0.3, causing the outer rule to fire first.
	// Mid-range peak position is sufficient to distinguish core from outer/cusp.
	case tauPeakPosNorm >= 0.2 && tauPeakPosNorm <= 0.65:
		profileClass = "core"
	default:
		profileClass = "flat"
	}
	return
}

// spearman computes the Spearman rank correlation coefficient between xs and ys.
// Both slices must have the same length (>= 2).
func spearman(xs, ys []float64) float64 {
	n := len(xs)
	if n < 2 {
		return 0
	}
	rx := ranks(xs)
	ry := ranks(ys)

	mx, my := mean(rx), mean(ry)
	var sumXX, sumYY, sumXY float64
	for i := range rx {
		dx := rx[i] - mx
		dy := ry[i] - my
		sumXX += dx * dx
		sumYY += dy * dy
		sumXY += dx * dy
	}
	denom := sumXX * sumYY
	if denom <= 0 {
		return 0
	}
	return sumXY / math.Sqrt(denom)
}

// ranks returns fractional ranks for a float slice (1-based, ties get average rank).
func ranks(xs []float64) []float64 {
	n := len(xs)
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return xs[idx[a]] < xs[idx[b]] })

	out := make([]float64, n)
	for i := 0; i < n; {
		j := i + 1
		for j < n && xs[idx[j]] == xs[idx[i]] {
			j++
		}
		avg := float64(i+j+1) / 2.0 // fractional rank (1-based)
		for k := i; k < j; k++ {
			out[idx[k]] = avg
		}
		i = j
	}
	return out
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}
