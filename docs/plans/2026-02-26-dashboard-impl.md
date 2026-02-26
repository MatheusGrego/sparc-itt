# Dashboard Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build the sparc-itt web dashboard — a single-page app showing a polar
galaxy heatmap, 4 scientific charts, and the ITT DOT graph — served from the
existing Go HTTP server.

**Architecture:** Pure static HTML/CSS/JS in `web/`. No build step. Go backend adds
`vobs_kms`/`vbar_kms` fields to `BinTension`. Frontend fetches `/api/galaxies` on
load and `/api/galaxy/:name` on selection, then renders all four panels.

**Tech Stack:** Vanilla JS, Chart.js 4 (CDN), d3 + d3-graphviz (CDN), HTML5 Canvas,
Go 1.22+

---

### Task 1: Add velocity fields to BinTension (backend)

**Files:**
- Modify: `analysis/results.go`
- Modify: `analysis/runner.go`
- Create: `analysis/runner_test.go`

**Step 1: Write the failing test**

Create `analysis/runner_test.go`:

```go
package analysis_test

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/MatheusGrego/sparc-itt/data"
)

func TestBinTensionVelocityFields(t *testing.T) {
	g := &data.Galaxy{
		Name: "VelTest",
		Bins: []data.RadialBin{
			{Radius: 1.0, Vobs: 80.0, Vgas: 20.0, Vdisk: 60.0, Vbulge: 0.0},
			{Radius: 3.0, Vobs: 120.0, Vgas: 15.0, Vdisk: 40.0, Vbulge: 10.0},
			{Radius: 6.0, Vobs: 130.0, Vgas: 10.0, Vdisk: 30.0, Vbulge: 5.0},
		},
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	gr, err := AnalyzeGalaxy(context.Background(), g, logger)
	if err != nil {
		t.Fatalf("AnalyzeGalaxy: %v", err)
	}
	if len(gr.Bins) == 0 {
		t.Fatal("expected bins in result")
	}
	for i, bt := range gr.Bins {
		if bt.VObs <= 0 {
			t.Errorf("bin %d: VObs=%f, want >0", i, bt.VObs)
		}
		if bt.VBar <= 0 {
			t.Errorf("bin %d: VBar=%f, want >0", i, bt.VBar)
		}
	}
	// First bin: Vobs=80, so VObs should be 80
	if gr.Bins[0].VObs != 80.0 {
		t.Errorf("bin 0: VObs=%f, want 80.0", gr.Bins[0].VObs)
	}
}
```

Note: the test imports `analysis` package, so use `analysis.AnalyzeGalaxy` if needed
— but since the file is in `package analysis_test`, use the full package path.
Actually write it as `package analysis_test` and import:
```go
import "github.com/MatheusGrego/sparc-itt/analysis"
```
Then call `analysis.AnalyzeGalaxy(...)`.

**Step 2: Run test to verify it fails**

Run: `go test ./analysis/ -run TestBinTensionVelocityFields -v`
Expected: FAIL — `analysis.BinTension` has no field `VObs`

**Step 3: Add fields to BinTension in `analysis/results.go`**

After the existing `GBarA0` field, add:

```go
VObs float64 `json:"vobs_kms"` // observed rotation velocity (km/s)
VBar float64 `json:"vbar_kms"` // baryonic rotation velocity = sqrt(Vgas²+Vdisk²+Vbulge²) km/s
```

The full struct after edit:
```go
type BinTension struct {
	Radius      float64 `json:"radius"`
	Tension     float64 `json:"tension"`
	Concealment float64 `json:"concealment"`
	WObs        float64 `json:"w_obs"`
	WBar        float64 `json:"w_bar"`
	Deficit     float64 `json:"deficit"`
	GBarA0      float64 `json:"g_bar_a0"`
	VObs        float64 `json:"vobs_kms"`
	VBar        float64 `json:"vbar_kms"`
}
```

**Step 4: Populate fields in `analysis/runner.go`**

In the `bt := BinTension{...}` literal (around line 163), add two fields:

```go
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
```

`vBar2` is already computed on line 150 as `bin.Vgas*bin.Vgas + bin.Vdisk*bin.Vdisk + bin.Vbulge*bin.Vbulge`.

**Step 5: Run test to verify it passes**

Run: `go test ./analysis/ -run TestBinTensionVelocityFields -v`
Expected: PASS

