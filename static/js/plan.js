// PhysioFlow – Plan detail page

const params  = new URLSearchParams(window.location.search);
const planId  = parseInt(params.get('id'));

let plan           = null;
let planExercises  = [];
let allExercises   = [];
let allPathologies = [];
let modifyTarget   = null; // current PlanExercise being modified

// ── Helpers ───────────────────────────────────────────────────────────────────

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

function fmtSetsReps(pe) {
  const sets = pe.sets;
  let base;
  if (pe.duration_sec > 0) {
    const d = pe.duration_sec;
    const dur = d < 60 ? `${d}s` : `${Math.round(d/60)}m`;
    base = `${sets}×${dur}`;
  } else {
    base = `${sets}×${pe.reps} reps`;
  }
  const tpd = pe.times_per_day ?? 1;
  return `${base} · ${tpd}×/day`;
}

// ── Meta strip ────────────────────────────────────────────────────────────────

function renderMeta() {
  if (!plan) return;
  const strip = document.getElementById('plan-meta-strip');
  const patient = plan.patient_name
    ? `<div class="plan-patient-display">${escHtml(plan.patient_name)}</div>`
    : '';
  const desc = plan.description
    ? `<div class="plan-desc-display">${escHtml(plan.description)}</div>`
    : '';

  strip.innerHTML = `
    <div class="plan-meta-main">
      <div class="plan-name-display">${escHtml(plan.name)}</div>
      ${patient}
      ${desc}
    </div>
    <div class="plan-meta-actions">
      <button class="btn btn-secondary btn-sm" id="print-plan-btn">
        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="6 9 6 2 18 2 18 9"/><path d="M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2"/><rect x="6" y="14" width="12" height="8"/></svg>
        ${t('plan.print')}
      </button>
      <button class="btn btn-secondary btn-sm" id="export-html-btn">
        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
        ${t('plan.exportHtml')}
      </button>
      <button class="btn btn-secondary btn-sm" id="edit-plan-btn">${t('plan.edit')}</button>
      <button class="btn btn-danger btn-sm" id="delete-plan-btn">${t('plan.delete')}</button>
    </div>`;

  document.getElementById('edit-plan-btn').addEventListener('click', openEditModal);
  document.getElementById('delete-plan-btn').addEventListener('click', deletePlan);
  document.getElementById('print-plan-btn').addEventListener('click', printPlan);
  document.getElementById('export-html-btn').addEventListener('click', exportHTML);
}

// ── Exercise rows ─────────────────────────────────────────────────────────────

function renderExercises() {
  const list = document.getElementById('plan-ex-list');
  if (planExercises.length === 0) {
    list.innerHTML = `
      <div class="empty-state">
        <h2>${t('plan.empty')}</h2>
        <p>${t('plan.emptySub')}</p>
      </div>`;
    return;
  }

  list.innerHTML = planExercises.map((pe, idx) => {
    const thumb = pe.image_url
      ? `<img src="${escHtml(pe.image_url)}" alt="${escHtml(pe.title)}">`
      : `<span class="plan-ex-thumb-placeholder">🏃</span>`;

    const modBadge = pe.is_modified
      ? `<span class="badge badge-modified">${t('plan.modified')}</span>`
      : '';

    return `
      <div class="plan-ex-row" data-id="${pe.id}" data-idx="${idx}" draggable="true">
        <span class="drag-handle" title="Drag to reorder">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="9" cy="5" r="1" fill="currentColor"/><circle cx="9" cy="12" r="1" fill="currentColor"/><circle cx="9" cy="19" r="1" fill="currentColor"/><circle cx="15" cy="5" r="1" fill="currentColor"/><circle cx="15" cy="12" r="1" fill="currentColor"/><circle cx="15" cy="19" r="1" fill="currentColor"/></svg>
        </span>
        <div class="plan-ex-thumb">${thumb}</div>
        <div class="plan-ex-info">
          <div class="plan-ex-title">${escHtml(pe.title)}</div>
          <div class="plan-ex-badges">
            <span class="badge badge-${pe.phase}">${tPhase(pe.phase)}</span>
            <span class="badge badge-${pe.difficulty}">${tDiff(pe.difficulty)}</span>
            ${modBadge}
          </div>
        </div>
        <div class="plan-ex-stats">${fmtSetsReps(pe)}</div>
        <div class="plan-ex-actions">
          <button class="btn btn-secondary btn-sm modify-btn" data-id="${pe.id}">${t('plan.modify')}</button>
          <button class="btn btn-ghost btn-sm btn-icon remove-btn" data-id="${pe.id}" title="Remove from plan">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
          </button>
        </div>
      </div>`;
  }).join('');

  // Modify buttons
  list.querySelectorAll('.modify-btn').forEach(btn => {
    btn.addEventListener('click', () => openModifyModal(parseInt(btn.dataset.id)));
  });

  // Remove buttons
  list.querySelectorAll('.remove-btn').forEach(btn => {
    btn.addEventListener('click', async () => {
      const peId = parseInt(btn.dataset.id);
      try {
        await api.removePlanExercise(planId, peId);
        planExercises = planExercises.filter(pe => pe.id !== peId);
        renderExercises();
        toast(t('plan.removed'));
      } catch (err) {
        toast(err.message, 'error');
      }
    });
  });

  // Drag-and-drop reorder
  initDragAndDrop();
}

