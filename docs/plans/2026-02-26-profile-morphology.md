# τ(r) Profile Morphology Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Compute τ(r) shape descriptors per galaxy and classify each into a dark-matter profile
morphology type (cusp / core / outer / flat), then surface that classification on the dashboard
and in the statistical analysis script.

**Architecture:** Three new float fields + one string field are added to `GalaxyResult`.
A pure function `ClassifyProfile([]BinTension)` in a new file `analysis/profile.go` computes
all four from the already-computed bins — no re-running of the ITT engine needed.
`AnalyzeGalaxy` calls it after the per-bin loop. The dashboard adds a badge; the Python script
adds a cross-tab of profile class vs Hubble type.

**Tech Stack:** Go 1.22 (analysis backend), vanilla JS (dashboard), Python 3 (analysis script)

---

## Background — what the descriptors mean

| Descriptor | Formula | DM interpretation |
|---|---|---|
| `tau_inner_frac` | mean τ(inner half) / mean τ(outer half) | > 1 → DM concentrated at center (cusp-like) |
| `tau_peak_pos_norm` | r_peak_τ / r_max | < 0.3 → inner peak (cusp); > 0.65 → outer peak |
| `tau_monotonicity` | Spearman ρ(r, τ) | < 0 → τ falls outward (cusp); > 0 → τ rises (outer) |
| `profile_class` | rule-based label | "cusp" / "core" / "outer" / "flat" |

**Classification rules (applied in order):**
1. `cusp`  — tau_inner_frac > 1.5  AND  tau_monotonicity < −0.1
2. `outer` — tau_peak_pos_norm > 0.65  OR  tau_monotonicity > 0.3
3. `core`  — tau_peak_pos_norm in [0.2, 0.65] (tau_inner_frac < 0.8 guard dropped: a low-inner mid-range peak almost always produces mono > 0.3, causing the outer rule to fire first)
4. `flat`  — everything else

---

## Task 1: Add profile fields to GalaxyResult

**Files:**
- Modify: `analysis/results.go:17-31`

**Step 1: Add four fields to `GalaxyResult`**

```go
// In GalaxyResult, after PeakTensionRadius:
TauInnerFrac     float64 `json:"tau_inner_frac"`     // mean τ inner-half / mean τ outer-half
TauPeakPosNorm   float64 `json:"tau_peak_pos_norm"`  // r_peak_τ / r_max ∈ [0,1]
TauMonotonicity  float64 `json:"tau_monotonicity"`   // Spearman ρ(r, τ) ∈ [−1,1]
ProfileClass     string  `json:"profile_class"`       // cusp | core | outer | flat
```

**Step 2: Verify it compiles**

```bash
go build ./...
```

Expected: no output (clean build).

**Step 3: Commit**

```bash
git add analysis/results.go
git commit -m "feat: add profile morphology fields to GalaxyResult"
```

---

## Task 2: Implement profile classifier

**Files:**
- Create: `analysis/profile.go`
- Create: `analysis/profile_test.go`

**Step 1: Write the failing tests first**

Create `analysis/profile_test.go`:

```go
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
```

**Step 2: Run tests to verify they fail**

```bash
go test ./analysis/ -run TestClassifyProfile -v
go test ./analysis/ -run TestSpearman -v
```

Expected: `FAIL` — `ClassifyProfile undefined`, `spearman undefined`.

**Step 3: Implement `analysis/profile.go`**

```go
package analysis

import "sort"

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
	case tauInnerFrac < 0.8 && tauPeakPosNorm >= 0.2 && tauPeakPosNorm <= 0.65:
		profileClass = "core"
	default:
		profileClass = "flat"
	}
	return
}

// spearman computes the Spearman rank correlation coefficient between xs and ys.
// Both slices must have the same length (≥ 2).
func spearman(xs, ys []float64) float64 {
	n := len(xs)
	if n < 2 {
		return 0
	}
	rx := ranks(xs)
	ry := ranks(ys)

	var sumXX, sumYY, sumXY float64
	mx, my := mean(rx), mean(ry)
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
	r := sumXY / (sumXX * sumYY)
	// Use the standard formula via std devs to avoid sqrt(sumXX*sumYY) precision issues
	_ = r
	return sumXY / sqrt64(sumXX*sumYY)
}

// ranks returns fractional ranks for a float slice.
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
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

func sqrt64(x float64) float64 {
	if x <= 0 {
		return 0
	}
	// Newton's method — avoids importing math just for Sqrt
	z := x / 2
	for i := 0; i < 50; i++ {
		z -= (z*z - x) / (2 * z)
	}
	return z
}
```

