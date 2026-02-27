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

/* ── Header chips ── */
function updateChips(g) {
  document.getElementById('chip-tau').textContent  = g.mean_tension.toFixed(4);
  document.getElementById('chip-jsd').textContent  = g.global_jsd.toFixed(4);
  document.getElementById('chip-mond').textContent =
    g.mond_radius > 0 ? g.mond_radius.toFixed(1) + ' kpc' : '—';
  document.getElementById('chip-bins').textContent = g.bin_count;
  document.getElementById('chip-phase').textContent = g.phase_name;
  const profileEl = document.getElementById('chip-profile');
  profileEl.textContent = g.profile_class || '—';
  profileEl.className = 'profile-badge profile-' + (g.profile_class || 'flat');
}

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
  const bins  = g.bins;
  const radii = bins.map(b => b.radius.toFixed(2));

  // ── Chart 1: Rotation curve (km/s) ──
  makeChart('chart-rotation', {
    type: 'line',
    data: {
      labels: radii,
      datasets: [
        {
          label: 'Vobs',
          data: bins.map(b => b.vobs_kms),
          borderColor: '#4fc3f7', borderWidth: 1.5,
          pointRadius: 0, tension: 0.3, fill: false,
        },
        {
          label: 'Vbar',
          data: bins.map(b => b.vbar_kms),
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
  makeChart('chart-tension', {
    type: 'line',
    data: {
      labels: radii,
      datasets: [{
        data: bins.map(b => b.tension),
        borderColor: '#ff7043', borderWidth: 1.5,
        pointRadius: bins.map(b =>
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
          label: 'wObs',
          data: bins.map(b => b.w_obs),
          borderColor: '#4fc3f7', backgroundColor: 'rgba(79,195,247,0.15)',
          borderWidth: 1.5, pointRadius: 0, tension: 0.2, fill: true,
        },
        {
          label: 'wBar',
          data: bins.map(b => b.w_bar),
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

/* ── ITT Graph (d3-graphviz) ── */
function renderGraph(g) {
  const note      = document.getElementById('graph-note');
  const container = document.getElementById('graph-container');

  container.innerHTML = '';

  const MAX_BINS = 25;
  if (g.bin_count > MAX_BINS) {
    note.textContent =
      `${g.bin_count} bins — ITT graph too large to render legibly (limit ${MAX_BINS})`;
    note.style.display = 'block';
    return;
  }

  note.style.display = 'none';

  const dot = g.graph_dot
    .replace(
      /^digraph \{/,
      'digraph {\n  graph [bgcolor="#0a0a14"];\n  node [style=filled fillcolor="#1a1a2e" fontcolor="#c8d0e0" color="#1f1f3a" fontname="monospace"];\n  edge [color="#4fc3f7" fontcolor="#5a6070" fontname="monospace"];'
    );

  d3.select('#graph-container')
    .graphviz({ useWorker: false })
    .width(container.clientWidth || 800)
    .height(280)
    .fit(true)
    .renderDot(dot);
}

/* ── Plasma colormap ── */
// Maps t in [0,1] to RGB string. 3-stop: black → purple → orange-red
function plasmaColor(t) {
  t = Math.max(0, Math.min(1, t));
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

/* ── Galaxy polar map ── */
function drawGalaxyMap(g) {
  const canvas = document.getElementById('galaxy-canvas');
  const ctx    = canvas.getContext('2d');
  const W = canvas.width, H = canvas.height;
  const cx = W / 2, cy = H / 2;
  const maxR = 185;

  ctx.clearRect(0, 0, W, H);
  ctx.fillStyle = '#0a0a14';
  ctx.fillRect(0, 0, W, H);

  if (!g.bins || g.bins.length === 0) return;

  const bins = g.bins;
  const rMax = bins[bins.length - 1].radius;
  const tMax = Math.max(...bins.map(b => b.tension));
  const tMin = Math.min(...bins.map(b => b.tension));
  const tRange = tMax - tMin || 1;

  function logPx(r) {
    if (r <= 0) return 0;
    return Math.log(r + 1) / Math.log(rMax + 1) * maxR;
  }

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
    ctx.setLineDash([]);
    ctx.stroke();
  }

  // Peak tension ring (gold dashed)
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

  canvas._bins = bins;
  canvas._rMax = rMax;
  canvas._maxR = maxR;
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
    const rKpc = Math.exp(dist / maxR * Math.log(rMax + 1)) - 1;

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