// ── Drag-and-drop ─────────────────────────────────────────────────────────────

let dragSrc = null;

function initDragAndDrop() {
  const rows = document.querySelectorAll('.plan-ex-row');
  rows.forEach(row => {
    row.addEventListener('dragstart', e => {
      dragSrc = row;
      e.dataTransfer.effectAllowed = 'move';
      row.style.opacity = '.4';
    });
    row.addEventListener('dragend', () => { row.style.opacity = ''; });
    row.addEventListener('dragover', e => { e.preventDefault(); e.dataTransfer.dropEffect = 'move'; });
    row.addEventListener('drop', async e => {
      e.preventDefault();
      if (dragSrc === row) return;

      const list = document.getElementById('plan-ex-list');
      const rows = [...list.querySelectorAll('.plan-ex-row')];
      const srcIdx = rows.indexOf(dragSrc);
      const dstIdx = rows.indexOf(row);

      // Reorder in-memory
      const moved = planExercises.splice(srcIdx, 1)[0];
      planExercises.splice(dstIdx, 0, moved);

      renderExercises();

      try {
        await api.reorderPlanExercises(planId, planExercises.map(pe => pe.id));
      } catch (err) {
        toast(err.message, 'error');
      }
    });
  });
}

// ── Edit Plan modal ───────────────────────────────────────────────────────────

function openEditModal() {
  document.getElementById('edit-name').value    = plan.name;
  document.getElementById('edit-patient').value = plan.patient_name;
  document.getElementById('edit-desc').value    = plan.description;
  document.getElementById('edit-plan-modal').classList.add('open');
  document.getElementById('edit-name').focus();
}

function closeEditModal() {
  document.getElementById('edit-plan-modal').classList.remove('open');
}

document.getElementById('close-edit-modal').addEventListener('click', closeEditModal);
document.getElementById('cancel-edit-btn').addEventListener('click', closeEditModal);
document.getElementById('edit-plan-modal').addEventListener('click', e => { if (e.target === e.currentTarget) closeEditModal(); });

document.getElementById('save-edit-btn').addEventListener('click', async () => {
  const name    = document.getElementById('edit-name').value.trim();
  const patient = document.getElementById('edit-patient').value.trim();
  const desc    = document.getElementById('edit-desc').value.trim();
  if (!name) { toast('Name is required', 'error'); return; }
  try {
    plan = await api.updatePlan(planId, { name, patient_name: patient, description: desc });
    closeEditModal();
    renderMeta();
    document.title = `PhysioFlow – ${plan.name}`;
    toast(t('plan.saved'));
  } catch (err) {
    toast(err.message, 'error');
  }
});

// ── Delete plan ───────────────────────────────────────────────────────────────

async function deletePlan() {
  if (!confirm(t('plan.deleteConfirm'))) return;
  try {
    await api.deletePlan(planId);
    window.location.href = '/plans.html';
  } catch (err) {
    toast(err.message, 'error');
  }
}

// ── Exercise Picker ───────────────────────────────────────────────────────────

