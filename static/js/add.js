// PhysioFlow – Add / Edit Exercise page

const params = new URLSearchParams(window.location.search);
const editId = params.get('id') ? parseInt(params.get('id')) : null;
let stepCount = 0;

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

// ── Image preview ─────────────────────────────────────────────────────────────
function setPreviewImage(url) {
  const preview = document.getElementById('add-image-preview');
  document.getElementById('image_url').value = url;
  if (url) {
    preview.innerHTML = `<img src="${escHtml(url)}" alt="Exercise image">`;
    document.getElementById('add-img-clear-btn').style.display = '';
  } else {
    preview.innerHTML = `<span class="add-image-placeholder">🏃</span>`;
    document.getElementById('add-img-clear-btn').style.display = 'none';
  }
}

document.getElementById('add-image-file').addEventListener('change', async e => {
  const file = e.target.files[0];
  if (!file) return;
  try {
    const { url } = await api.upload(file);
    setPreviewImage(url);
  } catch (err) { toast(err.message, 'error'); }
});

document.getElementById('add-img-clear-btn').addEventListener('click', () => setPreviewImage(''));

// ── Image search modal ────────────────────────────────────────────────────────
document.getElementById('add-img-search-btn').addEventListener('click', () => {
  const modal = document.getElementById('add-img-search-modal');
  modal.classList.add('open');
  const input = document.getElementById('add-img-search-input');
  const title = document.getElementById('title').value.trim();
  if (title) { input.value = title; }
  input.focus();
});

document.getElementById('add-img-search-close').addEventListener('click', () => {
  document.getElementById('add-img-search-modal').classList.remove('open');
});
document.getElementById('add-img-search-modal').addEventListener('click', e => {
  if (e.target === e.currentTarget) e.currentTarget.classList.remove('open');
});

document.getElementById('add-img-search-go').addEventListener('click', runAddImageSearch);
document.getElementById('add-img-search-input').addEventListener('keydown', e => {
  if (e.key === 'Enter') runAddImageSearch();
});

async function runAddImageSearch() {
  const query = document.getElementById('add-img-search-input').value.trim();
  if (!query) return;
  const body = document.getElementById('add-img-search-body');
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
      item.addEventListener('click', () => {
        setPreviewImage(img.url);
        document.getElementById('add-img-search-modal').classList.remove('open');
      });
      grid.appendChild(item);
    });
  } catch (err) {
    body.innerHTML = `<p class="img-search-empty" style="color:#dc2626">${escHtml(err.message)}</p>`;
  }
}

// ── Instructions ──────────────────────────────────────────────────────────────
function addStep(text = '') {
  stepCount++;
  const list = document.getElementById('instructions-list');
  const row = document.createElement('div');
  row.className = 'instruction-row';
  row.dataset.step = stepCount;
  row.innerHTML = `
    <span class="step-num">${stepCount}</span>
    <input type="text" class="form-input step-input" value="${escHtml(text)}"
           placeholder="${escHtml(t('add.stepPh'))}">
    <button type="button" class="btn btn-ghost btn-sm btn-icon remove-step-btn" title="Remove step">
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
    </button>`;
  row.querySelector('.remove-step-btn').addEventListener('click', () => {
    row.remove();
    renumberSteps();
  });
  list.appendChild(row);
}

function renumberSteps() {
  document.querySelectorAll('.instruction-row').forEach((row, i) => {
    row.querySelector('.step-num').textContent = i + 1;
  });
  stepCount = document.querySelectorAll('.instruction-row').length;
}

document.getElementById('add-step-btn').addEventListener('click', () => addStep());

// ── Load pathologies ──────────────────────────────────────────────────────────
async function loadPathologies(selected = []) {
  try {
    const pathologies = await api.listPathologies();
    const list = document.getElementById('pathology-list');
    list.innerHTML = pathologies.map(p => `
      <label class="pathology-check-item">
        <input type="checkbox" name="pathology" value="${escHtml(p.name)}"
               ${selected.includes(p.name) ? 'checked' : ''}>
        <span>${escHtml(p.name)}</span>
      </label>`).join('');
  } catch (e) {
    document.getElementById('pathology-list').innerHTML =
      `<p style="color:var(--muted);font-size:.85rem">${t('add.conditionsFail')}</p>`;
  }
}

// ── Load existing exercise for editing ────────────────────────────────────────
async function loadExercise() {
  if (!editId) {
    await loadPathologies();
    return;
  }
  try {
    const e = await api.getExercise(editId);
    document.getElementById('page-title').textContent = t('add.editTitle');
    document.getElementById('submit-btn').innerHTML = `
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg>
      ${t('add.update')}`;
    const translateBtn = document.getElementById('add-translate-btn');
    if (translateBtn) translateBtn.style.display = '';

    document.getElementById('title').value        = e.title;
    document.getElementById('description').value  = e.description;
    document.getElementById('sets').value         = e.sets;
    document.getElementById('reps').value         = e.reps;
    document.getElementById('duration_sec').value = e.duration_sec;
    document.getElementById('rest_sec').value     = e.rest_sec;
    document.getElementById('difficulty').value   = e.difficulty;
    document.getElementById('phase').value        = e.phase;
    document.getElementById('notes').value        = e.notes;

    if (e.image_url) setPreviewImage(e.image_url);

    (e.instructions || []).forEach(inst => addStep(inst.text));

    await loadPathologies(e.pathologies || []);
  } catch (err) {
    toast(err.message, 'error');
    await loadPathologies();
  }
}

