// PhysioFlow – Exercise detail page

const params = new URLSearchParams(window.location.search);
const exerciseId = parseInt(params.get('id'));
let exercise = null;
let allPathologies = [];

if (!exerciseId) {
  window.location.href = '/';
}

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
  if (!sec) return '—';
  if (sec < 60) return `${sec}s`;
  return `${Math.round(sec/60)}m`;
}

// ── Load ──────────────────────────────────────────────────────────────────────
async function load() {
  try {
    [exercise, allPathologies] = await Promise.all([
      api.getExercise(exerciseId),
      api.listPathologies(),
    ]);
    document.title = `${exercise.title} – PhysioFlow`;
    render();
  } catch (e) {
    document.getElementById('exercise-content').innerHTML =
      `<div class="empty-state"><h2>${t('ex.notFound')}</h2><p>${escHtml(e.message)}</p></div>`;
  }
}

// ── Render ────────────────────────────────────────────────────────────────────
function render() {
  const e = exercise;
  const setsReps = e.duration_sec > 0
    ? { value: formatDuration(e.duration_sec), label: t('ex.duration') }
    : { value: `${e.reps}`, label: t('ex.reps') };

  const lang = typeof getLang === 'function' ? getLang() : 'en';
  const displayTitle = (lang === 'nl' && e.title_nl) ? e.title_nl : e.title;
  const displayDesc  = (lang === 'nl' && e.description_nl) ? e.description_nl : e.description;
  const displayNotes = (lang === 'nl' && e.notes_nl) ? e.notes_nl : e.notes;

  const instructionsHTML = (e.instructions || []).length > 0
    ? `<ol class="instruction-list">
        ${e.instructions.map((inst, i) => {
          const dispText = (lang === 'nl' && inst.text_nl) ? inst.text_nl : inst.text;
          return `<li class="instruction-item">
            <span class="instruction-number">${i + 1}</span>
            <span class="instruction-text" data-iid="${inst.id}" contenteditable="false">${escHtml(dispText)}</span>
            <button class="btn btn-ghost btn-sm btn-icon edit-controls instruction-delete-btn" data-iid="${inst.id}"
              style="color:var(--muted);flex-shrink:0">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/><path d="M10 11v6M14 11v6"/><path d="M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2"/></svg>
            </button>
          </li>`;
        }).join('')}
      </ol>
      <button id="add-instruction-btn" class="btn btn-secondary btn-sm edit-mode-only" style="margin-top:.75rem">
        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
        ${t('ex.addStep')}
      </button>`
    : `<p style="color:var(--muted);font-size:.9rem;margin-bottom:.75rem">${t('ex.noInstructions')}</p>
       <button id="add-instruction-btn" class="btn btn-secondary btn-sm edit-mode-only">
         <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
         ${t('ex.addStep')}
       </button>`;

  const pathologyChipsHTML = (e.pathologies || []).map(name => `
    <span class="pathology-chip removable" data-name="${escHtml(name)}" title="Remove">${escHtml(name)}</span>`).join('');

  const imageHTML = e.image_url
    ? `<img src="${escHtml(e.image_url)}" alt="${escHtml(e.title)}">`
    : `<span class="exercise-image-placeholder">🏃</span>`;

  document.getElementById('exercise-content').innerHTML = `
    <div style="display:flex; align-items:flex-start; justify-content:space-between; gap:1rem; margin-bottom:1.5rem; flex-wrap:wrap;">
      <div style="display:flex;gap:.75rem;flex-wrap:wrap;align-items:center;">
        <span class="badge badge-${e.phase}">${tPhase(e.phase)}</span>
        <span class="badge badge-${e.difficulty}">${tDiff(e.difficulty)}</span>
      </div>
      <div style="display:flex;gap:.5rem;">
        <button id="fav-btn" class="btn btn-ghost btn-icon ${e.favorited ? 'active' : ''}" title="Favorite">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="${e.favorited ? 'currentColor' : 'none'}" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/></svg>
        </button>
        <button id="translate-btn" class="btn btn-secondary btn-sm">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 8l6 6"/><path d="M4 14l6-6 2-3"/><path d="M2 5h12"/><path d="M7 2h1"/><path d="m22 22-5-10-5 10"/><path d="M14 18h6"/></svg>
          ${t('translate.btn')}
        </button>
        <button id="edit-btn" class="btn btn-secondary btn-sm">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
          ${t('ex.edit')}
        </button>
        <button id="delete-btn" class="btn btn-danger btn-sm edit-controls">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/></svg>
          ${t('ex.delete')}
        </button>
      </div>
    </div>

    <div class="exercise-layout">
      <!-- Main content -->
      <div>
        <h1 style="font-size:1.75rem;font-weight:700;letter-spacing:-.02em;margin-bottom:.5rem"
            id="ex-title" contenteditable="false">${escHtml(displayTitle)}</h1>
        <p style="color:var(--muted);margin-bottom:1.5rem;line-height:1.6"
           id="ex-desc" contenteditable="false">${escHtml(displayDesc)}</p>

        <h2 style="font-size:1rem;font-weight:600;margin-bottom:1rem">${t('ex.instructions')}</h2>
        <div id="instructions-container">
          ${instructionsHTML}
        </div>

        ${displayNotes ? `
        <div style="margin-top:1.5rem;">
          <h2 style="font-size:1rem;font-weight:600;margin-bottom:.5rem">${t('ex.clinicalNotes')}</h2>
          <p id="ex-notes" contenteditable="false"
             style="font-size:.9rem;color:var(--muted);line-height:1.6;background:var(--hover-bg);padding:.875rem 1rem;border-radius:var(--radius);border:1px solid var(--border)">${escHtml(displayNotes)}</p>
        </div>` : ''}
      </div>

      <!-- Sidebar -->
      <div class="exercise-sidebar">
        <div class="exercise-image-wrap">
          ${imageHTML}
          <div class="exercise-image-upload" style="flex-direction:column;gap:.6rem;">
            <label for="image-file-input" style="cursor:pointer;display:flex;align-items:center;gap:.4rem;color:#fff;font-size:.8rem;font-weight:600;">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" x2="12" y1="3" y2="15"/></svg>
              ${t('ex.changePhoto')}
            </label>
            <button id="img-search-open-btn" type="button" style="display:flex;align-items:center;gap:.4rem;background:none;border:none;cursor:pointer;color:#fff;font-size:.8rem;font-weight:600;">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
              ${t('ex.searchPhoto')}
            </button>
          </div>
        </div>

        <div class="stats-grid">
          <div class="stat-card">
            <div class="stat-value">${e.sets}</div>
            <div class="stat-label">${t('ex.sets')}</div>
          </div>
          <div class="stat-card">
            <div class="stat-value">${setsReps.value}</div>
            <div class="stat-label">${setsReps.label}</div>
          </div>
          ${e.rest_sec ? `
          <div class="stat-card">
            <div class="stat-value">${formatDuration(e.rest_sec)}</div>
            <div class="stat-label">${t('ex.rest')}</div>
          </div>` : ''}
        </div>

        <div class="stat-edit-row">
          <div class="form-group">
            <label class="form-label">${t('add.sets')}</label>
            <input type="number" id="ex-sets" class="form-input" value="${e.sets}" min="1" max="20">
          </div>
          <div class="form-group">
            <label class="form-label">${t('add.reps')}</label>
            <input type="number" id="ex-reps" class="form-input" value="${e.reps}" min="0">
          </div>
          <div class="form-group">
            <label class="form-label">${t('add.duration')}</label>
            <input type="number" id="ex-dur" class="form-input" value="${e.duration_sec}" min="0">
          </div>
          <div class="form-group">
            <label class="form-label">${t('add.rest')}</label>
            <input type="number" id="ex-rest" class="form-input" value="${e.rest_sec}" min="0">
          </div>
        </div>

        <div style="margin-bottom:1.25rem;">
          <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:.6rem;">
            <h3 style="font-size:.875rem;font-weight:600;">${t('ex.conditions')}</h3>
            <button id="add-pathology-btn" class="btn btn-ghost btn-sm edit-controls" style="font-size:.75rem;">${t('ex.addCondition')}</button>
          </div>
          <div id="pathology-chips" class="pathology-chips">
            ${pathologyChipsHTML || `<span style="font-size:.85rem;color:var(--muted)">${t('ex.noneAssigned')}</span>`}
          </div>
        </div>

        <div class="edit-mode-only" style="display:flex;flex-direction:column;gap:.5rem;margin-top:1rem">
          <a href="/add.html?id=${e.id}" class="btn btn-secondary btn-sm" style="text-align:center;justify-content:center">
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
            ${t('ex.editFullForm')}
          </a>
        </div>
      </div>
    </div>
  `;

  bindEvents();
}