let pickerPathology = '';
const pickerSelected = new Set();

function openPicker() {
  pickerSelected.clear();
  document.getElementById('picker-search').value = '';
  pickerPathology = '';
  renderPickerFilters();
  renderPickerList();
  document.getElementById('picker-modal').classList.add('open');
  document.getElementById('picker-search').focus();
}

function closePicker() {
  document.getElementById('picker-modal').classList.remove('open');
}

document.getElementById('add-ex-btn').addEventListener('click', openPicker);
document.getElementById('close-picker-btn').addEventListener('click', closePicker);
document.getElementById('cancel-picker-btn').addEventListener('click', closePicker);
document.getElementById('picker-modal').addEventListener('click', e => { if (e.target === e.currentTarget) closePicker(); });

function renderPickerFilters() {
  const container = document.getElementById('picker-pathology-filters');
  const all = [{ name: 'All', value: '' }, ...allPathologies.map(p => ({ name: p.name, value: p.name }))];
  container.innerHTML = all.map(f =>
    `<button class="tag-filter-btn ${pickerPathology === f.value ? 'active' : ''}" data-value="${escHtml(f.value)}">${escHtml(f.name)}</button>`
  ).join('');
  container.querySelectorAll('.tag-filter-btn').forEach(btn => {
    btn.addEventListener('click', () => {
      pickerPathology = btn.dataset.value;
      renderPickerFilters();
      renderPickerList();
    });
  });
}

function renderPickerList() {
  const q = document.getElementById('picker-search').value.toLowerCase();
  const existingIds = new Set(planExercises.map(pe => pe.exercise_id));

  let filtered = allExercises.filter(e => !existingIds.has(e.id));
  if (pickerPathology) filtered = filtered.filter(e => e.pathologies && e.pathologies.includes(pickerPathology));
  if (q) filtered = filtered.filter(e => e.title.toLowerCase().includes(q) || e.description.toLowerCase().includes(q));

  const container = document.getElementById('picker-list');
  if (filtered.length === 0) {
    container.innerHTML = `<div style="padding:1rem; text-align:center; color:var(--muted); font-size:.875rem;">${t('plan.picker.none')}</div>`;
    updatePickerCount();
    return;
  }

  container.innerHTML = filtered.map(e => {
    const checked = pickerSelected.has(e.id);
    const thumb = e.image_url
      ? `<img src="${escHtml(e.image_url)}" alt="${escHtml(e.title)}">`
      : `<span style="font-size:1rem">🏃</span>`;
    return `
      <label class="picker-item" data-id="${e.id}">
        <input type="checkbox" ${checked ? 'checked' : ''} data-id="${e.id}">
        <div class="picker-item-thumb">${thumb}</div>
        <div class="picker-item-info">
          <div class="picker-item-title">${escHtml(e.title)}</div>
          <div class="picker-item-sub">${tPhase(e.phase)} · ${tDiff(e.difficulty)}</div>
        </div>
      </label>`;
  }).join('');

  container.querySelectorAll('input[type="checkbox"]').forEach(cb => {
    cb.addEventListener('change', () => {
      const id = parseInt(cb.dataset.id);
      if (cb.checked) pickerSelected.add(id);
      else pickerSelected.delete(id);
      updatePickerCount();
    });
  });

  updatePickerCount();
}

function updatePickerCount() {
  const n = pickerSelected.size;
  document.getElementById('picker-selected-count').textContent =
    n > 0 ? `${n} ${t('plan.picker.selected')}` : '';
}

document.getElementById('picker-search').addEventListener('input', renderPickerList);

document.getElementById('add-selected-btn').addEventListener('click', async () => {
  if (pickerSelected.size === 0) { toast('Select at least one exercise', 'error'); return; }
  const btn = document.getElementById('add-selected-btn');
  btn.disabled = true;
  try {
    for (const eid of pickerSelected) {
      const pe = await api.addPlanExercise(planId, { exercise_id: eid });
      if (pe) planExercises.push(pe);
    }
    closePicker();
    renderExercises();
    const addedWord = pickerSelected.size === 1 ? t('plan.addedSingle') : t('plan.addedPlural');
    toast(`${pickerSelected.size} ${addedWord}`);
  } catch (err) {
    toast(err.message, 'error');
  } finally {
    btn.disabled = false;
  }
});