> **Note:** `sqrt64` is a local helper to keep imports minimal. If `math` is already
> imported in the package (it will be after Task 3), replace `sqrt64(x)` with `math.Sqrt(x)`
> and delete the `sqrt64` function.

**Step 4: Run tests**

```bash
go test ./analysis/ -v
```

Expected: all 7 new tests PASS, existing tests still PASS.

**Step 5: Commit**

```bash
git add analysis/profile.go analysis/profile_test.go
git commit -m "feat: τ(r) profile shape classifier (cusp/core/outer/flat)"
```

---

## Task 3: Wire ClassifyProfile into AnalyzeGalaxy

**Files:**
- Modify: `analysis/runner.go:184` (after `gr.PeakTensionRadius = peakRadius`)

**Step 1: Add one call after the per-bin loop**

In `AnalyzeGalaxy`, find the line:

```go
gr.PeakTensionRadius = peakRadius
```

Add immediately after:

```go
gr.TauInnerFrac, gr.TauPeakPosNorm, gr.TauMonotonicity, gr.ProfileClass =
    ClassifyProfile(gr.Bins)
```

**Step 2: Replace `sqrt64` with `math.Sqrt` in profile.go**

Since `math` is imported in `runner.go` (same package), the package already imports `math`.
Edit `analysis/profile.go`: replace `sqrt64(sumXX*sumYY)` with `math.Sqrt(sumXX*sumYY)`,
then delete the `sqrt64` function entirely.

Add `"math"` to the import block of `profile.go`:

```go
import (
    "math"
    "sort"
)
```

**Step 3: Build and test**

```bash
go build ./...
go test ./analysis/ -v
```

Expected: clean build, all tests pass.

**Step 4: Verify profile fields appear in a quick smoke test**

```bash
go test ./analysis/ -run TestBinTensionVelocityFields -v
```

Expected: PASS (existing test unaffected).

**Step 5: Commit**

```bash
git add analysis/runner.go analysis/profile.go
git commit -m "feat: wire profile morphology classifier into AnalyzeGalaxy"
```

---

## Task 4: Regenerate results.json

**Files:**
- Regenerate: `.sparc-data/results.json`

**Step 1: Run the analysis pipeline**

```bash
go run . analyze
```

Expected output:
```
analyzing galaxy  name=CamB       progress=1/175
analyzing galaxy  name=D512-2     progress=2/175
...
analyzing galaxy  name=UGCA444    progress=175/175
```

Takes ~18 seconds. Writes `.sparc-data/results.json`.

**Step 2: Spot-check the new fields**

```bash
python3 -c "
import json
data = json.load(open('.sparc-data/results.json'))
g = next(g for g in data['galaxies'] if g['name'] == 'NGC2403')
print('profile_class    :', g['profile_class'])
print('tau_inner_frac   :', round(g['tau_inner_frac'], 3))
print('tau_peak_pos_norm:', round(g['tau_peak_pos_norm'], 3))
print('tau_monotonicity :', round(g['tau_monotonicity'], 3))
"
```

Expected: fields present, no `null` values, `profile_class` is one of cusp/core/outer/flat.

**Step 3: Commit**

```bash
git add .sparc-data/results.json
git commit -m "data: regenerate results.json with profile morphology fields"
```

---

## Task 5: Show profile class on dashboard

**Files:**
- Modify: `web/index.html:18` (header chips row)
- Modify: `web/app.js:42-49` (updateChips function)
- Modify: `web/style.css` (badge colours)

**Step 1: Add chip to HTML**