// ── Bind events ───────────────────────────────────────────────────────────────
function bindEvents() {
  // Edit mode toggle
  const editBtn = document.getElementById('edit-btn');
  editBtn.addEventListener('click', () => {
    const editing = document.body.classList.toggle('edit-mode');
    editBtn.textContent = editing ? t('ex.done') : t('ex.edit');
    editBtn.classList.toggle('btn-primary', editing);
    editBtn.classList.toggle('btn-secondary', !editing);

    // Toggle contenteditable
    ['ex-title', 'ex-desc', 'ex-notes'].forEach(id => {
      const el = document.getElementById(id);
      if (el) el.contentEditable = editing ? 'true' : 'false';
    });
    document.querySelectorAll('.instruction-text').forEach(el => {
      el.contentEditable = editing ? 'true' : 'false';
    });

    if (!editing) saveInlineEdits();
  });

  // Favorite
  document.getElementById('fav-btn')?.addEventListener('click', async () => {
    try {
      const newVal = !exercise.favorited;
      await api.setFavorited(exerciseId, newVal);
      exercise.favorited = newVal;
      const btn = document.getElementById('fav-btn');
      btn.classList.toggle('active', newVal);
      btn.querySelector('svg').setAttribute('fill', newVal ? 'currentColor' : 'none');
    } catch (e) { toast(e.message, 'error'); }
  });

  // Delete
  document.getElementById('delete-btn')?.addEventListener('click', async () => {
    if (!confirm(t('ex.deleteConfirm'))) return;
    try {
      await api.deleteExercise(exerciseId);
      window.location.href = '/';
    } catch (e) { toast(e.message, 'error'); }
  });

  // Add instruction
  document.getElementById('add-instruction-btn')?.addEventListener('click', async () => {
    const text = prompt('Enter instruction text:');
    if (!text?.trim()) return;
    const nextNum = (exercise.instructions || []).length + 1;
    try {
      const inst = await api.addInstruction(exerciseId, { step_number: nextNum, text: text.trim() });
      exercise.instructions = [...(exercise.instructions || []), inst];
      render();
      document.body.classList.add('edit-mode');
      document.getElementById('edit-btn').textContent = t('ex.done');
      document.getElementById('edit-btn').classList.replace('btn-secondary', 'btn-primary');
      document.querySelectorAll('.instruction-text').forEach(el => el.contentEditable = 'true');
    } catch (e) { toast(e.message, 'error'); }
  });

  // Delete instructions
  document.querySelectorAll('.instruction-delete-btn').forEach(btn => {
    btn.addEventListener('click', async () => {
      const iid = parseInt(btn.dataset.iid);
      if (!confirm('Delete this step?')) return;
      try {
        await api.deleteInstruction(exerciseId, iid);
        exercise.instructions = exercise.instructions.filter(i => i.id !== iid);
        render();
        document.body.classList.add('edit-mode');
        document.getElementById('edit-btn').textContent = t('ex.done');
        document.getElementById('edit-btn').classList.replace('btn-secondary', 'btn-primary');
        document.querySelectorAll('.instruction-text').forEach(el => el.contentEditable = 'true');
      } catch (e) { toast(e.message, 'error'); }
    });
  });

  // Remove pathology chips
  document.querySelectorAll('.pathology-chip.removable').forEach(chip => {
    chip.addEventListener('click', async () => {
      if (!document.body.classList.contains('edit-mode')) return;
      const name = chip.dataset.name;
      if (!confirm(`Remove "${name}" from this exercise?`)) return;
      try {
        await api.removeExercisePathology(exerciseId, name);
        exercise.pathologies = exercise.pathologies.filter(p => p !== name);
        document.getElementById('pathology-chips').innerHTML =
          exercise.pathologies.map(n =>
            `<span class="pathology-chip removable" data-name="${escHtml(n)}">${escHtml(n)}</span>`
          ).join('') || `<span style="font-size:.85rem;color:var(--muted)">${t('ex.noneAssigned')}</span>`;
        bindPathologyChips();
      } catch (e) { toast(e.message, 'error'); }
    });
  });

  // Add pathology
  document.getElementById('add-pathology-btn')?.addEventListener('click', async () => {
    const available = allPathologies.filter(p => !(exercise.pathologies || []).includes(p.name));
    if (available.length === 0) {
      toast('All conditions are already assigned');
      return;
    }
    const choices = available.map((p, i) => `${i + 1}. ${p.name}`).join('\n');
    const input = prompt(`Choose a condition to add:\n\n${choices}\n\nEnter the number or name:`);
    if (!input) return;
    const num = parseInt(input);
    const name = isNaN(num) ? input.trim() : available[num - 1]?.name;
    if (!name) { toast('Invalid selection', 'error'); return; }
    try {
      await api.addExercisePathology(exerciseId, name);
      exercise.pathologies = [...(exercise.pathologies || []), name];
      document.getElementById('pathology-chips').innerHTML =
        exercise.pathologies.map(n =>
          `<span class="pathology-chip removable" data-name="${escHtml(n)}">${escHtml(n)}</span>`
        ).join('');
      bindPathologyChips();
      toast('Condition added');
    } catch (e) { toast(e.message, 'error'); }
  });

  // Image upload
  document.getElementById('image-file-input').addEventListener('change', async e => {
    const file = e.target.files[0];
    if (!file) return;
    try {
      const { url } = await api.upload(file);
      await api.patchExercise(exerciseId, 'image_url', url);
      exercise.image_url = url;
      updateImageWrap(url);
      toast(t('ex.imageUpdated'));
    } catch (e) { toast(e.message, 'error'); }
  });

  // Image search open
  document.getElementById('img-search-open-btn')?.addEventListener('click', () => {
    const modal = document.getElementById('img-search-modal');
    modal.classList.add('open');
    const input = document.getElementById('img-search-input');
    input.value = exercise.title;
    input.focus();
    input.select();
  });

  // Image search close
  document.getElementById('img-search-close')?.addEventListener('click', () => {
    document.getElementById('img-search-modal').classList.remove('open');
  });
  document.getElementById('img-search-modal')?.addEventListener('click', e => {
    if (e.target === e.currentTarget) e.currentTarget.classList.remove('open');
  });

  // Image search execute
  document.getElementById('img-search-go')?.addEventListener('click', runImageSearch);
  document.getElementById('img-search-input')?.addEventListener('keydown', e => {
    if (e.key === 'Enter') runImageSearch();
  });

  // Translate button
  document.getElementById('translate-btn')?.addEventListener('click', openTranslateModal);
  document.getElementById('translate-cancel-btn')?.addEventListener('click', closeTranslateModal);
  document.getElementById('translate-modal')?.addEventListener('click', e => {
    if (e.target === e.currentTarget) closeTranslateModal();
  });
  document.getElementById('translate-generate-btn')?.addEventListener('click', runTranslation);
  document.getElementById('translate-approve-btn')?.addEventListener('click', approveTranslation);
}