// ── Modify Override modal ─────────────────────────────────────────────────────

function openModifyModal(peId) {
  modifyTarget = planExercises.find(pe => pe.id === peId);
  if (!modifyTarget) return;

  document.getElementById('modify-modal-title').textContent = `Modify: ${modifyTarget.title}`;

  // Times per day
  document.getElementById('mod-times-per-day').value = (modifyTarget.times_per_day ?? 1) > 1 ? modifyTarget.times_per_day : '';

  // Populate fields — show override value if set, else base value as placeholder
  const { base_sets, base_reps, base_duration_sec, base_rest_sec, base_notes,
          sets_override, reps_override, duration_sec_override, rest_sec_override, notes_override } = modifyTarget;

  setModifyField('mod-sets',     'mod-sets-hint',     sets_override,         base_sets,         `Base: ${base_sets}`);
  setModifyField('mod-reps',     'mod-reps-hint',     reps_override,         base_reps,         `Base: ${base_reps}`);
  setModifyField('mod-duration', 'mod-duration-hint', duration_sec_override, base_duration_sec, `Base: ${base_duration_sec}s`);
  setModifyField('mod-rest',     'mod-rest-hint',     rest_sec_override,     base_rest_sec,     `Base: ${base_rest_sec}s`);

  const notesEl = document.getElementById('mod-notes');
  notesEl.value = notes_override !== null && notes_override !== undefined ? notes_override : '';
  notesEl.placeholder = base_notes || 'No base notes';
  document.getElementById('mod-notes-hint').textContent = base_notes ? `Base: ${base_notes.substring(0,60)}${base_notes.length > 60 ? '…' : ''}` : '';

  document.getElementById('modify-modal').classList.add('open');
}

function setModifyField(inputId, hintId, overrideVal, baseVal, hintText) {
  const input = document.getElementById(inputId);
  input.value = (overrideVal !== null && overrideVal !== undefined) ? overrideVal : '';
  input.placeholder = String(baseVal);
  document.getElementById(hintId).textContent = hintText;
}

function closeModifyModal() {
  document.getElementById('modify-modal').classList.remove('open');
  modifyTarget = null;
}

document.getElementById('close-modify-btn').addEventListener('click', closeModifyModal);
document.getElementById('cancel-modify-btn').addEventListener('click', closeModifyModal);
document.getElementById('modify-modal').addEventListener('click', e => { if (e.target === e.currentTarget) closeModifyModal(); });

// Reset buttons
document.querySelectorAll('.reset-btn').forEach(btn => {
  btn.addEventListener('click', () => {
    const field = btn.dataset.field;
    if (field === 'sets')     document.getElementById('mod-sets').value     = '';
    if (field === 'reps')     document.getElementById('mod-reps').value     = '';
    if (field === 'duration') document.getElementById('mod-duration').value = '';
    if (field === 'rest')     document.getElementById('mod-rest').value     = '';
    if (field === 'notes')    document.getElementById('mod-notes').value    = '';
  });
});

document.getElementById('save-modify-btn').addEventListener('click', async () => {
  if (!modifyTarget) return;
  const tpdVal  = document.getElementById('mod-times-per-day').value.trim();
  const setsVal = document.getElementById('mod-sets').value.trim();
  const repsVal = document.getElementById('mod-reps').value.trim();
  const durVal  = document.getElementById('mod-duration').value.trim();
  const restVal = document.getElementById('mod-rest').value.trim();
  const notesVal = document.getElementById('mod-notes').value;

  const req = {
    times_per_day:         tpdVal   !== '' ? Math.max(1, parseInt(tpdVal)) : 1,
    sets_override:         setsVal  !== '' ? parseInt(setsVal)  : null,
    reps_override:         repsVal  !== '' ? parseInt(repsVal)  : null,
    duration_sec_override: durVal   !== '' ? parseInt(durVal)   : null,
    rest_sec_override:     restVal  !== '' ? parseInt(restVal)  : null,
    notes_override:        notesVal !== '' ? notesVal           : null,
  };

  try {
    const updated = await api.updatePlanExercise(planId, modifyTarget.id, req);
    if (updated) {
      const idx = planExercises.findIndex(pe => pe.id === modifyTarget.id);
      if (idx !== -1) planExercises[idx] = updated;
    }
    closeModifyModal();
    renderExercises();
    toast(t('plan.overrideSaved'));
  } catch (err) {
    toast(err.message, 'error');
  }
});

