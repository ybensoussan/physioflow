// PhysioFlow – Home page logic

let allExercises   = [];
let allPathologies = [];
let activePathology = null;
let showFavsOnly    = false;

// ── Toast ─────────────────────────────────────────────────────────────────────
function toast(msg, type = '') {
  const el = document.createElement('div');
  el.className = 'toast' + (type ? ' ' + type : '');
  el.textContent = msg;
  document.getElementById('toast-container').appendChild(el);
  setTimeout(() => el.remove(), 3000);
}

function escHtml(str) {
  return String(str ?? '').replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
}
function capitalize(s) { return s ? s.charAt(0).toUpperCase() + s.slice(1) : ''; }
function tPhase(p) { return t('phase.' + p) || capitalize(p); }
function tDiff(d)  { return t('diff.'  + d) || capitalize(d); }
function formatDuration(sec) {
  if (sec < 60) return `${sec}s`;
  return `${Math.round(sec / 60)}m`;
}

// ── Pathology filter pills ────────────────────────────────────────────────────
function renderPathologyFilters() {
  const container = document.getElementById('pathology-filters');
  const all = [{ name: 'All', value: '' }, ...allPathologies.map(p => ({ name: p.name, value: p.name }))];

  container.innerHTML = all.map(f => `
    <button class="tag-filter-btn ${(activePathology ?? '') === f.value ? 'active' : ''}"
            data-value="${escHtml(f.value)}">${escHtml(f.name)}</button>`).join('');

  container.querySelectorAll('.tag-filter-btn').forEach(btn => {
    btn.addEventListener('click', () => {
      activePathology = btn.dataset.value || null;
      renderPathologyFilters();
      renderExercises();
    });
  });
}

// ── Exercise grid ─────────────────────────────────────────────────────────────
function renderExercises() {
  const q          = document.getElementById('search-input').value.toLowerCase();
  const phase      = document.getElementById('phase-filter').value;
  const difficulty = document.getElementById('difficulty-filter').value;

  let filtered = allExercises;

  if (activePathology) {
    filtered = filtered.filter(e => e.pathologies && e.pathologies.includes(activePathology));
  }
  if (phase) {
    filtered = filtered.filter(e => e.phase === phase);
  }
  if (difficulty) {
    filtered = filtered.filter(e => e.difficulty === difficulty);
  }
  if (q) {
    filtered = filtered.filter(e =>
      e.title.toLowerCase().includes(q) || e.description.toLowerCase().includes(q));
  }
  if (showFavsOnly) {
    filtered = filtered.filter(e => e.favorited);
  }

  const countWord = filtered.length === 1 ? t('index.countSingle') : t('index.countPlural');
  document.getElementById('exercise-count').textContent = `${filtered.length} ${countWord}`;

  const grid = document.getElementById('exercise-grid');
  if (filtered.length === 0) {
    grid.innerHTML = `
      <div class="empty-state" style="grid-column:1/-1">
        <h2>${t('index.noResults')}</h2>
        <p>${t('index.noResultsSub')} <a href="/add.html" style="color:var(--brand)">${t('index.addNew')}</a>.</p>
      </div>`;
    return;
  }

  grid.innerHTML = filtered.map(e => exerciseCardHTML(e)).join('');

  grid.querySelectorAll('.exercise-card').forEach(card => {
    card.addEventListener('click', e => {
      if (e.target.closest('.card-fav-btn')) return;
      window.location.href = `/exercise.html?id=${card.dataset.id}`;
    });
  });

  grid.querySelectorAll('.card-fav-btn').forEach(btn => {
    btn.addEventListener('click', async e => {
      e.stopPropagation();
      const id = parseInt(btn.dataset.id);
      const ex = allExercises.find(x => x.id === id);
      if (!ex) return;
      const newVal = !ex.favorited;
      try {
        await api.setFavorited(id, newVal);
        ex.favorited = newVal;
        btn.classList.toggle('active', newVal);
        btn.innerHTML = heartIcon(newVal);
      } catch (err) {
        toast(err.message, 'error');
      }
    });
  });
}

function exerciseCardHTML(e) {
  const lang = getLang();
  const title = (lang === 'nl' && e.title_nl) ? e.title_nl : e.title;
  const desc  = (lang === 'nl' && e.description_nl) ? e.description_nl : e.description;

  const imgHTML = e.image_url
    ? `<img src="${escHtml(e.image_url)}" alt="${escHtml(title)}" loading="lazy">`
    : `<span class="exercise-card-image-placeholder">🏃</span>`;

  const setsReps = e.duration_sec > 0
    ? `${e.sets}×${formatDuration(e.duration_sec)}`
    : `${e.sets}×${e.reps} reps`;

  const tags  = (e.pathologies || []).slice(0, 2);
  const extra = (e.pathologies || []).length - 2;

  return `
    <div class="exercise-card" data-id="${e.id}">
      <div class="exercise-card-image">
        ${imgHTML}
        <button class="card-fav-btn ${e.favorited ? 'active' : ''}" data-id="${e.id}" title="Favorite">
          ${heartIcon(e.favorited)}
        </button>
      </div>
      <div class="exercise-card-body">
        <div class="card-tags">
          ${tags.map(t => `<span class="card-tag">${escHtml(t)}</span>`).join('')}
          ${extra > 0 ? `<span class="card-tag card-tag-more">+${extra}</span>` : ''}
        </div>
        <div class="exercise-card-title">${escHtml(title)}</div>
        <div class="exercise-card-desc">${escHtml(desc)}</div>
        <div class="exercise-card-meta">
          <span class="badge badge-${e.phase}">${tPhase(e.phase)}</span>
          <span class="badge badge-${e.difficulty}">${tDiff(e.difficulty)}</span>
          <span class="exercise-card-meta-item" style="margin-left:auto">
            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
            ${setsReps}
          </span>
        </div>
      </div>
    </div>`;
}

function heartIcon(active) {
  return `<svg width="14" height="14" viewBox="0 0 24 24" fill="${active ? 'currentColor' : 'none'}" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/></svg>`;
}

// ── Filter listeners ──────────────────────────────────────────────────────────
document.getElementById('search-input').addEventListener('input', renderExercises);
document.getElementById('phase-filter').addEventListener('change', renderExercises);
document.getElementById('difficulty-filter').addEventListener('change', renderExercises);
document.getElementById('fav-filter-btn').addEventListener('click', () => {
  showFavsOnly = !showFavsOnly;
  document.getElementById('fav-filter-btn').classList.toggle('active', showFavsOnly);
  renderExercises();
});

// ── Init ──────────────────────────────────────────────────────────────────────
(async () => {
  try {
    [allExercises, allPathologies] = await Promise.all([
      api.listExercises(),
      api.listPathologies(),
    ]);
  } catch (e) {
    toast(e.message, 'error');
  }

  // Pre-select pathology from URL ?pathology=ACL+Reconstruction
  const params = new URLSearchParams(window.location.search);
  if (params.get('pathology')) {
    activePathology = params.get('pathology');
  }

  renderPathologyFilters();
  renderExercises();
})();