In `web/index.html`, after the `phase` chip:

```html
  <span class="chip">profile <span id="chip-profile" class="profile-badge">—</span></span>
```

**Step 2: Populate chip in updateChips**

In `web/app.js`, inside `updateChips(g)`, add after the phase line:

```js
const profileEl = document.getElementById('chip-profile');
profileEl.textContent = g.profile_class || '—';
profileEl.className = 'profile-badge profile-' + (g.profile_class || 'flat');
```

**Step 3: Add badge colours to CSS**

In `web/style.css`, append:

```css
/* ── Profile morphology badge ── */
.profile-badge { font-weight: 600; }
.profile-cusp  { color: #ff4500; }   /* orange-red — concentrated inner */
.profile-core  { color: #4fc3f7; }   /* cyan — intermediate peak */
.profile-outer { color: #ab47bc; }   /* purple — outer-dominated */
.profile-flat  { color: var(--dim); } /* grey — no strong gradient */
```

**Step 4: Manual smoke test**

```bash
go run . serve
```

Open http://localhost:9090, select NGC2403 — the header should show a coloured profile badge.
Select a few galaxies and verify the badge changes.

**Step 5: Commit**

```bash
git add web/index.html web/app.js web/style.css
git commit -m "feat: show τ(r) profile class badge in dashboard header"
```

---

## Task 6: Extend Python analysis script

**Files:**
- Modify: `scripts/analyze_meta.py`

**Step 1: Add profile class cross-tab**

After the existing Hubble-type stratification block, add:

```python
# ── Profile class distribution ──────────────────────────────────────────────
print("\n## Profile class distribution\n")
classes = ['cusp', 'core', 'outer', 'flat']
type_groups = {
    'Early (S0–Sb, T≤3)':  [g for g in matched if g['hubble_t'] <= 3],
    'Mid (Sbc–Sc, T=4–5)': [g for g in matched if 4 <= g['hubble_t'] <= 5],
    'Late (Scd–Sd, T=6–7)':[g for g in matched if 6 <= g['hubble_t'] <= 7],
    'Irr (T≥8)':           [g for g in matched if g['hubble_t'] >= 8],
}
header = f"{'Type':<22}" + "".join(f"{c:>8}" for c in classes) + f"{'n':>6}"
print(header)
print("─" * len(header))
for label, group in type_groups.items():
    n = len(group)
    if n == 0:
        continue
    counts = {c: sum(1 for g in group if g.get('profile_class') == c) for c in classes}
    row = f"{label:<22}" + "".join(f"{counts[c]:>8}" for c in classes) + f"{n:>6}"
    print(row)

# ── Profile class vs deficit ─────────────────────────────────────────────────
print("\n## Mean deficit by profile class\n")
for cls in classes:
    subset = [g for g in matched if g.get('profile_class') == cls]
    if not subset:
        continue
    mean_def = sum(g['mean_deficit'] for g in subset) / len(subset)
    print(f"  {cls:<8}: n={len(subset):>3}  mean_deficit={mean_def:.3f}")
```

The `matched` list must include `profile_class` from `results.json`. Add it when building
`matched` — the results JSON already has the field after Task 4.

**Step 2: Load profile_class when building the matched list**

Find the line where `matched` entries are built (the `append` into `matched`).
Add `'profile_class': r.get('profile_class', 'flat')` to the dict.

**Step 3: Run the script**

```bash
python3 scripts/analyze_meta.py
```

Expected: existing output unchanged, two new sections printed at the end.

**Step 4: Commit**

```bash
git add scripts/analyze_meta.py
git commit -m "analysis: add profile class cross-tab and deficit breakdown to meta script"
```

---

## Definition of Done

- `go test ./...` — all green
- `go run . serve` — dashboard shows coloured profile badge per galaxy
- `python3 scripts/analyze_meta.py` — prints profile class distribution by Hubble type
- `.sparc-data/results.json` — contains `profile_class`, `tau_inner_frac`,
  `tau_peak_pos_norm`, `tau_monotonicity` for all 175 galaxies
