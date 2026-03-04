// PhysioFlow – Plans list page

let allPlans = [];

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

function timeAgo(dateStr) {
  const diff = Date.now() - new Date(dateStr).getTime();
  const mins  = Math.floor(diff / 60000);
  const hours = Math.floor(diff / 3600000);
  const days  = Math.floor(diff / 86400000);
  if (mins  < 1)   return 'just now';
  if (mins  < 60)  return `${mins}m ago`;
  if (hours < 24)  return `${hours}h ago`;
  if (days  < 30)  return `${days}d ago`;
  return new Date(dateStr).toLocaleDateString();
}

// ── Render ────────────────────────────────────────────────────────────────────

function renderPlans() {
  const q = document.getElementById('search-input').value.toLowerCase();
  let filtered = allPlans;
  if (q) {
    filtered = filtered.filter(p =>
      p.name.toLowerCase().includes(q) ||
      (p.patient_name && p.patient_name.toLowerCase().includes(q)) ||
      (p.description && p.description.toLowerCase().includes(q)));
  }

  const countWord = filtered.length === 1 ? t('plans.countSingle') : t('plans.countPlural');
  document.getElementById('plan-count').textContent = `${filtered.length} ${countWord}`;

  const grid = document.getElementById('plans-grid');
  if (filtered.length === 0) {
    grid.innerHTML = `
      <div class="empty-state" style="grid-column:1/-1">
        <h2>${t('plans.empty')}</h2>
        <p>${t('plans.emptySub')}</p>
        <button class="btn btn-primary" onclick="openModal()">${t('plans.new')}</button>
      </div>`;
    return;
  }

  grid.innerHTML = filtered.map(p => planCardHTML(p)).join('');

  grid.querySelectorAll('.plan-card').forEach(card => {
    card.addEventListener('click', e => {
      if (e.target.closest('.plan-delete-btn')) return;
      window.location.href = `/plan.html?id=${card.dataset.id}`;
    });
  });

  grid.querySelectorAll('.plan-delete-btn').forEach(btn => {
    btn.addEventListener('click', async e => {
      e.stopPropagation();
      if (!confirm(t('plans.deleteConfirm'))) return;
      try {
        await api.deletePlan(parseInt(btn.dataset.id));
        allPlans = allPlans.filter(p => p.id !== parseInt(btn.dataset.id));
        renderPlans();
        toast(t('plans.deleted'));
      } catch (err) {
        toast(err.message, 'error');
      }
    });
  });
}

function planCardHTML(p) {
  const exCount  = p.exercise_count ?? 0;
  const exWord   = exCount === 1 ? t('plans.exCountSingle') : t('plans.exCountPlural');
  const patient  = p.patient_name ? `<div style="font-size:.8rem;color:var(--muted);margin-bottom:.2rem">${escHtml(p.patient_name)}</div>` : '';
  const desc     = p.description  ? `<div class="exercise-card-desc">${escHtml(p.description)}</div>` : '';
  return `
    <div class="exercise-card plan-card" data-id="${p.id}" style="cursor:pointer">
      <div class="exercise-card-body" style="display:flex;align-items:flex-start;gap:.75rem;">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="var(--brand)" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" style="opacity:.7;flex-shrink:0;margin-top:.15rem"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/><polyline points="10 9 9 9 8 9"/></svg>
        <div style="flex:1;min-width:0">
          ${patient}
          <div class="exercise-card-title">${escHtml(p.name)}</div>
          ${desc}
          <div class="exercise-card-meta" style="margin-top:.4rem">
            <span style="color:var(--muted); font-size:.8rem">${exCount} ${exWord}</span>
            <span style="color:var(--muted); font-size:.75rem; margin-left:auto">${timeAgo(p.updated_at)}</span>
          </div>
        </div>
        <button class="btn btn-ghost btn-icon plan-delete-btn" data-id="${p.id}" title="Delete plan" style="color:var(--muted);flex-shrink:0">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/><path d="M10 11v6"/><path d="M14 11v6"/><path d="M9 6V4h6v2"/></svg>
        </button>
      </div>
    </div>`;
}

// ── Modal ─────────────────────────────────────────────────────────────────────

function openModal() {
  document.getElementById('plan-name-input').value    = '';
  document.getElementById('plan-patient-input').value = '';
  document.getElementById('plan-desc-input').value    = '';
  document.getElementById('new-plan-modal').classList.add('open');
  document.getElementById('plan-name-input').focus();
}

function closeModal() {
  document.getElementById('new-plan-modal').classList.remove('open');
}

document.getElementById('new-plan-btn').addEventListener('click', openModal);
document.getElementById('close-modal-btn').addEventListener('click', closeModal);
document.getElementById('cancel-modal-btn').addEventListener('click', closeModal);

document.getElementById('new-plan-modal').addEventListener('click', e => {
  if (e.target === e.currentTarget) closeModal();
});

document.getElementById('save-plan-btn').addEventListener('click', async () => {
  const name    = document.getElementById('plan-name-input').value.trim();
  const patient = document.getElementById('plan-patient-input').value.trim();
  const desc    = document.getElementById('plan-desc-input').value.trim();
  if (!name) {
    toast('Plan name is required', 'error');
    return;
  }
  try {
    const plan = await api.createPlan({ name, patient_name: patient, description: desc });
    closeModal();
    window.location.href = `/plan.html?id=${plan.id}`;
  } catch (err) {
    toast(err.message, 'error');
  }
});

document.getElementById('plan-name-input').addEventListener('keydown', e => {
  if (e.key === 'Enter') document.getElementById('save-plan-btn').click();
});

// ── Search ────────────────────────────────────────────────────────────────────
document.getElementById('search-input').addEventListener('input', renderPlans);

// ── Init ──────────────────────────────────────────────────────────────────────
(async () => {
  try {
    allPlans = await api.listPlans();
  } catch (err) {
    toast(err.message, 'error');
  }
  renderPlans();
})();