**Step 6: Run all tests**

Run: `go test ./...`
Expected: all PASS

**Step 7: Regenerate results.json**

Run: `go run . analyze`
Expected: 175 galaxies analyzed, `.sparc-data/results.json` updated

**Step 8: Verify the new fields appear**

Run:
```bash
python3 -c "
import json
with open('.sparc-data/results.json') as f: r=json.load(f)
g=r['galaxies'][0]
print(list(g['bins'][0].keys()))
print('vobs:', g['bins'][0]['vobs_kms'], 'vbar:', g['bins'][0]['vbar_kms'])
"
```
Expected: both `vobs_kms` and `vbar_kms` in keys, with non-zero values.

**Step 9: Commit**

```bash
git add analysis/results.go analysis/runner.go analysis/runner_test.go
git commit -m "feat: add vobs_kms and vbar_kms to BinTension"
```

---

### Task 2: HTML structure + CSS theme

**Files:**
- Create: `web/index.html`
- Create: `web/style.css`

No JavaScript yet. Just the skeleton that proves the layout works.

**Step 1: Create `web/style.css`**

```css
*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

:root {
  --bg:      #0a0a14;
  --surface: #111124;
  --border:  #1f1f3a;
  --text:    #c8d0e0;
  --dim:     #5a6070;
  --cyan:    #00e5ff;
  --gold:    #ffd700;
  --orange:  #ff7043;
  --amber:   #ffb300;
  --blue:    #4fc3f7;
  --font:    'JetBrains Mono', 'Fira Mono', monospace;
}

html, body { height: 100%; background: var(--bg); color: var(--text); font-family: var(--font); font-size: 13px; }

/* ── Header ── */
#header {
  display: flex; align-items: center; gap: 16px; padding: 10px 20px;
  background: var(--surface); border-bottom: 1px solid var(--border);
}
#header h1 { font-size: 15px; color: var(--cyan); letter-spacing: 0.1em; }
#galaxy-select {
  background: var(--bg); color: var(--text); border: 1px solid var(--border);
  padding: 4px 8px; font-family: var(--font); font-size: 12px;
}
.chip { color: var(--dim); font-size: 11px; }
.chip span { color: var(--text); margin-left: 4px; }

/* ── Main grid ── */
#main {
  display: grid;
  grid-template-columns: 420px 1fr;
  gap: 1px;
  background: var(--border);
  height: calc(100vh - 44px - 1px);
  overflow: hidden;
}

/* ── Left panel: galaxy map ── */
#left-panel {
  background: var(--bg); padding: 16px;
  display: flex; flex-direction: column; gap: 12px;
  overflow-y: auto;
}
#galaxy-canvas { display: block; border: 1px solid var(--border); }
#map-legend { font-size: 10px; color: var(--dim); line-height: 1.6; }
#map-legend .mond  { color: var(--cyan); }
#map-legend .peak  { color: var(--gold); }

/* ── Right panel: charts ── */
#right-panel {
  background: var(--bg); padding: 16px;
  display: flex; flex-direction: column; gap: 12px;
  overflow-y: auto;
}
.chart-wrap { position: relative; height: 160px; }
.chart-label { font-size: 10px; color: var(--dim); margin-bottom: 4px; }

/* ── Bottom: ITT graph ── */
#bottom-panel {
  grid-column: 1 / -1;
  background: var(--surface); border-top: 1px solid var(--border);
  padding: 12px 20px;
}
#graph-container { width: 100%; min-height: 280px; }
#graph-note { color: var(--dim); font-size: 11px; padding: 8px 0; }
```

**Step 2: Create `web/index.html`**