// ── Submit ────────────────────────────────────────────────────────────────────
document.getElementById('exercise-form').addEventListener('submit', async e => {
  e.preventDefault();

  const title = document.getElementById('title').value.trim();
  if (!title) { toast(t('add.nameRequired'), 'error'); return; }

  const instructions = [...document.querySelectorAll('.instruction-row')].map((row, i) => ({
    step_number: i + 1,
    text: row.querySelector('.step-input').value.trim(),
  })).filter(inst => inst.text);

  const pathologies = [...document.querySelectorAll('input[name="pathology"]:checked')]
    .map(cb => cb.value);

  const payload = {
    title,
    description:  document.getElementById('description').value.trim(),
    image_url:    document.getElementById('image_url').value,
    sets:         parseInt(document.getElementById('sets').value) || 3,
    reps:         parseInt(document.getElementById('reps').value) || 0,
    duration_sec: parseInt(document.getElementById('duration_sec').value) || 0,
    rest_sec:     parseInt(document.getElementById('rest_sec').value) || 0,
    difficulty:   document.getElementById('difficulty').value,
    phase:        document.getElementById('phase').value,
    notes:        document.getElementById('notes').value.trim(),
    instructions,
    pathologies,
  };

  const btn = document.getElementById('submit-btn');
  btn.disabled = true;
  btn.textContent = t('add.saving');

  try {
    let saved;
    if (editId) {
      saved = await api.updateExercise(editId, payload);
    } else {
      saved = await api.createExercise(payload);
    }
    window.location.href = `/exercise.html?id=${saved.id}`;
  } catch (err) {
    toast(err.message, 'error');
    btn.disabled = false;
    btn.innerHTML = `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg> ${t('add.save')}`;
  }
});

// ── Translate modal (edit mode only) ──────────────────────────────────────────

let _addTranslation = null;

function openAddTranslateModal() {
  const modal = document.getElementById('translate-modal');
  if (!modal) return;
  populateAddOriginalColumn();
  document.getElementById('translate-edit-col').innerHTML = '';
  document.getElementById('translate-approve-btn').disabled = true;
  _addTranslation = null;
  modal.classList.add('open');
}

function closeAddTranslateModal() {
  const modal = document.getElementById('translate-modal');
  if (modal) modal.classList.remove('open');
}

function populateAddOriginalColumn() {
  const direction = document.getElementById('translate-direction')?.value || 'en_to_nl';
  const isEnToNl = direction === 'en_to_nl';
  // Source from form fields (EN)
  const title = document.getElementById('title').value.trim();
  const desc  = document.getElementById('description').value.trim();
  const notes = document.getElementById('notes').value.trim();
  const steps = [...document.querySelectorAll('.instruction-row')].map((row, i) => ({
    step: i + 1,
    text: row.querySelector('.step-input').value.trim(),
  }));

  const col = document.getElementById('translate-original-col');
  col.innerHTML = `
    <div class="translate-field"><label>Title</label><div class="translate-original">${escHtml(title)}</div></div>
    <div class="translate-field"><label>Description</label><div class="translate-original" style="white-space:pre-wrap">${escHtml(desc)}</div></div>
    ${notes ? `<div class="translate-field"><label>Notes</label><div class="translate-original" style="white-space:pre-wrap">${escHtml(notes)}</div></div>` : ''}
    ${steps.map(s => `<div class="translate-field"><label>Step ${s.step}</label><div class="translate-original">${escHtml(s.text)}</div></div>`).join('')}
  `;
}

async function runAddTranslation() {
  if (!editId) { toast('Save the exercise first before translating', 'error'); return; }
  const direction = document.getElementById('translate-direction')?.value || 'en_to_nl';
  populateAddOriginalColumn();

  const editCol = document.getElementById('translate-edit-col');
  editCol.innerHTML = `<div class="spinner" style="margin:2rem auto"></div>`;
  document.getElementById('translate-generate-btn').disabled = true;
  document.getElementById('translate-approve-btn').disabled = true;

  try {
    const result = await api.translateExercise(editId, direction);
    _addTranslation = result;

    const isEnToNl = direction === 'en_to_nl';
    const title = isEnToNl ? (result.title_nl || '') : (result.title || '');
    const desc  = isEnToNl ? (result.description_nl || '') : (result.description || '');
    const notes = isEnToNl ? (result.notes_nl || '') : (result.notes || '');
    const insts = (result.instructions || []).map(i => ({
      id: i.id,
      text: isEnToNl ? (i.text_nl || '') : (i.text || ''),
    }));
    const steps = [...document.querySelectorAll('.instruction-row')];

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
          <label>Step ${steps[idx] ? idx + 1 : idx + 1}</label>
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

async function approveAddTranslation() {
  if (!_addTranslation || !editId) return;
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
    await api.saveTranslations(editId, payload);
    closeAddTranslateModal();
    toast(t('translate.saved'));
  } catch (e) {
    toast(e.message, 'error');
    document.getElementById('translate-approve-btn').disabled = false;
  }
}

document.getElementById('add-translate-btn')?.addEventListener('click', openAddTranslateModal);
document.getElementById('translate-cancel-btn')?.addEventListener('click', closeAddTranslateModal);
document.getElementById('translate-modal')?.addEventListener('click', e => {
  if (e.target === e.currentTarget) closeAddTranslateModal();
});
document.getElementById('translate-generate-btn')?.addEventListener('click', runAddTranslation);
document.getElementById('translate-approve-btn')?.addEventListener('click', approveAddTranslation);

// ── Init ──────────────────────────────────────────────────────────────────────
loadExercise();
