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
}

/* ── Stubs (filled in later tasks) ── */
function drawGalaxyMap(g)  { /* Task 4 */ }
function renderCharts(g)   { /* Task 5 */ }
function renderGraph(g)    { /* Task 6 */ }