```html
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>sparc-itt</title>
  <link rel="stylesheet" href="style.css">
</head>
<body>

<div id="header">
  <h1>sparc-itt</h1>
  <select id="galaxy-select"><option>loading…</option></select>
  <span class="chip">τ̄ <span id="chip-tau">—</span></span>
  <span class="chip">JSD <span id="chip-jsd">—</span></span>
  <span class="chip">r_MOND <span id="chip-mond">—</span></span>
  <span class="chip">bins <span id="chip-bins">—</span></span>
  <span class="chip">phase <span id="chip-phase">—</span></span>
</div>

<div id="main">
  <!-- Left: galaxy map -->
  <div id="left-panel">
    <canvas id="galaxy-canvas" width="400" height="400"></canvas>
    <div id="map-legend">
      <span class="mond">── MOND crossing radius</span> &nbsp;
      <span class="peak">── peak tension radius</span><br>
      color intensity = informational tension τ
    </div>
  </div>

  <!-- Right: charts -->
  <div id="right-panel">
    <div>
      <div class="chart-label">rotation curve — Vobs vs Vbar (km/s)</div>
      <div class="chart-wrap"><canvas id="chart-rotation"></canvas></div>
    </div>
    <div>
      <div class="chart-label">tension τ(r)</div>
      <div class="chart-wrap"><canvas id="chart-tension"></canvas></div>
    </div>
    <div>
      <div class="chart-label">baryonic acceleration g_bar / a₀</div>
      <div class="chart-wrap"><canvas id="chart-gbar"></canvas></div>
    </div>
    <div>
      <div class="chart-label">ITT weights — wObs vs wBar (normalised)</div>
      <div class="chart-wrap"><canvas id="chart-weights"></canvas></div>
    </div>
  </div>
</div>

<!-- Bottom: ITT graph -->
<div id="bottom-panel">
  <div id="graph-note">select a galaxy to load the ITT graph</div>
  <div id="graph-container"></div>
</div>

<script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.0/dist/chart.umd.min.js"></script>
<script src="https://d3js.org/d3.v7.min.js"></script>
<script src="https://unpkg.com/@hpcc-js/wasm@2.13.0/dist/graphviz.umd.js" type="javascript/worker"></script>
<script src="https://cdn.jsdelivr.net/npm/d3-graphviz@5.1.0/build/d3-graphviz.min.js"></script>
<script src="app.js"></script>

</body>
</html>
```

**Step 3: Visual check — static layout**

Run: `go run . serve`
Open: `http://localhost:9090`

Expected: dark page with header, empty canvas box on the left, empty chart areas
on the right, no JS errors in browser console (CDN scripts load successfully).

**Step 4: Commit**

```bash
git add web/index.html web/style.css
git commit -m "feat: dashboard HTML structure and dark CSS theme"
```

---

### Task 3: Galaxy selector (app.js core + chips)

**Files:**
- Create: `web/app.js`

**Step 1: Create `web/app.js` with fetch + select population**

```js
/* ── State ── */
let charts = {};
let currentGalaxy = null;

/* ── Boot ── */
document.addEventListener('DOMContentLoaded', async () => {
  const sel = document.getElementById('galaxy-select');
  const resp = await fetch('/api/galaxies');
  const galaxies = await resp.json();

  // Sort alphabetically
  galaxies.sort((a, b) => a.name.localeCompare(b.name));

  sel.innerHTML = galaxies
    .map(g => `<option value="${g.name}">${g.name}</option>`)
    .join('');

  sel.addEventListener('change', () => loadGalaxy(sel.value));

  // Load first galaxy immediately
  if (galaxies.length > 0) loadGalaxy(galaxies[0].name);
});

/* ── Load galaxy ── */
async function loadGalaxy(name) {
  const resp = await fetch(`/api/galaxy/${name}`);
  const g = await resp.json();
  currentGalaxy = g;

  updateChips(g);
  drawGalaxyMap(g);
  renderCharts(g);
  renderGraph(g);
}

/* ── Header chips ── */
function updateChips(g) {
  document.getElementById('chip-tau').textContent  = g.mean_tension.toFixed(4);
  document.getElementById('chip-jsd').textContent  = g.global_jsd.toFixed(4);
  document.getElementById('chip-mond').textContent =
    g.mond_radius > 0 ? g.mond_radius.toFixed(1) + ' kpc' : '—';
  document.getElementById('chip-bins').textContent = g.bin_count;
  document.getElementById('chip-phase').textContent = g.phase_name;
}

/* ── Stubs (filled in later tasks) ── */
function drawGalaxyMap(g)  { /* Task 4 */ }
function renderCharts(g)   { /* Task 5 */ }
function renderGraph(g)    { /* Task 6 */ }
```

**Step 2: Visual check**

Run: `go run . serve`
Open: `http://localhost:9090`

Expected:
- Dropdown populated with 175 galaxy names
- Header chips update when a galaxy is selected
- No JS errors in console