function updateImageWrap(url) {
  const wrap = document.querySelector('.exercise-image-wrap');
  if (!wrap) return;
  let img = wrap.querySelector('img');
  if (!img) {
    img = document.createElement('img');
    wrap.insertBefore(img, wrap.firstChild);
    wrap.querySelector('.exercise-image-placeholder')?.remove();
  }
  img.src = url;
  img.alt = exercise.title;
}

async function runImageSearch() {
  const query = document.getElementById('img-search-input').value.trim();
  if (!query) return;
  const body = document.getElementById('img-search-body');
  body.innerHTML = `<div class="spinner" style="margin:2rem auto"></div>`;
  try {
    const result = await api.searchImages(query);
    const images = (result && result.images) ? result.images : (Array.isArray(result) ? result : []);
    if (!images.length) {
      body.innerHTML = `<p class="img-search-empty">${t('imgSearch.noResults')}</p>`;
      return;
    }
    body.innerHTML = '<div class="img-results-grid"></div>';
    const grid = body.querySelector('.img-results-grid');
    images.forEach(img => {
      const item = document.createElement('div');
      item.className = 'img-result-item';
      const el = document.createElement('img');
      el.src = img.url;
      el.loading = 'lazy';
      el.onerror = () => item.remove();
      item.appendChild(el);
      item.addEventListener('click', async () => {
        try {
          await api.patchExercise(exerciseId, 'image_url', img.url);
          exercise.image_url = img.url;
          updateImageWrap(img.url);
          document.getElementById('img-search-modal').classList.remove('open');
          toast(t('ex.imageUpdated'));
        } catch (e) { toast(e.message, 'error'); }
      });
      grid.appendChild(item);
    });
  } catch (e) {
    body.innerHTML = `<p class="img-search-empty" style="color:#dc2626">${escHtml(e.message)}</p>`;
  }
}