// ── Export / Print ────────────────────────────────────────────────────────────

async function fetchFullExercises() {
  return Promise.all(planExercises.map(pe => api.getExercise(pe.exercise_id)));
}

function buildPrintHTML(planData, planExs, fullExs, lang) {
  const date = new Date().toLocaleDateString(lang === 'nl' ? 'nl-NL' : 'en-GB', { day: 'numeric', month: 'long', year: 'numeric' });

  const exerciseCards = planExs.map((pe, i) => {
    const ex = fullExs[i];
    const title = (lang === 'nl' && ex.title_nl) ? ex.title_nl : ex.title;
    const notes = pe.notes_override != null ? pe.notes_override
                : (lang === 'nl' && ex.notes_nl) ? ex.notes_nl : ex.notes;

    const setsReps = pe.duration_sec > 0
      ? `${pe.sets} × ${pe.duration_sec}s`
      : `${pe.sets} × ${pe.reps} reps`;
    const restStr = pe.rest_sec > 0 ? ` &nbsp;·&nbsp; rest ${pe.rest_sec}s` : '';
    const tpdStr  = ` &nbsp;·&nbsp; ${pe.times_per_day ?? 1}×/day`;

    const imgHTML = ex.image_url
      ? `<img class="ex-img" src="${ex.image_url}" alt="${escHtml(title)}">`
      : `<div class="ex-img-ph">🏃</div>`;

    const insts = (ex.instructions || []).map(inst => {
      const text = (lang === 'nl' && inst.text_nl) ? inst.text_nl : inst.text;
      return `<li>${escHtml(text)}</li>`;
    }).join('');

    return `
      <div class="ex-card">
        ${imgHTML}
        <div class="ex-body">
          <div class="ex-title">${escHtml(title)}</div>
          <div class="ex-rx">${escHtml(setsReps)}${restStr}${tpdStr}</div>
          ${insts ? `<ol class="ex-steps">${insts}</ol>` : ''}
          ${notes ? `<div class="ex-notes">${escHtml(notes)}</div>` : ''}
        </div>
      </div>`;
  }).join('');

  const patientLine = planData.patient_name ? `<div class="hdr-sub">${escHtml(planData.patient_name)}</div>` : '';
  const descLine    = planData.description   ? `<div class="hdr-sub">${escHtml(planData.description)}</div>`   : '';

  return `<!DOCTYPE html>
<html lang="${lang}">
<head>
<meta charset="UTF-8">
<title>${escHtml(planData.name)}</title>
<style>
  @page { size: A4 portrait; margin: 12mm 14mm; }
  *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: -apple-system, 'Segoe UI', Arial, sans-serif; font-size: 9pt; color: #1a1a1a; background: #fff; }

  /* Header */
  .hdr { display: flex; justify-content: space-between; align-items: flex-start;
         padding-bottom: 3mm; margin-bottom: 4mm; border-bottom: 2px solid #0070c0; }
  .hdr-logo { font-size: 11pt; font-weight: 800; color: #0070c0; letter-spacing: -.02em; }
  .hdr-logo span { color: #00b4d8; }
  .hdr-plan { font-size: 12pt; font-weight: 700; margin-bottom: 1mm; }
  .hdr-sub  { font-size: 8pt; color: #555; margin-top: .5mm; }
  .hdr-date { font-size: 8pt; color: #777; white-space: nowrap; margin-top: 1mm; }

  /* Exercise grid */
  .ex-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 3.5mm; }

  /* Exercise card */
  .ex-card { display: flex; gap: 3mm; padding: 3.5mm; border: 1px solid #d0d7de;
             border-radius: 3mm; break-inside: avoid; }
  .ex-img  { width: 24mm; height: 20mm; object-fit: cover; border-radius: 2mm;
             flex-shrink: 0; background: #f0f4f8; }
  .ex-img-ph { width: 24mm; height: 20mm; flex-shrink: 0; background: #f0f4f8;
               border-radius: 2mm; display: flex; align-items: center;
               justify-content: center; font-size: 16pt; color: #aaa; }
  .ex-body { flex: 1; min-width: 0; }
  .ex-title { font-weight: 700; font-size: 9pt; line-height: 1.2; margin-bottom: 1mm; }
  .ex-rx    { font-size: 8pt; font-weight: 600; color: #0070c0; margin-bottom: 1.5mm; }
  .ex-steps { padding-left: 3.5mm; font-size: 7.5pt; color: #333; line-height: 1.45; }
  .ex-steps li { margin-bottom: .4mm; }
  .ex-notes { font-size: 7pt; color: #666; margin-top: 1.5mm; font-style: italic; }

  /* Footer */
  .ftr { margin-top: 4mm; padding-top: 2mm; border-top: 1px solid #e0e0e0;
         font-size: 7pt; color: #aaa; display: flex; justify-content: space-between; }

  @media print {
    body { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  }
</style>
</head>
<body>
  <div class="hdr">
    <div>
      <div class="hdr-logo">Physio<span>Flow</span></div>
      <div class="hdr-plan">${escHtml(planData.name)}</div>
      ${patientLine}${descLine}
    </div>
    <div class="hdr-date">${date}</div>
  </div>

  <div class="ex-grid">
    ${exerciseCards}
  </div>

  <div class="ftr">
    <span>PhysioFlow</span>
    <span>${date}</span>
  </div>
</body>
</html>`;
}