**Step 3: Commit**

```bash
git add web/app.js
git commit -m "feat: galaxy selector and header chips"
```

---

### Task 4: Galaxy Polar Map (Canvas)

**Files:**
- Modify: `web/app.js`

Replace the `drawGalaxyMap` stub with the full implementation.

**Step 1: Add colormap helper + drawGalaxyMap**

Append to `web/app.js` (replace the stub):

```js
/* ── Plasma colormap ── */
// Maps t in [0,1] to RGB string. 3-stop: black → purple → orange-red
function plasmaColor(t) {
  // Stop 0: t=0   → [13, 27, 42]   (#0d1b2a)
  // Stop 1: t=0.5 → [123, 45, 139] (#7b2d8b)
  // Stop 2: t=1   → [255, 69, 0]   (#ff4500)
  let r, g, b;
  if (t <= 0.5) {
    const s = t * 2;
    r = Math.round(13  + s * (123 - 13));
    g = Math.round(27  + s * (45  - 27));
    b = Math.round(42  + s * (139 - 42));
  } else {
    const s = (t - 0.5) * 2;
    r = Math.round(123 + s * (255 - 123));
    g = Math.round(45  + s * (69  - 45));
    b = Math.round(139 + s * (0   - 139));
  }
  return `rgb(${r},${g},${b})`;
}

/* ── Galaxy map ── */
function drawGalaxyMap(g) {
  const canvas = document.getElementById('galaxy-canvas');
  const ctx    = canvas.getContext('2d');
  const W = canvas.width, H = canvas.height;
  const cx = W / 2, cy = H / 2;
  const maxR = 185; // max canvas radius (px)

  ctx.clearRect(0, 0, W, H);
  ctx.fillStyle = '#0a0a14';
  ctx.fillRect(0, 0, W, H);

  if (!g.bins || g.bins.length === 0) return;

  const bins = g.bins;
  const rMax = bins[bins.length - 1].radius;
  const tMax = Math.max(...bins.map(b => b.tension));
  const tMin = Math.min(...bins.map(b => b.tension));
  const tRange = tMax - tMin || 1;

  // log-scale mapping: canvas px from galaxy kpc
  function logPx(r) {
    if (r <= 0) return 0;
    return Math.log(r + 1) / Math.log(rMax + 1) * maxR;
  }

  // Draw annuli
  for (let i = 0; i < bins.length; i++) {
    const bin = bins[i];
    const inner = i === 0 ? 0 : logPx(bins[i - 1].radius);
    const outer = logPx(bin.radius);
    if (outer <= inner) continue;

    const t = (bin.tension - tMin) / tRange;
    ctx.beginPath();
    ctx.arc(cx, cy, outer, 0, 2 * Math.PI);
    ctx.arc(cx, cy, inner, 0, 2 * Math.PI, true);
    ctx.fillStyle = plasmaColor(t);
    ctx.fill();
  }

  // MOND radius ring (cyan)
  if (g.mond_radius > 0) {
    const rPx = logPx(g.mond_radius);
    ctx.beginPath();
    ctx.arc(cx, cy, rPx, 0, 2 * Math.PI);
    ctx.strokeStyle = '#00e5ff';
    ctx.lineWidth = 2;
    ctx.stroke();
  }

  // Peak tension ring (gold)
  if (g.peak_tension_radius > 0) {
    const rPx = logPx(g.peak_tension_radius);
    ctx.beginPath();
    ctx.arc(cx, cy, rPx, 0, 2 * Math.PI);
    ctx.strokeStyle = '#ffd700';
    ctx.lineWidth = 2;
    ctx.setLineDash([4, 3]);
    ctx.stroke();
    ctx.setLineDash([]);
  }

  // Store bin data on canvas for hover
  canvas._bins  = bins;
  canvas._rMax  = rMax;
  canvas._maxR  = maxR;
}

/* ── Canvas hover tooltip ── */
(function setupHover() {
  const canvas = document.getElementById('galaxy-canvas');
  const tooltip = document.createElement('div');
  tooltip.style.cssText =
    'position:fixed;background:#111124;border:1px solid #1f1f3a;padding:6px 10px;' +
    'font-size:11px;font-family:monospace;color:#c8d0e0;pointer-events:none;' +
    'display:none;z-index:100;white-space:pre;line-height:1.6';
  document.body.appendChild(tooltip);

  canvas.addEventListener('mousemove', e => {
    if (!canvas._bins) return;
    const rect = canvas.getBoundingClientRect();
    const mx = e.clientX - rect.left - canvas.width / 2;
    const my = e.clientY - rect.top  - canvas.height / 2;
    const dist = Math.sqrt(mx * mx + my * my);
    const rMax = canvas._rMax, maxR = canvas._maxR;

    // Invert log-scale: canvas px → kpc
    const rKpc = Math.exp(dist / maxR * Math.log(rMax + 1)) - 1;

    // Find closest bin
    const bins = canvas._bins;
    let closest = null, minDiff = Infinity;
    for (const b of bins) {
      const d = Math.abs(b.radius - rKpc);
      if (d < minDiff) { minDiff = d; closest = b; }
    }

    if (closest && dist <= maxR) {
      tooltip.style.display = 'block';
      tooltip.style.left = (e.clientX + 14) + 'px';
      tooltip.style.top  = (e.clientY - 10) + 'px';
      tooltip.textContent =
        `r = ${closest.radius.toFixed(2)} kpc\n` +
        `τ = ${closest.tension.toFixed(5)}\n` +
        `g_bar/a₀ = ${closest.g_bar_a0.toFixed(3)}\n` +
        `deficit = ${(closest.deficit * 100).toFixed(1)}%`;
    } else {
      tooltip.style.display = 'none';
    }
  });

  canvas.addEventListener('mouseleave', () => {
    tooltip.style.display = 'none';
  });
})();
```