function bindPathologyChips() {
  document.querySelectorAll('.pathology-chip.removable').forEach(chip => {
    chip.addEventListener('click', async () => {
      if (!document.body.classList.contains('edit-mode')) return;
      const name = chip.dataset.name;
      if (!confirm(`Remove "${name}" from this exercise?`)) return;
      try {
        await api.removeExercisePathology(exerciseId, name);
        exercise.pathologies = exercise.pathologies.filter(p => p !== name);
        document.getElementById('pathology-chips').innerHTML =
          exercise.pathologies.map(n =>
            `<span class="pathology-chip removable" data-name="${escHtml(n)}">${escHtml(n)}</span>`
          ).join('') || `<span style="font-size:.85rem;color:var(--muted)">${t('ex.noneAssigned')}</span>`;
        bindPathologyChips();
      } catch (e) { toast(e.message, 'error'); }
    });
  });
}

// ── Save inline edits ─────────────────────────────────────────────────────────
async function saveInlineEdits() {
  try {
    const title = document.getElementById('ex-title')?.textContent?.trim();
    const desc  = document.getElementById('ex-desc')?.textContent?.trim();
    const notes = document.getElementById('ex-notes')?.textContent?.trim();

    const sets    = parseInt(document.getElementById('ex-sets')?.value);
    const reps    = parseInt(document.getElementById('ex-reps')?.value);
    const durSec  = parseInt(document.getElementById('ex-dur')?.value);
    const restSec = parseInt(document.getElementById('ex-rest')?.value);

    const promises = [];
    if (title && title !== exercise.title) promises.push(api.patchExercise(exerciseId, 'title', title));
    if (desc !== undefined && desc !== exercise.description) promises.push(api.patchExercise(exerciseId, 'description', desc));
    if (notes !== undefined && notes !== exercise.notes) promises.push(api.patchExercise(exerciseId, 'notes', notes));
    if (!isNaN(sets)    && sets    !== exercise.sets)         promises.push(api.patchExercise(exerciseId, 'sets',         sets));
    if (!isNaN(reps)    && reps    !== exercise.reps)         promises.push(api.patchExercise(exerciseId, 'reps',         reps));
    if (!isNaN(durSec)  && durSec  !== exercise.duration_sec) promises.push(api.patchExercise(exerciseId, 'duration_sec', durSec));
    if (!isNaN(restSec) && restSec !== exercise.rest_sec)     promises.push(api.patchExercise(exerciseId, 'rest_sec',     restSec));

    // Save updated instructions
    document.querySelectorAll('.instruction-text').forEach(async el => {
      const iid = parseInt(el.dataset.iid);
      const text = el.textContent.trim();
      const inst = (exercise.instructions || []).find(i => i.id === iid);
      if (inst && text !== inst.text) {
        promises.push(api.updateInstruction(exerciseId, iid, { step_number: inst.step_number, text }));
      }
    });

    await Promise.all(promises);
    if (promises.length > 0) {
      exercise = await api.getExercise(exerciseId);
      toast(t('ex.saved'));
    }
  } catch (e) {
    toast(e.message, 'error');
  }
}

