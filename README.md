# sparc-itt

Applies the [ITT Engine](https://github.com/MatheusGrego/itt-engine) to the
[SPARC database](http://astroweb.cwru.edu/SPARC/) of 175 disk galaxies.

**What it measures:** The radial structural heterogeneity of gravitational
components across each galaxy's rotation curve — where and how sharply the
balance between gas, stellar disk, bulge, and unexplained mass shifts with
radius. This is distinct from, but correlated with, the raw baryonic mass
discrepancy.

---

## Quick start

```bash
git clone https://github.com/MatheusGrego/sparc-itt
cd sparc-itt
go run . download          # ~110 KB zip from astroweb.cwru.edu
go run . analyze           # 175 galaxies, ~18s, writes .sparc-data/results.json
go run . serve             # http://localhost:9090
```

Flags: `--data-dir` (default `.sparc-data`), `--port` (default `9090`).

---

## What the ITT Engine does here

At each radial bin *r_i*, the observed rotation velocity *V_obs* sets the
gravitational budget. Each visible component — gas, stellar disk, bulge — claims
a fraction of it (V²/V_obs²). The remainder is allocated to an `unknown`
phantom node.

These four fractions become weighted edges in a directed graph:

```
gas    ──w_gas──▶ rot_r0
disk   ──w_disk─▶ rot_r0
bulge  ──w_bulge▶ rot_r0
unknown─w_unk──▶ rot_r0
```

The ITT Engine computes **informational tension** τ(r_i) for each radial node:
how much would removing that node perturb each source's distribution across all
other radii? High tension means that bin is a structural outlier in the
rotation curve — the component balance there is unlike anywhere else in the
galaxy.

The engine uses Jensen-Shannon Divergence (symmetric, bounded in [0, 1]) and
normalises distributions internally before any computation.

---

## Findings across 175 galaxies

| Metric | Value |
|--------|-------|
| Galaxies analysed | 175 |
| Total radial bins | 3 391 |
| Bins where baryons explain ≥ 100% (*) | 1 053 (31%) |
| Pearson r (f_unknown, bin tension) | **0.095** |
| Highest mean tension | UGC07232 (τ̄ = 0.071) |
| Lowest mean tension | UGC02953 (τ̄ = 0.004) |

(*) "Maximum disk" bins where the stellar model over-predicts V_obs. The phantom
node is clamped at zero; tension in these bins reflects the disk's radial
gradient, not a dark-matter deficit. 31% of bins fall in this category across
the dataset.

**Key result:** The near-zero correlation between `f_unknown` and per-bin
tension (r = 0.095 across 3 391 bins) confirms that ITT tension is *not* a
restatement of the mass-discrepancy ratio. What drives tension is the
*shape* of each component's radial distribution — how concentrated it is, and
how abruptly it changes.

Two contrasting cases:

- **NGC3109** — 80% of gravity unexplained by baryons, yet τ̄ = 0.017. The
  dark-matter fraction is essentially flat across 25 radial bins. A uniform
  deficit creates no structural tension.

- **CamB** — "maximum disk" galaxy. The inner bins show V_disk up to 3.5× V_obs
  (strong disk concentration), falling to 0.55× at the outer edge. τ peaks at
  the inner bins because the disk's radial gradient is steep. This is a real
  structural signal — just not a dark-matter one.

---

## Architecture

```
sparc-itt/
├── data/           parse + download SPARC .dat files
│   ├── download.go  HTTPS fetch + zip extraction
│   ├── parser.go    7-column rotmod format → Galaxy structs
│   └── types.go
├── model/
│   └── graph.go     Galaxy → []itt.Event (fractional allocation)
├── analysis/
│   ├── runner.go    AnalyzeGalaxy / AnalyzeAll → GalaxyResult
│   └── results.go   JSON-serialisable result types
├── server/
│   └── api.go       REST: /api/galaxies  /api/galaxy/:name  /api/phases
├── web/             static dashboard (Chart.js + d3-graphviz)
└── main.go          cobra CLI: download | analyze | serve
```

---

## API

```
GET /api/galaxies          list of all 175 with summary stats
GET /api/galaxy/:name      full result including per-bin tension and DOT graph
GET /api/phases            name + phase classification for each galaxy
```

---

## Known limitations

1. **All phases = FullRecovery.** The ITT temporal classifier requires genuine
   time-series dynamics. Encoding radial position as pseudo-time (1 h/bin) does
   not produce the temporal variation needed to push galaxies into phases 1–3.
   Phase classification is not a useful discriminator for static rotation-curve
   data.

2. **Maximum-disk bins.** 31% of bins have baryonic sums > 1, meaning the SPARC
   mass model over-predicts at those radii. The phantom node is clamped at zero
   and tension in those bins reflects the baryonic gradient rather than a mass
   deficit.

3. **Per-engine-per-galaxy design.** One ITT Engine is instantiated per galaxy.
   GPU acceleration is not used (graph size ~10–50 nodes is below the threshold
   where GPU wins).

---

## Dependencies

- [itt-engine](https://github.com/MatheusGrego/itt-engine) — informational tension graphs
- [cobra](https://github.com/spf13/cobra) — CLI
- [Chart.js](https://www.chartjs.org/) (CDN) — tension + component charts
- [d3-graphviz](https://github.com/magjac/d3-graphviz) (CDN) — DOT graph rendering