**Step 2: Visual check**

Run: `go run . serve` → `http://localhost:9090`

Expected:
- Canvas shows concentric rings, dark center, brighter outer rings
- Cyan ring at MOND radius (if galaxy has one)
- Gold dashed ring at peak tension radius
- Hover tooltip shows bin data

Try NGC2403 (73 bins, MOND radius 2.9 kpc) and CamB (small galaxy, no MOND
crossing). Both should render.

**Step 3: Commit**

```bash
git add web/app.js
git commit -m "feat: galaxy polar map with log-scale rings and hover tooltip"
```

---

### Task 5: Chart.js charts (4 panels)

**Files:**
- Modify: `web/app.js`

Replace the `renderCharts` stub. We need to create charts on first call
and update their data on subsequent calls.

**Step 1: Add chart helper + renderCharts**

Append to `web/app.js` (replace the stub):

```js
/* ── Shared chart defaults ── */
const CHART_DEFAULTS = {
  responsive: true,
  maintainAspectRatio: false,
  animation: { duration: 200 },
  plugins: { legend: { display: false } },
  scales: {
    x: {
      grid: { color: '#1f1f3a' },
      ticks: { color: '#5a6070', font: { family: 'monospace', size: 10 } },
    },
    y: {
      grid: { color: '#1f1f3a' },
      ticks: { color: '#5a6070', font: { family: 'monospace', size: 10 } },
    },
  },
};

function makeChart(id, config) {
  if (charts[id]) charts[id].destroy();
  charts[id] = new Chart(document.getElementById(id), config);
  return charts[id];
}

function renderCharts(g) {
  const bins = g.bins;
  const radii = bins.map(b => b.radius.toFixed(2));

  // ── Chart 1: Rotation curve (km/s) ──
  makeChart('chart-rotation', {
    type: 'line',
    data: {
      labels: radii,
      datasets: [
        {
          label: 'Vobs', data: bins.map(b => b.vobs_kms),
          borderColor: '#4fc3f7', borderWidth: 1.5,
          pointRadius: 0, tension: 0.3, fill: false,
        },
        {
          label: 'Vbar', data: bins.map(b => b.vbar_kms),
          borderColor: '#ffb300', borderWidth: 1.5,
          pointRadius: 0, tension: 0.3, fill: false,
        },
      ],
    },
    options: {
      ...CHART_DEFAULTS,
      plugins: {
        legend: {
          display: true,
          labels: { color: '#5a6070', font: { family: 'monospace', size: 10 }, boxWidth: 12 },
        },
      },
      scales: {
        ...CHART_DEFAULTS.scales,
        x: { ...CHART_DEFAULTS.scales.x, title: { display: true, text: 'r (kpc)', color: '#5a6070' } },
        y: { ...CHART_DEFAULTS.scales.y, title: { display: true, text: 'km/s', color: '#5a6070' } },
      },
    },
  });

  // ── Chart 2: Tension τ(r) ──
  const mondAnnotation = g.mond_radius > 0 ? [{
    type: 'line', scaleID: 'x',
    value: g.mond_radius.toFixed(2),
    borderColor: '#00e5ff', borderWidth: 1.5, borderDash: [4, 3],
    label: { content: 'a₀', display: true, color: '#00e5ff', font: { size: 9 } },
  }] : [];

  makeChart('chart-tension', {
    type: 'line',
    data: {
      labels: radii,
      datasets: [{
        data: bins.map(b => b.tension),
        borderColor: '#ff7043', borderWidth: 1.5,
        pointRadius: bins.map((b, i) =>
          Math.abs(b.radius - g.peak_tension_radius) < 0.01 ? 5 : 0),
        pointBackgroundColor: '#ffd700',
        tension: 0.2, fill: false,
      }],
    },
    options: {
      ...CHART_DEFAULTS,
      scales: {
        ...CHART_DEFAULTS.scales,
        x: { ...CHART_DEFAULTS.scales.x, title: { display: true, text: 'r (kpc)', color: '#5a6070' } },
        y: { ...CHART_DEFAULTS.scales.y, title: { display: true, text: 'τ', color: '#5a6070' } },
      },
    },
  });

  // ── Chart 3: g_bar / a₀ ──
  makeChart('chart-gbar', {
    type: 'line',
    data: {
      labels: radii,
      datasets: [
        {
          data: bins.map(b => b.g_bar_a0),
          borderColor: '#ab47bc', borderWidth: 1.5,
          pointRadius: 0, tension: 0.2, fill: false,
        },
        {
          // Threshold line at y=1
          data: bins.map(() => 1.0),
          borderColor: '#00e5ff', borderWidth: 1, borderDash: [4, 3],
          pointRadius: 0, fill: false,
        },
      ],
    },
    options: {
      ...CHART_DEFAULTS,
      scales: {
        ...CHART_DEFAULTS.scales,
        x: { ...CHART_DEFAULTS.scales.x, title: { display: true, text: 'r (kpc)', color: '#5a6070' } },
        y: { ...CHART_DEFAULTS.scales.y, title: { display: true, text: 'g_bar / a₀', color: '#5a6070' } },
      },
    },
  });

  // ── Chart 4: ITT weights wObs vs wBar ──
  makeChart('chart-weights', {
    type: 'line',
    data: {
      labels: radii,
      datasets: [
        {
          label: 'wObs', data: bins.map(b => b.w_obs),
          borderColor: '#4fc3f7', backgroundColor: 'rgba(79,195,247,0.15)',
          borderWidth: 1.5, pointRadius: 0, tension: 0.2, fill: true,
        },
        {
          label: 'wBar', data: bins.map(b => b.w_bar),
          borderColor: '#ffb300', backgroundColor: 'rgba(255,179,0,0.15)',
          borderWidth: 1.5, pointRadius: 0, tension: 0.2, fill: true,
        },
      ],
    },
    options: {
      ...CHART_DEFAULTS,
      plugins: {
        legend: {
          display: true,
          labels: { color: '#5a6070', font: { family: 'monospace', size: 10 }, boxWidth: 12 },
        },
      },
      scales: {
        ...CHART_DEFAULTS.scales,
        x: { ...CHART_DEFAULTS.scales.x, title: { display: true, text: 'r (kpc)', color: '#5a6070' } },
        y: { ...CHART_DEFAULTS.scales.y, title: { display: true, text: 'weight', color: '#5a6070' } },
      },
    },
  });
}
```