// ── Translate modal ───────────────────────────────────────────────────────────

let _lastTranslation = null;

function openTranslateModal() {
  const modal = document.getElementById('translate-modal');
  if (!modal) return;
  // Populate original column
  populateOriginalColumn();
  document.getElementById('translate-edit-col').innerHTML = '';
  document.getElementById('translate-approve-btn').disabled = true;
  _lastTranslation = null;
  modal.classList.add('open');
}

function closeTranslateModal() {
  const modal = document.getElementById('translate-modal');
  if (modal) modal.classList.remove('open');
}

function populateOriginalColumn() {
  const direction = document.getElementById('translate-direction')?.value || 'en_to_nl';
  const e = exercise;
  const isEnToNl = direction === 'en_to_nl';
  const title = isEnToNl ? e.title : (e.title_nl || '');
  const desc  = isEnToNl ? e.description : (e.description_nl || '');
  const notes = isEnToNl ? e.notes : (e.notes_nl || '');
  const insts = (e.instructions || []).map(i => ({
    id: i.id,
    text: isEnToNl ? i.text : (i.text_nl || ''),
    step: i.step_number,
  }));

  const col = document.getElementById('translate-original-col');
  col.innerHTML = `
    <div class="translate-field"><label>Title</label><div class="translate-original">${escHtml(title)}</div></div>
    <div class="translate-field"><label>Description</label><div class="translate-original" style="white-space:pre-wrap">${escHtml(desc)}</div></div>
    ${notes ? `<div class="translate-field"><label>Notes</label><div class="translate-original" style="white-space:pre-wrap">${escHtml(notes)}</div></div>` : ''}
    ${insts.map(i => `<div class="translate-field"><label>Step ${i.step}</label><div class="translate-original">${escHtml(i.text)}</div></div>`).join('')}
  `;
}