async function printPlan() {
  const btn = document.getElementById('print-plan-btn');
  if (btn) btn.disabled = true;
  try {
    const fullExs = await fetchFullExercises();
    const lang = typeof getLang === 'function' ? getLang() : 'en';
    const html = buildPrintHTML(plan, planExercises, fullExs, lang);

    const iframe = document.createElement('iframe');
    iframe.style.cssText = 'position:fixed;top:-9999px;left:-9999px;width:0;height:0;border:none;';
    document.body.appendChild(iframe);
    iframe.contentDocument.write(html);
    iframe.contentDocument.close();
    iframe.contentWindow.focus();
    iframe.contentWindow.onafterprint = () => document.body.removeChild(iframe);
    setTimeout(() => iframe.contentWindow.print(), 600);
  } catch (err) {
    toast(err.message, 'error');
  } finally {
    if (btn) btn.disabled = false;
  }
}

async function exportHTML() {
  const btn = document.getElementById('export-html-btn');
  if (btn) btn.disabled = true;
  try {
    const fullExs = await fetchFullExercises();
    const lang = typeof getLang === 'function' ? getLang() : 'en';
    const html = buildPrintHTML(plan, planExercises, fullExs, lang);
    const blob = new Blob([html], { type: 'text/html; charset=utf-8' });
    const url  = URL.createObjectURL(blob);
    const a    = document.createElement('a');
    a.href     = url;
    a.download = (plan.name.replace(/[^a-z0-9]/gi, '-').toLowerCase() || 'plan') + '.html';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  } catch (err) {
    toast(err.message, 'error');
  } finally {
    if (btn) btn.disabled = false;
  }
}

// ── Init ──────────────────────────────────────────────────────────────────────

if (!planId) {
  document.getElementById('plan-meta-strip').innerHTML = `<div class="empty-state"><h2>Invalid plan URL</h2></div>`;
} else {
  (async () => {
    try {
      [plan, planExercises, allExercises, allPathologies] = await Promise.all([
        api.getPlan(planId),
        api.listPlanExercises(planId),
        api.listExercises(),
        api.listPathologies(),
      ]);
    } catch (err) {
      toast(err.message, 'error');
      document.getElementById('plan-meta-strip').innerHTML = `<div class="empty-state"><h2>${escHtml(err.message)}</h2></div>`;
      return;
    }

    if (!plan) {
      document.getElementById('plan-meta-strip').innerHTML = `<div class="empty-state"><h2>Plan not found</h2></div>`;
      return;
    }

    document.title = `PhysioFlow – ${plan.name}`;
    renderMeta();
    renderExercises();
    document.getElementById('add-ex-btn').style.display = 'inline-flex';
  })();
}