**Step 2: Visual check**

Run: `go run . serve` → `http://localhost:9090`

Expected:
- Four charts render with data
- Chart 1: two lines (Vobs blue, Vbar amber) with velocity in km/s
- Chart 2: tension line, gold dot near peak tension radius
- Chart 3: acceleration curve falling from left to right; cyan dashed threshold at y=1.0
- Chart 4: two shaded areas showing ITT weight distributions

Switch between a few galaxies (try NGC2403, DDO154, F574-2) to verify charts
update without errors.

**Step 3: Commit**

```bash
git add web/app.js
git commit -m "feat: add 4 Chart.js panels (rotation, tension, g_bar/a0, weights)"
```

---

### Task 6: d3-graphviz DOT graph

**Files:**
- Modify: `web/app.js`

Replace the `renderGraph` stub.

**Step 1: Add renderGraph**

Append to `web/app.js` (replace the stub):

```js
/* ── ITT Graph (d3-graphviz) ── */
function renderGraph(g) {
  const note      = document.getElementById('graph-note');
  const container = document.getElementById('graph-container');

  // Clear previous render
  container.innerHTML = '';

  const MAX_BINS = 25;
  if (g.bin_count > MAX_BINS) {
    note.textContent =
      `${g.bin_count} bins — ITT graph too large to render legibly (limit ${MAX_BINS})`;
    note.style.display = 'block';
    return;
  }

  note.style.display = 'none';

  // Inject dark-theme attributes into the DOT source
  const dot = g.graph_dot
    .replace(/^digraph \{/, 'digraph {\n  graph [bgcolor="#0a0a14"];\n  node [style=filled fillcolor="#1a1a2e" fontcolor="#c8d0e0" color="#1f1f3a" fontname="monospace"];\n  edge [color="#4fc3f7" fontcolor="#5a6070" fontname="monospace"];');

  d3.select('#graph-container')
    .graphviz({ useWorker: false })
    .width(container.clientWidth || 800)
    .height(280)
    .fit(true)
    .renderDot(dot);
}
```

