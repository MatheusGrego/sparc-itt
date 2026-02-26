# Dashboard Design — sparc-itt

**Date:** 2026-02-26
**Status:** Approved

---

## Purpose

A single-page browser dashboard that lets you select any of the 175 SPARC galaxies
and inspect four views simultaneously: (1) a spatial polar heatmap of tension across
the galaxy, (2) three scientific charts (rotation curve, tension profile, MOND
regime), (3) the raw ITT graph export from the engine.

No build step. Vanilla JS + Chart.js + d3-graphviz from CDN. Served by the existing
Go HTTP server on `GET /`.

---

## Layout

```
┌─────────────────────────────────────────────────────────────────────┐
│ sparc-itt  │  [dropdown: galaxy name]  │  τ̄=...  JSD=...  r_MOND=...│
├─────────────────────────┬───────────────────────────────────────────┤
│  GALAXY MAP (Canvas)    │  1. Rotation curve — Vobs vs Vbar (km/s)  │
│  400 × 400 px           │  2. τ(r) — tension profile                │
│  concentric rings       │  3. g_bar / a₀ — MOND regime              │
│  log-r scale            │  4. wObs vs wBar — ITT weights (norm.)    │
│  color = tension τ      │                                            │
│  cyan ring = MOND r     │                                            │
│  gold ring = peak τ     │                                            │
│                         │                                            │
├─────────────────────────┴───────────────────────────────────────────┤
│  ITT Graph (d3-graphviz)                                             │
│  Rendered if bin_count ≤ 25. Otherwise: "N bins — too large."        │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Components

### 1. Header bar

- Title: `sparc-itt`
- `<select>` populated from `GET /api/galaxies` on page load (alphabetical)
- Metric chips: `τ̄`, `JSD`, `r_MOND` (kpc or "—"), `bins`, `phase`

### 2. Galaxy Polar Map (Canvas, 400×400)

**Rendering logic:**

- Background: `#0a0a14`
- Center: `(200, 200)`
- For each bin `i` in `galaxy.bins`:
  - Inner radius: `log(r[i-1] + 1) / log(r_max + 1) × 185` (or 0 for first bin)
  - Outer radius: `log(r[i] + 1) / log(r_max + 1) × 185`
  - Fill color: tension τ[i] mapped to plasma colormap:
    - τ=0      → `#0d1b2a` (near black)
    - τ=τ_mid  → `#7b2d8b` (purple)
    - τ=τ_max  → `#ff4500` (deep orange-red)
  - Color interpolation: linear 3-stop gradient

**Highlights:**

- MOND radius ring: stroke `#00e5ff` (cyan), width 2px, drawn over the annulus
  where the bin closest to `mond_radius` sits.
- Peak tension ring: stroke `#ffd700` (gold), width 2px, drawn over the
  `peak_tension_radius` bin.

**Interaction:**

- Mouse hover: find which bin the cursor is over (binary search on log-r),
  show a tooltip: `r=... kpc | τ=... | g_bar/a₀=... | deficit=...`

### 3. Charts (Chart.js, stacked in right column)

All charts share: background `#0a0a14`, grid `#1f1f3a`, monospace font,
no legend unless necessary.

**Chart 1 — Rotation Curve (km/s)**
- Type: line
- X: radius (kpc)
- Y: velocity (km/s)
- Series: `Vobs` (blue `#4fc3f7`), `Vbar` (amber `#ffb300`)
- Data source: `bin.vobs_kms`, `bin.vbar_kms` (new fields, see backend change)

**Chart 2 — Tension τ(r)**
- Type: line
- X: radius (kpc)
- Y: tension τ
- Series: `τ(r)` (orange `#ff7043`)
- Annotation: vertical dashed cyan line at `mond_radius` labeled "a₀ crossing"
  (only drawn if `mond_radius > 0`)
- Point: gold circle at `peak_tension_radius`

**Chart 3 — g_bar / a₀**
- Type: line
- X: radius (kpc)
- Y: g_bar / a₀ (unitless)
- Horizontal line at `y=1.0` (cyan, dashed), labeled "MOND regime ↓"
- Area fill below y=1.0: `rgba(0, 229, 255, 0.05)`

**Chart 4 — ITT Weights (normalised)**
- Type: area
- X: radius (kpc)
- Y: weight
- Series: `wObs` (blue, filled), `wBar` (amber, filled)
- Alpha 0.4 for fill. Crossover = where the two sources swap dominance.

### 4. ITT Graph (d3-graphviz)

- Condition: `bin_count ≤ 25` → render DOT graph
- Condition: `bin_count > 25` → show: `"N bins — ITT graph too large to render legibly"`
- DOT source: `galaxy.graph_dot` from API response
- d3-graphviz config: `width=100%`, `height=300px`, dark node fill `#1a1a2e`,
  edge color `#4fc3f7`

---

## Backend change required

Add to `analysis/results.go`, `BinTension`:
```go
VObs float64 `json:"vobs_kms"` // km/s from SPARC data
VBar float64 `json:"vbar_kms"` // sqrt(Vgas²+Vdisk²+Vbulge²) km/s
```

Populate in `analysis/runner.go` alongside existing per-bin loop:
```go
VObs: bin.Vobs,
VBar: math.Sqrt(vBar2),
```

Regenerate `.sparc-data/results.json` after this change.

---

## Files

| File | Action |
|------|--------|
| `analysis/results.go` | Add `VObs`, `VBar` fields to `BinTension` |
| `analysis/runner.go` | Populate `VObs` and `VBar` in per-bin loop |
| `web/index.html` | New — page structure |
| `web/style.css` | New — dark theme |
| `web/app.js` | New — all JS logic (fetch, canvas, charts, d3-graphviz) |
| `.sparc-data/results.json` | Regenerate (`go run . analyze`) |

---

## Non-goals

- No galaxy list sidebar (dropdown is sufficient for 175 galaxies)
- No zoom/pan on canvas (v2)
- No search/filter
- No build system, no framework