async function runTranslation() {
  const direction = document.getElementById('translate-direction')?.value || 'en_to_nl';
  populateOriginalColumn();

  const editCol = document.getElementById('translate-edit-col');
  editCol.innerHTML = `<div class="spinner" style="margin:2rem auto"></div>`;
  document.getElementById('translate-generate-btn').disabled = true;
  document.getElementById('translate-approve-btn').disabled = true;

  try {
    const result = await api.translateExercise(exerciseId, direction);
    _lastTranslation = result;

    const isEnToNl = direction === 'en_to_nl';
    const title = isEnToNl ? (result.title_nl || '') : (result.title || '');
    const desc  = isEnToNl ? (result.description_nl || '') : (result.description || '');
    const notes = isEnToNl ? (result.notes_nl || '') : (result.notes || '');
    const insts = (result.instructions || []).map(i => ({
      id: i.id,
      text: isEnToNl ? (i.text_nl || '') : (i.text || ''),
    }));
    const origInsts = (exercise.instructions || []);

    editCol.innerHTML = `
      <div class="translate-field">
        <label>Title</label>
        <input class="form-input" id="tr-title" value="${escHtml(title)}">
      </div>
      <div class="translate-field">
        <label>Description</label>
        <textarea class="form-textarea" id="tr-desc" rows="3">${escHtml(desc)}</textarea>
      </div>
      <div class="translate-field">
        <label>Notes</label>
        <textarea class="form-textarea" id="tr-notes" rows="2">${escHtml(notes)}</textarea>
      </div>
      ${insts.map((i, idx) => `
        <div class="translate-field">
          <label>Step ${origInsts[idx]?.step_number || idx + 1}</label>
          <input class="form-input tr-inst" data-id="${i.id}" value="${escHtml(i.text)}">
        </div>`).join('')}
    `;
    document.getElementById('translate-approve-btn').disabled = false;
  } catch (e) {
    editCol.innerHTML = `<p style="color:#dc2626;font-size:.875rem">${escHtml(e.message)}</p>`;
  } finally {
    document.getElementById('translate-generate-btn').disabled = false;
  }
}

async function approveTranslation() {
  if (!_lastTranslation) return;
  const direction = document.getElementById('translate-direction')?.value || 'en_to_nl';
  const isEnToNl = direction === 'en_to_nl';

  const title = document.getElementById('tr-title')?.value || '';
  const desc  = document.getElementById('tr-desc')?.value || '';
  const notes = document.getElementById('tr-notes')?.value || '';
  const instInputs = document.querySelectorAll('.tr-inst');
  const instructions = Array.from(instInputs).map(el => ({
    id: parseInt(el.dataset.id),
    ...(isEnToNl ? { text_nl: el.value } : { text: el.value }),
  }));

  const payload = {
    direction,
    instructions,
    ...(isEnToNl ? { title_nl: title, description_nl: desc, notes_nl: notes }
                 : { title, description: desc, notes }),
  };

  try {
    document.getElementById('translate-approve-btn').disabled = true;
    exercise = await api.saveTranslations(exerciseId, payload);
    closeTranslateModal();
    render();
    toast(t('translate.saved'));
  } catch (e) {
    toast(e.message, 'error');
    document.getElementById('translate-approve-btn').disabled = false;
  }
}

load();