**Step 2: Visual check**

Run: `go run . serve` → `http://localhost:9090`

Expected:
- Select a galaxy with ≤25 bins (e.g., CamB with 16 bins, D512-2, D564-8)
- DOT graph renders as a dark-themed directed graph with cyan edges
- Source nodes `observed` and `baryonic` are visible with edges to `rot_r*` nodes
- Select a large galaxy (e.g., NGC2403 with 73 bins)
- "73 bins — ITT graph too large to render legibly" message appears instead

**Step 3: Commit**

```bash
git add web/app.js
git commit -m "feat: d3-graphviz ITT graph with dark theme and bin-count guard"
```

---

### Task 7: Final polish and end-to-end test

**Files:**
- Modify: `web/style.css` (minor fixes if layout needs adjustment)
- Modify: `web/app.js` (error handling)

**Step 1: Add basic error handling in loadGalaxy**

In `app.js`, update `loadGalaxy`:
```js
async function loadGalaxy(name) {
  try {
    const resp = await fetch(`/api/galaxy/${name}`);
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
    const g = await resp.json();
    currentGalaxy = g;
    updateChips(g);
    drawGalaxyMap(g);
    renderCharts(g);
    renderGraph(g);
  } catch (err) {
    console.error('loadGalaxy:', err);
  }
}
```

**Step 2: End-to-end checklist**

Run: `go run . serve`
Open: `http://localhost:9090`

Check each item manually:

- [ ] Page loads, dropdown has 175 entries
- [ ] Selecting NGC2403 (73 bins): polar map renders, 4 charts populate,
      "73 bins" message shows in graph panel
- [ ] Selecting CamB (16 bins, no MOND crossing): polar map shows no cyan ring
      (mond_radius = -1), DOT graph renders
- [ ] Selecting D631-7 (MOND crossing exists): cyan ring visible on map,
      vertical dashed line on tension chart
- [ ] Selecting F574-2 (0 deficit): Vobs ≈ Vbar on rotation curve, tension still non-zero
- [ ] Hover on galaxy map shows correct tooltip values
- [ ] Switching galaxies multiple times doesn't crash or leak memory
- [ ] Browser console has no unhandled errors

**Step 3: Commit**

```bash
git add web/app.js web/style.css
git commit -m "feat: dashboard complete — polar map, 4 charts, ITT graph, error handling"
```

---

## Summary of all commits

1. `feat: add vobs_kms and vbar_kms to BinTension`
2. `feat: dashboard HTML structure and dark CSS theme`
3. `feat: galaxy selector and header chips`
4. `feat: galaxy polar map with log-scale rings and hover tooltip`
5. `feat: add 4 Chart.js panels (rotation, tension, g_bar/a0, weights)`
6. `feat: d3-graphviz ITT graph with dark theme and bin-count guard`
7. `feat: dashboard complete — polar map, 4 charts, ITT graph, error handling`
